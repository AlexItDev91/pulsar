//go:build !linux

package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnsupportedInstaller(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "installer.exe")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build installer: %v\n%s", err, out)
	}
	_, err := exec.Command(binary, "install").Output()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || !strings.Contains(string(exit.Stderr), "requires Linux") {
		t.Fatalf("expected Linux requirement, got %v", err)
	}
}
