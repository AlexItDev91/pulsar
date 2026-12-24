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
			if err := testAlertUnit(t, dir, old).activateTelegram(path, []byte("new"), old); err == nil {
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
			if tc.first && !exists(filepath.Join(dir, alertService)) {
				t.Error("missing managed unit for retry")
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

func TestTelegramRotationDuringStartup(t *testing.T) {
	const script = `#!/bin/sh
case "$1" in
 is-active) echo "$STATE"; exit 3 ;;
 is-enabled) echo enabled ;;
 restart)
   cat "$CONFIG" >> "$CONFIG.started"
   if test "$FAIL_NEW" = yes && test "$(cat "$CONFIG")" = new; then exit 1; fi ;;
 disable) touch "$CONFIG.disabled" ;;
esac
`
	for _, tc := range []struct {
		name, state, failNew, wantConfig, wantStarted string
		wantErr                                       bool
	}{
		{"rotate", "activating", "no", "new", "new", false},
		{"restore", "activating", "yes", "old", "newold", true},
		{"unknown", "unknown", "no", "old", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "settings")
			t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
			t.Setenv("STATE", tc.state)
			t.Setenv("FAIL_NEW", tc.failNew)
			t.Setenv("CONFIG", path)
			if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			old := []byte("old")
			if err := os.WriteFile(path, old, 0600); err != nil {
				t.Fatal(err)
			}
			err := testAlertUnit(t, dir, old).activateTelegram(path, []byte("new"), old)
			if (err != nil) != tc.wantErr {
				t.Errorf("unexpected activation result: %v", err)
			}
			got, err := os.ReadFile(path)
			if err != nil || string(got) != tc.wantConfig {
				t.Errorf("configuration: %q, %v", got, err)
			}
			started, _ := os.ReadFile(path + ".started")
			if string(started) != tc.wantStarted || exists(path+".disabled") {
				t.Errorf("unexpected service state, restart sequence %q", started)
			}
		})
	}
}

func testAlertUnit(t *testing.T, dir string, old []byte) unitUpdate {
	t.Helper()
	path := filepath.Join(dir, alertService)
	if old != nil {
		if err := write(path, []byte(alertUnit), 0644); err != nil {
			t.Fatal(err)
		}
	}
	u, err := inspectUnit(path, alertUnit)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
