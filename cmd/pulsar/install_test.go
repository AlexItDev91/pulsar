package main

import (
	"strings"
	"testing"
)

func TestInstallCommand(t *testing.T) {
	if _, err := installCommand(); err == nil {
		t.Fatal("unpackaged client")
	}
	releaseVersion = "v0.1.0-alpha.1"
	amd64Pin = "123:" + strings.Repeat("a", 64)
	arm64Pin = "456:" + strings.Repeat("b", 64)
	line, err := installCommand()
	if err != nil || strings.Contains(line, "\n") || !strings.Contains(line, "sha256sum -c") || !strings.Contains(line, releaseVersion) || !strings.Contains(line, arm64Pin) {
		t.Fatal(line, err)
	}
	arm64Pin = "invalid"
	if _, err := installCommand(); err == nil {
		t.Fatal("invalid pin")
	}
}
