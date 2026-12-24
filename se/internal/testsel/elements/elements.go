// Package elements compares the code of a project with its elements: who may use whom, and which file belongs to which.
package elements

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
)

// Rule is the rule of code that differs from the elements.
const Rule = string(errid.BuildDeparts)

// Element is one element of the project: its id, the paths of its code that are there, and the elements that it may use.
type Element struct {
	ID          string
	Paths, Uses []string
}

// Use says that the code in the folder From imports the code in the folder To.
type Use struct{ From, To string }

// Departures gives what differs from the elements els of the step (its id) whose output is in the folder in: a use that
// no element allows, and a code file that belongs to no element. files are the code files, uses the uses of the code.
func Departures(step, in string, els []Element, files []string, uses []Use) []api.Finding {
	found := func(p, cause, remedy string) api.Finding {
		return api.Finding{Rule: Rule, Path: p, Severity: "error", Cause: cause, Remedy: remedy + in + " and run se " + step}
	}
	var out []api.Finding
	said := map[Use]bool{}
	uses = slices.Clone(uses)
	slices.SortFunc(uses, func(a, b Use) int { return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To)) })
	for _, u := range uses {
		from, to := ofFolder(els, files, u.From), ofFolder(els, files, u.To)
		if from == nil || to == nil || from.ID == to.ID || slices.Contains(from.Uses, to.ID) || said[u] {
			continue
		}
		said[u] = true
		out = append(out, found(u.From, fmt.Sprintf("forbidden dependency: %s imports %s (%s may not use %s)", u.From, u.To, from.ID, to.ID),
			"change the code, or change "+from.ID+" in "))
	}
	lost := lostFiles(els, files)
	for _, p := range lost {
		out = append(out, found(p, p+" belongs to no element of "+step, "move it, or name it in the Files of an element in "))
	}
	for _, e := range els {
		if len(lost) > 0 && len(e.Paths) == 0 {
			out = append(out, found(in, e.ID+" names no code that is there", "correct the Files of "+e.ID+" in "))
		}
	}
	slices.SortStableFunc(out, func(a, b api.Finding) int { return cmp.Compare(a.Path, b.Path) })
	return out
}

// holds gives the length of the path of the element that holds the file or folder p, the longest one; -1 for none.
func (e Element) holds(p string) int {
	n := -1
	for _, o := range e.Paths {
		switch {
		case o == ".":
			n = max(n, 0)
		case p == o || strings.HasPrefix(p, o+"/"):
			n = max(n, len(o))
		}
	}
	return n
}

// Of gives the element with the longest path that holds p; nil for none.
func Of(els []Element, p string) *Element {
	var best *Element
	n := -1
	for i, e := range els {
		if l := e.holds(p); l > n {
			best, n = &els[i], l
		}
	}
	return best
}

// ofFolder gives the element of the Go package in the folder dir: the one that all its files belong to, else the one that
// holds the folder.
func ofFolder(els []Element, files []string, dir string) *Element {
	var of *Element
	for _, f := range files {
		if path.Dir(f) != dir || path.Ext(f) != ".go" {
			continue
		}
		e := Of(els, f)
		if e == nil || of != nil && of != e {
			return Of(els, dir)
		}
		of = e
	}
	return cmp.Or(of, Of(els, dir))
}

// lostFiles gives the files that no element holds, in order. A folder with two or more code files, all of them such ones,
// stands for them, with a "/" at its end.
func lostFiles(els []Element, files []string) []string {
	all, none := map[string]int{}, map[string]int{} // per folder: its code files, and those of no element
	var lost []string
	for _, f := range files {
		no := Of(els, f) == nil
		if no {
			lost = append(lost, f)
		}
		for d := path.Dir(f); d != "."; d = path.Dir(d) {
			all[d]++
			if no {
				none[d]++
			}
		}
	}
	for i, f := range lost {
		for d := path.Dir(f); d != "." && none[d] == all[d]; d = path.Dir(d) {
			if all[d] > 1 {
				lost[i] = d + "/"
			}
		}
	}
	slices.Sort(lost)
	return slices.Compact(lost)
}
