package files

import (
	"errors"
	"testing"
)

var owners = Owners{"findings/": "E6", ".se/sessions/": "E2", "se.toml": "E2"}

// The contract suite (C9): one set of cases, run against the fake and the real module.
func suite(t *testing.T, f Files) {
	t.Run("write then read", func(t *testing.T) {
		if err := f.Write("findings/open.json", []byte(`[]`), "E6"); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read("findings/open.json"); err != nil || string(b) != "[]" {
			t.Fatalf("%q %v", b, err)
		}
	})
	t.Run("write to a path another element owns is refused", func(t *testing.T) {
		err := f.Write("findings/open.json", []byte(`x`), "E2")
		if err == nil || err.Error() != "findings/open.json is owned by E6" {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("read of a missing file", func(t *testing.T) {
		if _, err := f.Read("nope"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("list", func(t *testing.T) {
		_ = f.Write(".se/sessions/a.toml", nil, "E2")
		_ = f.Write(".se/sessions/b.toml", nil, "E2")
		if l, err := f.List(".se/sessions"); err != nil || len(l) != 2 || l[0] != "a.toml" {
			t.Fatalf("%v %v", l, err)
		}
	})
}

func TestFake(t *testing.T) { suite(t, NewFake(owners)) }
func TestReal(t *testing.T) { suite(t, Real{Root: t.TempDir(), Owners: owners}) }
