package access

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

var keyName = regexp.MustCompile("^[A-Za-z0-9_][A-Za-z0-9_.-]{0,119}$")

func validKeyName(name string) bool {
	return keyName.MatchString(name) && filepath.IsLocal(name) && !strings.HasSuffix(strings.ToLower(name), ".pub") && !strings.HasSuffix(name, ".")
}

func publicFile(dir, name string) (string, error) {
	if !validKeyName(name) {
		return "", errors.New("use a key filename in .ssh without the .pub suffix")
	}
	path := filepath.Join(dir, name+".pub")
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return "", errors.New("expected a matching .pub file in .ssh")
	}
	data, e := os.ReadFile(path)
	if e != nil {
		return "", e
	}
	key, _, e := PublicKey(string(data))
	if e != nil || !strings.HasPrefix(key, "ssh-ed25519 ") {
		return "", errors.New("automatic loading requires an Ed25519 viewing key. Use agent mode for hardware keys")
	}
	return key, nil
}

func keyDirectory() (string, error) {
	home, e := os.UserHomeDir()
	if e != nil || !filepath.IsAbs(home) {
		return "", errors.New("cannot locate home directory")
	}
	return filepath.Join(home, ".ssh"), nil
}

func ViewingKey(name string) (string, error) {
	dir, e := keyDirectory()
	if e != nil {
		return "", e
	}
	return publicFile(dir, name)
}

func (v Profile) keyPath(dir string) (string, error) {
	key, e := publicFile(dir, v.Autoload)
	if e != nil {
		return "", e
	}
	if v.Identity != key {
		return "", errors.New("viewing key differs from the enrolled public key")
	}
	path := filepath.Join(dir, v.Autoload)
	if e = checkPath(path, false); e != nil {
		return "", errors.New("check viewing key permissions and ownership in .ssh")
	}
	return path, nil
}

// ssh-keygen can prefer a stale adjacent .pub file. A private temporary
// directory provides a name without a companion so OpenSSH fingerprints
// the public portion embedded in the key file, even when it is encrypted.
func (v Profile) verifyKeyFile(ctx context.Context, path string) error {
	tool := sshPath()
	if !filepath.IsAbs(tool) {
		return errors.New("system OpenSSH unavailable")
	}
	dir, e := os.MkdirTemp("", "pulsar-key-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	if e = checkPath(dir, true); e != nil {
		return e
	}
	alias := filepath.Join(dir, "view")
	if e = os.Symlink(path, alias); e != nil {
		return errors.New("automatic key verification requires local symbolic links. Use the preloaded agent mode")
	}
	keygen := filepath.Join(filepath.Dir(tool), "ssh-keygen"+filepath.Ext(tool))
	out, e := exec.CommandContext(ctx, keygen, "-E", "sha256", "-lf", alias).Output()
	fields := strings.Fields(string(out))
	_, expected, parseErr := PublicKey(v.Identity)
	if e != nil || parseErr != nil || len(fields) < 2 || fields[1] != expected {
		return errors.New("OpenSSH could not verify the viewing key against the enrolled fingerprint")
	}
	return nil
}

// Only OpenSSH opens the private key. Recheck the selected identity after loading.
func (v Profile) loadKey(ctx context.Context, setup bool) error {
	if v.Autoload == "" {
		return nil
	}
	if os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_CLIENT") != "" {
		return errors.New("automatic key loading requires a trusted local login")
	}
	dir, e := keyDirectory()
	if e != nil {
		return e
	}
	path, e := v.keyPath(dir)
	if e != nil {
		return e
	}
	if setup {
		if e = setupAgent(ctx); e != nil {
			return e
		}
	}
	contains := func() bool {
		keys, e := identities(ctx, v.agentSocket())
		return e == nil && slices.Contains(keys, v.Identity)
	}
	if !(setup && runtime.GOOS == "darwin") && contains() {
		return nil
	}
	if e = v.verifyKeyFile(ctx, path); e != nil {
		return e
	}
	args := []string{path}
	if runtime.GOOS == "darwin" {
		args = append([]string{"--apple-use-keychain"}, args...)
	}
	tool := sshPath()
	if !filepath.IsAbs(tool) {
		return errors.New("system OpenSSH unavailable")
	}
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(tool), "ssh-add"+filepath.Ext(tool)), args...)
	v.useAgent(cmd)
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	if cmd.Run() != nil || !contains() {
		return errors.New("OpenSSH could not load the selected viewing key. Check your login agent and key store")
	}
	return nil
}

func (v Profile) SetupAutoload(ctx context.Context) error {
	if e := v.Validate(); e != nil {
		return e
	}
	return v.loadKey(ctx, true)
}

func (v Profile) useAgent(cmd *exec.Cmd) {
	if socket := v.agentSocket(); socket != "" {
		cmd.Env = append(os.Environ(), "SSH_AUTH_SOCK="+socket)
	}
}
