package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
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
		fmt.Fprintf(q.out, "%2d  %-20s %-12s %s\n", i+1, v.ID, v.Environment, v.Host)
	}
	i, e := q.index(len(list))
	if e != nil {
		return access.Profile{}, e
	}
	return list[i], nil
}
func (q prompt) enroll(ctx context.Context, store access.Store) error {
	keys, e := access.Identities(ctx)
	if e != nil {
		return e
	}
	fmt.Fprintln(q.out, "PULSAR   Register a viewing identity from ssh-agent")
	for i, k := range keys {
		_, fp, _ := access.PublicKey(k)
		fmt.Fprintf(q.out, "%d  %s\n", i+1, fp)
	}
	i, e := q.index(len(keys))
	if e != nil {
		return e
	}
	fmt.Fprintln(q.out, "Authorize this public key on the server:", keys[i])
	v := access.Profile{Identity: keys[i], Port: 22}
	v.ID = q.ask("Profile ID:")
	v.Environment = q.ask("Environment:")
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
	if _, e = v.Probe(ctx); e != nil {
		return e
	}
	if e = store.Save(v); e != nil {
		return e
	}
	fmt.Fprintln(q.out, "Verified. Connect with: pulsar", v.ID)
	return nil
}

var switchServer = errors.New("select another server")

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
	if len(args) == 2 && args[0] == "server" {
		switch args[1] {
		case "add":
			return q.enroll(ctx, store)
		case "list":
			for _, v := range list {
				fmt.Printf("%-18s %-14s %s:%d\n", v.ID, v.Environment, v.Host, v.Port)
			}
			return nil
		}
	}
	if len(args) > 1 {
		return errors.New("usage: pulsar [profile] | server add | server list")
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
		view := d
		view.Profile = v.ID + " / " + v.Environment
		session, e := v.Open(ctx)
		if e != nil {
			return e
		}
		e = display(&view, session)
		session.Close()
		if e != switchServer {
			return e
		}
		if len(list) == 1 {
			return nil
		}
		id = ""
	}
}

type source interface{ Next() (p.Frame, error) }
