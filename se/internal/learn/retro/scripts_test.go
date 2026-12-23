package retro

import (
	"slices"
	"strings"
	"testing"
)

// F22.i: each script gets exactly one disposition, in the order of the paths, whatever the order they come in.
// serves: F22.i
func TestEachScriptHasOneDisposition(t *testing.T) {
	in := []Script{
		{Path: "docs/scripts/work-LN-9/sum.py", Work: []string{"work-LN-9"}, Output: true},
		{Path: "docs/scripts/work-LN-3/count.py", Work: []string{"work-LN-3", "work-LN-9"}},
		{Path: "docs/scripts/work-LN-9/look.sh", Work: []string{"work-LN-9"}},
	}
	want := []string{
		"docs/scripts/work-LN-3/count.py promote 2 pieces of work ran it: work-LN-3, work-LN-9",
		"docs/scripts/work-LN-9/look.sh drop it kept no output, so it is no evidence",
		"docs/scripts/work-LN-9/sum.py freeze one piece of work ran it, and its output is beside it",
	}
	for range 2 {
		var got []string
		for _, d := range Dispositions(in) {
			got = append(got, strings.Join([]string{d.Path, string(d.Disposition), d.Reason}, " "))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q", got)
		}
		slices.Reverse(in)
	}
	if got := Dispositions(nil); got != nil {
		t.Errorf("no script: %v", got)
	}
}

// Each script is a finding of the report with the act that the yes of the person starts; with no script there is no class.
func TestTheReportNamesEachScript(t *testing.T) {
	of := func(r Report) []Finding {
		for _, c := range Classes(r) {
			if c.Name == scriptsClass {
				return c.Findings
			}
		}
		return nil
	}
	if fs := of(Report{}); fs != nil {
		t.Errorf("no script: %v", fs)
	}
	fs := of(Report{Scripts: []Script{{Path: "docs/scripts/d/a.py"}, {Path: "docs/scripts/d/b.py", Output: true}}})
	if len(fs) != 2 || fs[0].Action != "on your yes, drop it: `git rm docs/scripts/d/a.py`" || !strings.HasPrefix(fs[1].Action, "on your yes, freeze it: ") || fs[1].What != "`docs/scripts/d/b.py`" {
		t.Errorf("%+v", fs)
	}
}
