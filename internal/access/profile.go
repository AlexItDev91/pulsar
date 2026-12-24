// Package access stores public profiles and launches the system OpenSSH client.
package access

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"golang.org/x/crypto/ssh"
)

type Profile struct {
	ID          string
	Environment string
	Host        string
	Port        int
	Node        string
	HostKey     string
	Identity    string
}

// InstallCommand is reserved because the CLI accepts a bare profile ID.
const InstallCommand = "install-command"

var idPattern = regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$")
var domainPart = regexp.MustCompile("^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$")

func validHost(host string) bool {
	if ip, e := netip.ParseAddr(host); e == nil {
		return ip.Zone() == ""
	}
	if len(host) > 253 {
		return false
	}
	for _, part := range strings.Split(host, ".") {
		if !domainPart.MatchString(part) {
			return false
		}
	}
	return true
}

var ErrPublicKey = errors.New("expected one OpenSSH Ed25519 or FIDO public key without options")

// PublicKey strips comments and rejects authorized_keys options and additional lines.
func PublicKey(s string) (string, string, error) {
	s = strings.TrimSpace(s)
	if strings.ContainsAny(s, "\r\n") || len(s) > 4096 {
		return "", "", ErrPublicKey
	}
	k, _, options, rest, e := ssh.ParseAuthorizedKey([]byte(s))
	if e != nil || len(options) > 0 || len(rest) > 0 {
		return "", "", ErrPublicKey
	}
	switch k.Type() {
	case ssh.KeyAlgoED25519, ssh.KeyAlgoSKED25519, ssh.KeyAlgoSKECDSA256:
	default:
		return "", "", ErrPublicKey
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k))), ssh.FingerprintSHA256(k), nil
}
func (v Profile) Validate() error {
	if v.ID == InstallCommand {
		return errors.New("profile ID is reserved for the " + InstallCommand + " command")
	}
	if !idPattern.MatchString(v.ID) || !validHost(v.Host) || v.Port < 1 || v.Port > 65535 || !p.ValidLabel(v.Node) || !p.ValidLabel(v.Environment) {
		return errors.New("invalid profile ID, address, port, environment or node ID")
	}
	for _, key := range []string{v.HostKey, v.Identity} {
		canonical, _, e := PublicKey(key)
		if e != nil || key != canonical {
			return ErrPublicKey
		}
	}
	if !strings.HasPrefix(v.HostKey, "ssh-ed25519 ") || v.HostKey == v.Identity {
		return errors.New("use a distinct Ed25519 host key")
	}
	return nil
}

type Store struct{ Dir string }

func DefaultStore() (Store, error) {
	root, e := configRoot()
	if e != nil || !filepath.IsAbs(root) {
		return Store{}, errors.New("cannot locate user configuration directory")
	}
	return Store{Dir: root}, nil
}
func (s Store) prepare() error {
	if e := os.MkdirAll(s.Dir, 0700); e != nil {
		return e
	}
	return checkPath(s.Dir, true)
}
func (s Store) Save(v Profile) error {
	if e := v.Validate(); e != nil {
		return e
	}
	if e := s.prepare(); e != nil {
		return e
	}
	tmp, e := os.CreateTemp(s.Dir, ".new-")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	e = json.NewEncoder(tmp).Encode(v)
	if closeErr := tmp.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	if e = checkPath(tmp.Name(), false); e != nil {
		return e
	}
	// A hard link publishes a complete file and cannot replace an existing pin.
	if e = os.Link(tmp.Name(), filepath.Join(s.Dir, v.ID+".json")); e != nil {
		return fmt.Errorf("cannot create profile %s (existing profiles are protected): %w", v.ID, e)
	}
	return nil
}
func (s Store) List() ([]Profile, error) {
	if e := s.prepare(); e != nil {
		return nil, e
	}
	files, e := os.ReadDir(s.Dir)
	if e != nil {
		return nil, e
	}
	var profiles []Profile
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		path := filepath.Join(s.Dir, f.Name())
		if e = checkPath(path, false); e != nil {
			return nil, e
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return nil, e
		}
		var v Profile
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if dec.Decode(&v) != nil || dec.Decode(new(any)) != io.EOF || v.Validate() != nil || f.Name() != v.ID+".json" {
			return nil, errors.New("invalid Pulsar profile in configuration directory")
		}
		profiles = append(profiles, v)
	}
	return profiles, nil
}
func checkPath(path string, dir bool) error {
	info, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if info.IsDir() != dir || (!dir && (!info.Mode().IsRegular() || info.Size() > 16384)) || !private(path, info) {
		return errors.New("unsafe profile ownership, permissions, size or file type")
	}
	return nil
}
