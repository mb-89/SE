package tests

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/items"
	"se/internal/sedoc"
	"se/std"
)

// itemsIn gives the front matter of each file of a folder of this repository, by its name without .md, and checks each against
// the template. gaps are the fields that the template asks for and that a file is known to miss, by its name.
func itemsIn(t *testing.T, dir, template string, gaps map[string]string) map[string]map[string]any {
	t.Helper()
	tmpl, err := sedoc.Load(std.FS, template)
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(root, dir, "*"))
	heads := map[string]map[string]any{}
	for _, p := range files {
		name := strings.TrimSuffix(filepath.Base(p), ".md")
		if name == "README" {
			continue
		}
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
		heads[name] = m
		if m["id"] != name || m["template"] != "se-std/"+template {
			t.Errorf("%s/%s.md: id %v, template %v; its name is its ID", dir, name, m["id"], m["template"])
		}
		inst := maps.Clone(m)
		inst["body"] = sedoc.Parts(body)
		missing := ""
		for _, e := range tmpl.Check(inst, sedoc.Complete) {
			if e.Rule == sedoc.RuleMissing && e.Path == gaps[name] {
				missing = e.Path
				continue
			}
			t.Errorf("%s/%s.md: %+v", dir, name, e)
		}
		if missing != gaps[name] {
			t.Errorf("%s/%s.md misses %s no more: take it from the list of gaps", dir, name, gaps[name])
		}
	}
	if len(heads) == 0 {
		t.Fatalf("no file in %s/", dir)
	}
	return heads
}

// Each requirement of SE is one file with its ID as its name, and fits the template of a requirement.
//
// Serves: F31.a, F44.c, F44.d
func TestTheRequirementsAreItems(t *testing.T) { itemsIn(t, "requirements", "item/requirement", nil) }

// Each entry of SE's RAID register is one file with its ID as its name, and fits the template of an entry. Two rules hold
// between the entries: a live one has its two numbers, for the heat map, and one that is merged names one that is there.
//
// Serves: F44.c, F44.d, F22.c
func TestTheRaidEntriesAreItems(t *testing.T) {
	entries := itemsIn(t, "raid", "item/raid", map[string]string{"R1": "/tripwire", "R2": "/tripwire"}) // the person has given none yet
	for name, m := range entries {
		state, _ := m["state"].(string)
		if into, ok := strings.CutPrefix(state, "merged into "); ok && entries[into] == nil {
			t.Errorf("raid/%s.md is merged into %s, which the register does not hold", name, into)
		}
		if (state == "" || state == "open" || state == "accepted") && (m["probability"] == nil || m["impact"] == nil) {
			t.Errorf("raid/%s.md is live, and has no probability or no impact", name)
		}
	}
}

// Every requirement and every part of one that a card of the plan serves is there, by SE's own reader of the files.
//
// Serves: F31.a, F31.e
func TestCardsServeKnownRequirements(t *testing.T) {
	ids := map[string]bool{}
	for name := range itemsIn(t, "requirements", "item/requirement", nil) {
		p := "requirements/" + name + ".md"
		b, _ := os.ReadFile(filepath.Join(root, p))
		rs := items.Requirements(p, b)
		if len(rs) != 1 || rs[0].ID != name || rs[0].Kind != items.KindRequirement || rs[0].Text == "" {
			t.Fatalf("SE reads %s as %+v", p, rs)
		}
		ids[name] = true
		for _, m := range regexp.MustCompile(`(?:^| )([a-z])\. `).FindAllStringSubmatch(rs[0].Text, -1) {
			ids[name+"."+m[1]] = true
		}
	}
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
