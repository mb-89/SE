package checks

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// The answer of a check with more findings than a reader takes in: a count for each rule in place of a list. A project that
// lived without SE has hundreds at its first check.

const (
	maxListed   = 50 // up to so many findings are all listed
	maxExamples = 3  // of each rule, from different files
	maxFolders  = 6  // of each rule, those with the most findings
)

// noItem starts the remedy of the code of a project that holds no item. It marks these findings: they are one (fold).
const noItem = "write the first item: "

// storyPage is an item that needs none above it, so whoever writes it gets no next finding: a story is the top of the trace.
const storyPage = "a page such as docs/stories/S1.md with the front matter id: S1 and kind: story, which says what somebody wants"

// firstOf says whether f is one of the findings for the code of a project that holds no item.
func firstOf(f Finding) bool { return strings.HasPrefix(f.Remedy, noItem) }

// codePath is the path of the one finding for all code of a project with no item.
const codePath = "the code"

// fold makes the findings of the code of a project with no item one finding, with their count: they have one cause and one
// remedy, and each file with a finding of its own would hide the rest.
func (r *Result) fold() {
	var one *Finding
	n := 0
	r.Found = slices.DeleteFunc(slices.Clone(r.Found), func(f Finding) bool {
		if !firstOf(f) || f.Path == codePath {
			return f.Path == codePath
		}
		if n++; one == nil {
			one = &Finding{Rule: f.Rule, Severity: f.Severity, Path: codePath, Remedy: f.Remedy, Cause: f.Path}
		}
		return true
	})
	if one == nil {
		return
	}
	one.Cause = fmt.Sprintf("the project has no item, so nothing says what its code is for: %s with no serves line, such as %s",
		counted(n, "1 code file", "%d code files"), one.Cause)
	r.Found = append(r.Found, *one)
}

// folded gives the one finding of the code as it is kept; with none, what was kept goes.
func (r Result) folded() (keptFile, error) {
	r.fold()
	fs, err := ShapeAll(slices.DeleteFunc(r.Found, func(f Finding) bool { return f.Path != codePath }))
	return keptFile{p: codePath, shaped: fs}, err
}

// alone gives the findings that are kept with their own file.
func alone(fs []Finding) []Finding {
	return slices.DeleteFunc(slices.Clone(fs), firstOf)
}

// grouped gives the findings by rule, the most frequent first: the count, some examples, the folders with the most, and how
// to work them off. "" when they are few, or all of one file: then a list says more.
func grouped(found []Finding) string {
	type kind struct{ rule, severity string } // the old places of a rule can be warnings beside its errors
	by := map[kind][]Finding{}
	files := map[string]bool{}
	for _, f := range found {
		k := kind{f.Rule, f.Severity}
		by[k], files[f.Path] = append(by[k], f), true
	}
	if len(found) <= maxListed || len(files) == 1 {
		return ""
	}
	rules := slices.SortedFunc(maps.Keys(by), func(a, b kind) int {
		return cmp.Or(len(by[b])-len(by[a]), strings.Compare(a.rule, b.rule), strings.Compare(a.severity, b.severity))
	})
	var out []string
	next := ""
	for _, k := range rules {
		id, fs := k.rule, by[k]
		in := map[string]bool{}
		var examples []Finding
		for _, f := range fs {
			if !in[f.Path] && len(examples) < maxExamples {
				examples = append(examples, f)
			}
			in[f.Path] = true
		}
		head := fmt.Sprintf("%d %s %s", len(fs), id, k.severity)
		if len(in) > 1 {
			head += fmt.Sprintf(" in %d files", len(in))
		}
		out = append(out, head+"; se help "+id+" says why")
		for _, l := range lines(examples) {
			out = append(out, "  "+l)
		}
		if most := folders(fs); len(most) > 1 {
			var each []string
			for _, m := range most {
				each = append(each, fmt.Sprintf("%s %d", m.path, m.n))
			}
			out = append(out, "  where: "+strings.Join(capped(each, maxFolders, "and %d more places"), ", "))
			if next == "" {
				next = id + " " + most[len(most)-1].path // the smallest place of the most frequent rule: a start that ends soon
			}
		}
	}
	if next == "" {
		next = rules[0].rule
	}
	return strings.Join(append(out,
		fmt.Sprintf("work them off one rule or one folder at a time: se check <rule>, se check <folder> or se check <rule> <folder> lists them all when they are at most %d; for example: se check %s", maxListed, next),
		"a push checks only the files that it changes, each as a whole: an error in one of them stops it, a warning does not",
		"a release needs every finding closed, the warnings too"), "\n")
}

// counted gives a count in words: one for 1, else many, which holds the number.
func counted(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return fmt.Sprintf(many, n)
}

// capped gives the first most of the texts all, and more with the number of the others.
func capped(all []string, most int, more string) []string {
	if n := len(all) - most; n > 0 {
		return append(slices.Clone(all[:most]), fmt.Sprintf(more, n))
	}
	return all
}

// with gives list with each of more that it does not hold yet.
func with[T comparable](list []T, more ...T) []T {
	for _, v := range more {
		if !slices.Contains(list, v) {
			list = append(list, v)
		}
	}
	return list
}

// placeCount is a file or a folder, and how many findings it holds.
type placeCount struct {
	path string
	n    int
}

// folders gives the places below the folder that holds all of fs, those with the most findings first.
func folders(fs []Finding) []placeCount {
	top := path.Dir(fs[0].Path)
	for _, f := range fs {
		for top != "." && !strings.HasPrefix(f.Path, top+"/") {
			top = path.Dir(top)
		}
	}
	n := map[string]int{}
	for _, f := range fs {
		rest := strings.TrimPrefix(f.Path, top+"/")
		first, _, _ := strings.Cut(rest, "/")
		n[path.Join(top, first)]++
	}
	var out []placeCount
	for p, c := range n {
		out = append(out, placeCount{p, c})
	}
	slices.SortFunc(out, func(a, b placeCount) int { return cmp.Or(b.n-a.n, strings.Compare(a.path, b.path)) })
	return out
}
