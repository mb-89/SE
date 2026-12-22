package retro

import (
	"fmt"
	"strings"
	"testing"
)

func cards(file string, n int) (out []Change) {
	for i := range n {
		out = append(out, Change{ID: fmt.Sprint("id", i), Subject: fmt.Sprintf("AB%d.1 Work", i), Files: []string{file}})
	}
	return out
}

func only(hs []Hotspot, kind string) (out []Hotspot) {
	for _, h := range hs {
		if h.Kind == kind {
			out = append(out, h)
		}
	}
	return out
}

// F22.g: a file that many cards changed is central; a file with few cards, a bulk change and a file with no text are not.
func TestCentralFileReported(t *testing.T) {
	text := []byte("a\nb\n")
	r := Tree{Files: map[string][]byte{"a.go": text, "b.go": text, "c.py": text, "quiet.go": text, "logo.png": nil}}
	r.Changes = append(cards("a.go", 6), cards("c.py", 7)...)
	r.Changes = append(append(r.Changes, cards("quiet.go", 1)...), cards("logo.png", 9)...)
	for _, c := range cards("b.go", 6) {
		for i := range Bulk {
			c.Files = append(c.Files, fmt.Sprint("f", i))
		}
		r.Changes = append(r.Changes, c)
	}
	got := only(Hotspots(r, DefaultLimits()), Central)
	if len(got) != 2 || got[0].File != "c.py" || got[1] != (Hotspot{Kind: Central, File: "a.go", Commits: 6, Cards: 6, Finding: "2 lines"}) {
		t.Fatalf("%+v; want c.py, then a.go", got)
	}
}

// F22.g: a copy is told by the share of its lines; a small file and test data are not judged.
func TestCopyReported(t *testing.T) {
	var a, b strings.Builder
	for i := range 30 {
		fmt.Fprintf(&a, "name%d: {a: %d}\n", i, i)
		fmt.Fprintf(&b, "name%d: {b: %d}\n", i, i)
	}
	r := Tree{Files: map[string][]byte{"a.cue": []byte(a.String()), "b/a.cue": []byte("new\n" + a.String()), "c.cue": []byte(b.String()),
		"small.yaml": []byte("a: 1\n"), "small2.yaml": []byte("a: 1\n"), "testdata/a.cue": []byte(a.String())}}
	got := only(Hotspots(r, DefaultLimits()), Copy)
	if len(got) != 1 || got[0].File != "b/a.cue" || got[0].Finding != "same as `a.cue` (100 % of the lines)" {
		t.Errorf("%+v", got)
	}
}

// F22.g: an old word in a path is reported; a longer word, test data and an ignored path are not.
func TestOldNameReported(t *testing.T) {
	r := Tree{Files: map[string][]byte{"old/x.go": nil, "a/parseV1.go": nil, "testdata/old.go": nil, "golden/threshold.go": nil, "skip/old.go": nil}}
	l := DefaultLimits()
	l.Ignore = []string{"skip/*"}
	got := only(Hotspots(r, l), Old)
	if len(got) != 2 || got[0].File != "a/parseV1.go" || got[1].File != "old/x.go" {
		t.Errorf("%+v", got)
	}
}

func TestCardOf(t *testing.T) {
	for subject, want := range map[string]string{
		"LN2.8 The overhaul": "LN2.8", "RUN4: x": "RUN4", "Merge branch 'work/PG1.2' into dev": "PG1.2",
		"Narrow rules (#2958)": "#2958", "Plain words": "id",
	} {
		if got := CardOf(Change{ID: "id", Subject: subject}); got != want {
			t.Errorf("%q: %q; want %q", subject, got, want)
		}
	}
}
