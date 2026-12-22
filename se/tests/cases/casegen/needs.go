package casegen

import (
	"errors"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// The places that say what a generated case needs and which packages are merged, from the root of the repository.
const (
	Plan       = "ch6/i2/plan.md"
	RecordsDir = "ch7/i2/packages" // one design record per package; it reaches the default branch with the package
	// Archived names the packages, one per line, whose record is out of the working tree: Git keeps it.
	Archived = RecordsDir + "/archived.txt"
)

// Open gives, per story ("story-02-start-a-project") and integration test ("IT1"), the packages it needs that are not
// merged. A test with none is due: its cases are written, or red. The needs are the green points of plan.md, and for
// an integration test those that integration.yaml adds.
func Open(r Reader) (map[string][]string, error) {
	plan, err := r.Read(Plan)
	if err != nil {
		return nil, err
	}
	tests, err := r.Read(Integration)
	if err != nil {
		return nil, err
	}
	records, err := r.List(RecordsDir)
	if err != nil {
		return nil, err
	}
	if slices.Contains(records, path.Base(Archived)) {
		b, err := r.Read(Archived)
		if err != nil {
			return nil, err
		}
		for _, id := range strings.Fields(string(b)) {
			records = append(records, id+".md")
		}
	}
	needs := map[string][]string{}
	for _, l := range strings.Split(string(plan), "\n") {
		c := strings.Split(strings.Trim(strings.TrimSpace(l), "|"), " | ")
		if kind := strings.TrimSpace(c[0]); len(c) == 5 && (kind == "integration" || kind == "story") {
			id, _, _ := strings.Cut(strings.TrimSpace(c[1]), " ")
			needs[id] = strings.Split(strings.TrimSpace(c[4]), ", ")
		}
	}
	if len(needs) == 0 {
		return nil, errors.New(Plan + " names no green point: its table has changed")
	}
	var more struct {
		Tests map[string]struct{ Needs []string }
	}
	if err := yaml.Unmarshal(tests, &more); err != nil {
		return nil, err
	}
	for id, t := range more.Tests {
		needs[id] = append(needs[id], t.Needs...)
	}
	out := map[string][]string{}
	for id, ns := range needs {
		out[id] = []string{}
		for _, n := range ns {
			if !slices.Contains(records, n+".md") && !slices.Contains(out[id], n) {
				out[id] = append(out[id], n)
			}
		}
	}
	return out, nil
}

// Due says whether the case of the source line is due by open: every package it needs is merged. A case of a story or
// test that the plan does not know is not due; a new one is planned first (TestEachNeedCanBeMet).
func Due(open map[string][]string, id, source string) bool {
	missing, known := open[needKey(id, source)]
	return known && len(missing) == 0
}

// needKey gives the key in Open of the case of the source line: its story, or its integration test.
func needKey(id, source string) string {
	if name, ok := strings.CutPrefix(source, StoriesDir+"/"); ok {
		return strings.TrimSuffix(name, ".md")
	}
	return id
}
