package processfiles_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/process"
	processfiles "se/process"
)

// asked gives what the use id asks for below the heading name.
func asked(t *testing.T, uses []process.Use, id, name string) string {
	t.Helper()
	for _, u := range uses {
		if u.ID == id {
			for _, s := range u.Holds[0].Sections {
				if s.Name == name {
					return s.Says
				}
			}
		}
	}
	t.Fatalf("%s asks for no %q", id, name)
	return ""
}

// serves: F61.b
// Each gate preparation and each gate asks for every line of the Passes-when list of its chapter, so nobody has to make the list up. It is one
// list: both ask for the same lines.
func TestTheGatesNameTheirLists(t *testing.T) {
	m, fds := process.Installed(process.Full)
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	for chapter, id := range map[string]string{"1": "1.10", "2": "2.4", "3": "3.5", "4": "4.5", "5": "5.7", "6": "6.9", "7": "7.5"} {
		_, prep, ok := strings.Cut(asked(t, m.Uses(), id, "Passes when"), "each of these, with a link to its evidence: ")
		_, gate, also := strings.Cut(asked(t, m.Uses(), "gate-"+chapter, "Verify: built it right"), "one line per criterion, with its verdict, for each of these: ")
		if !ok || !also || prep != gate {
			t.Errorf("chapter %s: the preparation asks for %q, the gate for %q", chapter, prep, gate)
		}
		lines := strings.Split(strings.Trim(prep, "()"), "); (")
		if len(lines) < 3 || !strings.HasPrefix(lines[0], "every step above has its ") {
			t.Errorf("chapter %s: the list %q", chapter, lines)
		}
	}
}

// serves: F61.b, F61.d
// Each gate asks for the seven rounds before the verdict, in their order.
func TestAGateAsksForEachRound(t *testing.T) {
	m, fds := process.Installed(process.Full)
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	want := []string{"Understandable and in form", "Verify: built it right", "Validate: built the right thing", "Goals and traces", "Red team", "Steelman the opposite", "Rate every finding"}
	for _, u := range m.Uses() {
		if u.Kind != "gate" {
			continue
		}
		var got []string
		for _, s := range u.Holds[0].Sections {
			got = append(got, s.Name)
		}
		if !slices.Equal(got, want) || !u.Holds[0].Verdict {
			t.Errorf("%s asks for %q", u.ID, got)
		}
	}
}

// A project can have chapters and rounds of its own: a chapter with no list is asked for in general words, one with a list by
// its lines, and the person's own words for a round stay.
func TestTheGatesOfAProjectsOwnChapter(t *testing.T) {
	m, fds := process.Load(ownProcess(t, `package model

passes: "9": ["the lamp is lit", "the door is shut"]
uses: {
	"8.1":    #GatePrep & {with: chapter: 8}
	"gate-8": #Gate & {with: {chapter: 8, rounds: [{name: "Verify", says: "look at it with your own eyes"}]}, inputs: ["8.1"]}
	"9.1":    #GatePrep & {with: chapter: 9}
	"gate-9": #Gate & {with: chapter: 9, inputs: ["9.1"]}
}
`))
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	for _, c := range []struct{ id, name, want string }{
		{"8.1", "Passes when", "each item of the chapter's list, with a link to its evidence"},
		{"gate-8", "Verify", "look at it with your own eyes"},
		{"9.1", "Passes when", "each of these, with a link to its evidence: (the lamp is lit); (the door is shut)"},
		{"gate-9", "Verify: built it right", "one line per criterion, with its verdict, for each of these: (the lamp is lit); (the door is shut)"},
	} {
		if got := asked(t, m.Uses(), c.id, c.name); got != c.want {
			t.Errorf("%s: %q; want %q", c.id, got, c.want)
		}
	}
}

// ownProcess gives the full process with one more file.
func ownProcess(t *testing.T, own string) fs.FS {
	t.Helper()
	out := fstest.MapFS{"own.cue": {Data: []byte(own)}}
	err := fs.WalkDir(processfiles.Full, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(processfiles.Full, p)
		out[p] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
