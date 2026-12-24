package access

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

func gcrSocket() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(dir) || checkPath(dir, true) != nil {
		return ""
	}
	return filepath.Join(dir, "gcr", "ssh")
}
func (v Profile) agentSocket() string {
	if v.Autoload == "" {
		return ""
	}
	path := gcrSocket()
	if info, e := os.Lstat(path); e == nil && info.Mode()&os.ModeSocket != 0 {
		return path
	}
	return ""
}

func setupAgent(ctx context.Context) error {
	if gcrSocket() != "" {
		const systemctl = "/usr/bin/systemctl"
		const unit = "gcr-ssh-agent.socket"
		if exec.CommandContext(ctx, systemctl, "--user", "cat", unit).Run() == nil {
			if exec.CommandContext(ctx, systemctl, "--user", "enable", "--now", unit).Run() != nil {
				return errors.New("could not enable the user GCR agent socket")
			}
			return nil
		}
	}
	if os.Getenv("SSH_AUTH_SOCK") == "" {
		return errors.New("enable a desktop SSH agent or install gcr-ssh-agent before setup")
	}
	return nil
}
