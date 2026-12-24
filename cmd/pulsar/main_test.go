package main

import (
	"bytes"
	"encoding/json"
	"github.com/AlexItDev91/pulsar/internal/terminal"
	"strings"
	"testing"
)

func TestSnapshot(t *testing.T) {
	b, _ := json.Marshal(terminal.DemoFrame(0, 1))
	var out bytes.Buffer
	if err := snapshot(bytes.NewReader(b), &out); err != nil || !strings.Contains(out.String(), "eu-main") {
		t.Fatal(err)
	}
	out.Reset()
	if err := snapshot(strings.NewReader("bad"), &out); err == nil || out.Len() != 0 {
		t.Fatal("unverified output")
	}
}
