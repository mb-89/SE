package install

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
)

// machine is a Linux machine with apt, the harness claude and the default release source.
func machine(t *testing.T) (sio.IO, *osdoor.Fake) {
	t.Helper()
	fs := files.NewFake(files.Rules{Owners: files.Default(), Install: "/h/.se", Home: "/h", Repo: "/w"})
	p := programs.NewFake()
	p.TeachProgram("claude", func([]string, string) sio.Result { return sio.Result{} })
	o := osdoor.NewFake("linux")
	o.Teach("apt", sio.Result{})
	c := clock.NewFake(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	o.Clock = c
	return sio.IO{Files: fs, Programs: p, OS: o, Clock: c, Releases: releases.NewFake(nil, nil), Home: "/h", Install: "/h/.se"}, o
}

func run(x sio.IO, stdin string, args ...string) (cli.Answer, string) {
	var out, progress bytes.Buffer
	a := Setup(x, args, cli.Term{In: strings.NewReader(stdin), Out: &out}, &progress)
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
		{[]string{"install", "nothing"}, "unknown component: nothing", "one of: git, vale, lefthook"},
		{[]string{"install", "--version", "6.0.0"}, "6.0.0 is not a release of SE", "one of: 7.2.0"},
		{[]string{"remove", "nothing"}, "unknown component: nothing", "one of: git, vale, lefthook, or --all"},
		{[]string{"remove"}, "RUNME setup remove takes one component or --all", "RUNME setup remove --all"},
		{[]string{"frobnicate"}, "unknown setup command: frobnicate", "RUNME setup install, upgrade, list, repair or remove"},
	} {
		if a, _ := run(x, "", c.args...); a.Kind != cli.Refusal || a.Note.Cause != c.cause || a.Note.Remedy != c.remedy {
			t.Errorf("%v: %+v", c.args, a)
		}
	}
	if a, _ := run(x, "", "remove", "vale"); a.Kind != cli.Done {
		t.Fatal(a)
	}
	if a, _ := run(x, "", "remove", "vale"); a.Kind != cli.Refusal || a.Note.Cause != "vale is not installed" {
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
	_ = x.Files.Write("/h/.claude/settings.json", []byte("{}"), files.Installer)
	if v := Verify(x); len(v) != 1 || v[0] != "the shell door is not registered in claude" {
		t.Fatalf("verify: %q", v)
	}
	if a, _ := run(x, "", "repair"); a.Result != "repaired: the registration in claude" || len(Verify(x)) > 0 {
		t.Errorf("repair: %+v %q", a, Verify(x))
	}
}

// A package that was on the machine before SE stays on it at a removal of the component (F17).
func TestRemoveKeepsWhatWasThere(t *testing.T) {
	x, o := machine(t)
	o.Installed["vale"] = "3.10"
	run(x, "", "install")
	if a, _ := run(x, "", "remove", "vale"); a.Kind != cli.Done || o.Installed["vale"] != "3.10" {
		t.Fatalf("%+v %v", a, o.Installed)
	}
	if o.Installed["lefthook"] == "" {
		t.Fatal("lefthook is not installed")
	}
}

// Components have no order: any order of installs gives the same lockfile (C21 use 12).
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
	if a, b := lockOf("vale", "lefthook"), lockOf("lefthook", "vale"); a != b {
		t.Fatalf("%s\n!=\n%s", a, b)
	}
}

// The list names the release, the lockfile, the harnesses and the systems the release was tested on (C01 use 1).
func TestListFirstLine(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	a, _ := run(x, "", "list")
	first, _, _ := strings.Cut(a.Result, "\n")
	if !strings.HasPrefix(first, "se 7.2.0 (apm.lock ") || !strings.HasSuffix(first, ".; claude); tested on: linux") {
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

// Windows: winget is the source and the hand removal (C21 error 4).
func TestWindowsRemoveByHand(t *testing.T) {
	x, _ := machine(t)
	w := osdoor.NewFake("windows")
	w.Teach("winget", sio.Result{})
	w.Fail = []string{"remove vale"}
	x.OS = w
	run(x, "", "install")
	a, _ := run(x, "", "remove", "vale")
	if a.Kind != cli.Critical || a.Note.Remedy != "winget uninstall vale" {
		t.Fatalf("%+v", a)
	}
}

// The se component holds the se program of the release: bin/se, in the lockfile, repaired and removed as the
// other files of the component (CR-13 #812).
func TestProgram(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	want, _ := x.Releases.Program()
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

// The se program and the hook scripts are executable on disk, also after a repair (the harness runs them).
func TestExecutable(t *testing.T) {
	x, _ := machine(t)
	home := t.TempDir()
	x.Home, x.Install = home, home+"/.se"
	x.Files = files.Real{Root: t.TempDir(), Rules: files.Rules{Owners: files.Default(), Install: x.Install, Home: home}}
	check := func(when string) { // the fake se is a shell script: each file runs when it is executable
		for _, p := range []string{"bin/se", "hooks/pre.sh"} {
			if r, err := (osdoor.Real{}).Start(x.Install+"/"+p, nil, nil, ""); err != nil || r.Exit != 0 {
				t.Errorf("%s: %s does not run (%v %+v)", when, p, err, r)
			}
		}
	}
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	check("install")
	_ = x.Files.Write(x.Install+"/bin/se", []byte("broken"), files.Installer)
	run(x, "", "repair")
	check("repair")
}

// CR-13 #814: Claude Code gets the hooks and no MCP entry; an entry of an older SE goes.
func TestClaudeHasNoMCPEntry(t *testing.T) {
	x, _ := machine(t)
	_ = x.Files.Write("/h/.claude.json", []byte(`{"mcpServers": {"se": {"command": "old"}, "mine": {"command": "x"}}}`), files.Installer)
	run(x, "", "install")
	b, _ := x.Files.Read("/h/.claude.json")
	if strings.Contains(string(b), `"se"`) || !strings.Contains(string(b), `"mine"`) {
		t.Fatalf("~/.claude.json: %s", b)
	}
}

// E5 (CR-13 #826): the installer writes every agent file of SE, the prose reviewer included, and removes them all.
func TestAgentFiles(t *testing.T) {
	x, _ := machine(t)
	run(x, "", "install")
	for _, f := range []string{"se.md", "se-prose-review.md"} {
		if b, err := x.Files.Read("/h/.claude/agents/" + f); err != nil || !strings.Contains(string(b), "name: "+strings.TrimSuffix(f, ".md")+"\n") {
			t.Errorf("%s after install: %v %q", f, err, b)
		}
	}
	run(x, "y\n", "remove", "--all")
	if _, err := x.Files.Read("/h/.claude/agents/se-prose-review.md"); err == nil {
		t.Error("se-prose-review.md after remove --all")
	}
}
