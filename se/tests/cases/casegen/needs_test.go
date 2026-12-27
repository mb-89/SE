package casegen

import (
	"encoding/json"
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/io/files"
)

// A test is due once each package it needs has its design record: the needs of the plan and those that
// integration.yaml adds. A story counts for all its lines.
func TestDueWhenEachNeedIsMerged(t *testing.T) {
	tree := files.NewFake(files.Rules{})
	seed := func(p, s string) {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	seed(Plan, "| Kind | Test | Green point | Round | Needs |\n|---|---|---|---|---|\n| integration | IT1 (C1.a) | B2 | 3 | A1, B2 |\n"+
		"| integration | IT2 (C1.b) | A1 | 1 | A1 |\n| story | story-02-x | B2 | 3 | A1, B2 |\n")
	seed(Integration, "tests:\n  IT1: {serves: C1.a}\n  IT2: {serves: C1.b, needs: [C3]}\n")
	seed(RecordsDir+"/A1.md", "a\n")
	check := func(when string, it1, it2, story bool) {
		t.Helper()
		open, err := Open(tree)
		if err != nil {
			t.Fatal(err)
		}
		got := []bool{Due(open, "IT1", Integration), Due(open, "IT2", Integration), Due(open, "S2.u1.e1", StoriesDir+"/story-02-x.md"),
			Due(open, "IT9", Integration)}
		if want := []bool{it1, it2, story, false}; !slices.Equal(got, want) {
			t.Errorf("%s: due %v, want %v; open %v", when, got, want, open)
		}
	}
	check("A1 merged", false, false, false)
	seed(RecordsDir+"/B2.md", "b\n")
	check("A1 and B2 merged", true, false, true)
	seed(Archived, "C3\nD4\n") // a record that left the working tree counts as well
	check("all merged", true, true, true)
	seed(Plan, "no table\n")
	if _, err := Open(tree); err == nil {
		t.Error("a plan with no green point gives no error: then no case would ever be due")
	}
}

// se: reads ../i2/*.json ../../../../ch6/i2/packages.yaml ../../../../ch6/i2/integration.yaml ../../../../ch6/i2/plan.md ../../../../ch7/i2/packages/*

// Every generated case can turn red one day: the plan knows its story or test, and packages.yaml plans each package it
// waits for. A story in unplanned has no package: when the plan gets its row, it goes from the list.
func TestEachNeedCanBeMet(t *testing.T) {
	unplanned := map[string]string{
		"story-03.3-let-the-flow-go-on":          "no package made it: each of its cases runs",
		"story-16-use-a-tool-with-or-without-se": "no package of packages.yaml serves F65 to F67 yet",
	}
	disk := files.Real{Root: "../../../.."}
	open, err := Open(disk)
	if err != nil {
		t.Fatal(err)
	}
	b, err := disk.Read("ch6/i2/packages.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var plan struct {
		Groups map[string]struct{ Packages map[string]any }
	}
	if err := yaml.Unmarshal(b, &plan); err != nil {
		t.Fatal(err)
	}
	planned := map[string]bool{}
	for _, g := range plan.Groups {
		for p := range g.Packages {
			planned[p] = true
		}
	}
	for key, missing := range open {
		for _, p := range missing {
			if !planned[p] {
				t.Errorf("%s waits for %s, which packages.yaml does not plan: its cases are never due", key, p)
			}
		}
		if unplanned[key] != "" {
			t.Errorf("%s is in %s now: take it from the list unplanned", key, Plan)
		}
	}
	tables, err := disk.List(TablesDir)
	if err != nil || len(tables) == 0 {
		t.Fatalf("%q %v", tables, err)
	}
	for _, n := range tables {
		b, err := disk.Read(TablesDir + "/" + n)
		if err != nil {
			t.Fatal(err)
		}
		var cases []struct{ ID, Source string }
		if err := json.Unmarshal(b, &cases); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		for _, c := range cases {
			if key := needKey(c.ID, c.Source); open[key] == nil && unplanned[key] == "" {
				t.Errorf("%s: %s has no row in %s: the case is never due", c.ID, key, Plan)
			}
		}
	}
}
