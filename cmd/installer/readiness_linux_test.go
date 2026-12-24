package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAlertReadiness(t *testing.T) {
	if !strings.Contains(alertUnit, "Type=notify\n") || !strings.Contains(alertUnit, "TimeoutStartSec=") {
		t.Error("service startup can succeed before loading saved incidents")
	}
	dir := t.TempDir()
	socket := filepath.Join(dir, "notify")
	peer, err := net.ListenPacket("unixgram", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	t.Setenv("NOTIFY_SOCKET", socket)
	path := filepath.Join(dir, "incidents.json")
	for _, data := range []string{"{", "{}"} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		m := monitor{path: path}
		if err := m.start(); (err == nil) != (data == "{}") {
			t.Fatal("unexpected state load result", err)
		}
		wait := time.Second
		if data == "{" {
			wait = 50 * time.Millisecond
		}
		peer.SetReadDeadline(time.Now().Add(wait))
		var buf [64]byte
		n, _, err := peer.ReadFrom(buf[:])
		if data == "{" {
			if !os.IsTimeout(err) {
				t.Fatal("corrupt state announced readiness", err)
			}
		} else if err != nil || string(buf[:n]) != "READY=1" {
			t.Fatal("missing service readiness", err)
		}
	}
}

func TestRunningInstaller(t *testing.T) {
	path, err := os.Executable()
	if err != nil || !runningInstaller(path) {
		t.Fatal("failed to recognize installed binary", err)
	}
	other := filepath.Join(t.TempDir(), "installer")
	if err := os.WriteFile(other, []byte("different build"), 0755); err != nil {
		t.Fatal(err)
	}
	if runningInstaller(other) {
		t.Fatal("accepted different executable")
	}
}
