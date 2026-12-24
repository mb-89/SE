package items

import (
	"os"
	"path"
	"strings"
	"testing"

	"se/internal/msg"
)

// loadProject is a project with a derived value and a document that uses it.
func loadProject() map[string]string {
	return map[string]string{
		"docs/F12.md": "---\nid: F12\ntemplate: req\nvalues:\n  max-load: 1200 kg\n  safety-factor: 1.5\n" +
			"  design-load: {derive: \"[[#max-load]] * [[#safety-factor]]\"}\n---\n# F12\n",
		"docs/A.md": "---\nid: A\ntemplate: req\n---\nA holds [[F12#design-load]].\n",
	}
}

// derivedOf gives the se.derived of an item by name.
func derivedOf(t *testing.T, it *msg.Item) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	list, _ := it.Fields["se.derived"].([]any)
	for _, d := range list {
		m, ok := d.(map[string]any)
		if !ok {
			t.Fatalf("a derived value is a %T", d)
		}
		out[m["name"].(string)] = m
	}
	return out
}

// edit replaces the file at p in the index, as a burst would.
func (s *server) edit(p, text string) {
	e := parse(p, []byte(text))
	s.x.mu.Lock()
	s.x.entries[p] = &e
	s.x.mu.Unlock()
	s.x.derive()
}

// D-1: a derived value shows at its use, and on its item, and is never written.
func TestDerivedValueShowsAtItsUse(t *testing.T) {
	s := newServer(t, loadProject(), false)
	u, ok := uses(t, s.get("docs/A.md"))["F12#design-load"]
	if !ok || u["value"] != 1800.0 || u["unit"] != "kg" || u["shown"] != "1800 kg" ||
		u["derive"] != "[[#max-load]] * [[#safety-factor]]" {
		t.Errorf("the use %v", u)
	}
	if sh, _ := s.get("docs/A.md").Fields["se.shown"].(string); !strings.Contains(sh, "[1800 kg](docs/F12.md#design-load") {
		t.Errorf("se.shown %q", sh)
	}
	d := derivedOf(t, s.get("docs/F12.md"))["design-load"]
	if d["value"] != 1800.0 || d["shown"] != "1800 kg" || d["guess"] != false ||
		d["derive"] != "[[#max-load]] * [[#safety-factor]]" {
		t.Errorf("se.derived %v", d)
	}
	if strings.Contains(s.file("docs/F12.md"), "1800") {
		t.Error("the result was written into the file")
	}
	if it := s.get("docs/A.md"); it.Fields["se.derived"] != nil {
		t.Errorf("an item with no derived value has se.derived: %v", it.Fields["se.derived"])
	}
	if fs := findingsOf(t, loadProject()); len(fs) != 0 {
		t.Errorf("findings %v", fs)
	}
	s.noCalls()
}

// D-2 (the card, C11.c): a derivation with a condition is refused as an error finding; no result is shown.
// serves: C11.c
func TestDerivationWithConditionIsRefused(t *testing.T) {
	p := loadProject()
	p["docs/F12.md"] = strings.Replace(p["docs/F12.md"], `[[#max-load]] * [[#safety-factor]]`,
		`{if [[#max-load]] > 1000 {x: 2}}.x`, 1)
	fs := findingsOf(t, p)
	f, ok := fs["itm-014@docs/F12.md#design-load"]
	if !ok || len(fs) != 1 {
		t.Fatalf("findings %v; want one itm-014", fs)
	}
	q5(t, &f)
	if f.Rule != RuleValueFlow || f.Severity != "error" || !strings.Contains(f.Cause, "a condition (if)") {
		t.Errorf("the finding %+v", f)
	}
	s := newServer(t, p, false)
	if _, ok := uses(t, s.get("docs/A.md"))["F12#design-load"]; ok {
		t.Error("a refused derivation has a use")
	}
	if d := s.get("docs/F12.md").Fields["se.derived"]; d != nil {
		t.Errorf("a refused derivation is in se.derived: %v", d)
	}
}

// D-3 (the card, C11.d): a changed input marks the kept result out of date; the next read computes again.
// serves: C11.d
func TestChangedInputMarksCachedResultOutOfDate(t *testing.T) {
	s := newServer(t, loadProject(), false)
	if u := uses(t, s.get("docs/A.md"))["F12#design-load"]; u["shown"] != "1800 kg" {
		t.Fatalf("the use %v", u)
	}
	c, ok := s.x.cached("docs/F12.md", "design-load")
	if !ok || c.Result.Shown() != "1800 kg" || c.Derive != "[[#max-load]] * [[#safety-factor]]" {
		t.Fatalf("the kept result %+v, %v", c, ok)
	}
	s.edit("docs/F12.md", strings.Replace(loadProject()["docs/F12.md"], "1200 kg", "1300 kg", 1))
	if st := s.x.stale("docs/F12.md", "design-load"); strings.Join(st, ",") != "#max-load" {
		t.Errorf("stale %v; want #max-load", st)
	}
	if u := uses(t, s.get("docs/A.md"))["F12#design-load"]; u["shown"] != "1950 kg" {
		t.Errorf("after the change: the use %v", u)
	}
	if st := s.x.stale("docs/F12.md", "design-load"); len(st) != 0 {
		t.Errorf("after the read: stale %v", st)
	}
}

// D-4 (the card): a unit that does not fit is an error finding.
func TestUnitsAreCheckedInItems(t *testing.T) {
	p := loadProject()
	p["docs/F12.md"] = strings.Replace(p["docs/F12.md"], `[[#max-load]] * [[#safety-factor]]`,
		`[[#max-load]] + [[#safety-factor]]`, 1)
	fs := findingsOf(t, p)
	f, ok := fs["itm-015@docs/F12.md#design-load"]
	if !ok || len(fs) != 1 {
		t.Fatalf("findings %v; want one itm-015", fs)
	}
	q5(t, &f)
	if !strings.Contains(f.Cause, "kg") || f.Severity != "error" {
		t.Errorf("the finding %+v", f)
	}
}

// D-5: a result from a guess is a guess.
func TestGuessInputMakesGuessResultInItems(t *testing.T) {
	p := loadProject()
	p["docs/F12.md"] = strings.Replace(p["docs/F12.md"], "safety-factor: 1.5", "safety-factor: {value: 1.5, guess: true}", 1)
	s := newServer(t, p, false)
	if d := derivedOf(t, s.get("docs/F12.md"))["design-load"]; d["guess"] != true {
		t.Errorf("se.derived %v; want a guess", d)
	}
	if u := uses(t, s.get("docs/A.md"))["F12#design-load"]; u["guess"] != true {
		t.Errorf("the use %v; want a guess", u)
	}
}

// D-6: a derived value of a derived value of another item computes; a cycle is one error finding per value in it.
func TestChainAndCycle(t *testing.T) {
	p := loadProject()
	p["docs/G.md"] = "---\nid: G\ntemplate: req\nvalues:\n  two-loads: {derive: \"2 * [[F12#design-load]]\"}\n---\nG needs [[G#two-loads]].\n"
	s := newServer(t, p, false)
	if d := derivedOf(t, s.get("docs/G.md"))["two-loads"]; d["shown"] != "3600 kg" {
		t.Errorf("the chain: %v", d)
	}
	if fs := findingsOf(t, p); len(fs) != 0 {
		t.Errorf("the chain: findings %v", fs)
	}
	p["docs/H.md"] = "---\nid: H\ntemplate: req\nvalues:\n  a: {derive: \"[[#b]] + 1\"}\n  b: {derive: \"[[#a]] * 2\"}\n---\n"
	fs := findingsOf(t, p)
	for _, id := range []string{"itm-015@docs/H.md#a", "itm-015@docs/H.md#b"} {
		if f, ok := fs[id]; !ok || !strings.Contains(f.Cause, "uses itself") {
			t.Errorf("%s: %+v; findings %v", id, f, fs)
		}
	}
	if len(fs) != 2 {
		t.Errorf("findings %v; want two", fs)
	}
}

// An input link to a value that does not exist is a fault of the derivation.
func TestMissingInputIsAFinding(t *testing.T) {
	p := loadProject()
	p["docs/F12.md"] = strings.Replace(p["docs/F12.md"], "[[#safety-factor]]", "[[#safety]]", 1)
	fs := findingsOf(t, p)
	if f, ok := fs["itm-015@docs/F12.md#design-load"]; !ok || !strings.Contains(f.Cause, "#safety") {
		t.Errorf("findings %v; want a values.derive that names #safety", fs)
	}
}

// D-9 (C11.a, C11.b; an aid to the inspection): the sample project holds inputs (a decision, a measurement, a
// guess) and derivations over them, and every value resolves with no finding.
// serves: C11.a, C11.b
func TestSampleProject(t *testing.T) {
	dir := "testdata/derived-sample"
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	p := map[string]string{}
	for _, e := range es {
		b, err := os.ReadFile(path.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		p["sample/"+e.Name()] = string(b)
	}
	if len(p) < 3 {
		t.Fatalf("the sample has %d files", len(p))
	}
	if fs := findingsOf(t, p); len(fs) != 0 {
		t.Errorf("findings %v", fs)
	}
	s := newServer(t, p, false)
	n := 0
	for f := range p {
		n += len(derivedOf(t, s.get(f)))
	}
	if n < 3 {
		t.Errorf("%d derived values; want at least 3", n)
	}
}
