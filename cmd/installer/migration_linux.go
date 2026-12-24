package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type unitUpdate struct {
	path, desired string
	previous      []byte
	created       os.FileInfo
}

func inspectUnit(path, desired string) (unitUpdate, error) {
	u := unitUpdate{path: path, desired: desired}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return u, nil
	}
	if err != nil {
		return u, err
	}
	if !info.Mode().IsRegular() {
		return u, fmt.Errorf("expected a regular unit file at %s", path)
	}
	u.previous, err = os.ReadFile(path)
	if err != nil {
		return u, err
	}
	// v1's original templates differ only by this exact block. All options,
	// including the node and Docker privileges, must match byte for byte.
	legacy := strings.Replace(desired, serviceSandbox, "", 1)
	if string(u.previous) != desired && string(u.previous) != legacy {
		if path == alertPath {
			return u, errors.New("unmanaged alerts unit")
		}
		return u, errors.New("installed options differ or unmanaged unit. Repeat the original --name and --docker settings")
	}
	return u, nil
}

func (u *unitUpdate) apply() error {
	now, err := inspectUnit(u.path, u.desired)
	if err != nil {
		return err
	}
	if string(now.previous) != string(u.previous) {
		return errors.New("unit changed during configuration")
	}
	if string(u.previous) == u.desired {
		return nil
	}
	if err = write(u.path, []byte(u.desired), 0644); err != nil {
		return err
	}
	u.created, err = os.Lstat(u.path)
	return err
}

func (u unitUpdate) restore() error {
	if u.created != nil {
		if err := u.check(); err != nil {
			return err
		}
		if u.previous == nil {
			if err := os.Remove(u.path); err != nil {
				return err
			}
		} else if err := write(u.path, u.previous, 0644); err != nil {
			return err
		}
	}
	return command("systemctl", "daemon-reload")
}

type serviceState struct{ active, enabled bool }

func priorState(name string) (serviceState, error) {
	active, err := serviceStatus(name, "is-active")
	if err != nil {
		return serviceState{}, err
	}
	enabled, err := serviceStatus(name, "is-enabled")
	return serviceState{active, enabled}, err
}
func serviceStatus(name, query string) (bool, error) {
	yes, no := "enabled", "disabled"
	if query == "is-active" {
		yes, no = "active", "inactive"
	}
	out, err := exec.Command("systemctl", query, name).Output()
	status := strings.TrimSpace(string(out))
	// systemctl exits with 3 while a service is still trying to start.
	if query == "is-active" && status == "activating" {
		exit, ok := err.(*exec.ExitError)
		if err == nil || ok && exit.ExitCode() == 3 {
			return true, nil
		}
	}
	if status == yes && err == nil {
		return true, nil
	}
	if status == no || query == "is-active" && status == "failed" {
		return false, nil
	}
	return false, fmt.Errorf("cannot determine prior %s state with systemctl %s", name, query)
}

func (u unitUpdate) check() error {
	path, created, desired := u.path, u.created, u.desired
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || !os.SameFile(created, info) || info.Mode() != created.Mode() || !info.ModTime().Equal(created.ModTime()) {
		return errors.New("unit changed during installation")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if string(data) != desired {
		return errors.New("unit contents changed during installation")
	}
	return nil
}
