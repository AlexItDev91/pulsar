package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestTelegramBeforeInstall(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("isolated root requires chroot")
	}
	// Run the real wizard against an empty /opt in a disposable child root.
	if os.Getenv("PULSAR_PREFLIGHT_CHILD") == "yes" {
		if err := unix.Chroot("."); err != nil {
			t.Fatal(err)
		}
		os.Args = []string{"installer", "telegram"}
		if err := configureTelegram(); err == nil || err.Error() != "install Pulsar first" {
			t.Fatal("unexpected wizard result", err)
		}
		if exists(root) {
			t.Fatal("Telegram wizard created an unmanaged installation directory")
		}
		return
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "opt"), 0755); err != nil {
		t.Fatal(err)
	}
	tty, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer tty.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestTelegramBeforeInstall$")
	if testing.CoverMode() != "" {
		cmd.Args = append(cmd.Args, "-test.gocoverdir=.")
	}
	cmd.Dir = dir
	cmd.Stdin = tty
	cmd.Env = append(os.Environ(), "PULSAR_PREFLIGHT_CHILD=yes")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
