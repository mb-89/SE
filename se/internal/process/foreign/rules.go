// Package foreign reads the house rules of a project that is not SE's, and states them for the agent (F13.a). It reads
// only what IF9 lists, and writes nothing (Q3.b).
package foreign

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
)

// Tree is what the reader needs of the files port (C36): the names in a folder. It opens no file.
type Tree interface {
	List(dir string) ([]string, error)
}

// History is what the reader needs of the version control port (C37).
type History interface {
	Newest(ref string, n int) ([]sio.Commit, error)
	Branches() ([]string, error)
}

// AgentFiles are the files with rules for an agent.
func AgentFiles() []string {
	return []string{"AGENTS.md", "CLAUDE.md", ".github/copilot-instructions.md"}
}

// GuideDirs are the folders in which a Git forge looks for a guide of contribution, a file CONTRIBUTING*.
func GuideDirs() []string { return []string{".", ".github", "docs"} }

// InIF9 says whether IF9 allows the read of p: an agent file, a guide, or a folder of guides.
func InIF9(p string) bool { return slices.Contains(GuideDirs(), p) || written(p) }

// written says whether the file p holds written rules.
func written(p string) bool {
	return slices.Contains(AgentFiles(), p) ||
		slices.Contains(GuideDirs(), path.Dir(p)) && strings.HasPrefix(strings.ToUpper(path.Base(p)), "CONTRIBUTING")
}

// Rules are the house rules of a project.
type Rules struct {
	Written      []string // the files with written rules
	Conventional bool     // the subjects have the form type(scope): subject
	SubjectMax   int      // the length that nine of ten subjects keep; 0: no history
	Trailers     []string // the trailers that at least half of the commits carry
	Examples     []string // the newest subjects
	Branches     []string // the prefixes that at least two branches share, such as feature/
}

// newest is how many commits show the style of the history.
const newest = 50

// conventional is the subject of a conventional commit.
var conventional = regexp.MustCompile(`^[a-z]+(\([^)]*\))?!?: `)

// Read reads the house rules of the project of t and h; h is nil in no Git repository. A project with none gives none.
// The error names each read that failed; the rules hold what the others gave.
func Read(t Tree, h History) (Rules, error) {
	var r Rules
	var failed []error
	for _, dir := range GuideDirs() {
		names, err := t.List(dir)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			failed = append(failed, fmt.Errorf("%s: %w", dir, err))
		}
		for _, n := range slices.Sorted(slices.Values(names)) {
			if p := path.Join(dir, n); written(p) {
				r.Written = append(r.Written, p)
			}
		}
	}
	if h == nil {
		return r, errors.Join(failed...)
	}
	cs, err := h.Newest("HEAD", newest)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		failed = append(failed, err)
	}
	r.commits(cs)
	bs, err := h.Branches()
	if err != nil {
		failed = append(failed, err)
	}
	count := map[string]int{}
	for _, b := range bs {
		if p, _, ok := strings.Cut(b, "/"); ok {
			count[p+"/"]++
		}
	}
	r.Branches = atLeast(count, 2)
	return r, errors.Join(failed...)
}

// commits reads the style of the commits cs, the newest first.
func (r *Rules) commits(cs []sio.Commit) {
	if len(cs) == 0 {
		return
	}
	var lengths []int
	form, trailers := 0, map[string]int{}
	for i, c := range cs {
		subject, _, _ := strings.Cut(c.Message, "\n")
		if i < 3 {
			r.Examples = append(r.Examples, subject)
		}
		lengths = append(lengths, len([]rune(subject)))
		if conventional.MatchString(subject) {
			form++
		}
		keys := map[string]bool{}
		for _, t := range c.Trailers {
			keys[t.Key] = true
		}
		for k := range keys {
			trailers[k]++
		}
	}
	slices.Sort(lengths)
	r.SubjectMax = lengths[(len(lengths)*9+9)/10-1]
	r.Conventional = form*10 >= len(cs)*8
	r.Trailers = atLeast(trailers, (len(cs)+1)/2)
}

// atLeast gives the keys that count n or more, sorted.
func atLeast(count map[string]int, n int) []string {
	maps.DeleteFunc(count, func(_ string, c int) bool { return c < n })
	return slices.Sorted(maps.Keys(count))
}

// Text states the rules for the agent. It names the files and never copies them: the harness loads its own agent file.
func (r Rules) Text() string {
	lines := []string{"This project is foreign. Its house rules come first, over SE's guidance."}
	if len(r.Written) > 0 {
		lines = append(lines, "Read and follow "+strings.Join(r.Written, ", ")+".")
	}
	if r.SubjectMax > 0 {
		var style []string
		if r.Conventional {
			style = append(style, "type(scope): subject")
		}
		style = append(style, fmt.Sprintf("up to %d characters", r.SubjectMax))
		if len(r.Trailers) > 0 {
			style = append(style, "with the trailer "+strings.Join(r.Trailers, " and "))
		}
		var quoted []string
		for _, e := range r.Examples {
			quoted = append(quoted, `"`+e+`"`)
		}
		lines = append(lines, "Write a commit subject as the history does: "+strings.Join(style, ", ")+", such as "+strings.Join(quoted, ", ")+".")
	}
	if len(r.Branches) > 0 {
		lines = append(lines, "Name a branch as the others: "+strings.Join(r.Branches, ", ")+".")
	}
	return strings.Join(append(lines, "Follow the style that the code shows."), "\n")
}
