package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/AlexItDev91/pulsar/internal/access"
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/AlexItDev91/pulsar/internal/terminal"
)

type prompt struct {
	in  *bufio.Scanner
	out io.Writer
}

func promptFor(r io.Reader, w io.Writer) prompt { return prompt{bufio.NewScanner(r), w} }
func (q prompt) ask(label string) string {
	fmt.Fprint(q.out, label, " ")
	if !q.in.Scan() {
		return ""
	}
	return strings.TrimSpace(q.in.Text())
}
func (q prompt) index(count int) (int, error) {
	i, e := strconv.Atoi(q.ask("Number:"))
	if e != nil || i < 1 || i > count {
		return 0, errors.New("no selection")
	}
	return i - 1, nil
}
func serverProfile(v access.Profile) terminal.ServerProfile {
	address := v.Host
	if v.Port != 22 {
		address = net.JoinHostPort(v.Host, strconv.Itoa(v.Port))
	}
	return terminal.ServerProfile{ID: v.ID, Node: v.Node, Address: address}
}

func choose(list []access.Profile, id string, q prompt) (access.Profile, error) {
	if id != "" {
		for _, v := range list {
			if v.ID == id {
				return v, nil
			}
		}
		return access.Profile{}, errors.New("unknown profile ID")
	}
	if len(list) == 1 {
		return list[0], nil
	}
	fmt.Fprintln(q.out, "PULSAR     Select server    READ ONLY")
	for i, v := range list {
		fmt.Fprintf(q.out, "%2d  %-20s %-12s %s\n", i+1, v.ID, v.Node, serverProfile(v).Address)
	}
	i, e := q.index(len(list))
	if e != nil {
		return access.Profile{}, e
	}
	return list[i], nil
}
func (q prompt) confirmAutoload(fingerprint string) bool {
	fmt.Fprintln(q.out, "Dedicated viewing key", fingerprint)
	switch runtime.GOOS {
	case "darwin":
		fmt.Fprintln(q.out, "Let Apple OpenSSH store the passphrase in Keychain and reload this key on demand.")
	case "windows":
		fmt.Fprintln(q.out, "Enable automatic startup of the Windows OpenSSH agent (may request UAC) and persist this key in it.")
	case "linux":
		fmt.Fprintln(q.out, "Enable the user GCR agent socket if installed. Choose Remember in the desktop dialog. Other agents may ask for the passphrase after login.")
	}
	fmt.Fprintln(q.out, "Local programs with agent access can request signatures. OS settings survive a failed connection.")
	return q.ask("Type ENABLE to continue:") == "ENABLE"
}

func (q prompt) agentKey(ctx context.Context) (string, error) {
	keys, e := access.Identities(ctx)
	if e != nil {
		return "", e
	}
	fmt.Fprintln(q.out, "PULSAR   Register a viewing identity from ssh-agent")
	for i, k := range keys {
		_, fp, _ := access.PublicKey(k)
		fmt.Fprintf(q.out, "%d  %s\n", i+1, fp)
	}
	i, e := q.index(len(keys))
	if e != nil {
		return "", e
	}

	return keys[i], nil
}
func (q prompt) keyChoice(ctx context.Context) (access.Profile, error) {
	v := access.Profile{Port: 22}
	var e error
	switch q.ask("Viewing key after login [1 automatic, 2 already in agent]:") {
	case "1":
		v.Autoload = q.ask("Dedicated encrypted Ed25519 filename in ~/.ssh (without .pub):")
		v.Identity, e = access.ViewingKey(v.Autoload)
	case "2":
		v.Identity, e = q.agentKey(ctx)
	default:
		e = errors.New("no key mode selected")
	}
	return v, e
}
func (q prompt) enable(ctx context.Context, v access.Profile) error {
	_, fp, e := access.PublicKey(v.Identity)
	if e != nil {
		return e
	}
	if !q.confirmAutoload(fp) {
		return errors.New("automatic loading cancelled")
	}
	return v.SetupAutoload(ctx)
}
func (q prompt) configure(ctx context.Context, store access.Store, old access.Profile) error {
	v := old
	v.Autoload = q.ask("Dedicated key filename in ~/.ssh without .pub, or OFF to return to agent mode:")
	if v.Autoload == "OFF" {
		v.Autoload = ""
	} else {
		if v.Autoload == "" {
			return errors.New("no filename supplied")
		}
		if e := q.enable(ctx, v); e != nil {
			return e
		}
		if _, e := v.Probe(ctx); e != nil {
			return e
		}
	}
	if e := store.SetAutoload(old, v.Autoload); e != nil {
		return e
	}
	fmt.Fprintln(q.out, "Updated profile", v.ID)
	return nil
}
func (q prompt) enroll(ctx context.Context, store access.Store) error {
	v, e := q.keyChoice(ctx)
	if e != nil {
		return e
	}
	fmt.Fprintln(q.out, "Authorize this public key on the server:", v.Identity)
	v.ID = q.ask("Profile ID (local alias):")
	v.Host = q.ask("Host:")
	if port := q.ask("Port [22]:"); port != "" {
		v.Port, _ = strconv.Atoi(port)
	}
	v.Node = q.ask("Collector node ID:")
	var fp string
	v.HostKey, fp, e = access.PublicKey(q.ask("Paste the trusted server Ed25519 public key:"))
	if e != nil {
		return e
	}
	if e = v.Validate(); e != nil {
		return e
	}
	fmt.Fprintln(q.out, "Verify this HOST fingerprint in the provider console:", fp)
	if q.ask("Type the profile ID to verify and connect:") != v.ID {
		return errors.New("enrollment cancelled")
	}
	if v.Autoload != "" {
		if e = q.enable(ctx, v); e != nil {
			return e
		}
	}
	if _, e = v.Probe(ctx); e != nil {
		return e
	}
	if e = store.Save(v); e != nil {
		return e
	}
	fmt.Fprintln(q.out, "Verified. Connect with: pulsar", v.ID)
	return nil
}

var errSwitchServer = errors.New("select another server")

func remote(args []string, d terminal.Dashboard, once bool) error {
	store, e := access.DefaultStore()
	if e != nil {
		return e
	}
	list, e := store.List()
	if e != nil {
		return e
	}
	q := promptFor(os.Stdin, os.Stderr)
	ctx := context.Background()
	if len(args) == 3 && args[0] == "server" && args[1] == "autoload" && args[2] != "" {
		v, e := choose(list, args[2], q)
		if e != nil {
			return e
		}
		return q.configure(ctx, store, v)
	}
	if len(args) == 2 && args[0] == "server" {
		switch args[1] {
		case "add":
			return q.enroll(ctx, store)
		case "list":
			for _, v := range list {
				fmt.Printf("%-18s %-14s %s\n", v.ID, v.Node, serverProfile(v).Address)
			}
			return nil
		}
	}
	if len(args) > 1 {
		return errors.New("usage: pulsar [profile] | server add | server list | server autoload ID")
	}
	id := ""
	if len(args) == 1 {
		id = args[0]
	}
	if len(list) == 0 && id == "" && !once {
		return q.enroll(ctx, store)
	}
	if len(list) == 0 {
		return errors.New("no profile. Run pulsar server add")
	}
	for {
		v, e := choose(list, id, q)
		if e != nil {
			return e
		}
		if once {
			f, e := v.Probe(ctx)
			if e != nil {
				return e
			}
			return json.NewEncoder(os.Stdout).Encode(f)
		}
		if err := v.PrepareKey(ctx); err != nil {
			return err
		}
		view := d
		for _, server := range list {
			view.Profiles = append(view.Profiles, serverProfile(server))
		}
		view.Profile = serverProfile(v)
		feed := remoteFeed(func(ctx context.Context) (connection, error) { return v.Open(ctx) }, retryDelay)
		if strings.HasPrefix(v.Identity, "sk-") {
			feed = func(ctx context.Context, out chan<- update) error {
				session, err := v.Open(ctx)
				if err != nil {
					return err
				}
				defer session.Close()
				return localFeed(session)(ctx, out)
			}
		}
		e = display(&view, feed)
		if e != errSwitchServer {
			return e
		}
		id = view.SwitchTo
	}
}

type source interface{ Next() (p.Frame, error) }
