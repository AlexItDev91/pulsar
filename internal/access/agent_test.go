//go:build darwin || linux

package access

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Use a disposable unencrypted fixture with no passphrase to save. Never
// connect to the operator's agent or change desktop service configuration.
func TestReloadAfterAgentRestart(t *testing.T) {
	for _, tool := range []string{"/usr/bin/ssh-agent", "/usr/bin/ssh-keygen", "/usr/bin/ssh-add"} {
		if _, err := os.Stat(tool); err != nil {
			t.Skip("requires system OpenSSH")
		}
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SSH_CONNECTION", "")
	t.Setenv("SSH_CLIENT", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	dir := filepath.Join(home, ".ssh")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "view")
	if err := exec.Command("/usr/bin/ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", file).Run(); err != nil {
		t.Fatal(err)
	}
	v := example(t)
	v.Autoload = "view"
	var err error
	v.Identity, err = ViewingKey(v.Autoload)
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []string{"login", "second login", "stale public file"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			socketDir, err := os.MkdirTemp("/tmp", "pulsar-agent-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(socketDir)
			socket := filepath.Join(socketDir, "agent")
			t.Setenv("SSH_AUTH_SOCK", socket)
			agent := exec.CommandContext(ctx, "/usr/bin/ssh-agent", "-D", "-a", socket)
			if err = agent.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { cancel(); agent.Wait() }()
			for i := 0; i < 100; i++ {
				if _, e := os.Stat(socket); e == nil {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if _, err = Identities(ctx); err == nil {
				t.Fatal("expected empty agent")
			}
			if scenario == "stale public file" {
				other := filepath.Join(dir, "other")
				if err := exec.Command("/usr/bin/ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", other).Run(); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(other, file); err != nil {
					t.Fatal(err)
				}
				if v.loadKey(ctx, false) == nil {
					t.Fatal("accepted a stale companion public key")
				}
				if keys, err := Identities(ctx); err == nil || len(keys) != 0 {
					t.Fatal("loaded an unrelated key into the agent")
				}
				return
			}
			if err = v.loadKey(ctx, false); err != nil {
				t.Fatal(err)
			}
			keys, err := Identities(ctx)
			if err != nil || !slices.Equal(keys, []string{v.Identity}) {
				t.Fatal("unexpected identities", err)
			}
		})
	}
}
