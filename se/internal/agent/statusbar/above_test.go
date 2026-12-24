package statusbar

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
)

// A session with several repositories starts in the folder above them: its feed has the sum of the counts and the state
// of each project. A project that SE has not read yet does not make a count unknown.
func TestTheFeedOfAFolderAboveProjects(t *testing.T) {
	fs := fakefiles.NewFake(filerules.Rules{Install: "/h/.se", Home: "/h"})
	on := false
	above := func() *Above {
		return &Above{Files: fs, Path: "/h/.se/" + FoldersFile, Date: func() string { return "2026-12-23" }, Door: func() int { return 27190 }, On: func() bool { return on }}
	}
	read := func() map[string]Feed {
		t.Helper()
		b, err := fs.Read("/h/.se/" + FoldersFile)
		out := map[string]Feed{}
		if err != nil || json.Unmarshal(b, &out) != nil {
			t.Fatalf("%q, %v", b, err)
		}
		return out
	}
	if err := above().Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Read("/h/.se/" + FoldersFile); err == nil {
		t.Error("a build that is not installed wrote in the folder of the installation")
	}
	on = true
	a := above()
	if err := a.Start(); err != nil {
		t.Fatal(err)
	}
	if f := read()[""]; f.Version == "" || f.Date != "2026-12-23" || f.Door != 27190 || len(f.Counts)+len(f.Projects) > 0 {
		t.Errorf("a folder with no project: %+v", f)
	}
	_ = a.Watch("/w", []Below{{Top: "/w/SE", Name: "SE"}, {Top: "/w/flow", Name: "flow", Step: Flow}, {Top: "/w/rig", Name: "rig"}})
	_ = a.Take("/w/SE", Feed{Counts: map[string]int{"N": 2, "W": 1}, Step: "iteration 2", Part: true})
	if f := read()["/w"]; !maps.Equal(f.Counts, map[string]int{"N": 2, "W": 1}) || !f.Part || len(f.Projects) != 3 || f.Projects[1].Step != Flow {
		t.Errorf("one of two is read: %+v", f)
	}
	_ = a.Take("/w/rig", Feed{Counts: map[string]int{"N": 1}, Step: "step 3.2"})
	_ = a.Take("/other", Feed{Counts: map[string]int{"N": 9}})
	f := read()["/w"]
	if !maps.Equal(f.Counts, map[string]int{"N": 3, "W": 1}) || f.Projects[2].Step != "step 3.2" || f.Date != "2026-12-23" {
		t.Errorf("both are read: %+v", f)
	}
	b := above() // the next daemon
	if len(b.Names("/w", false)) != 1 || !b.Looks("/w", "", false) {
		t.Errorf("the next daemon: %q; want the folder of the one before, not known yet", b.Names("/w", false))
	}
	if len(b.Names("/x", true)) > 0 {
		t.Error("a folder that nobody watched")
	}
	_ = b.Watch("/w", nil)
	if got := slices.Collect(maps.Keys(read())); !slices.Equal(got, []string{""}) {
		t.Errorf("no project is left: %q", got)
	}
}

// The harness, git and the system write one folder in several ways. The feed stands under the name of the harness, for the
// bar asks by it, and the counts of a project come in under the name of the hub.
func TestAFolderHasSeveralNames(t *testing.T) {
	fs := fakefiles.NewFake(filerules.Rules{Install: "/h/.se", Home: "/h"})
	asked := 0
	a := &Above{Files: fs, Path: "/h/.se/" + FoldersFile, Date: func() string { return "" }, Door: func() int { return 1 },
		On: func() bool { return true }, Same: func(x, y string) bool { asked++; return strings.EqualFold(x, y) }}
	if err := a.Watch("/W/Up", []Below{{Top: filepath.FromSlash("/w/up/a"), Name: "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := a.Take(filepath.FromSlash("/w/up/a"), Feed{Counts: map[string]int{"Q": 2}}); err != nil {
		t.Fatal(err)
	}
	b, _ := fs.Read("/h/.se/" + FoldersFile)
	if !strings.Contains(string(b), `"Q":2`) {
		t.Errorf("the counts of the project are missing: %s", b)
	}
	if got := a.Names("/w/up", true); !slices.Equal(got, []string{"/W/Up"}) {
		t.Errorf("the names of the folder: %q", got)
	}
	asked = 0
	if got := a.Names("/w/up", false); len(got) > 0 || asked > 0 {
		t.Errorf("a tool call: %q, and the disk was asked %d times", got, asked)
	}
}

// F1.b: a tool call that ended looks for a new project while the folder has none, and when it came from a project that is
// not in the feed. Every other tool call in a folder that this daemon knows costs no look at the disk.
func TestAToolCallLooksForANewProject(t *testing.T) {
	fs := fakefiles.NewFake(filerules.Rules{Install: "/h/.se", Home: "/h"})
	a := &Above{Files: fs, Path: "/h/.se/" + FoldersFile, Date: func() string { return "" }, Door: func() int { return 1 },
		On: func() bool { return true }}
	looks := func(state, folder, own string, ended, want bool) {
		t.Helper()
		if got := a.Looks(folder, own, ended); got != want {
			t.Errorf("%s, a call from %q, ended %v: looks %v; want %v", state, own, ended, got, want)
		}
	}
	looks("not known", "/w", "", false, true)
	_ = a.Watch("/w", nil)
	looks("no project", "/w", "", false, false)
	looks("no project", "/w", "", true, true)
	looks("no project", "/w", "new", true, true)
	if got := a.Names("/w", false); !slices.Equal(got, []string{"/w"}) {
		t.Errorf("a call from a project below a folder with no feed: %q; want the folder, where a session started", got)
	}
	_ = a.Watch("/w", []Below{{Top: "/w/rig", Name: "rig"}})
	looks("one project", "/w", "", true, false)
	looks("one project", "/w", "rig", true, false)
	looks("one project", "/w", "new", false, false)
	looks("one project", "/w", "new", true, true)
}

// F1.b: while a folder has no project, a tool call looks only at the names that are new since the last look, and at the
// folders that were empty then, for a project may be made in one.
func TestAToolCallLooksAtTheNewNamesOnly(t *testing.T) {
	a := &Above{}
	full := func(n string) bool { return n != "empty" }
	if got := a.New("/w", []string{"a", "b", "empty"}); len(got) != 3 {
		t.Errorf("the first look: %q; want every name", got)
	}
	a.Without("/w", []string{"a", "b", "empty"}, full)
	if got := a.New("/w", []string{"a", "b", "empty", "rig"}); !slices.Equal(got, []string{"empty", "rig"}) {
		t.Errorf("the next look: %q; want empty and rig", got)
	}
	if got := a.New("/x", []string{"a"}); len(got) != 1 {
		t.Errorf("another folder: %q", got)
	}
}

// A band opens its files only when it hears of news: so each change of what a band shows is one, and a look that changes
// nothing is none.
func TestTheNewsFollowWhatTheBandsShow(t *testing.T) {
	news := 0
	a := &Above{Files: fakefiles.NewFake(filerules.Rules{Install: "/h/.se", Home: "/h"}), Path: "/h/.se/" + FoldersFile, Date: func() string { return "" },
		Door: func() int { return 1 }, On: func() bool { return true }, News: func() { news++ }}
	step := func(what string, want bool, do func()) {
		t.Helper()
		was := news
		if do(); (news != was) != want {
			t.Errorf("%s: %d news; want some: %v", what, news-was, want)
		}
	}
	one := func() { _ = a.Take("/p", Feed{V: 1, Counts: map[string]int{"N": 1}}) }
	step("the start", true, func() { _ = a.Start() })
	step("a feed", true, one)
	step("the same feed", false, one)
	step("another count", true, func() { _ = a.Take("/p", Feed{V: 1, Counts: map[string]int{"N": 2}}) })
	step("a folder above it", true, func() { _ = a.Watch("/", []Below{{Top: "/p", Name: "p"}}) })
	step("the same folder", false, func() { _ = a.Watch("/", []Below{{Top: "/p", Name: "p"}}) })
	step("a project that left", true, func() { a.Left("/p") })
}
