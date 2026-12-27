package process

import (
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
)

// serves: F8.c
// Each step of the full process has one end: a yes of the person in the session up to the chapter of the setting, and after it at
// each kickoff, each gate and where the person has a real choice; else its checks. The four packages of chapter 7 and the small process keep
// their own rules.
func TestWhoEndsAStep(t *testing.T) {
	const (
		asks  = "5.0 5.1 5.2 5.5 6.0 6.1 6.7 7.0"
		gates = "gate-1 gate-2 gate-3 gate-4 gate-5 gate-6 gate-7"
		first = "1.0 1.1 1.2 1.3 1.4 1.5 1.6 1.7 1.8 1.9 1.10 2.0 2.1 2.2 2.3 2.4 3.0 3.1 3.2 3.3 3.4 3.5 4.0 4.1 4.2 4.3 4.4 4.5"
		none  = "5.3 5.4 5.6 5.7 7.1 7.2 7.3 7.4"
	)
	want := func(ids string) []string { return slices.Sorted(slices.Values(strings.Fields(ids))) }
	uses := usesOfSize(t, Full)
	for _, c := range []struct {
		with      int
		yes       string
		nYes, nGo int
	}{
		{4, first + " " + asks + " " + gates, 43, 17},
		{0, asks + " 1.0 2.0 3.0 4.0 4.2 4.4 " + gates, 21, 39},
		{7, "", 56, 4},
	} {
		got := map[string][]string{}
		for _, u := range uses {
			got[u.End(c.with)] = append(got[u.End(c.with)], u.ID)
		}
		for _, ids := range got {
			slices.Sort(ids)
		}
		if len(got[EndYes]) != c.nYes || len(got[EndGreen]) != c.nGo || c.yes != "" && !slices.Equal(got[EndYes], want(c.yes)) {
			t.Errorf("with %d: %d yes %v, %d green", c.with, len(got[EndYes]), got[EndYes], len(got[EndGreen]))
		}
		for _, id := range want(none) {
			if c.with == 4 && !slices.Contains(got[EndGreen], id) {
				t.Errorf("%s asks for the person", id)
			}
		}
	}
	for _, u := range usesOfSize(t, Small) {
		if e := u.End(7); e != EndGreen {
			t.Errorf("%s of the small process ends with %s", u.ID, e)
		}
	}
}

// The setting is the project's, and 4 when nobody set it.
func TestWithPerson(t *testing.T) {
	for text, want := range map[string]int{"project: {}\n": 4, "process.with-person: 0\n": 0, "process:\n  with-person: 6\n": 6, "process.with-person: \"2\"\n": 4, "process.with-person: 9\n": 4, "process.with-person: -1\n": 4} {
		f := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
		if err := f.Seed("se.yaml", []byte(text)); err != nil {
			t.Fatal(err)
		}
		if got := WithPerson(f); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}
