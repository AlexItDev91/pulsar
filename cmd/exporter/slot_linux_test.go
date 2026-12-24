package main

import (
	"crypto/ed25519"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func TestViewerSessionLimit(t *testing.T) {
	if path := os.Getenv("PULSAR_TEST_SOCKET"); path != "" {
		os.Args = []string{"exporter", "-socket", path}
		main()
		return
	}
	dir := t.TempDir()
	socket := filepath.Join(dir, "collector")
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	auth := func(id byte, comment string) string {
		seed := make([]byte, ed25519.SeedSize)
		seed[0] = id
		k, e := ssh.NewPublicKey(ed25519.NewKeyFromSeed(seed).Public())
		if e != nil {
			t.Fatal(e)
		}
		return "publickey " + strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k))) + " " + comment + "\n"
	}
	connect := func(record string, allow bool) func() {
		cmd := exec.Command(os.Args[0], "-test.run=^TestViewerSessionLimit$")
		cmd.Env = []string{"PULSAR_TEST_SOCKET=" + socket}
		if record != "" {
			path := filepath.Join(dir, "auth")
			if e := os.WriteFile(path, []byte(record), 0600); e != nil {
				t.Fatal(e)
			}
			cmd.Env = append(cmd.Env, "SSH_USER_AUTH="+path)
		}
		if e := cmd.Start(); e != nil {
			t.Fatal(e)
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait(); close(done) }()
		t.Cleanup(func() { cmd.Process.Kill(); <-done })
		if !allow {
			select {
			case err := <-done:
				if err == nil {
					t.Fatal("denied viewer exited successfully")
				}
			case <-time.After(2 * time.Second):
				t.Fatal("viewer not rejected before opening collector stream")
			}
			return nil
		}
		l.SetDeadline(time.Now().Add(3 * time.Second))
		c, e := l.Accept()
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { c.Close() })
		return func() {
			c.Close()
			select {
			case e := <-done:
				if e != nil {
					t.Fatal(e)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("viewer did not exit")
			}
		}
	}
	for _, record := range []string{auth(1, "viewer"), ""} {
		stop := connect(record, true)
		for range 3 {
			connect(record, true)
		}
		same := record
		if record != "" {
			same = auth(1, "other comment")
		}
		connect(same, false)
		stop()
		connect(same, true)
	}
	connect(auth(2, "viewer"), true)
	connect("publickey invalid\n", false)
	connect(auth(1, "x")+auth(2, "y"), false)
}

func TestViewerSlotLifetime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth")
	t.Setenv("SSH_USER_AUTH", path)
	if slot, err := reserveViewerSlot(); err == nil {
		slot.Close()
		t.Fatal("missing authentication file treated as a legacy session")
	}
	pub, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, append([]byte("publickey "), ssh.MarshalAuthorizedKey(key)...), 0600); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		slot, err := reserveViewerSlot()
		if err != nil {
			t.Fatal(err)
		}
		if err = slot.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
