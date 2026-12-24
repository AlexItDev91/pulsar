package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRollbackFirstUnit(t *testing.T) {
	for _, change := range []string{"unchanged", "edited", "replaced", "symlink"} {
		t.Run(change, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			calls := filepath.Join(dir, "calls")
			t.Setenv("CALLS", calls)
			if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte("#!/bin/sh\necho \"$*\" >> \"$CALLS\"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, service)
			desired, err := unit("old", false)
			if err != nil {
				t.Fatal(err)
			}
			if err = write(path, []byte(desired), 0644); err != nil {
				t.Fatal(err)
			}
			created, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			switch change {
			case "edited":
				err = os.WriteFile(path, []byte(desired+"# local edit\n"), 0644)
			case "replaced":
				err = write(path, []byte(desired), 0644)
			case "symlink":
				if err = os.Rename(path, path+".saved"); err == nil {
					err = os.Symlink(path+".saved", path)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			err = rollbackFirstUnit(path, created, desired)
			log, _ := os.ReadFile(calls)
			if change != "unchanged" {
				if err == nil || !exists(path) || len(log) != 0 {
					t.Errorf("changed unit must be preserved without service actions: %v %q", err, log)
				}
				return
			}
			if err != nil || exists(path) || string(log) != "stop "+service+"\ndaemon-reload\n" {
				t.Errorf("first install rollback did not remove unit and reload: %v %q", err, log)
			}
		})
	}
}
