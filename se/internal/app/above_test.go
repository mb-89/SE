package app

import (
	"maps"
	"path"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// aboveWorld gives the folder /w, which is no repository, with the SE projects ant and bee and the project cat, which only
// se-flow manages, but for those in without. opened gives the folders whose repository a command opened.
func aboveWorld(t *testing.T, without ...string) (x doorset.IO, projects map[string]*fakefiles.Fake, opened func() []string) {
	t.Helper()
	x, _ = world(t, false)
	up := fakefiles.NewFake(filerules.Rules{Home: "/home/kim", Install: "/home/kim/.se"})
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
	projects = map[string]*fakefiles.Fake{}
	worlds := map[string]doorset.IO{}
	for _, n := range []string{"ant", "bee", "cat"} {
		y, tree := world(t, n != "cat")
		if n == "cat" {
			_ = tree.Seed(sio.FlowTool, []byte("x"))
		}
		y.Dir, tree.Repo = "/w/"+n, "/w/"+n
		worlds["/w/"+n], projects[n] = y, tree
	}
	var tops []string
	x.At = func(dir string) doorset.IO {
		tops = append(tops, path.Base(dir))
		y, ok := worlds[dir]
		if !ok {
			t.Fatalf("a command opened %s", dir)
		}
		return y
	}
	return x, projects, func() []string { out := tops; tops = nil; return out }
}

// An act that names no project, in a folder above several, names the choices in one line and opens none of them. With the
// project that the hook wrote into the call it is for that one, and says so.
func TestAnActAboveProjects(t *testing.T) {
	for _, args := range [][]string{{"note", "a gap"}, {"cfg", "set", "process.size", "full"}, {"check", "chk-035"}, {"cfg", "set", "sentinel.x", "off", "--project", "--why", "bee"}} {
		x, _, opened := aboveWorld(t)
		code, out, errs := run(x, "", args...)
		if code == 0 || out != "" || strings.Count(errs, "\n") != 1 || !strings.Contains(errs, "ant, bee, cat") || !strings.Contains(errs, "cd ant && se "+args[0]) {
			t.Errorf("se %v: %d %q %q; want one line with the choices", args, code, out, errs)
		}
		if got := opened(); len(got) != 0 {
			t.Errorf("se %v opened %v to ask", args, got)
		}
		_, _, errs = run(x, "", slices.Concat([]string{"--chat", "c1", "--in", "bee"}, args)...)
		if got := opened(); !slices.Equal(got, []string{"bee"}) || !strings.HasPrefix(errs, "se: in bee\n") {
			t.Errorf("se --in bee %v works in %v and says %q", args, got, errs)
		}
	}
	x, _, opened := aboveWorld(t)
	for _, in := range []string{"gnu", "../bee", "/w/bee"} {
		if code, _, errs := run(x, "", "--in", in, "next"); code == 0 || len(opened()) != 0 || !strings.Contains(errs, "ant, bee, cat") {
			t.Errorf("se --in %s, which is no project here: %d %q", in, code, errs)
		}
	}
	y, _ := world(t, true)
	y.At = x.At
	if code, _, errs := run(y, "", "--in", "bee", "next"); code == 0 || len(opened()) != 0 {
		t.Errorf("se --in in a project: %d %q; want a refusal", code, errs)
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

// What needs no project works where it stands, and a word that is no command says so.
func TestWhatNeedsNoProjectAsksNothing(t *testing.T) {
	x, _, opened := aboveWorld(t)
	for _, args := range [][]string{{"cfg", "get", "process.size"}, {"id", "REQ"}, {"mode"}, {"version"}, {"help"}, {"nxt"}, {"next", "--help"}} {
		if _, _, errs := run(x, "", args...); len(opened()) != 0 || strings.Contains(errs, "ant, bee") {
			t.Errorf("se %v asks for a project: %q", args, errs)
		}
	}
}

// Each command of the shell has its place in the table of cli.ActOf: a new one works above projects only when the table says how.
func TestEachCommandHasItsPlaceAboveProjects(t *testing.T) {
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	names := slices.Collect(maps.Keys(commands()))
	for _, c := range reg.In(resolve.PlaceShell) {
		names = append(names, strings.Fields(c.Name)[0])
	}
	for _, n := range names {
		if !cli.Placed(n) {
			t.Errorf("se %s has no place in the table of internal/cli/above.go", n)
		}
	}
}

// What an act writes stands in the project that it was for, and in no other.
func TestAnActAboveProjectsStandsInItsProject(t *testing.T) {
	x, projects, _ := aboveWorld(t)
	if code, _, errs := run(x, "", "--in", "bee", "bench"); code != 0 {
		t.Fatal(errs)
	}
	if bee, ant := records(projects["bee"]), records(projects["ant"]); len(bee) == 0 || len(ant) != 0 {
		t.Errorf("bee has the records %q and ant %q", bee, ant)
	}
}

// records names what se bench wrote into the project.
func records(tree *fakefiles.Fake) []string {
	names, _ := tree.List(".se/bench")
	return names
}

// A file that the command names decides its project, and the project gets the path from its own top. Files of two projects go
// to both.
func TestAFileAboveProjectsIsOfItsProject(t *testing.T) {
	x, projects, opened := aboveWorld(t)
	for _, n := range []string{"ant", "bee"} {
		_ = projects[n].Seed("ch6/contracts.json", []byte(`{"contracts": {"C12": {"users": []}}}`))
	}
	for _, c := range []struct{ args, want string }{
		{"ant/ch6/contracts.json", "ant"}, {"./ant/ch6/contracts.json", "ant"}, {"/w/ant/ch6/contracts.json", "ant"}, {"ant", "ant"},
		{"ant/ch6/contracts.json bee/ch6/contracts.json", "ant bee"},
	} {
		_, out, errs := run(x, "", append([]string{"check"}, strings.Fields(c.args)...)...)
		if got := strings.Join(opened(), " "); got != c.want {
			t.Errorf("se check %s works in %q; want %q (%s)", c.args, got, c.want, errs)
		}
		if !strings.Contains(out+errs, "chk-029") {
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
}

// The options before the command stand in any order: the chat of the agent is not lost behind the project.
func TestTheChatBehindTheProjectIsKept(t *testing.T) {
	said := func(options ...string) string {
		x, _, _ := aboveWorld(t)
		_, out, errs := run(x, "", append(options, "fits", "--yes", "R1")...)
		return out + errs
	}
	want := said("--chat", "c1", "--in", "bee")
	if want == said("--in", "bee") {
		t.Fatalf("the answer does not tell a chat from a person: %q", want)
	}
	if got := said("--in", "bee", "--chat", "c1"); got != want {
		t.Errorf("the chat behind the project: %q; want %q", got, want)
	}
}
