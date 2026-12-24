package main

import (
	"github.com/AlexItDev91/pulsar/internal/health"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func TestAlertUnitAndState(t *testing.T) {
	for _, setting := range []string{"DynamicUser=yes", "LoadCredential=telegram:/etc/pulsar/telegram.json", "StateDirectory=pulsar-alerts", "NoNewPrivileges=yes"} {
		if !strings.Contains(alertUnit, setting) {
			t.Fatal(setting)
		}
	}
	if strings.Contains(alertUnit, "docker") || strings.Contains(alertUnit, "pulsar-view") {
		t.Fatal("unnecessary privileges")
	}
	path := filepath.Join(t.TempDir(), "state")
	m := monitor{path: path}
	if err := m.load(); err != nil {
		t.Fatal(err)
	}
	m.state.Observe(time.Now(), health.Facts{Files: health.Capacity{Free: 1, Total: 100}}, []health.Check{health.Inodes{}})
	if err := m.save(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("state permissions")
	}
	other := monitor{path: path}
	if err := other.load(); err != nil || other.state.Message("demo") == "" {
		t.Fatal("lost pending notification", err)
	}
	if err := other.save(); err != nil {
		t.Fatal(err)
	}
	after, _ := os.Stat(path)
	if !os.SameFile(info, after) {
		t.Fatal("unchanged state rewritten")
	}
}
