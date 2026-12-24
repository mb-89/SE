package files

import (
	"os"
	"path/filepath"
	"testing"

	sio "se/internal/io/port"
)

// #2943: Holder gives the repository that holds a path outside this repository, and whether it is an SE project.
func TestFakeHolder(t *testing.T) {
	f := NewFake(Rules{Repo: "/w/proj", Temp: "/tmp/se"})
	f.Repos = map[string]bool{"/w/flow": false, "/w/other": true}
	f.Link("/v", "/w")
	for _, c := range []struct {
		p    string
		want sio.Holder
		ok   bool
	}{
		{"/w/flow/src/a.go", sio.Holder{Top: "/w/flow", Path: "src/a.go"}, true},
		{"/w/flow", sio.Holder{Top: "/w/flow", Path: "."}, true},
		{"/v/other/se.yaml", sio.Holder{Top: "/w/other", Path: "se.yaml", SE: true}, true},
		{"/w/proj/a.md", sio.Holder{}, false}, // this repository is no other one
		{"/w/a.md", sio.Holder{}, false},
		{"/etc/hosts", sio.Holder{}, false},
		{"a.md", sio.Holder{}, false},
	} {
		if got, ok := f.Holder(c.p); got != c.want || ok != c.ok {
			t.Errorf("%s: %+v %v, want %+v %v", c.p, got, ok, c.want, c.ok)
		}
	}
	if in, err := f.At("sub"); err != nil {
		t.Fatal(err)
	} else if _, ok := in.Holder("/w/flow/x"); !ok {
		t.Error("At keeps no Repos")
	}
}

// #2943: the real module finds a repository by its .git (a folder, or the file of a worktree) and an SE project by
// its se.yaml.
func TestRealHolder(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	top := t.TempDir()
	mk := func(p string, file bool) {
		p = filepath.Join(top, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if file {
			if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		} else if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mk("proj/.git", false)
	mk("flow/.git", false)
	mk("other/.git", true)
	mk("other/se.yaml", true)
	mk("tool/.git", false)
	if err := os.WriteFile(filepath.Join(top, "tool", "se.yaml"), []byte("runme:\n  run: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := Real{Root: filepath.Join(top, "proj")}
	real := RealPath(filepath.ToSlash(top))
	for _, c := range []struct {
		p    string
		want sio.Holder
		ok   bool
	}{
		{"flow/src/a.go", sio.Holder{Top: real + "/flow", Path: "src/a.go"}, true},
		{"other/notes/a.md", sio.Holder{Top: real + "/other", Path: "notes/a.md", SE: true}, true},
		{"tool/se.yaml", sio.Holder{Top: real + "/tool", Path: "se.yaml"}, true}, // the se.yaml of another tool
		{"proj/a.md", sio.Holder{}, false},
		{"a.md", sio.Holder{}, false},
	} {
		if got, ok := r.Holder(filepath.Join(top, c.p)); got != c.want || ok != c.ok {
			t.Errorf("%s: %+v %v, want %+v %v", c.p, got, ok, c.want, c.ok)
		}
	}
	// A caller in no repository: the folder that the process runs in hides no project, and gives no file.
	t.Chdir(filepath.Join(top, "other"))
	none := Real{Rules: Rules{NoRepo: true}}
	if got, ok := none.Holder(filepath.Join(top, "other", "se.yaml")); !ok || !got.SE {
		t.Errorf("the project this process runs in: %+v %v; want it found", got, ok)
	}
	if b, err := none.Read("se.yaml"); err == nil {
		t.Errorf("a relative path read %q of the folder this process runs in; want a refusal", b)
	}
}
