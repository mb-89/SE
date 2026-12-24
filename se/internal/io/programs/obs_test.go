package programs

import (
	"os"
	"path/filepath"
	"testing"

	"se/internal/io/port"
)

// DEC-U92: obs-document and obs-html are those that SE installed, before one on the PATH, and also where the PATH names neither.
// Any other program of that folder is not found through it.
func TestTheObsOfSEGoesFirst(t *testing.T) {
	home, other := t.TempDir(), t.TempDir()
	file := func(dir, name string) string {
		t.Helper()
		p := filepath.Join(dir, (Real{}).File(name))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return filepath.ToSlash(p)
	}
	env := map[string]string{"HOME": home, "USERPROFILE": home, "PATH": other}
	r := Real{Env: []string{"HOME=" + home, "USERPROFILE=" + home, "PATH=" + other}}
	if r.OnPath("obs-html", env) {
		t.Error("obs-html is there, and nobody installed it")
	}
	theirs := file(other, "obs-html")
	if p, ok := r.Where("obs-html"); !ok || p != theirs || !r.OnPath("obs-html", env) {
		t.Errorf("the one on the PATH: %s", p)
	}
	bin := filepath.FromSlash(port.ObsBin(env))
	file(bin, "node")
	for _, name := range []string{"obs-html", "obs-document"} {
		ours := file(bin, name)
		if p, ok := r.Where(name); !ok || p != ours || !r.OnPath(name, env) {
			t.Errorf("%s is %s; want %s", name, p, ours)
		}
	}
	if r.OnPath("node", env) {
		t.Error("another program is taken out of the folder of obs")
	}
}
