package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/AlexItDev91/pulsar/internal/health"
	"golang.org/x/sys/unix"
)

const healthInterval = 30 * time.Second
const memoryPSIPath = "/proc/pressure/memory"

func warnMissingMemoryPSI() {
	if health.Pressure(readCounter(memoryPSIPath)) == nil {
		fmt.Fprintln(os.Stderr, "warning: memory PSI unavailable. Memory pressure alerts require a valid full avg60 reading from", memoryPSIPath)
	}
}

func readCounter(path string) string {
	data, _ := os.ReadFile(path)
	return strings.TrimSpace(string(data))
}
func observeHost() health.Facts {
	f := health.Facts{
		Boot:  readCounter("/proc/sys/kernel/random/boot_id"),
		OOM:   health.OOMCount(readCounter("/proc/vmstat")),
		Stall: health.Pressure(readCounter(memoryPSIPath)),
	}
	var stat unix.Statfs_t
	if err := unix.Statfs("/", &stat); err == nil {
		f.Blocks = health.Capacity{Free: stat.Bavail, Total: stat.Blocks}
		f.Files = health.Capacity{Free: stat.Ffree, Total: stat.Files}
	} else {
		fmt.Fprintln(os.Stderr, "root filesystem statistics unavailable")
	}
	return f
}

type monitor struct {
	path  string
	saved []byte
	state health.State
	retry time.Time
}

func (m *monitor) load() error {
	b, err := os.ReadFile(m.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	// Decode separately: a type error can leave partially populated fields.
	var state *health.State
	if err := json.Unmarshal(b, &state); err != nil || state == nil {
		if err := archiveInvalidState(m.path, b); err != nil {
			return err
		}
		m.saved, m.state = nil, health.State{}
		return nil
	}
	m.saved, m.state = b, *state
	return nil
}

// Keep the original until a private, uniquely named copy is safely written.
func archiveInvalidState(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".corrupt-*")
	if err != nil {
		return err
	}
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, os.Remove(file.Name()))
	}
	if err = os.Remove(path); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "warning: invalid incident state archived at", file.Name(), "starting with empty state")
	return nil
}

func (m *monitor) save() error {
	data, err := json.Marshal(m.state)
	if err != nil || bytes.Equal(data, m.saved) {
		return err
	}
	if err = write(m.path, data, 0600); err != nil {
		return err
	}
	m.saved = data
	return nil
}
func (m *monitor) persist() {
	// A full disk must not prevent a critical notification.
	if err := m.save(); err != nil {
		fmt.Fprintln(os.Stderr, "cannot persist incident state", err)
	}
}
func (m *monitor) start() error {
	if err := m.load(); err != nil {
		return err
	}
	warnMissingMemoryPSI()
	socket := os.Getenv("NOTIFY_SOCKET")
	if socket == "" {
		return errors.New("systemd readiness socket unavailable")
	}
	conn, err := net.Dial("unixgram", socket)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Write([]byte("READY=1"))
	return err
}

func runAlerts() error {
	credentials, dir := os.Getenv("CREDENTIALS_DIRECTORY"), os.Getenv("STATE_DIRECTORY")
	if os.Geteuid() == 0 || !filepath.IsAbs(credentials) || !filepath.IsAbs(dir) {
		return errors.New("use the dedicated systemd alert service")
	}
	b, err := os.ReadFile(filepath.Join(credentials, "telegram"))
	if err != nil {
		return err
	}
	var bot health.Telegram
	if json.Unmarshal(b, &bot) != nil || !bot.Valid() {
		return errors.New("invalid Telegram configuration")
	}
	host, err := os.Hostname()
	if err != nil {
		return err
	}
	m := monitor{path: filepath.Join(dir, "incidents.json")}
	if err = m.start(); err != nil {
		return err
	}
	checks := []health.Check{health.Disk{}, health.Inodes{}, health.Memory{}, health.OOM{}, health.Reboot{}}
	tick := time.NewTicker(healthInterval)
	defer tick.Stop()
	for now := time.Now(); ; now = <-tick.C {
		m.state.Observe(now, observeHost(), checks)
		m.persist()
		msg := m.state.Message(host)
		if msg == "" || now.Before(m.retry) {
			continue
		}
		if err := bot.Send(context.Background(), msg); err != nil {
			fmt.Fprintln(os.Stderr, err)
			if wait, ok := err.(health.RetryAfter); ok {
				m.retry = time.Now().Add(time.Duration(wait))
			}
			continue
		}
		m.state.Delivered(time.Now())
		m.persist()
	}
}
