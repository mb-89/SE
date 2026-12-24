package process

import (
	"slices"
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
)

// serves: F8.c
// Each step of the full process has one end: a yes of the person in the session up to the chapter of the setting, then a bless at
// the gates and where the person has a real choice, else its checks. The four packages of chapter 7 keep their own rules. In the
// small process the person ends the need and the shape, unless the setting is 0.
func TestWhoEndsAStep(t *testing.T) {
	const (
		blesses = "5.0 5.1 5.2 5.5 6.0 6.1 6.7 7.0"
		gates   = "gate-1 gate-2 gate-3 gate-4 gate-5 gate-6 gate-7"
		first   = "1.0 1.1 1.2 1.3 1.4 1.5 1.6 1.7 1.8 1.9 1.10 2.0 2.1 2.2 2.3 2.4 3.0 3.1 3.2 3.3 3.4 3.5 4.0 4.1 4.2 4.3 4.4 4.5"
	)
	uses := usesOfSize(t, Full)
	ends := func(with int, flow bool) map[string][]string {
		out := map[string][]string{}
		for _, u := range uses {
			e := u.End(with, flow)
			out[e] = append(out[e], u.ID)
		}
		for _, ids := range out {
			slices.Sort(ids)
		}
		return out
	}
	want := func(ids string) []string { return slices.Sorted(slices.Values(strings.Fields(ids))) }
	for _, c := range []struct {
		with              int
		flow              bool
		yes, bless        string
		nYes, nBless, nGo int
	}{
		{4, true, first, gates + " " + blesses, 28, 15, 17},
		{4, false, first + " " + blesses, gates, 36, 7, 17},
		{0, true, "", gates + " " + blesses + " 1.0 2.0 3.0 4.0 4.2 4.4", 0, 21, 39},
		{7, true, "", gates, 49, 7, 4},
	} {
		got := ends(c.with, c.flow)
		if len(got[EndYes]) != c.nYes || len(got[EndBless]) != c.nBless || len(got[EndGreen]) != c.nGo {
			t.Errorf("with %d, flow %v: %d yes, %d bless, %d green", c.with, c.flow, len(got[EndYes]), len(got[EndBless]), len(got[EndGreen]))
		}
		if c.yes != "" && !slices.Equal(got[EndYes], want(c.yes)) || !slices.Equal(got[EndBless], want(c.bless)) {
			t.Errorf("with %d, flow %v:\nyes   %v\nbless %v", c.with, c.flow, got[EndYes], got[EndBless])
		}
	}
	for with, want := range map[int]string{4: "need shape", 1: "need shape", 0: ""} {
		var got []string
		for _, u := range usesOfSize(t, Small) {
			if u.End(with, false) == EndYes {
				got = append(got, u.ID)
			}
		}
		if strings.Join(got, " ") != want {
			t.Errorf("with %d the person ends %v of the small process, want %q", with, got, want)
		}
	}
}

// The setting is the project's, and 4 when nobody set it.
func TestWithPerson(t *testing.T) {
	for text, want := range map[string]int{"project: {}\n": 4, "components: {se: {config: {process: {process.with-person: 0}}}}\n": 0, "components: {se: {config: {process: {process.with-person: 6}}}}\n": 6, "components: {se: {config: {process: {process.with-person: 9}}}}\n": 4, "process.with-person: 0\n": 4} {
		f := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})
		if err := f.Seed("se.yaml", []byte(text)); err != nil {
			t.Fatal(err)
		}
		if got := WithPerson(f); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}
