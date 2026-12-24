package main

import (
	"bytes"
	"github.com/AlexItDev91/pulsar/internal/access"
	"strings"
	"testing"
)

func TestRemoteSelection(t *testing.T) {
	list := []access.Profile{{ID: "one"}, {ID: "two"}}
	for _, v := range []struct{ id, in, want string }{{"two", "", "two"}, {"", "1\n", "one"}, {"", "2\n", "two"}, {"missing", "", ""}, {"", "3\n", ""}} {
		var out bytes.Buffer
		choice, e := choose(list, v.id, promptFor(strings.NewReader(v.in), &out))
		if choice.ID != v.want || (e != nil) != (v.want == "") {
			t.Fatal(v, choice, e)
		}
	}
}

func TestAutoloadConsent(t *testing.T) {
	for _, input := range []string{"", "no\n", "yes\n", "AUTO\n"} {
		var out bytes.Buffer
		if promptFor(strings.NewReader(input), &out).confirmAutoload("SHA256:sample") {
			t.Fatal("unexpected consent")
		}
		if !strings.Contains(out.String(), "SHA256:sample") {
			t.Fatal("no fingerprint")
		}
	}
	if !promptFor(strings.NewReader("ENABLE\n"), &bytes.Buffer{}).confirmAutoload("SHA256:sample") {
		t.Fatal("no consent")
	}
}

func TestServerSelectionShowsNodeAndAddress(t *testing.T) {
	var out bytes.Buffer
	list := []access.Profile{{ID: "office", Node: "web-01", Host: "192.0.2.10", Port: 22}, {ID: "lab", Node: "web-02", Host: "2001:db8::1", Port: 2222}}
	_, err := choose(list, "", promptFor(strings.NewReader("1\n"), &out))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"office", "web-01", "192.0.2.10", "web-02", "[2001:db8::1]:2222"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
}
