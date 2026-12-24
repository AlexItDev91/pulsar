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
