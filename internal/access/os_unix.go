//go:build !windows

package access

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
)

func configRoot() (string, error) {
	dir, e := os.UserConfigDir()
	if runtime.GOOS == "darwin" {
		return filepath.Join(dir, "Pulsar"), e
	}
	return filepath.Join(dir, "pulsar"), e
}
func private(_ string, info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uint32(os.Getuid()) && info.Mode().Perm()&0077 == 0
}
func sshPath() string { return "/usr/bin/ssh" }
