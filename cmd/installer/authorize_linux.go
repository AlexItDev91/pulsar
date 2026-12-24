package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/AlexItDev91/pulsar/internal/access"
)

const (
	sshConfig = "/etc/ssh/sshd_config"
	keys      = config + "/authorized_keys"
	viewer    = "pulsar-view"
)

func owned(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Uid == 0
}
func reloadUnit() (string, error) {
	for _, unit := range []string{"ssh.service", "sshd.service"} {
		if exec.Command("systemctl", "is-active", "--quiet", unit).Run() == nil {
			return unit, nil
		}
	}
	return "", errors.New("start the existing SSH service before enrolling a viewer")
}
func installedPolicy(config []byte) string {
	for _, block := range []string{policy, legacyPolicy} {
		if bytes.HasSuffix(config, []byte(block)) {
			return block
		}
	}
	return ""
}

func verifyPolicy(path, block string) error {
	if e := command("sshd", "-t", "-f", path); e != nil {
		return e
	}
	out, e := exec.Command("sshd", "-T", "-f", path, "-C", "user=pulsar-view,host=localhost,addr=127.0.0.1").Output()
	if e != nil {
		return e
	}
	for _, line := range strings.Split(block, "\n") {
		if !strings.HasPrefix(line, "    ") {
			continue
		}
		field, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		if !bytes.Contains(out, []byte(strings.ToLower(field)+" "+value+"\n")) {
			return fmt.Errorf("SSH setting %s is overridden", field)
		}
	}
	return nil
}
func authorize() error {
	if len(os.Args) != 2 {
		return errors.New("authorize reads a public key from the terminal")
	}
	if !exists(root+"/current/exporter") || !exists(root+"/.managed") {
		return errors.New("install Pulsar before enrollment")
	}
	unit, e := reloadUnit()
	if e != nil {
		return e
	}
	info, e := os.Lstat(sshConfig)
	if e != nil || !info.Mode().IsRegular() || !owned(info) || info.Mode().Perm()&0022 != 0 {
		return errors.New("expected a root-owned regular sshd_config")
	}
	original, e := os.ReadFile(sshConfig)
	if e != nil {
		return e
	}
	block := installedPolicy(original)
	existing := block != ""
	if block == legacyPolicy {
		fmt.Fprintln(os.Stderr, "Legacy viewer policy shares four sessions. For per-key limits, append '    ExposeAuthInfo yes' to the managed Match block, validate sshd_config and reload SSH.")
	}
	if !existing && (account(viewer) || exists(keys) || bytes.Contains(original, []byte(viewer))) {
		return errors.New("conflicting viewer account or SSH policy")
	}
	if existing && !account(viewer) {
		return errors.New("managed viewer account missing")
	}
	pub, e := os.ReadFile("/etc/ssh/ssh_host_ed25519_key.pub")
	if e != nil {
		return e
	}
	host, fp, e := access.PublicKey(string(pub))
	if e != nil {
		return e
	}
	fmt.Println("Verify through the trusted server console. Host public key:", host)
	fmt.Println("Host fingerprint:", fp)
	fmt.Println("Keep an independent admin session open. Enrollment adds a restricted Match User block at the end of sshd_config and reloads SSH on first use.")
	fmt.Print("Paste the public viewing key: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return errors.New("no public key supplied")
	}
	key, fingerprint, e := access.PublicKey(scanner.Text())
	if e != nil {
		return e
	}
	if key == host {
		return errors.New("use a distinct operator key")
	}
	fmt.Println("Viewing key fingerprint:", fingerprint)
	fmt.Print("Check the fingerprint with the operator and type AUTHORIZE to proceed: ")
	if !scanner.Scan() || scanner.Text() != "AUTHORIZE" {
		return errors.New("enrollment cancelled")
	}
	if !existing {
		if e = setupSSH(original, unit, info.Mode().Perm()); e != nil {
			return e
		}
	} else if e = verifyPolicy(sshConfig, block); e != nil {
		return e
	}
	if e = command("usermod", "--shell", "/bin/sh", viewer); e != nil {
		return e
	}
	if e = addViewingKey(keys, key); e != nil {
		return e
	}
	fmt.Println("Read-only viewing key authorized.")
	return nil
}

func addViewingKey(path, key string) error {
	old, e := os.ReadFile(path)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	entry := []byte(`restrict,command="/opt/pulsar/current/exporter" ` + key)
	for line := range bytes.Lines(old) {
		if bytes.Equal(bytes.TrimRight(line, "\r\n"), entry) {
			return nil
		}
	}
	if len(old) > 0 && old[len(old)-1] != '\n' {
		old = append(old, '\n')
	}
	return write(path, append(append(old, entry...), '\n'), 0644)
}

type sshFiles struct{ path, backup string }

func setupSSH(original []byte, unit string, mode os.FileMode) error {
	return (sshFiles{sshConfig, config + "/sshd_config.before-pulsar"}).setup(original, unit, mode)
}

func (s sshFiles) setup(original []byte, unit string, mode os.FileMode) error {
	source, e := os.Lstat(s.path)
	if e != nil || !source.Mode().IsRegular() || source.Mode().Perm() != mode {
		return errors.New("expected unchanged SSH configuration file")
	}
	tmp, e := os.CreateTemp(filepath.Dir(s.path), ".pulsar-policy-")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	candidate := append(bytes.Clone(original), policy...)
	if _, e = tmp.Write(candidate); e != nil {
		tmp.Close()
		return e
	}
	if e = tmp.Close(); e != nil {
		return e
	}
	if e = verifyPolicy(tmp.Name(), policy); e != nil {
		return e
	}
	if e = command("sshd", "-t"); e != nil {
		return e
	}
	if e = os.Chmod(tmp.Name(), mode); e != nil {
		return e
	}
	proposed, e := os.Lstat(tmp.Name())
	if e != nil {
		return e
	}
	saved, e := s.saveOriginal(original)
	if e != nil {
		return e
	}
	cleanup := func(cause error) error {
		if !unchangedSSHFile(s.backup, saved, original) {
			return errors.Join(cause, errors.New("SSH backup changed during enrollment, inspect it before retrying"))
		}
		return errors.Join(cause, os.Remove(s.backup))
	}
	if !unchangedSSHFile(s.path, source, original) {
		return errors.New("SSH configuration changed during enrollment, original backup retained")
	}
	if e = os.Rename(tmp.Name(), s.path); e != nil {
		return cleanup(e)
	}
	if e = verifyPolicy(s.path, policy); e == nil {
		e = command("systemctl", "reload", unit)
	}
	if !unchangedSSHFile(s.path, proposed, candidate) {
		return errors.Join(e, errors.New("SSH configuration changed during activation, original backup retained"))
	}
	// No account or key exists until the daemon has accepted the restricted policy.
	if e == nil {
		e = command("useradd", "--system", "--gid", viewer, "--no-create-home", "--home-dir", config, "--shell", "/usr/sbin/nologin", "--password", "*", viewer)
	}
	if e == nil {
		// Match Group can change the effective policy once the account exists.
		// Keep nologin and the managed configuration for a safe retry on failure.
		return verifyPolicy(s.path, policy)
	}
	if !unchangedSSHFile(s.path, proposed, candidate) {
		return errors.Join(e, errors.New("SSH configuration changed before rollback, original backup retained"))
	}
	if err := write(s.path, original, mode); err != nil {
		return errors.Join(e, err)
	}
	return cleanup(errors.Join(e, command("systemctl", "reload", unit)))
}

// Publish only a complete backup, without replacing an earlier administrator copy.
func (s sshFiles) saveOriginal(original []byte) (os.FileInfo, error) {
	f, err := os.CreateTemp(filepath.Dir(s.backup), ".pulsar-backup-")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(original); err == nil {
		err = f.Sync()
	}
	info, statErr := f.Stat()
	if err = errors.Join(err, statErr, f.Close()); err != nil {
		return nil, err
	}
	if err = os.Link(f.Name(), s.backup); os.IsExist(err) {
		return nil, errors.New("previous SSH backup exists, inspect it before enrollment")
	}
	return info, err
}

func unchangedSSHFile(path string, created os.FileInfo, want []byte) bool {
	info, err := os.Lstat(path)
	if err != nil || !os.SameFile(info, created) || info.Mode() != created.Mode() || !info.ModTime().Equal(created.ModTime()) {
		return false
	}
	now, old := info.Sys().(*syscall.Stat_t), created.Sys().(*syscall.Stat_t)
	if now.Uid != old.Uid || now.Gid != old.Gid {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && bytes.Equal(data, want)
}
