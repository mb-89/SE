package checks

import (
	"fmt"
	"slices"
	"testing"

	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
)

// The person finds in the open findings that a settings file changed while a command of the agent ran. It stands through a check, and
// goes when the change is committed or taken back. The file of a chat gives an information, which stops no release.
func TestAChangedSettingsFileStaysToldUntilItIsCommitted(t *testing.T) {
	for _, how := range []string{"committed", "taken back"} {
		x := ruleWorld(t, nil)
		write := func(text string) {
			t.Helper()
			if err := x.Files.Write("se.yaml", []byte(text), "settings"); err != nil {
				t.Fatal(err)
			}
		}
		open := func() string {
			t.Helper()
			if a := Check(x, []string{"--all"}); a.Kind != 0 {
				t.Fatalf("%+v", a)
			}
			o, err := openAt(x, changedRule)
			if err != nil {
				t.Fatal(err)
			}
			var out []string
			for _, f := range o.Findings {
				out = append(out, f.Path+" "+f.Severity)
			}
			return fmt.Sprint(out)
		}
		write("rule.chk-011.level: \"info\"\n")
		if got := open(); got != "[]" {
			t.Errorf("a change that nobody told: %s", got)
		}
		if err := x.Files.Write(".se/sessions/c1.yaml", []byte("{}\n"), "settings"); err != nil {
			t.Fatal(err)
		}
		SettingsChanged(x, []string{"se.yaml", ".se/sessions/c1.yaml"})
		for range 2 {
			if got, want := open(), "[.se/sessions/c1.yaml info se.yaml warning]"; got != want {
				t.Errorf("after the call: %s, want %s", got, want)
			}
		}
		if how == "taken back" {
			write("{}\n")
		} else if _, err := x.VCS.Commit("settings", nil, []string{"se.yaml"}); err != nil {
			t.Fatal(err)
		}
		if got := open(); got != "[.se/sessions/c1.yaml info]" {
			t.Errorf("%s: %s", how, got)
		}
	}
}

// The finding of a changed settings file goes where Git's file has other ends of lines than its commit (core.autocrlf), stands while a
// running se push has the change aside, and stops no release where no commit has the file yet.
func TestAChangedSettingsFileIsJudgedByItsText(t *testing.T) {
	x := ruleWorld(t, nil)
	tree := x.Files.(*files.Fake)
	g := vcs.NewFake(tree)
	g.Init("main")
	x.VCS = g
	open := func() (out []string) {
		t.Helper()
		o, err := openAt(x, changedRule)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range o.Findings {
			out = append(out, f.Path+" "+f.Severity)
		}
		return out
	}
	want := func(what string, fs ...string) {
		t.Helper()
		if got := open(); !slices.Equal(got, fs) {
			t.Errorf("%s: %q, want %q", what, got, fs)
		}
	}
	put := func(p, text string) {
		t.Helper()
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	SettingsChanged(x, []string{"se.yaml"})
	want("no commit has the file", "se.yaml info")
	put("se.yaml", "# a1\nproject:\n  name: p\n")
	if _, err := g.CommitAll("settings", true); err != nil {
		t.Fatal(err)
	}
	want("committed")

	put("se.yaml", "# a2\r\nproject:\r\n  name: p\r\n")
	SettingsChanged(x, []string{"se.yaml"})
	want("changed", "se.yaml warning")
	put(state.UnderWayPath, "branch: work\naside: [se.yaml]\n")
	put("se.yaml", "# a1\nproject:\n  name: p\n") // the push put the change aside
	want("while a push has it aside", "se.yaml warning")
	put(state.UnderWayPath, "branch: [\n")
	want("while nobody knows what is aside", "se.yaml warning")
	tree.Delete(state.UnderWayPath)
	put("se.yaml", "# a1\r\nproject:\r\n  name: p\r\n")
	want("taken back, with the ends of lines of Windows")
}
