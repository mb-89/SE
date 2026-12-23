package install

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
)

// cloned is a machine where RUNME in the clone /c installs SE. sh gives r for each call of RUNME, and keeps its words.
func cloned(t *testing.T, r *sio.Result) (sio.IO, *[]string) {
	t.Helper()
	x, _ := machine(t)
	x.Env = map[string]string{"here": "/c"}
	ran := &[]string{}
	x.Programs.(*programs.Fake).TeachProgram("sh", func(args []string, _ string) sio.Result {
		*ran = append(*ran, strings.Join(args, " "))
		return *r
	})
	g := x.VCS.(*vcs.Fake)
	err := g.Init("main")
	if _, e := g.CommitAll("c", true); errors.Join(err, e) != nil {
		t.Fatal(err, e)
	}
	clone := x
	x.At = func(string) sio.IO { return clone }
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	x.Env = nil // the hub and se do not run under RUNME
	return x, ran
}

// F1.e: SE asks the RUNME that installed it what is new. What it says is the star of the band and stands in setup list;
// no word or no answer is none. The next install clears it.
func TestSEAsksRUNMEWhatIsNew(t *testing.T) {
	const news = "RUNME: this tool has a newer version (a here, b there); to take it: RUNME.cmd update"
	r := &sio.Result{Stdout: news + "\n"}
	x, ran := cloned(t, r)
	look := func(when string, want ...string) {
		t.Helper()
		if err := Look(x); err != nil || !slices.Equal(Updates(x), want) {
			t.Errorf("%s: %q, %v; want %q", when, Updates(x), err, want)
		}
	}
	look("a new version", news)
	// The commit is that of the installed SE: somebody may have pulled the clone by hand since then.
	head, _ := x.VCS.Head("HEAD")
	if want := []string{"/c/RUNME.cmd update --dry-run " + head.ID}; head.ID == "" || !slices.Equal(*ran, want) {
		t.Errorf("SE ran sh %q; want %q", *ran, want)
	}
	if got, want := Date(x), head.Date.UTC().Format(time.DateOnly); got != want {
		t.Errorf("the day of SE: %q; want %q", got, want)
	}
	if a, _ := run(x, "", "list"); !strings.HasSuffix(a.Result, "\n"+news) {
		t.Errorf("the list: %q", a.Result)
	}
	*r = sio.Result{Stderr: "fatal: no network"}
	look("no network")
	*r = sio.Result{Exit: 2, Stdout: news}
	look("a RUNME that does not know the word")
	*r = sio.Result{Stdout: news}
	look("again", news)
	if a, _ := run(x, "", "upgrade"); a.Kind != cli.Done || len(Updates(x)) > 0 {
		t.Errorf("after an install: %+v, %q", a, Updates(x))
	}
	y, _ := machine(t)
	run(y, "", "install")
	if err := Look(y); err != nil || len(Updates(y)) > 0 {
		t.Errorf("no RUNME: %q, %v", Updates(y), err)
	}
}

// F1.e: se update is a call of RUNME's update. Its answer names what the harness read before it; a refusal of RUNME comes
// back with its cause and its remedy.
func TestUpdateCallsRUNME(t *testing.T) {
	r := &sio.Result{Stderr: "SE 7.4.0 installed for claude\nRUNME: this tool is at abc1234, 2026-12-23\n"}
	x, ran := cloned(t, r)
	var said strings.Builder
	a := Update(x, nil, &said)
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "RUNME: this tool is at abc1234") || !strings.Contains(a.Result, "/h/.claude/skills/se/agents/se.md") {
		t.Errorf("%+v", a)
	}
	if !slices.Equal(*ran, []string{"/c/RUNME.cmd update"}) || strings.Count(said.String(), "\n") != 1 {
		t.Errorf("SE ran sh %q and said %q; want the update, and one line that it builds", *ran, said.String())
	}
	*r = sio.Result{Exit: 2, Stderr: "error: x.go does not build\nRUNME: refused: the new version did not get ready; this clone is back at abc1234; remedy: try again later\n"}
	a = Update(x, nil, &said)
	if a.Kind == cli.Done || a.Note.ID != errid.InstallUpdateFailed || a.Note.Remedy != "try again later" ||
		!strings.Contains(said.String(), "x.go does not build") || !strings.Contains(a.Note.Cause, "back at abc1234") {
		t.Errorf("%+v, said %q", a.Note, said.String())
	}
	*r = sio.Result{Exit: 127, Stderr: "sh: 0: cannot open /c/RUNME.cmd: No such file\n"} // story 6, played: the clone is gone
	if a = Update(x, nil, &said); a.Note.Remedy != "run RUNME.cmd install in a clone of SE" {
		t.Errorf("no clone: %+v", a.Note)
	}
	y, _ := machine(t)
	run(y, "", "install")
	if a := Update(y, nil, &said); a.Kind != cli.Refusal || a.Note.ID != errid.InstallUpdateFolder {
		t.Errorf("no RUNME: %+v", a)
	}
}

// RUNME's update ends with setup upgrade, and nobody is there to say yes: a new release goes in without a question.
func TestAnUpgradeAsksNothingForSE(t *testing.T) {
	x, _ := machine(t)
	x.Releases = releases.NewFake([]string{"7.4.0"}, nil)
	run(x, "", "install")
	x.Releases = releases.NewFake([]string{"7.4.0", "7.5.0"}, nil)
	a, _ := run(x, "", "install")
	if l, _ := readLock(x); a.Kind != cli.Done || l.SE != "7.4.0" {
		t.Errorf("install with no yes: %+v, SE %s", a, l.SE)
	}
	a, out := run(x, "", "upgrade")
	if l, _ := readLock(x); a.Kind != cli.Done || l.SE != "7.5.0" || strings.Contains(out, "[y/N]") {
		t.Errorf("upgrade: %+v, SE %s, %q", a, l.SE, out)
	}
}
