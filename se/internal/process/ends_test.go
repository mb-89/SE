package process

import (
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
)

// serves: F8.c
// What the person has to do with the end of each step of the full process: up to the chapter of the setting they see it, at five steps they
// have a real choice, and at each gate they say yes. The small process asks nothing.
func TestWhatThePersonDoesAtTheEndOfAStep(t *testing.T) {
	full, fs := Installed(Full)
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	for with, want := range map[int]map[string]string{
		4: {EndChoice: "5.1 5.2 5.5 6.1 6.7", EndGate: "gate-1 gate-2 gate-3 gate-4 gate-5 gate-6 gate-7",
			EndShown: "1.0 1.1 1.2 1.3 1.4 1.5 1.6 1.7 1.8 1.9 2.0 2.1 2.2 2.3 3.0 3.1 3.2 3.3 3.4 4.0 4.1 4.2 4.3 4.4"},
		0: {EndChoice: "5.1 5.2 5.5 6.1 6.7", EndShown: ""},
	} {
		got := map[string][]string{}
		for _, u := range full.Uses() {
			got[u.End(with)] = append(got[u.End(with)], u.ID)
		}
		for end, ids := range want {
			if slices.Sort(got[end]); !slices.Equal(got[end], slices.Sorted(slices.Values(strings.Fields(ids)))) {
				t.Errorf("with %d, %s: %v; want %s", with, end, got[end], ids)
			}
		}
	}
	small, _ := Installed(Small)
	for _, u := range small.Uses() {
		if e := u.End(7); e != EndGreen {
			t.Errorf("%s of the small process ends with %s", u.ID, e)
		}
	}
}

// The setting is the project's, and 4 when nobody set it.
func TestWithPerson(t *testing.T) {
	for text, want := range map[string]int{"project: {}\n": 4, "process.with-person: 0\n": 0, "process.with-person: 6\n": 6, "process.with-person: \"2\"\n": 4, "process.with-person: 9\n": 4, "process.with-person: -1\n": 4} {
		f := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
		if err := f.Seed("se.yaml", []byte(text)); err != nil {
			t.Fatal(err)
		}
		if got := WithPerson(f); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}
