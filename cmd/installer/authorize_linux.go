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
func verifyPolicy(path string) error {
	if e := command("sshd", "-t", "-f", path); e != nil {
		return e
	}
	out, e := exec.Command("sshd", "-T", "-f", path, "-C", "user=pulsar-view,host=localhost,addr=127.0.0.1").Output()
	if e != nil {
		return e
	}
	for _, line := range strings.Split(policy, "\n") {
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
	existing := bytes.HasSuffix(original, []byte(policy))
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
	} else if e = verifyPolicy(sshConfig); e != nil {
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
	tmp, e := os.CreateTemp(filepath.Dir(s.path), ".pulsar-policy-")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	if _, e = tmp.Write(append(bytes.Clone(original), policy...)); e != nil {
		tmp.Close()
		return e
	}
	if e = tmp.Close(); e != nil {
		return e
	}
	if e = verifyPolicy(tmp.Name()); e != nil {
		return e
	}
	backup := s.backup
	if exists(backup) {
		return errors.New("previous SSH backup exists, inspect it before enrollment")
	}
	if e = write(backup, original, 0600); e != nil {
		return e
	}
	if e = command("useradd", "--system", "--gid", viewer, "--no-create-home", "--home-dir", config, "--shell", "/usr/sbin/nologin", "--password", "*", viewer); e != nil {
		return e
	}
	// No key is authorized until the active daemon has the validated policy.
	if e = command("sshd", "-t"); e != nil {
		return e
	}
	latest, e := os.ReadFile(s.path)
	if e != nil || !bytes.Equal(latest, original) {
		return errors.New("SSH configuration changed during enrollment")
	}
	if e = os.Chmod(tmp.Name(), mode); e != nil {
		return e
	}
	if e = os.Rename(tmp.Name(), s.path); e != nil {
		return e
	}
	if e = verifyPolicy(s.path); e == nil {
		e = command("systemctl", "reload", unit)
	}
	if e != nil {
		return errors.Join(e, write(s.path, original, mode), command("systemctl", "reload", unit))
	}
	return nil
}
