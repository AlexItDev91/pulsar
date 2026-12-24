package main

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestInstallDirectoryUmask(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("installer requires root-owned directories")
	}
	dir := filepath.Join(t.TempDir(), "releases")
	previous := unix.Umask(0077)
	defer unix.Umask(previous)
	check := func(want os.FileMode) {
		t.Helper()
		if err := ensureDirectory(dir); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Fatalf("mode %04o, want %04o", got, want)
		}
	}
	check(0755)
	if err := os.Chmod(dir, 0750); err != nil {
		t.Fatal(err)
	}
	check(0750)
}
