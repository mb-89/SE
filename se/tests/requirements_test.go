package tests

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/templates"
)

// requirements gives the fields of each requirement of SE by its file name, and the IDs that they define.
func requirements(t *testing.T) (items map[string]map[string]any, ids map[string]bool) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(root, "requirements", "*"))
	items, ids = map[string]map[string]any{}, map[string]bool{}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, _ := strings.Cut(string(b), "---\n")
		head, _, ok := strings.Cut(rest, "---\n")
		var m map[string]any
		if err := yaml.Unmarshal([]byte(head), &m); err != nil || !ok {
			t.Fatalf("%s: no front matter (%v)", p, err)
		}
		name := strings.TrimSuffix(filepath.Base(p), ".md")
		items[name], ids[name] = m, true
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
	set, _ := templates.Load(templates.Default())
	tmpl := set.Get("requirement")
	items, _ := requirements(t)
	if len(items) == 0 {
		t.Fatal("no requirement in requirements/")
	}
	for name, m := range items {
		if m["id"] != name || m["template"] != "requirement" {
			t.Errorf("requirements/%s.md: id %v, template %v", name, m["id"], m["template"])
		}
		for _, p := range templates.Check(tmpl, templates.ItemOf(tmpl, m, "")) {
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

// The board holds no requirement any more: requirements/ is the only source (DEC-U65).
func TestTheBoardHoldsNoRequirements(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "board-export/work.md"))
	if err != nil {
		t.Fatal(err)
	}
	if m := regexp.MustCompile(`(?m)^\| (?:ID \| Requirement|(?:F|IF|C|Q)\d+) \|`).Find(b); m != nil {
		t.Errorf("board-export/work.md has a requirement again (%s): change the file in requirements/, and take the table out", m)
	}
}
