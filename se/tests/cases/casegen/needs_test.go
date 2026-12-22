package casegen

import (
	"slices"
	"testing"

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
	seed(RecordsDir+"/C3.md", "c\n")
	check("all merged", true, true, true)
	seed(Plan, "no table\n")
	if _, err := Open(tree); err == nil {
		t.Error("a plan with no green point gives no error: then no case would ever be due")
	}
}
