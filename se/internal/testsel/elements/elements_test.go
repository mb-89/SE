package elements

import (
	"slices"
	"strings"
	"testing"
)

// causes gives the path and the cause of each departure.
func causes(els []Element, files []string, uses []Use) []string {
	var out []string
	for _, f := range Departures("5.5", "ch5/element-structure/", els, files, uses) {
		out = append(out, f.Path+": "+f.Cause)
	}
	return out
}

// F57.f: the comparison names each use that no element allows and each file of no element, and nothing in a clean project.
func TestDeparturesAreNamed(t *testing.T) {
	els := []Element{{"E2", []string{"src/report"}, []string{"E3"}}, {"E3", []string{"src/bill"}, nil}, {"E5", []string{"src/billing", "src/main.go"}, []string{"E2", "E3"}}}
	files := []string{"src/bill/a.go", "src/billing/b.go", "src/main.go", "src/report/print.go"}
	allowed := []Use{{"src/report", "src/bill"}, {"src", "src/report"}, {"src/billing", "src/billing/in"}}
	for _, c := range []struct {
		name  string
		els   []Element
		files []string
		uses  []Use
		want  []string
	}{
		{"clean", els, files, allowed, nil},
		{"a use and a file", els, append([]string{"src/util/x.go"}, files...), append([]Use{{"src/report", "src/billing"}, {"src/report", "src/billing"}}, allowed...),
			[]string{"src/report: forbidden dependency: src/report imports src/billing (E2 may not use E5)",
				"src/util/x.go: src/util/x.go belongs to no element of 5.5"}},
		{"the file at the top names its folder", els, files, []Use{{"src/bill", "src"}},
			[]string{"src/bill: forbidden dependency: src/bill imports src (E3 may not use E5)"}},
		{"a whole folder once", els, append([]string{"lib/a/x.go", "lib/b/y.py", "tool.py"}, files...), nil,
			[]string{"lib/: lib/ belongs to no element of 5.5", "tool.py: tool.py belongs to no element of 5.5"}},
		{"one wrong path", append([]Element{{ID: "E1"}}, els...), append([]string{"src/util/x.go"}, files...), nil,
			[]string{"ch5/element-structure/: E1 names no code that is there", "src/util/x.go: src/util/x.go belongs to no element of 5.5"}},
		{"an element that is not built yet", append([]Element{{ID: "E1"}}, els...), files, nil, nil},
		{"the longest path wins", []Element{{"E1", []string{"."}, nil}, {"E2", []string{"src/report"}, nil}}, files, []Use{{"src/report", "src/bill"}},
			[]string{"src/report: forbidden dependency: src/report imports src/bill (E2 may not use E1)"}},
	} {
		if got := causes(c.els, c.files, c.uses); !slices.Equal(got, c.want) {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
		}
	}
	if f := Departures("5.5", "ch5/element-structure/", els, files, []Use{{"src/report", "src/billing"}}); f[0].Remedy != "change the code, or change E2 in ch5/element-structure/ and run se 5.5" {
		t.Errorf("%s", f[0].Remedy)
	}
}
