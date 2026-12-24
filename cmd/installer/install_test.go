package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSwitch(t *testing.T) {
	dir := t.TempDir()
	if err := activate(dir, "v1", func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	fail := func() error { return os.ErrInvalid }
	if err := activate(dir, "v2", fail); err == nil {
		t.Fatal("failed upgrade accepted")
	}
	path := filepath.Join(dir, "current")
	if got, e := os.Readlink(path); e != nil || got != "releases/v1" {
		t.Fatal(got, e)
	}
}
func TestUnit(t *testing.T) {
	data, e := unit("example", false)
	if e != nil || !strings.Contains(data, "User=pulsar-agent") || strings.Contains(data, "docker.sock") {
		t.Fatal(data, e)
	}
	data, e = unit("test", true)
	if e != nil || !strings.Contains(data, "--docker /var/run/docker.sock") {
		t.Fatal(data, e)
	}
	for _, name := range []string{"", "%n", "x\nExecStart=/bin/foo", "../x"} {
		if _, e = unit(name, false); e == nil {
			t.Fatal("unsafe name")
		}
	}
}
func TestPolicy(t *testing.T) {
	for _, s := range []string{"Match User pulsar-view", "AuthenticationMethods publickey", "DisableForwarding yes", "PermitTTY no", "PermitUserRC no", "ExposeAuthInfo yes", "ForceCommand /opt/pulsar/current/exporter"} {
		if !strings.Contains(policy, s) {
			t.Error(s)
		}
	}
}
func TestDockerOptionsPersist(t *testing.T) {
	data, e := unit("example", true)
	if e != nil || !strings.Contains(data, "SupplementaryGroups=docker") {
		t.Fatal("missing group in canonical unit")
	}
}
