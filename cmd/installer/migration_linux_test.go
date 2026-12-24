package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnitSandbox(t *testing.T) {
	standalone, _ := unit("demo", false)
	docker, _ := unit("demo", true)
	for _, tc := range []struct{ name, data, legacyDigest string }{
		{"standalone", standalone, "95e80d16266c81ec4777d7f39e59b2fa4c3e547ea8c50a553c0671490f2b21af"},
		{"docker", docker, "d8bb8a1e3ea36443d2a980b53514fa848b1709f8aa7e84c64e911fb67949e997"},
		{"alerts", alertUnit, "6c6b50d737bd1828a06a40f7dfb08c8f7b13ae4fe2cc175e469da6ac1c011cbd"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := tc.data
			for _, setting := range []string{"PrivateDevices=yes", "RestrictNamespaces=yes", "LockPersonality=yes", "TasksMax=256"} {
				if !strings.Contains(old, "\n"+setting+"\n") {
					t.Errorf("missing service setting %s", setting)
				}
				old = strings.Replace(old, setting+"\n", "", 1)
			}
			if fmt.Sprintf("%x", sha256.Sum256([]byte(old))) != tc.legacyDigest {
				t.Error("original unit no longer matches the deployed template")
			}
		})
	}
}

func TestAlertUnitRollback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, alertService)
	config := filepath.Join(dir, "settings")
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("UNIT", path)
	script := `#!/bin/sh
case "$1" in
 daemon-reload) cp "$UNIT" "$UNIT.loaded" ;;
 is-active) echo active ;;
 is-enabled) echo enabled ;;
 enable) exit 1 ;;
 restart) cp "$UNIT.loaded" "$UNIT.started" ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	previous := strings.Replace(alertUnit, "PrivateTmp=yes\n", "", 1)
	if err := write(path, []byte(previous), 0644); err != nil {
		t.Fatal(err)
	}
	if err := activateAlertsUnit(path, config, []byte("new"), []byte("old")); err == nil {
		t.Fatal("expected activation failure")
	}
	for _, file := range []string{path, path + ".started"} {
		got, err := os.ReadFile(file)
		if err != nil || string(got) != previous {
			t.Errorf("expected previous unit in %s, error %v", file, err)
		}
	}
}
