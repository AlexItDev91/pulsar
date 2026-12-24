package main

import (
	"bytes"
	"embed"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/AlexItDev91/pulsar/internal/stream"
	"golang.org/x/sys/unix"
)

//go:embed payload
var bundle embed.FS
var version = "dev"

const config = "/etc/pulsar"

func main() {
	os.Setenv("PATH", "/usr/sbin:/usr/bin:/sbin:/bin")
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "pulsar-installer:", e)
		os.Exit(1)
	}
}
func run() error {
	if len(os.Args) < 2 {
		return errors.New("use install [--name ID] [--docker] authorize or telegram")
	}
	if os.Args[1] == "version" {
		fmt.Println(version)
		return nil
	}
	if os.Args[1] == "alerts" {
		return runAlerts()
	}
	if os.Geteuid() != 0 {
		return errors.New("run the verified installer as root")
	}
	if _, e := os.Stat("/run/systemd/system"); e != nil {
		return errors.New("a running systemd system manager is required")
	}
	lock, e := os.OpenFile("/run/pulsar-install.lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer lock.Close()
	if e = unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); e != nil {
		return errors.New("another installation is active")
	}
	switch os.Args[1] {
	case "install":
		opts := flag.NewFlagSet("install", flag.ContinueOnError)
		name, _ := os.Hostname()
		opts.StringVar(&name, "name", name, "public node ID")
		docker := opts.Bool("docker", false, "grant the dedicated collector access to the privileged Docker socket")
		if e = opts.Parse(os.Args[2:]); e != nil {
			return e
		}
		if opts.NArg() != 0 {
			return errors.New("unexpected install arguments")
		}
		return install(name, *docker)
	case "telegram":
		return configureTelegram()
	case "authorize":
		return authorize()
	default:
		return errors.New("unknown installer operation")
	}
}
func command(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		return fmt.Errorf("%s failed: %w", name, e)
	}
	return nil
}
func exists(path string) bool  { _, e := os.Lstat(path); return !os.IsNotExist(e) }
func account(name string) bool { return exec.Command("id", "-u", name).Run() == nil }
func ensureDirectory(path string) error {
	if !exists(path) {
		const mode = 0755
		if e := os.Mkdir(path, mode); e != nil {
			return e
		}
		// The download command uses umask 077. Service users must traverse this directory.
		if e := os.Chmod(path, mode); e != nil {
			return e
		}
	}
	return validateDirectory(path)
}

func validateDirectory(path string) error {
	info, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !info.IsDir() || info.Mode().Perm()&0022 != 0 || !owned(info) {
		return fmt.Errorf("unsafe installation directory %s", path)
	}
	return nil
}
func stage() error {
	base := root + "/releases"
	if e := ensureDirectory(base); e != nil {
		return e
	}
	dest := base + "/" + version
	if exists(dest) {
		if e := ensureDirectory(dest); e != nil {
			return e
		}
		for _, name := range []string{"collector", "exporter"} {
			b, e := os.ReadFile(dest + "/" + name)
			if e != nil {
				return e
			}
			want, _ := bundle.ReadFile("payload/" + name)
			if !bytes.Equal(b, want) {
				return errors.New("installed files differ from this release")
			}
		}
		return nil
	}
	tmp, e := os.MkdirTemp(base, ".stage-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	for _, name := range []string{"collector", "exporter"} {
		b, e := bundle.ReadFile("payload/" + name)
		if e != nil {
			return e
		}
		if e = write(tmp+"/"+name, b, 0755); e != nil {
			return e
		}
	}
	self, err := os.ReadFile("/proc/self/exe")
	if err != nil {
		return err
	}
	if err = write(tmp+"/installer", self, 0755); err != nil {
		return err
	}
	if e = os.Chmod(tmp, 0755); e != nil {
		return e
	}
	return os.Rename(tmp, dest)
}
func install(node string, docker bool) error {
	desired, e := unit(node, docker)
	if e != nil {
		return e
	}
	if !nodeID.MatchString(version) || version == "dev" {
		return errors.New("use a packaged release")
	}
	for _, name := range []string{"collector", "exporter"} {
		if _, e := bundle.Open("payload/" + name); e != nil {
			return errors.New("incomplete server bundle")
		}
	}
	if docker && (!exists("/var/run/docker.sock") || exec.Command("getent", "group", "docker").Run() != nil) {
		return errors.New("--docker needs a Docker socket and docker group")
	}
	if e = ensureDirectory("/opt"); e != nil {
		return e
	}
	var stat unix.Statfs_t
	if e = unix.Statfs("/opt", &stat); e != nil || stat.Bavail*uint64(stat.Bsize) < 32<<20 {
		return errors.New("need 32 MiB available under /opt")
	}
	existing := exists(root)
	if !existing {
		for _, path := range []string{unitPath, config, "/run/pulsar"} {
			if exists(path) {
				return fmt.Errorf("unmanaged path %s", path)
			}
		}
		for _, user := range []string{"pulsar-view", "pulsar-agent"} {
			if account(user) || exec.Command("getent", "group", user).Run() == nil {
				return errors.New("Pulsar user or group already exists")
			}
		}
		if exec.Command("systemctl", "cat", service).Run() == nil {
			return errors.New("unmanaged systemd service")
		}
	}
	if e = ensureDirectory(root); e != nil {
		return e
	}
	marker := root + "/.managed"
	if existing {
		b, e := os.ReadFile(marker)
		if e != nil || string(b) != "pulsar-v1" {
			return errors.New("unmanaged /opt/pulsar")
		}
	} else if e = write(marker, []byte("pulsar-v1"), 0600); e != nil {
		return e
	}
	if e = ensureDirectory(config); e != nil {
		return e
	}
	if e = stage(); e != nil {
		return e
	}
	if !account("pulsar-agent") {
		if e = command("useradd", "--system", "--user-group", "--no-create-home", "--home-dir", "/nonexistent", "--shell", "/usr/sbin/nologin", "pulsar-agent"); e != nil {
			return e
		}
	}
	if exec.Command("getent", "group", "pulsar-view").Run() != nil {
		if e = command("groupadd", "--system", "pulsar-view"); e != nil {
			return e
		}
	}
	if info, err := os.Lstat(unitPath); err == nil && !info.Mode().IsRegular() {
		return errors.New("expected a regular collector unit file")
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	old, e := os.ReadFile(unitPath)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	if e == nil {
		if !strings.HasPrefix(string(old), "[Unit]\nDescription=Pulsar metrics collector\n") {
			return errors.New("unmanaged unit")
		}
		// Preserve the node ID and privileges across upgrades.
		if string(old) != desired {
			return errors.New("installed options differ. Repeat the original --name and --docker settings")
		}
	}
	current, err := os.Readlink(root + "/current")
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if current == "releases/"+version && len(old) > 0 && healthy(node, docker) == nil && exec.Command("systemctl", "is-enabled", "--quiet", service).Run() == nil {
		fmt.Println("Already running", version, node)
		return nil
	}
	if e = write(unitPath, []byte(desired), 0644); e != nil {
		return e
	}
	created, e := os.Lstat(unitPath)
	if e != nil {
		return e
	}
	e = activate(root, version, func() error {
		if e := command("systemctl", "daemon-reload"); e != nil {
			return e
		}
		if e := command("systemctl", "restart", service); e != nil {
			return e
		}
		for range 24 {
			if healthy(node, docker) == nil {
				return command("systemctl", "enable", service)
			}
			time.Sleep(500 * time.Millisecond)
		}
		return errors.New("collector readiness check failed")
	})
	if e != nil {
		if len(old) > 0 && current != "" {
			return errors.Join(e, write(unitPath, old, 0644), command("systemctl", "daemon-reload"), command("systemctl", "restart", service))
		}
		if len(old) == 0 && current == "" {
			return errors.Join(e, rollbackFirstUnit(unitPath, created, desired))
		}
		return errors.Join(e, command("systemctl", "stop", service))
	}
	fmt.Println("Collector ready:", node, version)
	fmt.Println("SSH and alerts unchanged. Run /opt/pulsar/current/installer authorize to enroll a viewer or /opt/pulsar/current/installer telegram for optional health alerts.")
	return nil
}
func healthy(node string, docker bool) error {
	c, e := net.DialTimeout("unix", stream.DefaultSocket, time.Second)
	if e != nil {
		return e
	}
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	f, e := protocol.NewReader(c).Next()
	if e != nil || f.Name != node || f.Stale(time.Now()) || docker && f.Docker != protocol.OK {
		return errors.New("collector not ready")
	}
	return nil
}

func rollbackFirstUnit(path string, created os.FileInfo, desired string) error {
	check := func() error {
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || !os.SameFile(created, info) || info.Mode() != created.Mode() || !info.ModTime().Equal(created.ModTime()) {
			return errors.New("collector unit changed during installation")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if string(data) != desired {
			return errors.New("collector unit contents changed during installation")
		}
		return nil
	}
	if err := check(); err != nil {
		return err
	}
	stopErr := command("systemctl", "stop", service)
	if err := check(); err != nil {
		return errors.Join(stopErr, err)
	}
	if err := os.Remove(path); err != nil {
		return errors.Join(stopErr, err)
	}
	return errors.Join(stopErr, command("systemctl", "daemon-reload"))
}
