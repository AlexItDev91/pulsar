package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTelegramRollback(t *testing.T) {
	for _, tc := range []struct {
		name                           string
		active, enabled, first, broken bool
	}{
		{name: "disabled"},
		{name: "stopped", enabled: true},
		{name: "active", active: true},
		{name: "first", first: true},
		{name: "restore failed", active: true, broken: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "settings")
			t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
			t.Setenv("CONFIG", path)
			t.Setenv("ACTIVE", "inactive")
			t.Setenv("ENABLED", "disabled")
			if tc.active {
				t.Setenv("ACTIVE", "active")
			}
			if tc.enabled {
				t.Setenv("ENABLED", "enabled")
			}
			if tc.broken {
				t.Setenv("BROKEN", "yes")
			}
			script := `#!/bin/sh
echo "$1" >> "$CONFIG.calls"
case "$1" in
 is-active) echo "$ACTIVE"; test "$ACTIVE" = active || exit 3 ;;
 is-enabled) echo "$ENABLED"; test "$ENABLED" = enabled || exit 1 ;;
 enable)
   if test "$BROKEN" = yes; then mv "$CONFIG" "$CONFIG.old"; mkdir "$CONFIG"; fi
   exit 1 ;;
 restart) cat "$CONFIG" >> "$CONFIG.started" ;;
esac
`
			if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			var old []byte
			if !tc.first {
				old = []byte("old")
				if err := os.WriteFile(path, old, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := activateTelegram(path, []byte("new"), old); err == nil {
				t.Fatal("expected activation failure")
			}
			calls, _ := os.ReadFile(path + ".calls")
			started, _ := os.ReadFile(path + ".started")
			if strings.Contains(string(started), "old") != (tc.active && !tc.broken) {
				t.Errorf("wrong restart: %q, calls %s", started, calls)
			}
			if strings.Contains(string(calls), "disable\n") == tc.enabled {
				t.Errorf("wrong boot restoration: %s", calls)
			}
			if tc.first && exists(path) {
				t.Error("left new token")
			}
			if !tc.first && !tc.broken {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != "old" {
					t.Fatal("missing old configuration")
				}
			}
			if tc.broken && strings.Contains(string(calls), "enable\nrestart") {
				t.Error("restart despite failed restore")
			}
		})
	}
}
