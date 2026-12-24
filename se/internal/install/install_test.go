package install

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"se/internal/agent/plugin"
	"se/internal/cli"
	"se/internal/editable"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	settings "se/internal/settings/component"
)

// machine is a Linux machine with apt, the harness claude and the default release source.
func machine(t *testing.T) (sio.IO, *osdoor.Fake) {
	t.Helper()
	fs := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Install: "/h/.se", Home: "/h", Repo: "/w", Clone: "/c"})
	p := programs.NewFake()
	p.TeachProgram("claude", func([]string, string) sio.Result { return sio.Result{} })
	o := osdoor.NewFake("linux")
	o.Teach("apt", sio.Result{})
	c := clock.NewFake(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	o.Clock = c
	g := vcs.NewFake(fs)
	return sio.IO{Files: fs, VCS: g, Identity: g, Programs: p, OS: o, Clock: c, Releases: releases.NewFake(nil, nil),
		Home: "/h", Install: "/h/.se"}, o
}

// ownTags are the tags of the settings themselves, as app.Editable gives them to the program.
func ownTags() Tags {
	return Tags{Read: editable.Tags, Set: settings.SetEditable, Drop: settings.DropEditable, Run: settings.RunOf, On: settings.On,
		Folders: func(x sio.IO, root string) (out []Folder, _ []*msg.Refusal) {
			plan := settings.Editable(x, root)
			for _, it := range plan.Items {
				out = append(out, Folder{it.Name, it.Path})
			}
			return out, plan.Refused
		}}
}

func run(x sio.IO, stdin string, args ...string) (cli.Answer, string) {
	var out, progress bytes.Buffer
	a := Setup(x, args, cli.Term{In: strings.NewReader(stdin), Out: &out}, &progress, ownTags())
	return a, out.String() + progress.String()
}

func TestRefusals(t *testing.T) {
	x, _ := machine(t)
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	for _, c := range []struct {
		args          []string
		cause, remedy string
	}{
		{[]string{"install", "nothing"}, "unknown component: nothing", "one of: git, obs; RUNME setup list says what else there is"},
		{[]string{"install", "--version", "6.0.0"}, "this folder holds SE " + releases.This() + ", not 6.0.0", "take that version in the clone of SE: git switch --detach v6.0.0, then RUNME setup install in a terminal; git switch - goes back"},
		{[]string{"remove", "nothing"}, "unknown component: nothing", "one of: git, obs; RUNME setup list names what is here"},
		{[]string{"remove", "git", "se"}, "RUNME setup remove takes one component at most", "RUNME setup remove"},
		{[]string{"frobnicate"}, "unknown setup command: frobnicate", "RUNME setup install, upgrade, list, repair or remove"},
	} {
		if a, _ := run(x, "", c.args...); a.Kind != cli.Refusal || a.Note.Cause != c.cause || a.Note.Remedy != c.remedy {
			t.Errorf("%v: %+v", c.args, a)
		}
	}
	if a, _ := run(x, "", "remove", "git"); a.Kind != cli.Done {
		t.Fatal(a)
	}
	if a, _ := run(x, "", "remove", "git"); a.Kind != cli.Refusal || a.Note.Cause != "git is not installed" {
		t.Errorf("remove twice: %+v", a)
	}
}

func TestRepair(t *testing.T) {
	x, _ := machine(t)
	if a, _ := run(x, "", "repair"); a.Kind != cli.Refusal || a.Note.Remedy != "RUNME setup install" {
		t.Errorf("repair with nothing installed: %+v", a)
	}
	run(x, "", "install")
	if a, _ := run(x, "", "repair"); a.Result != "nothing to repair" {
		t.Errorf("repair of a sound installation: %+v", a)
	}
	// A changed plugin file: TestRepairWritesThePluginAgain (plugin_test.go).
}

// The clone whose RUNME.cmd runs may lie anywhere, also outside the home folder: the setup reads its side tools there and
// writes nothing into it. A clone that it may not read stops the setup: an installation without its tools is not whole.
func TestSideToolsOfACloneOutsideTheHomeFolder(t *testing.T) {
	x, _ := machine(t)
	x.Env = map[string]string{"here": "/src/se"}
	tree := files.NewFake(files.Rules{Install: "/h/.se", Home: "/h", Temp: "/tmp", Clone: "/src/se"})
	x.Files = tree
	if err := tree.Seed("/src/se/tools/listener/go.mod", []byte("module listener\n")); err != nil {
		t.Fatal(err)
	}
	run(x, "", "install")
	if _, err := x.Files.Read("/h/.se/tools/listener/go.mod"); err != nil {
		t.Errorf("the installed tool: %v", err)
	}
	if err := x.Files.Write("/src/se/tools/listener/go.mod", nil, files.Installer); err == nil {
		t.Error("the setup may write into the clone")
	}
	x, _ = machine(t)
	x.Env = map[string]string{"here": "/src/se"}
	x.Files = files.NewFake(files.Rules{Install: "/h/.se", Home: "/h", Temp: "/tmp"})
	if a, _ := run(x, "", "install"); a.Kind == cli.Done || !strings.Contains(a.Note.Cause, "/src/se/tools") {
		t.Errorf("a clone that cannot be read: %+v", a)
	}
}

// TL1.1 L3: the installation holds the source of the side tools, so that se tool works from any folder. A file that a tool
// has no more goes at the next install, a repair brings a lost one back, and a removal leaves none.
func TestSideToolsAreInstalled(t *testing.T) {
	x, _ := machine(t)
	x.Env = map[string]string{"here": "/h/src/se"}
	tree := x.Files.(*files.Fake)
	for p, text := range map[string]string{"listener/go.mod": "module listener\n", "listener/main.go": "package main\n", "listener/sub/a.go": "package sub\n", "script.sh": "no tool\n"} {
		if err := tree.Seed("/h/src/se/tools/"+p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	there := func(p string) bool { _, err := x.Files.Read("/h/.se/tools/" + p); return err == nil }
	run(x, "", "install")
	if !there("listener/go.mod") || !there("listener/sub/a.go") || there("script.sh") {
		t.Fatalf("the installed tools: %v", tree.Snapshot())
	}
	if err := errors.Join(tree.Remove("/h/.se/tools/listener/main.go", files.Installer)); err != nil {
		t.Fatal(err)
	}
	if a, _ := run(x, "", "repair"); !strings.Contains(a.Result, "tools/listener/main.go") || !there("listener/main.go") {
		t.Errorf("the repair: %+v", a)
	}
	tree.Delete("/h/src/se/tools/listener/sub/a.go")
	if err := tree.Seed("/h/src/se/tools/listener/main.go", []byte("package main // new\n")); err != nil {
		t.Fatal(err)
	}
	run(x, "", "install")
	if b, _ := x.Files.Read("/h/.se/tools/listener/main.go"); string(b) != "package main // new\n" || there("listener/sub/a.go") {
		t.Errorf("after the next install: %q; the old file is there: %v", b, there("listener/sub/a.go"))
	}
	run(x, "", "remove", "--yes")
	if there("listener/go.mod") || there("listener/main.go") {
		t.Error("a removal leaves the tools")
	}
}

// A package that was on the machine before SE stays on it at a removal of the component (F17).
func TestRemoveKeepsWhatWasThere(t *testing.T) {
	x, o := machine(t)
	o.Installed["git"] = "2.43"
	run(x, "", "install")
	if a, _ := run(x, "", "remove", "git"); a.Kind != cli.Done || o.Installed["git"] != "2.43" {
		t.Fatalf("%+v %v", a, o.Installed)
	}
}

// Components have no order: any order of installs gives the same lockfile (C21 use 12). Git is the one package
// component (CR-13 #828, #829): removed and installed again, it gives the lockfile of the first install.
func TestNoOrder(t *testing.T) {
	lockOf := func(order ...string) string {
		x, _ := machine(t)
		run(x, "", "install")
		for _, p := range order {
			run(x, "", "remove", p)
		}
		for _, p := range order {
			run(x, "", "install", p)
		}
		b, _ := x.Files.Read("/h/.se/apm.lock")
		return string(b)
	}
	if a, b := lockOf(), lockOf("git"); a != b {
		t.Fatalf("%s\n!=\n%s", a, b)
	}
}

// The list names the release, the lockfile, the harnesses and the systems the release was tested on (C01 use 1).
func TestListFirstLine(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	a, _ := run(x, "", "list")
	first, _, _ := strings.Cut(a.Result, "\n")
	if !strings.HasPrefix(first, "se "+releases.This()+" (apm.lock ") || !strings.HasSuffix(first, ".; claude); tested on: linux") {
		t.Fatalf("%q", first)
	}
}

// A progress line comes once a minute of a long operation (Q15), on the progress stream.
func TestProgress(t *testing.T) {
	x, o := machine(t)
	o.Takes["install git"] = 61
	a, out := run(x, "", "install")
	if a.Kind != cli.Done || !strings.Contains(out, "se: progress: install git, 60 s\n") || strings.Contains(out, "120 s") {
		t.Fatalf("%+v %q", a, out)
	}
}

// Windows: winget is the source and the hand removal (C21 error 3).
func TestWindowsRemoveByHand(t *testing.T) {
	x, _ := machine(t)
	w := osdoor.NewFake("windows")
	w.Teach("winget", sio.Result{})
	w.Fail = []string{"remove git"}
	x.OS = w
	run(x, "", "install")
	a, _ := run(x, "", "remove", "git")
	if a.Kind != cli.Critical || a.Note.Remedy != "winget uninstall --id Git.Git" { // winget's id of Git
		t.Fatalf("%+v", a)
	}
}

// The se component holds the se program of the release: bin/se, in the lockfile, repaired and removed as the
// other files of the component (CR-13 #812).
func TestProgram(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	want, _ := x.Releases.Program("se")
	if b, err := x.Files.Read("/h/.se/bin/se"); err != nil || !bytes.Equal(b, want) {
		t.Fatalf("bin/se %q %v", b, err)
	}
	if l, _ := readLock(x); l.Files["bin/se"] != sum(want) {
		t.Fatalf("lock %v", l.Files)
	}
	_ = x.Files.Write("/h/.se/bin/se", []byte("broken"), files.Installer)
	if a, _ := run(x, "", "repair"); a.Result != "repaired: bin/se" {
		t.Fatalf("repair: %+v", a)
	}
	if b, _ := x.Files.Read("/h/.se/bin/se"); !bytes.Equal(b, want) {
		t.Fatalf("after repair %q", b)
	}
	run(x, "", "remove", "--all")
	if _, err := x.Files.Read("/h/.se/bin/se"); err == nil {
		t.Fatal("bin/se after remove --all")
	}
}

// CI1.2: on Windows the installed programs are se.exe and se-hook.exe: in the installation, in the lock, in the
// plugin's MCP command and in its hook commands.
func TestWindowsProgramNames(t *testing.T) {
	x, _ := machine(t)
	x.Programs.(*programs.Fake).GOOS = "windows"
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	l, _ := readLock(x)
	for _, p := range []string{"bin/se.exe", "bin/se-hook.exe"} {
		if _, err := x.Files.Read("/h/.se/" + p); err != nil || l.Files[p] == "" {
			t.Errorf("%s: %v; in the lock %q", p, err, l.Files[p])
		}
	}
	if _, ok := l.Files["bin/se"]; ok {
		t.Errorf("the lock names bin/se: %v", l.Files)
	}
	b, _ := x.Files.Read(claudePlugin + ".claude-plugin/plugin.json")
	h, _ := x.Files.Read(claudePlugin + "hooks/hooks.json")
	if !strings.Contains(string(b), `"/h/.se/bin/se.exe"`) || !strings.Contains(string(h), "/h/.se/bin/se-hook.exe --harness") {
		t.Errorf("the plugin names the programs without .exe:\n%s\n%s", b, h)
	}
}

// The programs are executable on disk, also after a repair (the harness runs them). Windows
// has no mode bits: a program runs by its suffix, so there each file is there under its name (CI1.2).
func TestExecutable(t *testing.T) {
	x, _ := machine(t)
	windows := (programs.Real{}).File("se") != "se" // this machine's suffix, from the programs door
	if windows {
		x.Programs.(*programs.Fake).GOOS = "windows"
	}
	home := t.TempDir()
	x.Home, x.Install = home, home+"/.se"
	x.Files = files.Real{Root: t.TempDir(), Rules: files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Install: x.Install, Home: home}}
	check := func(when string) { // the fake se is a shell script: each file runs when it is executable
		for _, p := range []string{Program(x, "se"), Program(x, "se-hook")} {
			if windows {
				if _, err := os.Stat(x.Install + "/" + p); err != nil {
					t.Errorf("%s: %s is not there (%v)", when, p, err)
				}
				continue
			}
			if r, err := (osdoor.Real{}).Start(x.Install+"/"+p, nil, nil, ""); err != nil || r.Exit != 0 {
				t.Errorf("%s: %s does not run (%v %+v)", when, p, err, r)
			}
		}
	}
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	check("install")
	_ = x.Files.Write(x.Install+"/"+Program(x, "se"), []byte("broken"), files.Installer)
	run(x, "", "repair")
	check("repair")
}

// E5 (CR-13 #826): the installer writes every agent file of SE, the prose reviewer included, and removes them all:
// for Claude Code in SE's plugin (AB1.1), for Copilot in its agents folder.
func TestAgentFiles(t *testing.T) {
	x, _ := machine(t)
	x.Programs.(*programs.Fake).TeachProgram("copilot", func([]string, string) sio.Result { return sio.Result{} })
	run(x, "", "install")
	for _, dir := range []string{"/h/.claude/skills/se/agents/", "/h/.copilot/agents/"} {
		for _, f := range []string{"se.md", "se-prose-review.md", "se-retro.md"} {
			if b, err := x.Files.Read(dir + f); err != nil || !strings.Contains(string(b), "name: "+strings.TrimSuffix(f, ".md")+"\n") {
				t.Errorf("%s%s after install: %v %q", dir, f, err, b)
			}
		}
	}
	run(x, "y\n", "remove", "--all")
	for _, p := range []string{"/h/.claude/skills/se/agents/se-prose-review.md", "/h/.copilot/agents/se-prose-review.md", "/h/.claude/skills/se/agents/se-retro.md", "/h/.copilot/agents/se-retro.md"} {
		if _, err := x.Files.Read(p); err == nil {
			t.Errorf("%s after remove --all", p)
		}
	}
}

// CR-13 #828: SE has no Git hook; lefthook's was never wired either. The install writes no hooks/pre-push and no
// file of a package component; the packages are Git only, and obs is no package.
func TestNoGitHook(t *testing.T) {
	x, o := machine(t)
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	if _, err := x.Files.Read("/h/.se/hooks/pre-push"); err == nil {
		t.Fatal("hooks/pre-push is installed")
	}
	for _, p := range owned(sio.IO{}, "se") {
		if strings.HasPrefix(p, "components/") || p == "hooks/pre-push" {
			t.Errorf("a file of the se component: %s", p)
		}
	}
	if l, _ := readLock(x); len(l.Components) != 2 || l.Components["git"].Version == "" || l.Components[obs].Version == "" {
		t.Fatalf("lock %+v", l)
	}
	if len(o.Installed) != 1 || o.Installed["git"] == "" {
		t.Fatalf("installed %v", o.Installed)
	}
}

// CR-13 #831 (C21): with no harness found, RUNME setup install installs SE all the same, exit 0, registers it in no
// agent and starts no session; the answer says so.
func TestNoHarness(t *testing.T) {
	x, _ := machine(t)
	x.Programs = programs.NewFake() // claude is not taught: no harness answers --version
	a, _ := run(x, "", "install")
	want := "SE " + releases.This() + " installed; no harness found: SE is not registered in an agent (install Claude Code or Copilot, " +
		"then run RUNME setup install again)"
	if a.Kind != cli.Done || !strings.HasSuffix(a.Result, want) || len(a.Warnings) != 0 {
		t.Fatalf("%+v", a)
	}
	if l, _ := readLock(x); l.SE != releases.This() || len(l.Harnesses) != 0 {
		t.Fatalf("lock %+v", l)
	}
	if _, err := x.Files.Read("/h/.claude/skills/se/.claude-plugin/plugin.json"); err == nil {
		t.Fatal("registered in claude")
	}
	if a, _ := run(x, "", "list"); !strings.Contains(a.Result, "..; no harness); tested on: linux") {
		t.Fatalf("list: %+v", a)
	}
}

// C21 use 12 (Q17): `RUNME setup install <component>` takes a package that is on the machine at the version SE
// requires as it is, as the install line does: no package manager call (a real apt cannot pin "git=2.43").
func TestInstallOneTakesWhatIsThere(t *testing.T) {
	x, o := machine(t)
	o.Installed["git"] = "2.43"
	run(x, "", "install")
	run(x, "", "remove", "git")
	o.Fail = []string{"install git"}
	if a, _ := run(x, "", "install", "git"); a.Kind != cli.Done || a.Result != "" {
		t.Fatalf("install git: %+v", a)
	}
	if l, _ := readLock(x); l.Components["git"] != (component{Version: "2.43", Source: "apt", Before: true}) {
		t.Fatalf("lock %+v", l.Components)
	}
	o.Installed["git"] = "2.40" // older than SE requires: installed
	run(x, "", "remove", "git")
	o.Fail = nil
	if a, _ := run(x, "", "install", "git"); a.Kind != cli.Done || a.Result != "installed git 2.43 (apt)" {
		t.Fatalf("install an older git: %+v", a)
	}
}

// Story 3.1: the list says which components there are beside the installed ones, and how each is added.
func TestTheListNamesWhatCanBeAdded(t *testing.T) {
	x, _ := machine(t)
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	if a, _ := run(x, "", "list"); !strings.Contains(a.Result, "to add to a project: a tool file (se help tool file), or a folder of your own (se help add component)") || strings.Contains(a.Result, "to add: git") {
		t.Errorf("the list: %q", a.Result)
	}
	run(x, "", "remove", "git")
	if a, _ := run(x, "", "list"); !strings.Contains(a.Result, "to add: git (RUNME setup install git)") {
		t.Errorf("without git: %q", a.Result)
	}

	if a, _ := run(x, "", "install", "foo"); !strings.Contains(a.Note.Remedy, "RUNME setup list") {
		t.Errorf("an unknown one: %+v", a)
	}
}

// C21 use 1, C38 use 6 (CR-13 #845): the install report comes first, then the session gets the terminal; the exit
// code of RUNME setup install is the session's.
func TestSessionGetsTheTerminal(t *testing.T) {
	x, _ := machine(t)
	p := x.Programs.(*programs.Fake)
	p.TeachProgram("claude", func(args []string, stdin string) sio.Result {
		if len(args) == 1 && args[0] == "--version" {
			return sio.Result{}
		}
		return sio.Result{Exit: 4, Stdout: "session: " + stdin + "\n"}
	})
	var out, progress strings.Builder
	a := Setup(x, []string{"install"}, cli.Term{In: strings.NewReader(""), Out: &out}, &progress, ownTags())
	var stdout, stderr strings.Builder
	code := a.Write("RUNME setup install", &stdout, &stderr)
	all := out.String() + stdout.String()
	if code != 4 || !strings.HasSuffix(all, "installed for claude\nsession: <terminal>\n") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, all, stderr.String())
	}
	if len(p.Interactives) != 1 || p.Interactives[0] != "claude --agent se:se" {
		t.Fatalf("interactive runs: %q", p.Interactives)
	}
}

// CR-13 #846 (F1, C21): on a host whose Git has no identity, RUNME setup install asks for name and email once and
// saves them in Git's global settings; then the session starts.
func TestIdentityAsked(t *testing.T) {
	x, _ := machine(t)
	g := x.VCS.(*vcs.Fake)
	g.NoIdentity()
	a, out := run(x, "Ada Lovelace\nada@example.com\n", "install")
	if a.Kind != cli.Done || !strings.Contains(out, "Git has no identity yet: SE commits with it. Your name: Your email: ") ||
		!strings.Contains(out, "Git identity saved: Ada Lovelace <ada@example.com> (git config --global)") {
		t.Fatalf("%+v\n%s", a, out)
	}
	if g.Global["user.name"] != "Ada Lovelace" || g.Global["user.email"] != "ada@example.com" {
		t.Fatalf("global settings: %v", g.Global)
	}
	if p := x.Programs.(*programs.Fake); len(p.Interactives) != 1 {
		t.Fatalf("no session: %q", p.Interactives)
	}
	if _, out := run(x, "", "install"); strings.Contains(out, "identity") { // once: the second install asks nothing
		t.Fatalf("asked again: %s", out)
	}
}

// With an identity, nothing is asked and nothing is written.
func TestIdentityKnown(t *testing.T) {
	x, _ := machine(t)
	g := x.VCS.(*vcs.Fake)
	if _, out := run(x, "", "install"); strings.Contains(out, "identity") || len(g.Global) != 0 {
		t.Fatalf("%s %v", out, g.Global)
	}
}

// No answer (an empty line, or no terminal): nothing is saved; a warning names the remedy, and SE installs all the
// same.
func TestIdentityNotGiven(t *testing.T) {
	x, _ := machine(t)
	g := x.VCS.(*vcs.Fake)
	g.NoIdentity()
	a, _ := run(x, "\n", "install")
	want := cli.Note{Cause: "Git has no identity: SE cannot commit",
		Remedy: `git config --global user.name "<your name>"; git config --global user.email "<your email>"` +
			"; or RUNME setup install --git-name <name> --git-email <email>"}
	if a.Kind != cli.Done || len(a.Warnings) != 1 || a.Warnings[0] != want || len(g.Global) != 0 {
		t.Fatalf("%+v %v", a, g.Global)
	}
}

// UN1 T6 (DEC-U83): undo is plain Git. The agent file names the commands that take back a local step, and the one
// for a pushed commit.
func TestAgentFileNamesUndo(t *testing.T) {
	b, err := os.ReadFile("../agent/agents/se.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"git reflog -5", "git switch -", "git reset --keep HEAD@{1}", "git revert"} {
		if !strings.Contains(string(b), "`"+c) {
			t.Errorf("the agent file does not name %s", c)
		}
	}
}

// MS1.4 R1: another build of the installed release replaces SE's programs at the next install, so a branch of the
// same version runs its own se and se-hook. The same build again writes nothing new.
func TestNewBuildSameVersionReplacesPrograms(t *testing.T) {
	x, _ := machine(t)
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	old, _ := x.Files.Read("/h/.se/bin/se")
	x.Releases.(*releases.Fake).Build = " 2"
	a, out := run(x, "", "install")
	if a.Kind != cli.Done {
		t.Fatalf("install of the new build: %+v", a)
	}
	for _, p := range []string{"bin/se", "bin/se-hook"} {
		now, _ := x.Files.Read("/h/.se/" + p)
		want, _ := x.Releases.Program(strings.TrimPrefix(p, "bin/"))
		if string(now) != string(want) {
			t.Errorf("%s after another build of %s: %q; want the new build %q", p, releases.This(), now, want)
		}
	}
	if string(old) == string(want(x)) {
		t.Fatal("the test's two builds are the same")
	}
	if !strings.Contains(a.Result+out, "replaced") {
		t.Errorf("answer %q, output %q; want a line that says SE's files were replaced", a.Result, out)
	}
	if a, out := run(x, "", "install"); a.Kind != cli.Done || strings.Contains(a.Result+out, "replaced") {
		t.Errorf("the same build again: %+v, output %q; want done, nothing replaced", a, out)
	}
}

// want gives the se program of x's release source.
func want(x sio.IO) []byte {
	b, _ := x.Releases.Program("se")
	return b
}

// The module of the tool files puts the skill of a tool into the plugin, on the doors that its manifest names. A door that SE holds
// shut is no missing plugin.
func TestTheSkillOfAToolFileReachesThePlugin(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	if err := ToolSkill(gate.For("toolfile", x), "greeter"); err != nil {
		t.Fatal(err)
	}
	p, want := plugin.ToolSkill("greeter")
	if b, err := x.Files.Read(pluginDir(x) + p); err != nil || !bytes.Equal(b, want) {
		t.Errorf("the skill: %q, %v", b, err)
	}
	if err := ToolSkill(gate.For("log", x), "other"); err == nil {
		t.Error("a refused plugin looks like none")
	}
}

// busy is a disk where a program runs from the file path, as Windows then refuses its removal.
type busy struct {
	sio.Files
	path string
}

func (b busy) Remove(p, by string) error {
	if p == b.path {
		return errors.New("a program uses it")
	}
	return b.Files.Remove(p, by)
}

// The hub goes first: while its program cannot be removed, the other programs stay, and SE works on.
//
// serves: F17
func TestAHubThatStaysKeepsTheOtherPrograms(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	x.Files = busy{x.Files, "/h/.se/bin/se-hub"}
	if a, _ := run(x, "", "remove", "--yes"); a.Kind != cli.Critical || !strings.Contains(a.Note.Cause, "a program uses it") {
		t.Errorf("%+v", a)
	}
	for _, n := range programNames() {
		if _, err := x.Files.Read("/h/.se/bin/" + n); err != nil {
			t.Errorf("%s: %v; want it there", n, err)
		}
	}
}

// A lockfile that names no files, with the word null, stops no command of the setup.
//
// serves: F17
func TestALockfileWithNoFiles(t *testing.T) {
	for _, verb := range []string{"remove --yes", "install", "repair"} {
		x, _ := machine(t)
		run(x, "", "install")
		if err := x.Files.Write("/h/.se/"+lockName, []byte(`{"format": "apm-lock/1", "se": "0.0.1", "components": {}, "files": null}`), "install"); err != nil {
			t.Fatal(err)
		}
		if a, _ := run(x, "", strings.Fields(verb)...); a.Kind != cli.Done {
			t.Errorf("%s: %+v", verb, a)
		}
	}
}

// A clone whose side tool has a name that is neither a file nor a folder is refused: an installation with a part of a tool would not build.
//
// serves: F62
func TestASideToolThatDoesNotReadStopsTheInstall(t *testing.T) {
	x, _ := machine(t)
	x.Env = map[string]string{"here": "/c"}
	fs := x.Files.(*files.Fake)
	for p, b := range map[string]string{"/c/tools/demo/go.mod": "module demo\n", "/c/tools/demo/main.go": "package main\n"} {
		if err := fs.Seed(p, []byte(b)); err != nil {
			t.Fatal(err)
		}
	}
	x.Files = linkedClone{x.Files}
	if a, _ := run(x, "", "install"); a.Kind != cli.Critical || !strings.Contains(a.Note.Cause, "cannot write the installation") {
		t.Errorf("%+v; want a refusal", a)
	}
}

// linkedClone is a clone with a link to nothing beside main.go.
type linkedClone struct{ sio.Files }

func (l linkedClone) List(dir string) ([]string, error) {
	names, err := l.Files.List(dir)
	if strings.TrimSuffix(dir, "/") == "/c/tools/demo" {
		names = append(names, ".#main.go")
	}
	return names, err
}
