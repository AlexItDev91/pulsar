package access

import (
	"context"
	"errors"
	"golang.org/x/sys/windows"
	"os/exec"
	"path/filepath"
)

func setupAgent(ctx context.Context) error {
	dir, e := windows.GetSystemDirectory()
	if e != nil {
		return e
	}
	shell := filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe")
	const enable = `$ErrorActionPreference='Stop'
$s=Get-Service -Name ssh-agent
if ($s.StartType -ne 'Automatic' -or $s.Status -ne 'Running') {
 $p=Start-Process -FilePath "$PSHOME\powershell.exe" -Verb RunAs -Wait -PassThru -ArgumentList '-NoProfile -NonInteractive -Command "Set-Service -Name ssh-agent -StartupType Automatic -ErrorAction Stop; Start-Service -Name ssh-agent -ErrorAction Stop"'
 exit $p.ExitCode
}`
	if exec.CommandContext(ctx, shell, "-NoProfile", "-NonInteractive", "-Command", enable).Run() != nil {
		return errors.New("enable the Windows OpenSSH Authentication Agent service with automatic startup and approve UAC")
	}
	return nil
}
