//go:build !cgo

package access

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/AlexItDev91/pulsar/internal/protocol"
	"golang.org/x/sys/unix"
)

// A copy of the static test executable stands in for OpenSSH only inside
// the disposable root. No connection or workstation identity is needed.
func TestMain(m *testing.M) {
	if os.Args[0] == "/usr/bin/ssh" {
		if !slices.Contains(os.Args, "StrictHostKeyChecking=yes") || !slices.Contains(os.Args, "HostKeyAlias=eu-main") || os.Args[len(os.Args)-1] != "main.example.invalid" {
			os.Exit(1)
		}
		if err := json.NewEncoder(os.Stdout).Encode(protocol.New("node1", "boot", 1)); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestSSHSession(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("isolated SSH launcher requires chroot")
	}
	if os.Getenv("PULSAR_SESSION_CHILD") != "yes" {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "usr/bin"), 0755); err != nil {
			t.Fatal(err)
		}
		for _, dir := range []string{"tmp", "dev"} {
			if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(root, "dev/null"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		binary, err := os.ReadFile("/proc/self/exe")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(root, "usr/bin/ssh"), binary, 0700); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestSSHSession$")
		if testing.CoverMode() != "" {
			cmd.Args = append(cmd.Args, "-test.gocoverdir=.")
		}
		cmd.Dir = root
		cmd.Env = []string{"PULSAR_SESSION_CHILD=yes"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return
	}
	p := example(t)
	if err := unix.Chroot("."); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	s, err := p.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	func() {
		defer s.Close()
		for _, file := range []struct{ name, want string }{
			{"identity.pub", p.Identity + "\n"},
			{"known_hosts", p.ID + " " + p.HostKey + "\n"},
		} {
			path := filepath.Join(s.dir, file.name)
			got, err := os.ReadFile(path)
			if err != nil || string(got) != file.want {
				t.Fatalf("incorrect %s: %v", file.name, err)
			}
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm() != 0600 {
				t.Fatalf("unsafe %s: %v", file.name, err)
			}
		}
		if f, err := s.Next(); err != nil || f.Name != p.Node {
			t.Fatalf("expected node: %v", err)
		}
	}()
	p.Node = "other"
	if _, err := p.Probe(ctx); err == nil || err.Error() != "unexpected server ID" {
		t.Fatalf("wrong node: %v", err)
	}
	if files, err := os.ReadDir("/tmp"); err != nil || len(files) != 0 {
		t.Fatalf("session files left: %v %v", files, err)
	}
}
