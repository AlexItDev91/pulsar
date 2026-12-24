package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddViewingKey(t *testing.T) {
	const key = "ssh-ed25519 example"
	const entry = "restrict,command=\"/opt/pulsar/current/exporter\" " + key
	const other = "restrict,command=\"/opt/pulsar/current/exporter\" ssh-ed25519 different"
	for _, tc := range []struct{ name, initial, want string }{
		{"empty", "", entry + "\n"},
		{"unterminated", other, other + "\n" + entry + "\n"},
		{"already present", entry + "\n" + other + "\n", entry + "\n" + other + "\n"},
		{"unterminated duplicate", entry, entry},
		{"commented", "#" + entry + "\n", "#" + entry + "\n" + entry + "\n"},
		{"CRLF", entry + "\r\n", entry + "\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "authorized_keys")
			if err := os.WriteFile(path, []byte(tc.initial), 0644); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := addViewingKey(path, key); err != nil {
					t.Fatal(err)
				}
				got, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != tc.want {
					t.Fatalf("got %q, want %q", got, tc.want)
				}
			}
		})
	}
}
