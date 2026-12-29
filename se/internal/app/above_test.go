package app

import (
	"path"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
)

// aboveWorld gives the folder /w, which is no repository, with the SE projects ant and bee and the project cat, which only
// se-flow manages, but for those in without. opened gives the folders whose repository a command opened.
func aboveWorld(t *testing.T, without ...string) (x sio.IO, projects map[string]*files.Fake, opened func() []string) {
	t.Helper()
	x, _ = world(t, false)
	up := files.NewFake(files.Rules{Home: "/home/kim", Install: "/home/kim/.se"})
	for p, text := range map[string]string{"ant/.git/HEAD": "x", "ant/se.yaml": "project:\n", "bee/.git/HEAD": "x", "bee/se.yaml": "project:\n",
		"cat/.git/HEAD": "x", "cat/" + state.FlowTool: "x", "dog/a.md": "x", "gnu/.git/HEAD": "x", "a.md": "x"} {
		if top, _, _ := strings.Cut(p, "/"); slices.Contains(without, top) {
			continue
		}
		if err := up.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	x.Files, x.VCS, x.Dir, x.Install = up, vcs.NewFake(up), "/w", "/home/kim/.se"
	projects = map[string]*files.Fake{}
	worlds := map[string]sio.IO{}
	for _, n := range []string{"ant", "bee", "cat"} {
		y, tree := world(t, n != "cat")
		if n == "cat" {
			_ = tree.Seed(state.FlowTool, []byte("x"))
		}
		y.Dir, tree.Repo = "/w/"+n, "/w/"+n
		worlds["/w/"+n], projects[n] = y, tree
	}
	var tops []string
	x.At = func(dir string) sio.IO {
		tops = append(tops, path.Base(dir))
		y, ok := worlds[dir]
		if !ok {
			t.Fatalf("a command opened %s", dir)
		}
		return y
	}
	return x, projects, func() []string { out := tops; tops = nil; return out }
}

// An act in a folder above projects names the way into them in one line and does nothing, for the guard of a project does not
// see a call from there: also when a word of it is the name of a project, and when there is only one.
func TestAnActAboveProjects(t *testing.T) {
	for _, args := range [][]string{{"note", "a gap"}, {"cfg", "set", "process.outputs", "2.1 = a/"}, {"check", "chk-035"}, {"raid", "add", "issue", "ant/x"},
		{"config", "set", "guard.git.force-push", "off", "--project", "--reason", "ant"}, {"config", "set", "guard.x", "off", "--reason", "ant/x"}} {
		for _, without := range [][]string{nil, {"bee", "cat"}} {
			x, projects, opened := aboveWorld(t, without...)
			before := read(projects["ant"], "se.yaml")
			code, out, errs := run(x, "", args...)
			if code == 0 || out != "" || strings.Count(errs, "\n") != 1 || !strings.Contains(errs, "ant") || !strings.Contains(errs, "cd ant && se "+args[0]) {
				t.Errorf("se %v: %d %q %q; want one line with the choices", args, code, out, errs)
			}
			if got := opened(); len(got) != 0 || read(projects["ant"], "se.yaml") != before {
				t.Errorf("se %v opened %v", args, got)
			}
		}
	}
}

// se next names the flow of the checkouts and the command that goes on with it, as at the start of a session. With no flow it asks.
func TestNextAboveProjectsNamesTheFlow(t *testing.T) {
	x, _, _ := aboveWorld(t)
	if _, out, errs := run(x, "", "next"); strings.Contains(out+errs, "this folder has the projects") {
		t.Errorf("with the flow in cat: %q %q", out, errs)
	}
	x, _, opened := aboveWorld(t, "cat")
	if code, _, errs := run(x, "", "next"); code == 0 || !strings.Contains(errs, "ant, bee") || len(opened()) != 0 {
		t.Errorf("with no flow: %d %q; want the choices", code, errs)
	}
}

// What needs no project, and what takes a path from this folder, works where it stands, as a word that is no command does.
func TestWhatNeedsNoProjectAsksNothing(t *testing.T) {
	x, _, opened := aboveWorld(t)
	for _, args := range [][]string{{"cfg", "get", "process.outputs"}, {"id", "REQ"}, {"mode"}, {"version"}, {"help"}, {"nxt"}, {"next", "--help"},
		{"doc", "get", "ant/a.md"}, {"doc", "create", "pugh", "ant/docs.md"}, {"test", "ant/a_test.go"}} {
		if _, _, errs := run(x, "", args...); len(opened()) != 0 || strings.Contains(errs, "this folder has the projects") {
			t.Errorf("se %v is not as in any folder: %q", args, errs)
		}
	}
}

// A file that the command names decides its project. Files of two projects go to both.
func TestAFileAboveProjectsIsOfItsProject(t *testing.T) {
	x, projects, opened := aboveWorld(t)
	for _, n := range []string{"ant", "bee"} {
		_ = projects[n].Seed("ch6/contracts.json", []byte(`{"contracts": {"C12": {"users": []}}}`))
	}
	for _, c := range []struct{ args, want string }{
		{"ant/ch6/contracts.json", "ant"}, {"./ant/ch6/contracts.json", "ant"}, {"/w/ant/ch6/contracts.json", "ant"}, {"ant", "ant"}, {"ant/ch6/contracts.json bee/ch6/contracts.json", "ant bee"},
	} {
		_, out, errs := run(x, "", append([]string{"check"}, strings.Fields(c.args)...)...)
		if got := strings.Join(opened(), " "); got != c.want {
			t.Errorf("se check %s works in %q; want %q (%s)", c.args, got, c.want, errs)
		}
		if !strings.Contains(out+errs, "chk-029") {
			t.Errorf("se check %s: %q %q; want the finding of the file", c.args, out, errs)
		}
	}
}

// se status answers for each project, also for one that only se-flow manages.
func TestTheStatusAboveProjectsHasTheFlow(t *testing.T) {
	x, _, _ := aboveWorld(t)
	_, out, errs := run(x, "", "status")
	for _, want := range []string{"ant: ", "bee: ", "cat: se-flow manages it"} {
		if !strings.Contains("\n"+out, "\n"+want) {
			t.Errorf("se status: %q %q; want a line of %s", out, errs, want)
		}
	}
	if strings.Contains(out, "gnu") || strings.Contains(out, "dog") {
		t.Errorf("a folder that is no project has a line: %q", out)
	}
}
