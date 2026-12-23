package app

import (
	"encoding/json"
	"path"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
)

// aboveWorld gives the folder /w, which is no repository, with the SE projects ant and bee and the project cat, which only
// se-flow manages, but for those in without. opened gives the folders whose repository a command opened.
func aboveWorld(t *testing.T, without ...string) (x sio.IO, projects map[string]*files.Fake, opened func() []string) {
	t.Helper()
	x, _ = world(t, false)
	up := files.NewFake(files.Rules{Home: "/home/kim", Install: "/home/kim/.se"})
	for p, text := range map[string]string{"ant/.git/HEAD": "x", "ant/se.yaml": "project:\n", "bee/.git/HEAD": "x", "bee/se.yaml": "project:\n",
		"cat/.git/HEAD": "x", "cat/" + sio.FlowTool: "x", "dog/a.md": "x", "gnu/.git/HEAD": "x", "a.md": "x"} {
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
			_ = tree.Seed(sio.FlowTool, []byte("x"))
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

// worked says that the session c1 worked last in the repository at top.
func worked(t *testing.T, x *sio.IO, top string) {
	t.Helper()
	b, _ := json.Marshal([]sio.Worked{{Chat: "c0", Top: "/w/ant"}, {Chat: "c1", Top: top}})
	if err := x.Files.(*files.Fake).Seed(x.Install+"/"+sio.WorkedFile, b); err != nil {
		t.Fatal(err)
	}
	x.Env = harness.WithChat(x.Env, "c1")
}

// An act that names no project, in a folder above several: it takes the one where the session worked last, and says which.
// With none known it names the choices in one line, and opens none of them.
func TestAnActAboveProjects(t *testing.T) {
	for _, args := range [][]string{{"next"}, {"note", "a gap"}, {"cfg", "get", "project.name"}, {"check", "chk-035"}} {
		x, _, opened := aboveWorld(t)
		code, out, errs := run(x, "", args...)
		if code == 0 || out != "" || strings.Count(errs, "\n") != 1 || !strings.Contains(errs, "ant, bee, cat") || !strings.Contains(errs, "cd ant && se "+args[0]) {
			t.Errorf("se %v with no project known: %d %q %q; want one line with the choices", args, code, out, errs)
		}
		if got := opened(); len(got) != 0 {
			t.Errorf("se %v opened %v to ask", args, got)
		}
		worked(t, &x, "/w/bee")
		_, _, errs = run(x, "", args...)
		if got := opened(); len(got) != 1 || got[0] != "bee" {
			t.Errorf("se %v works in %v; want bee, where the session worked last", args, got)
		}
		if !strings.Contains(errs, "in bee: this session worked there last") {
			t.Errorf("se %v does not say which project it took: %q", args, errs)
		}
		worked(t, &x, "/w/gnu") // since then it worked in a repository that is no project
		if _, _, errs = run(x, "", args...); !strings.Contains(errs, "ant, bee, cat") {
			t.Errorf("se %v after work elsewhere: %q; want the choices", args, errs)
		}
		opened()
	}
}

// The note stands in the project that the act was for, and in no other.
func TestANoteAboveProjectsStandsInItsProject(t *testing.T) {
	x, projects, _ := aboveWorld(t)
	worked(t, &x, "/w/bee")
	size := func(f *files.Fake) int { names, _ := f.List("raid"); return len(names) + len(read(f, "raid.md")) }
	before := map[string]int{}
	for n, tree := range projects {
		before[n] = size(tree)
	}
	if code, _, errs := run(x, "", "raid", "add", "issue", "The hall is taken"); code != 0 {
		t.Fatal(errs)
	}
	if size(projects["bee"]) == before["bee"] || size(projects["ant"]) != before["ant"] {
		t.Error("the entry does not stand in bee alone")
	}
}

// A file that the command names decides its project, whatever the session worked in last. Files of two projects go to both.
func TestAFileAboveProjectsIsOfItsProject(t *testing.T) {
	x, projects, opened := aboveWorld(t)
	for _, n := range []string{"ant", "bee"} {
		_ = projects[n].Seed("b.md", []byte("---\nid: REQ-BBBBB\nkind: requirement\ntraces: REQ-CCCCC\n---\n"))
		_ = x.Files.(*files.Fake).Seed(n+"/b.md", []byte("x"))
	}
	worked(t, &x, "/w/bee")
	for _, c := range []struct{ args, want string }{
		{"ant/b.md", "ant"}, {"./ant/b.md", "ant"}, {"/w/ant/b.md", "ant"}, {"ant", "ant"}, {"ant/b.md bee/b.md", "ant bee"},
	} {
		_, out, errs := run(x, "", append([]string{"check"}, strings.Fields(c.args)...)...)
		if got := strings.Join(opened(), " "); got != c.want {
			t.Errorf("se check %s works in %q; want %q (%s)", c.args, got, c.want, errs)
		}
		if !strings.Contains(out+errs, "REQ-CCCCC") {
			t.Errorf("se check %s: %q %q; want the finding of the file", c.args, out, errs)
		}
	}
	if code, _, errs := run(x, "", "form", "ant/a.html", "bee/b.html"); code == 0 || !strings.Contains(errs, "ant, bee") {
		t.Errorf("a command that is for one project, with files of two: %d %q", code, errs)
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

// One project is no question, and what needs none works as before.
func TestOneProjectBelowIsNoQuestion(t *testing.T) {
	x, _, opened := aboveWorld(t, "bee", "cat")
	if _, _, errs := run(x, "", "next"); len(opened()) != 1 || !strings.Contains(errs, "in ant: it is the only project here") {
		t.Errorf("se next: %q", errs)
	}
	for _, args := range [][]string{{"version"}, {"help"}, {"next", "--help"}} {
		if _, _, errs := run(x, "", args...); len(opened()) != 0 || strings.Contains(errs, "ant") {
			t.Errorf("se %v is of no project: %q", args, errs)
		}
	}
}
