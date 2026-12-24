package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestAlertMemoryPSIWarning(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("isolated proc fixtures require chroot")
	}
	if os.Getenv("PULSAR_PSI_CHILD") == "yes" {
		if err := unix.Chroot("."); err != nil {
			t.Fatal(err)
		}
		t.Setenv("NOTIFY_SOCKET", "/notify")
		m := monitor{path: "/incidents.json"}
		if err := m.start(); err != nil {
			t.Fatal(err)
		}
		observeHost()
		observeHost()
		return
	}
	for _, tc := range []struct {
		name, content string
		warnings      int
	}{
		{"missing", "", 1},
		{"invalid", "full avg60=bad", 1},
		{"zero", "full avg60=0.00", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.content != "" {
				path := filepath.Join(dir, "proc/pressure/memory")
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(tc.content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			socket, err := net.ListenPacket("unixgram", filepath.Join(dir, "notify"))
			if err != nil {
				t.Fatal(err)
			}
			defer socket.Close()
			cmd := exec.Command(os.Args[0], "-test.run=^TestAlertMemoryPSIWarning$")
			if testing.CoverMode() != "" {
				cmd.Args = append(cmd.Args, "-test.gocoverdir=.")
			}
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PULSAR_PSI_CHILD=yes")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			if n := strings.Count(string(out), "memory PSI"); n != tc.warnings {
				t.Fatalf("got %d memory PSI warnings, want %d: %s", n, tc.warnings, out)
			}
		})
	}
}
