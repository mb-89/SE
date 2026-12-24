package items

import (
	"slices"
	"strings"
	"testing"
)

// changeRig is the watcher rig on the value project (IT2.1), committed.
func changeRig(t *testing.T, project map[string]string) *rig {
	t.Helper()
	w := newWorld(t)
	for p, text := range project {
		w.seed(p, text)
	}
	w.commit()
	return newRig(t, w)
}

// read gives the item at p as items/get gives it, with its derived fields.
func (r *rig) read(p string) map[string]any {
	r.t.Helper()
	e, ok := r.x.Get(p)
	if !ok {
		r.t.Fatalf("%s is not in the index", p)
	}
	return r.x.derived(e).Fields
}

// shownOf gives the shown text of the use of link in the item at p, and its se.shown.
func (r *rig) shownOf(p, link string) (string, string) {
	r.t.Helper()
	f := r.read(p)
	list, _ := f["se.values"].([]any)
	for _, u := range list {
		if m, _ := u.(map[string]any); m["link"] == link {
			s, _ := f["se.shown"].(string)
			return m["shown"].(string), s
		}
	}
	r.t.Fatalf("%s has no use of %s: %v", p, link, f["se.values"])
	return "", ""
}

const f12Head = "---\nid: F12\ntemplate: req\nvalues:\n  max-pressure: "

func f12With(value string) string {
	return f12Head + value + "\n  start: 2026-03-01\n---\n# F12\n\n## Context\n\nThe pump.\n"
}

// C-1 (the card, F63.c): a change reaches both uses; no other item goes out of date.
// serves: F63.c
func TestChangeReachesBothUses(t *testing.T) {
	r := changeRig(t, valueProject())
	before := map[string]string{}
	for _, p := range []string{"docs/A.md", "docs/B.md"} {
		e, _ := r.x.Get(p)
		before[p] = e.Hash
	}
	r.edit("docs/F12.md", f12With("350 bar"))
	b := r.burst()
	for _, p := range []string{"docs/A.md", "docs/B.md"} {
		if s, _ := r.shownOf(p, "F12#max-pressure"); s != "350 bar" {
			t.Errorf("%s shows %q, want 350 bar", p, s)
		}
		e, _ := r.x.Get(p)
		if e.Hash != before[p] {
			t.Errorf("%s was written", p)
		}
		for k := range r.read(p) {
			if strings.HasPrefix(k, "se.") && k != "se.values" && k != "se.shown" {
				t.Errorf("%s has the field %s", p, k)
			}
		}
	}
	if got := itemPaths(r.changed()); !slices.Equal(got, []string{"docs/F12.md", "docs/A.md", "docs/B.md"}) {
		t.Errorf("items/changed holds %v, want F12, then A and B", got)
	}
	if !slices.Equal(b.Shown, []string{"docs/A.md", "docs/B.md"}) {
		t.Errorf("Burst.Shown %v, want A and B", b.Shown)
	}
	for _, f := range IndexFindings(r.x) {
		if f.Path == "docs/A.md" || f.Path == "docs/B.md" {
			t.Errorf("a finding on a use: %+v", f)
		}
	}
}

// C-2 (the card, F63.d): a guess shows ~ at each use.
// serves: F63.d
func TestGuessShowsTildeAtEachUse(t *testing.T) {
	p := valueProject()
	p["docs/F12.md"] = f12With("{value: 300, unit: bar, guess: true}")
	r := changeRig(t, p)
	for _, u := range []string{"docs/A.md", "docs/B.md"} {
		s, body := r.shownOf(u, "F12#max-pressure")
		if s != "~300 bar" {
			t.Errorf("%s: the use shows %q, want ~300 bar", u, s)
		}
		if u == "docs/A.md" && !strings.Contains(body, "[~300 bar](docs/F12.md#max-pressure") {
			t.Errorf("%s: se.shown %q", u, body)
		}
	}
}

// C-3: an edit of the defining item that leaves its values alone sends no use again.
func TestOtherEditOfTheDefinerSendsNoUser(t *testing.T) {
	r := changeRig(t, valueProject())
	r.edit("docs/F12.md", f12With("300 bar")+"More text.\n")
	b := r.burst()
	if got := itemPaths(r.changed()); !slices.Equal(got, []string{"docs/F12.md"}) {
		t.Errorf("items/changed holds %v, want F12 alone", got)
	}
	if len(b.Shown) != 0 {
		t.Errorf("Burst.Shown %v, want none", b.Shown)
	}
}

// C-4: turning a guess on reaches the uses: they are sent again, with ~.
func TestGuessToggleReachesTheUses(t *testing.T) {
	r := changeRig(t, valueProject())
	r.edit("docs/F12.md", f12With("{value: 300, unit: bar, guess: true}"))
	b := r.burst()
	if !slices.Equal(b.Shown, []string{"docs/A.md", "docs/B.md"}) {
		t.Errorf("Burst.Shown %v, want A and B", b.Shown)
	}
	if s, _ := r.shownOf("docs/B.md", "F12#max-pressure"); s != "~300 bar" {
		t.Errorf("B shows %q, want ~300 bar", s)
	}
}

// C-5: a change of an input reaches the use of a derived value computed from it.
func TestDerivedChainReachesTheUse(t *testing.T) {
	r := changeRig(t, loadProject())
	r.edit("docs/F12.md", strings.Replace(loadProject()["docs/F12.md"], "1200 kg", "1000 kg", 1))
	b := r.burst()
	if !slices.Equal(b.Shown, []string{"docs/A.md"}) {
		t.Errorf("Burst.Shown %v, want A", b.Shown)
	}
	if s, _ := r.shownOf("docs/A.md", "F12#design-load"); s != "1500 kg" {
		t.Errorf("A shows %q, want 1500 kg", s)
	}
	if got := itemPaths(r.changed()); !slices.Equal(got, []string{"docs/F12.md", "docs/A.md"}) {
		t.Errorf("items/changed holds %v, want F12 and A", got)
	}
}
