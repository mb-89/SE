package install

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/editable"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
)

// echoModule is the manifest of a component that answers one request.
const echoModule = "template: manifest/1\nelement: echo\nports:\n  ask: {port: answer request item, name: echo/ask}\n"

// project is a machine whose project /w asks for the components of list, and the component echo in the folder /h/echo.
// built has the folders whose RUNME.cmd ran; fail, when set, is what it answers.
type project struct {
	t     *testing.T
	x     sio.IO
	o     *osdoor.Fake
	tree  *files.Fake
	built []string
	fail  string
}

func editableWorld(t *testing.T, list string) *project {
	t.Helper()
	x, o := machine(t)
	x.Dir = "/w"
	p := &project{t: t, x: x, o: o, tree: x.Files.(*files.Fake)}
	x.Programs.(*programs.Fake).TeachProgram("sh", func(args []string, _ string) sio.Result {
		if len(args) != 2 || args[1] != "install" || !strings.HasSuffix(args[0], "/RUNME.cmd") {
			return sio.Result{Exit: 2, Stderr: "unexpected: " + strings.Join(args, " ")}
		}
		if p.fail != "" {
			return sio.Result{Exit: 1, Stderr: p.fail}
		}
		p.built = append(p.built, strings.TrimSuffix(args[0], "/RUNME.cmd"))
		return sio.Result{}
	})
	p.write("/w/se.yaml", "components:\n  se: {connect: {}}\n"+list)
	p.write("/h/echo/component.yaml", "name: echo\n")
	p.write("/h/echo/se.yaml", "runme:\n  run: $here/.build/echo serve $here/data\n")
	p.write("/h/echo/module.yaml", echoModule)
	p.write("/h/echo/.build/echo", "program\n")
	p.write("/h/echo/main.go", "package main\n")
	return p
}

func (p *project) write(path, text string) {
	p.t.Helper()
	if err := p.tree.Seed(path, []byte(text)); err != nil {
		p.t.Fatal(err)
	}
}

func (p *project) record() hub.Record {
	p.t.Helper()
	r, _, err := readRecord(p.x)
	if err != nil {
		p.t.Fatal(err)
	}
	return r
}

func (p *project) done(args ...string) cli.Answer {
	p.t.Helper()
	a, _ := run(p.x, "", args...)
	if a.Kind != cli.Done {
		p.t.Fatalf("%v: %+v", args, a)
	}
	return a
}

func warned(a cli.Answer, words ...string) bool {
	return slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
		return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(n.Cause+"; "+n.Remedy, w) })
	})
}

const echoList = "  echo: {version: \"^1.0\"}\n"

// F11.j: the entry of the record comes from the folder: its program with the words of run:, the requests of its module.yaml,
// its needs, and a version of its content. The list shows the folder.
func TestEntryFromTheFolder(t *testing.T) {
	p := editableWorld(t, echoList+"  tool: {version: \"^1.0\"}\n  page: {source: tools/page.html, version: 1.0.0, sha256: ab}\n") // a tool file is no missing component
	p.write("/h/echo/se.yaml", "components:\n  tool: {version: \"^1.0\"}\n  lint: {version: \"^1.0\", dev: true}\nrunme:\n  need: go\n  run: $here/.build/echo serve $here/data\n")
	a := p.done("install", "--editable", "../h/echo")
	r := p.record()
	if len(r.Components) != 1 || !strings.Contains(a.Result, "this project uses echo from ../h/echo") {
		t.Fatalf("the answer %+v, the record %+v", a, r)
	}
	c := r.Components[0]
	if c.Name != "echo" || c.Program != "/h/echo/.build/echo" || !slices.Equal(c.Args, []string{"serve", "/h/echo/data"}) || !c.Hub || !c.Enabled ||
		!slices.Equal(c.Names, []string{"echo/ask"}) || !slices.Equal(c.Dependencies, []string{"tool"}) || !strings.HasPrefix(c.Version, "editable+") || len(c.Version) != len("editable+")+8 {
		t.Errorf("the entry: %+v", c)
	}
	if !warned(a, "tool is missing", "this project and echo needs it", "--editable") || warned(a, "page is missing") {
		t.Errorf("what is missing is not named with both: %+v", a.Warnings)
	}
	if a := p.done("list"); !strings.Contains(a.Result, "echo editable, from ../h/echo ("+c.Version+")") || !strings.Contains(a.Result, "page 1.0.0, a tool file of this project (tools/page.html)") {
		t.Errorf("the list: %+v", a)
	}
	p.write("/h/echo/se.yaml", "runme:\n  run: $HOME/echo\n")
	if a := p.done("upgrade"); !warned(a, `"$HOME/echo"`, "$here") {
		t.Errorf("another variable: %+v", a.Warnings)
	}
	p.write("/h/echo/se.yaml", "runme:\n  run: node $here/echo.js\n") // a program of the machine
	if p.done("upgrade"); p.record().Components[0].Program != "/bin/node" {
		t.Errorf("a program on the PATH: %+v", p.record().Components[0])
	}
}

// F11.j: a build gives a new version when a file of the folder changed, and only then; the record is not written again for
// the same one. The setting component.<name> switches the component off.
func TestUnchangedFolderKeepsItsVersion(t *testing.T) {
	p := editableWorld(t, echoList)
	p.done("install", "--editable", "/h/echo")
	first := p.record().Components[0].Version
	p.done("upgrade")
	if now := p.record().Components[0].Version; now != first || len(p.built) != 2 {
		t.Errorf("nothing changed: %s, then %s; %d builds", first, now, len(p.built))
	}
	p.write("/h/echo/main.go", "package main // changed\n")
	if a := p.done("upgrade"); p.record().Components[0].Version == first || !strings.Contains(a.Result, "echo editable+") {
		t.Errorf("after a change: %s; %+v", p.record().Components[0].Version, a)
	}
	p.write("/w/se.yaml", "component.echo: \"off\"\ncomponents:\n"+echoList) // as se cfg set writes it (settings, TestAComponentOfTheProjectHasItsSwitch)
	if p.done("upgrade"); p.record().Components[0].Enabled {
		t.Error("component.echo off: it is enabled")
	}
}

// F11.j: a build that fails keeps the last good one, and says so with the words of the build. A first build that fails
// leaves the project as it was.
func TestFailedBuildKeepsTheLastGood(t *testing.T) {
	p := editableWorld(t, echoList)
	p.fail = "main.go:3: undefined: x"
	if a, _ := run(p.x, "", "install", "--editable", "/h/echo"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "undefined: x") {
		t.Fatalf("the first build fails: %+v", a)
	}
	if tags, _ := editable.Tags(p.x); len(tags) != 0 || len(p.record().Components) != 0 {
		t.Errorf("it left the tag %v and the record %+v", tags, p.record())
	}
	p.fail = ""
	p.done("install", "--editable", "/h/echo")
	good := p.record().Components[0]
	p.write("/h/echo/main.go", "package main // broken\n")
	p.fail = "main.go:1: broken"
	if a := p.done("upgrade"); !warned(a, "main.go:1: broken", "the build "+good.Version+" stays in use", "RUNME setup install") {
		t.Errorf("the failed build: %+v", a.Warnings)
	}
	if now := p.record().Components; len(now) != 1 || now[0].Version != good.Version {
		t.Errorf("the record after it: %+v", now)
	}
}

// F11.j: a component with no section runme: has content alone: nothing runs, the hub starts nothing, and a change of the
// content is a new version.
func TestContentHasNoBuild(t *testing.T) {
	p := editableWorld(t, "  texts: {remote: r, version: v1.0.0}\n")
	p.write("/h/texts/component.yaml", "name: texts\n")
	p.write("/h/texts/module.yaml", "templates:\n  data: [letter]\n")
	p.write("/h/texts/letter/template.yaml", "one\n")
	p.done("install", "--editable", "/h/texts")
	c := p.record().Components[0]
	if c.Hub || c.Program != "" || len(p.built) != 0 {
		t.Errorf("content: %+v, built %v", c, p.built)
	}
	p.write("/h/texts/letter/template.yaml", "two\n")
	if p.done("upgrade"); p.record().Components[0].Version == c.Version {
		t.Error("changed content has the same version")
	}
}

// F11.j: the way back drops the tag, the entry and the files that hold nothing more.
func TestTagDroppedCleansUp(t *testing.T) {
	p := editableWorld(t, echoList)
	p.done("install", "--editable", "/h/echo")
	if a := p.done("install", "echo"); !strings.Contains(a.Result, "echo is not editable any more") || !warned(a, "echo is missing, and this project needs it") {
		t.Errorf("the way back: %+v", a)
	}
	for _, f := range []string{recordPath, sio.LocalFile} {
		if b, err := p.x.Files.Read(f); err == nil {
			t.Errorf("%s is still there: %s", f, b)
		}
	}
	if a, _ := run(p.x, "", "install", "echo"); a.Kind != cli.Refusal || a.Note.Cause != "unknown component: echo" {
		t.Errorf("once more: %+v", a)
	}
}

// F11.j: what cannot work is refused and changes nothing: no component in the folder, one that the project does not ask for,
// a se.local.yaml that Git tracks, and a wrong call.
func TestEditableRefusals(t *testing.T) {
	p := editableWorld(t, "")
	p.write("/h/nothing/x", "x")
	for args, want := range map[string]string{"/h/nothing": "/h/nothing holds no component.yaml", "/h/echo": "se.yaml does not name echo", "/h/none": "holds no component.yaml"} {
		a, _ := run(p.x, "", "install", "--editable", args)
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) || a.Note.Remedy == "" {
			t.Errorf("%s: %+v; want %q", args, a, want)
		}
	}
	for _, args := range [][]string{{"install", "--editable"}, {"upgrade", "--editable", "/h/echo"}, {"install", "echo", "--editable", "/h/echo"}} {
		if a, _ := run(p.x, "", args...); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "--editable <folder>") {
			t.Errorf("%v: %+v", args, a)
		}
	}
	if _, err := p.x.Files.Read(sio.LocalFile); err == nil || len(p.built) != 0 {
		t.Errorf("a refusal left a tag, or built: %v", p.built)
	}
}

// F11.j, Story 9: an editable SE is the one that this RUNME.cmd has just built, for the whole machine; the project gets no
// build of its own. Another SE folder installs itself. The way back is setup install se.
func TestEditableSE(t *testing.T) {
	p := editableWorld(t, "")
	p.write("/w/component.yaml", "name: se\n")
	p.write("/h/other/component.yaml", "name: se\n")
	p.x.Env = map[string]string{"here": "/w"}
	if a, _ := run(p.x, "", "install", "--editable", "/h/other"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "in /h/other: RUNME.cmd setup install --editable .") {
		t.Errorf("another folder of SE: %+v", a)
	}
	a := p.done("install", "--editable", ".")
	if !strings.Contains(a.Result, "SE is editable, from ., for every project") || !strings.Contains(a.Result, "installed for claude") || len(p.record().Components) != 0 {
		t.Errorf("the answer: %+v", a)
	}
	if a := p.done("list"); !strings.Contains(a.Result, "se editable, from .") {
		t.Errorf("the list: %+v", a)
	}
	p.done("install", "se")
	if a := p.done("list"); strings.Contains(a.Result, "editable") {
		t.Errorf("after the way back: %+v", a)
	}
}

// IT32 (Q17.c): when tool is removed, SE names it with echo, which needs it; and again when echo is got ready.
// serves: Q17.c
func TestMissingNamesBoth(t *testing.T) {
	p := editableWorld(t, echoList)
	p.write("/h/echo/se.yaml", "components:\n  tool: {version: \"^1.0\"}\nrunme:\n  run: $here/.build/echo\n")
	p.write("/h/tool/component.yaml", "name: tool\n")
	p.done("install", "--editable", "/h/echo")
	p.done("install", "--editable", "/h/tool")
	if n := len(p.record().Components); n != 2 {
		t.Fatalf("%d components", n)
	}
	if a := p.done("remove", "tool"); !strings.Contains(a.Result, "removed tool") || !warned(a, "tool is missing now, and echo needs it") {
		t.Errorf("the removal: %+v", a)
	}
	for _, args := range [][]string{{"upgrade"}, {"list"}} {
		if a := p.done(args...); !warned(a, "tool is missing, and echo needs it") {
			t.Errorf("%v: %+v", args, a.Warnings)
		}
	}
}

// F17.a: git stays when another program of the machine needs it now, and the answer names both. A repair brings back a build
// whose record is gone.
func TestNeededByAnotherStays(t *testing.T) {
	p := editableWorld(t, echoList)
	p.done("install", "--editable", "/h/echo")
	p.done("upgrade")
	_ = p.x.Files.Remove(recordPath, files.Installer)
	if a := p.done("repair"); !strings.Contains(a.Result, "repaired: echo editable+") || len(p.record().Components) != 1 {
		t.Errorf("the repair: %+v", a)
	}
	p.o.Needed = map[string]string{"git": "git-lfs"}
	if a := p.done("remove", "git"); a.Result != "git stays on this machine, for git-lfs needs it; SE has it off its list" || p.o.Installed["git"] == "" {
		t.Errorf("git alone: %+v", a)
	}
	p.done("install", "git")
	x, o := machine(t)
	run(x, "", "install")
	o.Needed = map[string]string{"git": "git-lfs"}
	if a, _ := run(x, "", "remove", "--yes"); !strings.Contains(a.Result, "kept: git (git-lfs needs it)") || o.Installed["git"] == "" {
		t.Errorf("all of SE: %+v", a)
	}
}

// F1.e: an SE folder that stands on an older version warns before it goes back, and does nothing without a yes; nobody at a
// terminal is no yes.
func TestOlderFolderWarns(t *testing.T) {
	for _, verb := range []string{"install", "upgrade"} {
		x, _ := machine(t)
		x.Releases = releases.NewFake([]string{"2.4.0"}, nil)
		run(x, "", "install")
		x.Releases = releases.NewFake([]string{"2.3.0"}, nil)
		a, said := run(x, "n\n", verb)
		if a.Kind != cli.Done || !strings.Contains(said, "2.3.0, older than the installed 2.4.0") || a.Result != "SE 2.4.0 stays; nothing changed" ||
			!warned(a, "the older SE 2.3.0", "RUNME.cmd update") {
			t.Errorf("%s, no: %+v %q", verb, a, said)
		}
		if a, _ := run(x, "y\n", verb); a.Kind != cli.Done {
			t.Errorf("%s, yes: %+v", verb, a)
		}
		if l, _ := readLock(x); l.SE != "2.3.0" {
			t.Errorf("%s: after a yes SE is %s", verb, l.SE)
		}
	}
}

// F17.c: a folder that a program holds open cannot go: the removal names it, with how to remove it.
func TestLockedFileIsNamed(t *testing.T) {
	x, _ := machine(t)
	x.Own = []string{"/h/state/se"}
	run(x, "", "install")
	x.Files = held{x.Files}
	a, _ := run(x, "", "remove", "--yes")
	if a.Kind != cli.Done || !warned(a, "could not remove /h/state/se", "hub.log is open", "close the sessions of SE, then RUNME setup remove") {
		t.Errorf("%+v", a)
	}
}

// held is a disk where a program holds the log of the hub open, as Windows then refuses its removal.
type held struct{ sio.Files }

func (h held) RemoveAll(dir, by string) error {
	if dir == "/h/state/se" {
		return errors.New("hub.log is open in another program")
	}
	return h.Files.RemoveAll(dir, by)
}

// F11.j: the list and the setup say what does not run, and why: a component that is off, one that answers no request, and one that the
// project names and that is not here, also where nothing else is.
//
// serves: F11.j
func TestTheListSaysWhatDoesNotRun(t *testing.T) {
	p := editableWorld(t, echoList)
	if a := p.done("install"); !warned(a, "echo is missing, and this project needs it") {
		t.Errorf("the setup, named and not here: %+v", a)
	}
	if a := p.done("list"); !warned(a, "echo is missing, and this project needs it") {
		t.Errorf("the list, named and not here: %+v", a)
	}
	p.write("/h/echo/module.yaml", "template: manifest/1\nelement: echo\n")
	if a := p.done("install", "--editable", "/h/echo"); !warned(a, "echo "+idle, "se help add component") {
		t.Errorf("no request: %+v", a)
	}
	if a := p.done("list"); !strings.Contains(a.Result, "): "+idle) {
		t.Errorf("the list: %s", a.Result)
	}
	p.write("/h/echo/module.yaml", echoModule)
	if a := p.done("upgrade"); warned(a, idle) {
		t.Errorf("with a request: %+v", a)
	}
	p.write("/w/se.yaml", "component.echo: \"off\"\ncomponents:\n"+echoList)
	if a := p.done("list"); !strings.Contains(a.Result, "): off (component.echo), from the next RUNME setup install on") {
		t.Errorf("off, and not yet: %s", a.Result)
	}
	p.done("upgrade")
	if a := p.done("list"); !strings.Contains(a.Result, "): off (component.echo)\n") {
		t.Errorf("off: %s", a.Result)
	}
}

// A wrong type in one key of an entry hides nothing from a reader that does not ask for that key: who needs a component, and which
// tool files there are.
//
// serves: F11.j
func TestAWrongTypeHidesNoOtherKey(t *testing.T) {
	const wrong = "  %s: {version: [1]}\n"
	p := editableWorld(t, echoList)
	p.write("/h/echo/se.yaml", "components:\n"+fmt.Sprintf(wrong, "tool")+"runme:\n  run: $here/.build/echo\n")
	p.done("install", "--editable", "/h/echo")
	if c, _ := builtOf(p.record(), "echo"); !slices.Equal(c.Dependencies, []string{"tool"}) {
		t.Errorf("the record: echo needs %v; want tool", c.Dependencies)
	}
	p = editableWorld(t, fmt.Sprintf(wrong, "lamp"))
	for _, args := range [][]string{{"upgrade"}, {"list"}} {
		if a := p.done(args...); !warned(a, "lamp is missing, and this project needs it") {
			t.Errorf("%v: %+v", args, a.Warnings)
		}
	}
	p = editableWorld(t, fmt.Sprintf(wrong, "echo"))
	p.done("install", "--editable", "/h/echo")
	if a := p.done("remove", "echo"); !warned(a, "echo is missing now, and this project needs it") {
		t.Errorf("the removal: %+v", a)
	}
	p = editableWorld(t, "  lamp: {dev: [1], sha256: ab, source: tools/lamp, version: \"1\"}\n")
	if a := p.done("list"); !strings.Contains(a.Result, "lamp 1, a tool file of this project (tools/lamp)") {
		t.Errorf("the list: %+v", a)
	}
}
