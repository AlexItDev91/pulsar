package access

import (
	"context"
	"errors"
	"os"
	"runtime"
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
