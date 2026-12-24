package access

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAutoloadBinding(t *testing.T) {
	v := example(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "view")
	if e := os.WriteFile(file+".pub", []byte(v.Identity+" viewer\n"), 0644); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(file, nil, 0600); e != nil {
		t.Fatal(e)
	}
	v.Autoload = "view"
	if _, e := v.keyPath(dir); e != nil {
		t.Fatal(e)
	}
	v.Identity = public(t)
	if _, e := v.keyPath(dir); e == nil {
		t.Fatal("accepted different public key")
	}
	for _, bad := range []string{"../view", "-K", "view.pub", "x/dir", "a:b", "a\\b", "view\n", "."} {
		v.Autoload = bad
		if v.Validate() == nil {
			t.Fatal(bad)
		}
	}
}
func TestAutoloadUpdate(t *testing.T) {
	s := Store{Dir: filepath.Join(t.TempDir(), "profiles")}
	v := example(t)
	if e := s.Save(v); e != nil {
		t.Fatal(e)
	}
	changed := v
	changed.Identity = public(t)
	if s.SetAutoload(changed, "view") == nil {
		t.Fatal("changed identity")
	}
	if e := s.SetAutoload(v, "view"); e != nil {
		t.Fatal(e)
	}
	list, e := s.List()
	v.Autoload = "view"
	if e != nil || len(list) != 1 || list[0] != v {
		t.Fatal(e)
	}
	if e = s.SetAutoload(v, ""); e != nil {
		t.Fatal(e)
	}
}

func TestOnlyLocalLoginCanAutoload(t *testing.T) {
	t.Setenv("SSH_CONNECTION", "remote")
	v := example(t)
	if e := v.loadKey(t.Context(), false); e != nil {
		t.Fatal(e)
	}
	v.Autoload = "view"
	if e := v.loadKey(t.Context(), false); e == nil || !strings.Contains(e.Error(), "local login") {
		t.Fatal(e)
	}
}
