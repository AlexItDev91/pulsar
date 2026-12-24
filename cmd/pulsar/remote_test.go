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
