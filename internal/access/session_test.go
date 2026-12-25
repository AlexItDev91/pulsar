package access

import (
	"context"
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestCanceledSessionLeavesNoFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX temporary directory selection")
	}
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	session, err := example(t).Open(ctx)
	if session != nil {
		session.Close()
		t.Fatal("started a canceled session")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled launch, got %v", err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("session files left: %v %v", files, err)
	}
}

func TestBatchSessionNeverReloadsViewingKey(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX temporary directory selection")
	}
	// The key file is gone after initial enrollment. A retry must reach
	// the batch SSH launcher without trying to load a key in the UI.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SSH_CONNECTION", "")
	t.Setenv("SSH_CLIENT", "")
	v := example(t)
	v.Autoload = "view"
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	s, err := v.Open(ctx)
	if s != nil {
		s.Close()
		t.Fatal("started a canceled session")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("batch launch entered key preparation: %v", err)
	}
}

func TestProbeStillChecksAutoloadBeforeDial(t *testing.T) {
	t.Setenv("SSH_CONNECTION", "remote")
	v := example(t)
	v.Autoload = "view"
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := v.Probe(ctx); err == nil || !strings.Contains(err.Error(), "local login") {
		t.Fatalf("probe skipped key preparation: %v", err)
	}
}
