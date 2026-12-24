package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

const serviceSandbox = `PrivateDevices=yes
RestrictNamespaces=yes
LockPersonality=yes
TasksMax=256
`

const (
	root     = "/opt/pulsar"
	service  = "pulsar-collector.service"
	unitPath = "/etc/systemd/system/" + service
)

var nodeID = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$")

func unit(name string, docker bool) (string, error) {
	if !nodeID.MatchString(name) {
		return "", errors.New("invalid collector node ID")
	}
	opt, group := "", ""
	if docker {
		group = "\nSupplementaryGroups=docker"
		opt = " --docker /var/run/docker.sock"
	}
	return fmt.Sprintf(`[Unit]
Description=Pulsar metrics collector
After=network.target

[Service]
Type=simple
User=pulsar-agent
Group=pulsar-view%s
RuntimeDirectory=pulsar
RuntimeDirectoryMode=0750
ExecStart=/opt/pulsar/current/collector --group-socket --name %s%s
Restart=on-failure
RestartSec=3
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
`+serviceSandbox+`ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
RestrictAddressFamilies=AF_UNIX
CapabilityBoundingSet=
UMask=0077

[Install]
WantedBy=multi-user.target
`, group, name, opt), nil
}

func write(path string, data []byte, mode os.FileMode) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".pulsar-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(data); e == nil {
		e = f.Chmod(mode)
	}
	if e == nil {
		e = f.Sync()
	}
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}

func activate(dir, version string, start func() error) error {
	path := filepath.Join(dir, "current")
	old, e := os.Readlink(path)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	swap := func(target string) error {
		tmp, e := os.MkdirTemp(dir, ".switch-")
		if e != nil {
			return e
		}
		defer os.RemoveAll(tmp)
		link := filepath.Join(tmp, "current")
		if e = os.Symlink(target, link); e != nil {
			return e
		}
		return os.Rename(link, path)
	}
	if e = swap("releases/" + version); e != nil {
		return e
	}
	if e = start(); e != nil {
		if old == "" {
			return errors.Join(e, os.Remove(path))
		}
		return errors.Join(e, swap(old))
	}
	return nil
}
