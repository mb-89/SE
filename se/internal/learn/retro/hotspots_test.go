package retro

import (
	"fmt"
	"strings"
	"testing"
)

// repo is the fake repository of the hotspots: a Go module of ten packages. msg embeds contracts.cue; eight packages
// depend on msg.
func repo() Tree {
	t := Tree{Files: map[string][]byte{
		"se/msg/contracts.cue": []byte("#Log: {}\n#Item: {}\n#Both: {}\n#None: {}\n"),
		"se/msg/msg.go":        []byte("package msg\n\ntype Log struct{}\ntype Item struct{}\n"),
		"se/p0/p.go":           []byte("package p0\n\nimport m \"se/msg\"\n\nvar _ m.Log\nvar _ m.Both\n"),
		"se/p1/p.go":           []byte("package p1\n\nimport \"se/msg\"\n\nvar _ msg.Item\nvar _ msg.Both\n"),
		"se/leaf/leaf.go":      []byte("package leaf\n"),
	}}
	t.Packages = append(t.Packages, Package{Path: "se/msg", Module: "se", Files: []string{"se/msg/msg.go", "se/msg/contracts.cue"}},
		Package{Path: "se/leaf", Module: "se", Files: []string{"se/leaf/leaf.go"}})
	for i := range 8 {
		t.Packages = append(t.Packages, Package{Path: fmt.Sprintf("se/p%d", i), Module: "se", Files: []string{fmt.Sprintf("se/p%d/p.go", i)}, Deps: []string{"se/msg", "fmt"}})
	}
	t.Packages = append(t.Packages, Package{Path: "spike", Module: "spike", Files: []string{"spike/main.go"}}) // another module: no part of the share
	return t
}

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

// F22.g: a file that most packages build from and that many cards changed is central, with the owners of its parts.
func TestCentralFileReported(t *testing.T) {
	r := repo()
	r.Changes = cards("se/msg/contracts.cue", 6)
	got := only(Hotspots(r, DefaultLimits()), Central)
	if len(got) != 1 || got[0].File != "se/msg/contracts.cue" || got[0].Reach != 0.9 || got[0].Cards != 6 || got[0].Commits != 6 {
		t.Fatalf("%+v", got)
	}
	if want := "split by owner: se/p0: Log; se/p1: Item. 1 parts are shared, 1 are used by no other package"; got[0].Finding != want {
		t.Errorf("the finding: %q; want %q", got[0].Finding, want)
	}
}

// F22.g: a file with a small reach, or with few cards, is not central; a bulk change counts for no file; without the
// packages, no file is central and its reach is unknown.
func TestQuietFileNotReported(t *testing.T) {
	for name, cs := range map[string][]Change{"small reach": cards("se/leaf/leaf.go", 6), "one card": cards("se/msg/msg.go", 1)} {
		r := repo()
		r.Changes = cs
		if got := Hotspots(r, DefaultLimits()); len(got) != 0 {
			t.Errorf("%s: %+v", name, got)
		}
	}
	r := repo()
	for _, c := range cards("se/msg/msg.go", 6) {
		for i := range Bulk {
			c.Files = append(c.Files, fmt.Sprint("f", i))
		}
		r.Changes = append(r.Changes, c)
	}
	if got := Hotspots(r, DefaultLimits()); len(got) != 0 {
		t.Errorf("bulk changes: %+v", got)
	}
	r = repo()
	r.Changes, r.Packages = cards("se/msg/old.go", 6), nil
	r.Files["se/msg/old.go"] = nil
	if got := Hotspots(r, DefaultLimits()); len(got) != 1 || got[0].Kind != Old || got[0].Reach != -1 {
		t.Errorf("no packages: %+v", got)
	}
}

// F22.g: files that are copies come as one group, by lines or by names; a small file is not judged.
func TestCopyReported(t *testing.T) {
	var a, b strings.Builder
	for i := range 30 {
		fmt.Fprintf(&a, "#Name%d: {a: %d}\n", i, i)
		fmt.Fprintf(&b, "#Name%d: {b: \"%d\"}\n", i, i)
	}
	r := Tree{Files: map[string][]byte{"a.cue": []byte(a.String()), "b/a.cue": []byte(a.String()), "c.cue": []byte(b.String()),
		"small.yaml": []byte("a: 1\n"), "small2.yaml": []byte("a: 1\n"), "testdata/a.cue": []byte(a.String())}}
	got := only(Hotspots(r, DefaultLimits()), Copy)
	if len(got) != 1 || got[0].File != "a.cue" || got[0].Finding != "same as `b/a.cue`, `c.cue` (lines 100 %)" {
		t.Errorf("%+v", got)
	}
}

// F22.g: an old word in a path or in a package-level name is reported; a parameter, a longer word and test data are not.
func TestOldNameReported(t *testing.T) {
	r := Tree{Files: map[string][]byte{
		"old/x.go":            nil,
		"a.go":                []byte("package a\n\nfunc LegacyParse(old int) {}\n\ntype T struct{ retroV1 int }\n\nvar golden int\n"),
		"testdata/old.go":     nil,
		"golden/threshold.go": nil,
		"skip/old.go":         nil,
	}}
	l := DefaultLimits()
	l.Ignore = []string{"skip/*"}
	got := only(Hotspots(r, l), Old)
	if len(got) != 2 || got[0].File != "a.go" || got[0].Finding != "old names: `LegacyParse`, `retroV1`" || got[1].File != "old/x.go" {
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
