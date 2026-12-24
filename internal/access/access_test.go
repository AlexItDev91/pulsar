package access

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func public(t *testing.T) string {
	t.Helper()
	pub, _, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	k, e := ssh.NewPublicKey(pub)
	if e != nil {
		t.Fatal(e)
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k)))
}
func example(t *testing.T) Profile {
	return Profile{ID: "eu-main", Host: "main.example.invalid", Port: 22, Node: "node1", Identity: public(t), HostKey: public(t)}
}
func TestValidation(t *testing.T) {
	v := example(t)
	if v.Validate() != nil {
		t.Fatal("valid profile")
	}
	for _, change := range []func(*Profile){
		func(p *Profile) { p.Host = "-proxy" }, func(p *Profile) { p.Host = "a\nb" }, func(p *Profile) { p.ID = "../a" }, func(p *Profile) { p.Port = 0 }, func(p *Profile) { p.Node = "" },
		func(p *Profile) { p.Identity = p.HostKey }, func(p *Profile) { p.Identity = "not a key" }, func(p *Profile) { p.HostKey += "\n" + p.HostKey },
	} {
		p := v
		change(&p)
		if p.Validate() == nil {
			t.Fatal("accepted invalid profile")
		}
	}
}
func TestProfiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "with spaces")
	s := Store{Dir: dir}
	p := example(t)
	if e := s.Save(p); e != nil {
		t.Fatal(e)
	}
	if s.Save(p) == nil {
		t.Fatal("overwrote trusted profile")
	}
	list, e := s.List()
	if e != nil || len(list) != 1 || list[0] != p {
		t.Fatal(e)
	}
	if runtime.GOOS == "windows" {
		return // Windows checks the file ACL instead of POSIX permission bits.
	}
	if e = os.Chmod(filepath.Join(dir, p.ID+".json"), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = s.List(); e == nil {
		t.Fatal("unsafe permissions")
	}
}
func TestClientOptions(t *testing.T) {
	p := example(t)
	args := strings.Join(p.args(), " ")
	for _, part := range []string{"-F none", "StrictHostKeyChecking=yes", "BatchMode=yes", "IdentitiesOnly=yes", "ForwardAgent=no", "ControlPath=none", "UserKnownHostsFile=known_hosts", "pulsar-view"} {
		if !strings.Contains(args, part) {
			t.Fatal(part)
		}
	}
}

func TestProfileReservesInstallCommand(t *testing.T) {
	v := example(t)
	v.ID = "install-command"
	if v.Validate() == nil {
		t.Fatal("accepted a profile ID intercepted by the installer command")
	}
	v.ID = "install-command-lab"
	if err := v.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLegacyEnvironmentIsReadOnly(t *testing.T) {
	store := Store{Dir: filepath.Join(t.TempDir(), "profiles")}
	v := example(t)
	if err := store.Save(v); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(store.Dir, v.ID+".json")
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "Environment") {
		t.Fatal("unexpected environment in new profile", err)
	}
	for _, field := range []string{"Environment", "Unrecognized"} {
		raw := strings.Replace(string(data), "{", "{\""+field+"\":\"production\",", 1)
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		list, err := store.List()
		if field == "Environment" {
			if err != nil || len(list) != 1 || list[0] != v {
				t.Fatal("legacy profile failed to load", err)
			}
		} else if err == nil {
			t.Fatal("accepted unknown field")
		}
	}
}
