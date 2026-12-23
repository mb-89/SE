package statusbar

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"se/internal/io/files"
)

// A session with several repositories starts in the folder above them: its feed has the sum of the counts and the state
// of each project. A project that SE has not read yet does not make a count unknown.
func TestTheFeedOfAFolderAboveProjects(t *testing.T) {
	fs := files.NewFake(files.Rules{Install: "/h/.se", Home: "/h"})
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
	if holds, known := b.Holds("/w"); !holds || known {
		t.Errorf("the next daemon: %v, %v; want the folder of the one before", holds, known)
	}
	if holds, _ := b.Holds("/x"); holds {
		t.Error("a folder that nobody watched")
	}
	_ = b.Watch("/w", nil)
	if got := slices.Collect(maps.Keys(read())); !slices.Equal(got, []string{""}) {
		t.Errorf("no project is left: %q", got)
	}
}
