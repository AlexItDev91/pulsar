package access

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

func (v Profile) args() []string {
	a := []string{"-F", "none", "-T", "-i", "identity.pub", "-p", strconv.Itoa(v.Port), "-l", "pulsar-view"}
	for _, opt := range []string{"BatchMode=yes", "PreferredAuthentications=publickey", "IdentitiesOnly=yes", "StrictHostKeyChecking=yes", "HostKeyAlias=" + v.ID, "UserKnownHostsFile=known_hosts", "GlobalKnownHostsFile=none", "UpdateHostKeys=no", "ForwardAgent=no", "ForwardX11=no", "ClearAllForwardings=yes", "ControlPath=none", "ConnectTimeout=10", "ServerAliveInterval=10", "ServerAliveCountMax=2"} {
		a = append(a, "-o", opt)
	}
	return append(a, "--", v.Host)
}

type Session struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
	dir    string
	stream io.ReadCloser
	reader *p.Reader
	node   string
}

func (s *Session) Close() {
	s.cancel()
	s.stream.Close()
	s.cmd.Wait()
	os.RemoveAll(s.dir)
}
func (s *Session) Next() (p.Frame, error) {
	f, e := s.reader.Next()
	if e != nil {
		if errors.Is(e, io.EOF) {
			return p.Frame{}, fmt.Errorf("SSH stream ended or rejected. Check connectivity, host pin, agent key and exporter: %w", e)
		}
		return p.Frame{}, fmt.Errorf("SSH snapshot rejected: %w", e)
	}
	if f.Name != s.node {
		return p.Frame{}, errors.New("unexpected server ID")
	}
	return f, nil
}

// PrepareKey can run interactive ssh-add. Call it once before the screen
// takes over the terminal, never from a reconnect goroutine.
func (v Profile) PrepareKey(ctx context.Context) error {
	if e := v.Validate(); e != nil {
		return e
	}
	return v.loadKey(ctx, false)
}

// Open uses only batch-mode SSH with the prepared agent. A private working
// directory isolates credentials and trust files from the caller's directory.
func (v Profile) Open(parent context.Context) (*Session, error) {
	if e := v.Validate(); e != nil {
		return nil, e
	}
	if !filepath.IsAbs(sshPath()) {
		return nil, errors.New("system OpenSSH unavailable")
	}
	dir, e := os.MkdirTemp("", "pulsar-ssh-")
	if e != nil {
		return nil, e
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(dir)
		}
	}()
	if e = checkPath(dir, true); e != nil {
		return nil, e
	}
	if e = os.WriteFile(filepath.Join(dir, "identity.pub"), []byte(v.Identity+"\n"), 0600); e != nil {
		return nil, e
	}
	if e = os.WriteFile(filepath.Join(dir, "known_hosts"), []byte(v.ID+" "+v.HostKey+"\n"), 0600); e != nil {
		return nil, e
	}
	ctx, cancel := context.WithCancel(parent)
	cmd := exec.CommandContext(ctx, sshPath(), v.args()...)
	cmd.Dir = dir
	v.useAgent(cmd)
	stream, e := cmd.StdoutPipe()
	if e != nil {
		cancel()
		return nil, e
	}
	if e = cmd.Start(); e != nil {
		cancel()
		stream.Close()
		return nil, e
	}
	ok = true
	return &Session{cmd: cmd, cancel: cancel, dir: dir, stream: stream, reader: p.NewReader(stream), node: v.Node}, nil
}
func (v Profile) Probe(ctx context.Context) (p.Frame, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if e := v.PrepareKey(ctx); e != nil {
		return p.Frame{}, e
	}
	s, e := v.Open(ctx)
	if e != nil {
		return p.Frame{}, e
	}
	defer s.Close()
	f, e := s.Next()
	if e == nil && f.Stale(time.Now()) {
		return p.Frame{}, errors.New("stale snapshot, check host clock and collector")
	}
	return f, e
}

// Identities returns only supported public keys, without agent comments.
func Identities(ctx context.Context) ([]string, error) { return identities(ctx, "") }
func identities(ctx context.Context, socket string) ([]string, error) {
	path := sshPath()
	if !filepath.IsAbs(path) {
		return nil, errors.New("system OpenSSH unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tool := filepath.Join(filepath.Dir(path), "ssh-add"+filepath.Ext(path))
	cmd := exec.CommandContext(ctx, tool, "-L")
	if socket != "" {
		cmd.Env = append(os.Environ(), "SSH_AUTH_SOCK="+socket)
	}
	b, e := cmd.Output()
	if e != nil {
		return nil, errors.New("load a dedicated viewing key into ssh-agent first")
	}
	var keys []string
	for line := range strings.SplitSeq(string(b), "\n") {
		if key, _, err := PublicKey(line); err == nil {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return nil, ErrPublicKey
	}
	return keys, nil
}
