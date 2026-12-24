package tests

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/sedoc"
	"se/internal/sedoc/templates"
	"se/std"
)

// itemsIn gives the front matter and the body of each file of a folder of this repository, by its name without .md.
func itemsIn(t *testing.T, dir string) (heads map[string]map[string]any, bodies map[string]string) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(root, dir, "*"))
	heads, bodies = map[string]map[string]any{}, map[string]string{}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, _ := strings.Cut(string(b), "---\n")
		head, body, ok := strings.Cut(rest, "---\n")
		var m map[string]any
		if err := yaml.Unmarshal([]byte(head), &m); err != nil || !ok {
			t.Fatalf("%s: no front matter (%v)", p, err)
		}
		name := strings.TrimSuffix(filepath.Base(p), ".md")
		heads[name], bodies[name] = m, body
		if m["id"] != name {
			t.Errorf("%s/%s.md has the ID %v; its name is its ID", dir, name, m["id"])
		}
	}
	if len(heads) == 0 {
		t.Fatalf("no file in %s/", dir)
	}
	return heads, bodies
}

// requirements gives the fields of each requirement of SE by its ID, and the IDs that they define.
func requirements(t *testing.T) (items map[string]map[string]any, ids map[string]bool) {
	t.Helper()
	items, _ = itemsIn(t, "requirements")
	ids = map[string]bool{}
	for name, m := range items {
		ids[name] = true
		facets, _ := m["facets"].([]any)
		for _, f := range facets {
			if l, ok := f.(map[string]any)["letter"].(string); ok {
				ids[name+"."+l] = true
			}
		}
	}
	return items, ids
}

// Each requirement of SE is one file with its ID as its name, and fits the requirement template (BD1.1).
//
// Serves: F31.a, F44.c, F44.d
func TestTheRequirementsAreItems(t *testing.T) {
	docs := &templates.Service{Std: std.FS}
	tmpl, err := docs.ItemTemplate("requirement")
	if err != nil {
		t.Fatal(err)
	}
	items, _ := requirements(t)
	for name, m := range items {
		if m["template"] != "requirement" {
			t.Errorf("requirements/%s.md: template %v", name, m["template"])
		}
		for _, p := range docs.CheckItem(tmpl, m, "") {
			t.Errorf("requirements/%s.md: %+v", name, p)
		}
	}
	if s := items["F47"]["state"]; s != "backlogged" {
		t.Errorf("F47 has the state %v; it waits", s)
	}
}

// Every requirement and every facet that a card of the plan serves is there.
//
// Serves: F31.a, F31.e
func TestCardsServeKnownRequirements(t *testing.T) {
	_, ids := requirements(t)
	b, err := os.ReadFile(filepath.Join(root, "ch6/i2/packages.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	served := 0
	for _, l := range regexp.MustCompile(`serves: \[([^\]]*)\]`).FindAllStringSubmatch(string(b), -1) {
		for _, id := range regexp.MustCompile(`\b(?:F|IF|C|Q)\d+(?:\.[a-z])?\b`).FindAllString(l[1], -1) {
			if served++; !ids[id] {
				t.Errorf("a card serves %s, which no file of requirements/ has", id)
			}
		}
	}
	if served == 0 {
		t.Error("no card of the plan serves a requirement")
	}
}

// Each entry of SE's RAID register is one file with its ID as its name, and fits the template of an entry (BD1.2). Two rules
// hold between the entries: a live one has its two numbers, for the heat map, and one that is merged names one that is there.
//
// Serves: F44.c, F44.d, F22.c
func TestTheRaidEntriesAreItems(t *testing.T) {
	tmpl, err := sedoc.Load(std.FS, "item/raid")
	if err != nil {
		t.Fatal(err)
	}
	entries, bodies := itemsIn(t, "raid")
	for name, m := range entries {
		if m["template"] != "se-std/item/raid" {
			t.Errorf("raid/%s.md: template %v", name, m["template"])
		}
		inst := maps.Clone(m)
		inst["body"] = sedoc.Parts(bodies[name])
		for _, e := range tmpl.Check(inst, sedoc.Complete) {
			t.Errorf("raid/%s.md: %+v", name, e)
		}
		state, _ := m["state"].(string)
		if into, ok := strings.CutPrefix(state, "merged into "); ok && entries[into] == nil {
			t.Errorf("raid/%s.md is merged into %s, which the register does not hold", name, into)
		}
		if (state == "" || state == "open" || state == "accepted") && (m["probability"] == nil || m["impact"] == nil) {
			t.Errorf("raid/%s.md is live, and has no probability or no impact", name)
		}
	}
}

// The board holds no requirement and no entry of the RAID register any more: the files are the only source (DEC-U65).
func TestTheBoardHoldsNoItems(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "board-export/work.md"))
	if err != nil {
		t.Fatal(err)
	}
	if m := regexp.MustCompile(`(?m)^\| (?:ID \| (?:Requirement|Type)|(?:F|IF|C|Q|R|A|I|DEP|DEC|D)\d+) \|`).Find(b); m != nil {
		t.Errorf("board-export/work.md has an item again (%s): change the file in requirements/ or raid/, and take the row out", m)
	}
}
