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
	for _, data := range []string{"{", "{}", `{"Last":{"Boot":"discard-me"},"Incidents":123}`, "null"} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		m := monitor{path: path}
		if err := m.start(); err != nil {
			t.Fatal("unexpected startup failure", err)
		}
		if m.state.Last.Boot != "" || len(m.state.Incidents) != 0 {
			t.Fatal("loaded partial state")
		}
		peer.SetReadDeadline(time.Now().Add(time.Second))
		var buf [64]byte
		n, _, err := peer.ReadFrom(buf[:])
		if err != nil || string(buf[:n]) != "READY=1" {
			t.Fatal("missing service readiness", err)
		}
		if data != "{}" {
			if exists(path) {
				t.Fatal("corrupt state still active")
			}
			if err = m.save(); err != nil {
				t.Fatal(err)
			}
		}
	}
	files, err := filepath.Glob(path + ".corrupt-*")
	if err != nil || len(files) != 3 {
		t.Fatal("missing incident archives", files, err)
	}
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("archive permissions", err)
		}
	}
}

func TestAlertStateFailures(t *testing.T) {
	dir := t.TempDir()
	// A valid source path whose archive name exceeds the Linux component limit.
	path := filepath.Join(dir, strings.Repeat("x", 255))
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{dir, path} {
		m := monitor{path: name}
		if err := m.load(); err == nil {
			t.Fatal("ignored state I/O failure")
		}
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "{" {
		t.Fatal("lost original", err)
	}
}

func TestAlertCorruptWarning(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "incidents.json")
	const invalid = "private-invalid-state"
	if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
		t.Fatal(err)
	}
	logFile, err := os.CreateTemp(dir, "log")
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()
	original := os.Stderr
	defer func() { os.Stderr = original }()
	os.Stderr = logFile
	m := monitor{path: path}
	if err = m.load(); err != nil {
		t.Fatal(err)
	}
	message, err := os.ReadFile(logFile.Name())
	if err != nil || !strings.Contains(string(message), "warning") || strings.Contains(string(message), invalid) {
		t.Fatal("missing or unsafe warning", err)
	}
	files, err := filepath.Glob(path + ".corrupt-*")
	if err != nil || len(files) != 1 {
		t.Fatal("missing archive", err)
	}
	data, err := os.ReadFile(files[0])
	if err != nil || string(data) != invalid {
		t.Fatal("changed original", err)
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
