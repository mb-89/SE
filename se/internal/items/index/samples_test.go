package index

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/testkit/golden"
)

// samples gives the sample items of SET1.5 by name: right and wrong ones of each item template of SE.
func samples(t *testing.T) map[string]string {
	t.Helper()
	file := func(name string) string {
		b, err := os.ReadFile("../../sedoc/testdata/items/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	edit := func(text string, pairs ...string) string {
		for i := 0; i < len(pairs); i += 2 {
			if !strings.Contains(text, pairs[i]) {
				t.Fatalf("a sample has no %q", pairs[i])
			}
			text = strings.Replace(text, pairs[i], pairs[i+1], 1)
		}
		return text
	}
	named := func(text, template string) string { return edit(text, "---\n", "---\ntemplate: "+template+"\n") }
	in, out := named(file("input.md"), "designinput"), named(file("output.md"), "DesignInput")
	f44, q13 := file("F44.md"), file("Q13.md")
	step := "---\nid: S1\ntitle: Build\ntemplate: stepitem\nrole: builder\nsipoc:\n  suppliers: [designer]\n  inputs: []\n  process: build it\n  outputs: [a part]\n  customers: []\n---\n"
	plain := "---\nid: X1\ntitle: One\ntemplate: item\nstatus: done\ntags: [a, b]\n---\nText.\n"
	sipoc := "---\ntemplate: sipoc\nsuppliers: [a]\ninputs: [b]\nprocess: do\noutputs: [c]\ncustomers: [d]\n---\n"
	part := "---\ntemplate: part\nlead: a\noutline: b\nsections: {}\n---\n"
	section := edit(out[strings.Index(out, "## Design output"):], "## Design output", "")
	output := "---\ntemplate: designoutput\n" + strings.TrimLeft("lead: \"Outcome: x\"\noutline: \"For the person\\nTime\"\nsections:\n  For the person: {lead: x, outline: \"\", sections: {}}\n  Time: {lead: \"**Work:** 1 **Overhead:** 1 **Lost:** 1\", outline: \"\", sections: {}}\n", "\n") + "---\n"
	if section == "" {
		t.Fatal("output.md has no design output")
	}
	return map[string]string{
		"input":               in,
		"input-no-estimate":   edit(in, "estimate_min: 120\n", ""),
		"input-estimate-text": edit(in, "estimate_min: 120\n", "estimate_min: long\ncolor: red\n"),
		"input-estimate-zero": edit(in, "estimate_min: 120\n", "estimate_min: 0\n"),
		"input-no-outcome":    edit(in, "\nOutcome: ", "\nThe outcome: "),
		"input-person-late":   edit(in, "## For the person\n", "## Decisions first\n\nText.\n\n## For the person\n"),
		"input-no-tests":      edit(in, "## Tests\n", "## Trials\n"),
		"input-no-serves":     edit(in, "serves: [F56.b, F56.c]", "serves: []"),
		"input-empty":         "---\nid: X2\ntemplate: designinput\n---\n",
		"output":              out,
		"output-no-person":    edit(out, "### For the person\n\n- The three templates", "### Summary\n\n- The three templates"),
		"output-no-time":      edit(out, "### Time\n", "### Times\n"),
		"output-time-early":   edit(out, "- **Lost:** 5 min.\n", "- **Lost:** 5 min.\n\n### After\n\nMore.\n"),
		"output-no-lost":      edit(out, "- **Lost:** 5 min.\n", ""),
		"designoutput":        output,
		"designoutput-wrong":  edit(output, "Outcome: x", "x", "  Time:", "  Times:"),
		"F44":                 f44,
		"F44-old-mark":        edit(f44, "template: requirement\n", "template: Requirement@708ee71f\n"),
		"F44-three":           edit(f44, "kind: functional", "kind: 7\ncolour: red", "why: Each", "whys: Each"),
		"F44-facet-method":    edit(f44, "methods: [inspection, test]", "methods: [guess]"),
		"F44-facet-field":     edit(f44, "    name: Derive\n", "    name: Derive\n    note: x\n"),
		"F44-facet-no-check":  edit(f44, "    text: each item a person reviews has one home\n    verification:\n      methods: [inspection, test]\n      pass: \"Inspection; test: a commit that adds a derived file is refused\"\n", "    text: each item a person reviews has one home\n"),
		"F44-facet-text":      edit(f44, "why: Each", "adds2: 1\nwhy: Each", "facets:\n", "facets:\n  - d\n"),
		"F44-no-facets":       regexp.MustCompile(`(?s)facets:.*\nwhy`).ReplaceAllString(f44, "facets: []\nwhy"),
		"F44-phase-number":    edit(f44, `phases: ["5a"]`, `phases: ["5a", 6]`),
		"F44-phase-no-list":   edit(f44, `phases: ["5a"]`, `phases: 5a`),
		"F44-draft":           edit(f44, "status: review", "status: draft"),
		"F44-no-status":       edit(f44, "status: review\n", ""),
		"F44-wrong-id":        edit(f44, "id: F44", "id: F44a"),
		"F44-text-behind-id":  edit(f44, "id: F44", "id: F44 old"),
		"F44-no-title":        edit(f44, "title: Templates", "title: \"\""),
		"F44-empty":           "---\nid: F99\ntemplate: requirement\n---\n",
		"Q13":                 q13,
		"Q13-text-below":      q13 + "\nA note below.\n",
		"step":                step,
		"step-no-outputs":     edit(step, "outputs: [a part]", "outputs: []"),
		"step-role":           edit(step, "role: builder", "role: cook"),
		"step-sipoc-field":    edit(step, "  inputs: []\n", "  inputs: []\n  colour: red\n"),
		"step-sipoc-short":    edit(step, "  inputs: []\n", "", "  customers: []\n", ""),
		"step-sipoc-lists":    edit(step, "  suppliers: [designer]\n", "", "  process: build it\n  outputs: [a part]\n", ""),
		"step-no-sipoc":       regexp.MustCompile(`(?s)sipoc:.*---`).ReplaceAllString(step, "---"),
		"step-sipoc-text":     regexp.MustCompile(`(?s)sipoc:.*---`).ReplaceAllString(step, "sipoc: x\n---"),
		"step-text-behind-id": edit(step, "id: S1", "id: S1 old"),
		"item":                plain,
		"item-three":          edit(plain, "title: One", "title: 7\ncolor: red", "id: X1\n", ""),
		"item-status":         edit(plain, "status: done", "status: parked"),
		"item-tags":           edit(plain, "tags: [a, b]", "tags: [a, 7]"),
		"item-no-status":      edit(plain, "status: done\n", ""),
		"sipoc":               sipoc,
		"sipoc-wrong":         edit(sipoc, "suppliers: [a]", "suppliers: []", "process: do\n", "process: \"\"\n"),
		"part":                part,
		"part-wrong":          edit(part, "lead: a\n", "", "outline: b", "outline: 3"),
		"nosuch":              "---\nid: A1\ntemplate: nosuch\n---\n",
	}
}

// T (SET1.5, F44.d): the sample items have the findings that they had before the item templates moved to se-std: the same
// rule, field, line and words. Three things differ: text behind the ID of a step is an error now, an ID is told with the
// form of the parent too, for a child only narrows, and a list that is left out is told as the list, not as its first element.
func TestSameFindingsThroughTheGate(t *testing.T) {
	const file = "testdata/item-findings.golden"
	w := newWorld(t)
	all := samples(t)
	for name, text := range all {
		w.seed("docs/"+name+".md", text)
	}
	w.commit()
	x, _ := w.start()
	rep := sampleReporter(t, w)
	fs, _ := watchWith(t, w, x, rep).findings()
	byItem := map[string][]string{}
	for _, id := range ids(fs) {
		f := fs[id]
		if strings.HasPrefix(id, string(errid.ItemsFieldValue)) || strings.HasPrefix(id, string(errid.ItemsFieldUnknown)) || strings.HasPrefix(id, string(errid.ItemsFieldMissing)) || strings.HasPrefix(id, string(errid.ItemsTemplateUnknown)) || strings.HasPrefix(id, string(errid.ItemsFacet)) {
			q5(t, f)
			name := strings.TrimSuffix(strings.TrimPrefix(f.Path, "docs/"), ".md")
			byItem[name] = append(byItem[name], fmt.Sprintf("  %s, line %d\n    cause: %s\n    expectation: %s\n    remedy: %s\n", id, f.Line, f.Cause, f.Expectation, f.Remedy))
		}
	}
	var b strings.Builder
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for n := range all {
			if !yield(n) {
				return
			}
		}
	}) {
		b.WriteString(name + "\n" + strings.Join(byItem[name], ""))
	}
	if golden.Renew() {
		if err := os.WriteFile(file, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	g, o := strings.Split(b.String(), "\n"), strings.Split(strings.ReplaceAll(string(want), "\r\n", "\n"), "\n")
	for i := range max(len(g), len(o)) {
		if i >= len(g) || i >= len(o) || g[i] != o[i] {
			at := func(l []string) string { return strings.Join(l[min(i, len(l)):min(i+4, len(l))], "\n") }
			t.Fatalf("line %d of %s:\n%s\nand the check gives\n%s\nremedy: %s", i+1, file, at(o), at(g), golden.Remedy(t))
		}
	}
}

func sampleReporter(t *testing.T, w *world) *Reporter {
	t.Helper()
	rep := NewReporter(w.port, w.tree)
	return rep
}

// SET1.5 (Q17.a): an item is checked against the project's own template of the name, which starts from the one of SE. A
// template there that cannot be used is a finding of each item that names it, with the reason.
func TestItemOfAProjectsOwnTemplate(t *testing.T) {
	const cue = "template: {name: \"requirement\", version: \"1.0.0\", extends: \"se-std/item/requirement\"}\n\n#Requirement: open & {\n\towner!: string & !=\"\"\n}\n"
	for what, c := range map[string]struct{ cue, id, cause string }{
		"one more field": {cue, string(errid.ItemsFieldMissing) + "@docs/F44.md#owner", "owner is missing; the template Requirement requires it"},
		"a wrong one":    {strings.Replace(cue, "owner!: string & !=\"\"", "why: int", 1), string(errid.ItemsTemplateUnknown) + "@docs/F44.md", "contradicts"},
	} {
		w := newWorld(t)
		w.seed("docs/F44.md", samples(t)["F44"])
		w.seed("templates/module.yaml", "templates:\n  data: [requirement]\n")
		w.seed("templates/requirement/content.cue", c.cue)
		w.commit()
		x, _ := w.start()
		rep := NewReporter(w.port, w.tree)
		r := watchWith(t, w, x, rep)
		fs, _ := r.findings()
		if !slices.Equal(ids(fs), []string{c.id}) || !strings.Contains(fs[c.id].Cause, c.cause) {
			t.Errorf("%s: %v; want %s with %q", what, fs, c.id, c.cause)
			continue
		}
		q5(t, fs[c.id])
		w.seed("templates/module.yaml", "templates:\n  data: []\n") // the project takes its template away
		if err := rep.Index(x); err != nil {
			t.Fatal(err)
		}
		if fs, _ := r.findings(); len(fs) != 0 {
			t.Errorf("%s, taken away: %v; want no finding", what, ids(fs))
		}
	}
}
