package files

import (
	"os"
	"path/filepath"
	"testing"
)

// A glance gives each path the place that the disk gives it: through links to folders and files, a link that leads nowhere yet, a chain
// of links, a loop, a folder that is not there, and a name below a file.
func TestAGlanceSeesWhatTheDiskSays(t *testing.T) {
	top := t.TempDir()
	repo, far := filepath.Join(top, "repo"), filepath.Join(top, "far")
	for _, d := range []string{filepath.Join(repo, "a", "b"), filepath.Join(far, "c")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "a", "f"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, to := range map[string]string{"out": far, "chain": "out", "in": "a/b", "file": "a/f", "nowhere": filepath.Join(far, "new"), "loop": "loop2", "loop2": "loop",
		"a/b/up": "../../out"} {
		if err := os.Symlink(filepath.FromSlash(to), filepath.Join(repo, filepath.FromSlash(name))); err != nil {
			t.Skip("no links here: " + err.Error())
		}
	}
	r := Real{Root: repo, Rules: Rules{Temp: filepath.Join(top, "tmp"), Home: filepath.Join(top, "home")}}
	g := r.Glance()
	for _, p := range []string{"a/f", "a/f/x", "out", "out/c", "out/c/new/x", "chain/c/y", "in/z", "in/up/c", "file", "nowhere", "nowhere/deep", "loop", "loop/x", "gone/x/y", ".", "a/../out/q", "../far/c", "../repo/in/z"} {
		for range 2 { // what it saw once, too
			for _, q := range []string{p, filepath.ToSlash(repo) + "/" + p} {
				want, no := r.Rel(q)
				got, err := g.Rel(q)
				if got != want || (err == nil) != (no == nil) {
					t.Errorf("%s: %q %v; the disk says %q %v", q, got, err, want, no)
				}
			}
			abs := filepath.ToSlash(filepath.Join(repo, filepath.FromSlash(p)))
			wh, wok := r.Holder(abs)
			if h, ok := g.Holder(abs); h != wh || ok != wok {
				t.Errorf("%s is held by %+v %v; the disk says %+v %v", p, h, ok, wh, wok)
			}
		}
	}
}
