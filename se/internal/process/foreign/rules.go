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

	sio "se/internal/io/port"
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

// GuideDirs are the folders in which a Git forge looks for a guide of contribution (guides).
func GuideDirs() []string { return []string{".", ".github", "docs"} }

// written says whether the file p holds written rules.
func written(p string) bool {
	return slices.Contains(AgentFiles(), p) ||
		slices.Contains(GuideDirs(), path.Dir(p)) && slices.ContainsFunc(guides(), func(g string) bool { return strings.HasPrefix(strings.ToUpper(path.Base(p)), g) })
}

// guides are how the names of the files begin in which projects write how to work on them.
func guides() []string {
	return []string{"CONTRIBUTING", "HACKING", "DEVELOPING", "DEVELOPMENT", "STYLEGUIDE", "STYLE_GUIDE", "CODING_STYLE", "PULL_REQUEST_TEMPLATE"}
}

// Rules are the house rules of a project.
type Rules struct {
	Written      []string // the files with written rules
	Conventional bool     // the subjects have the form type(scope): subject
	SubjectMax   int      // the length that nine of ten subjects keep; 0: too few to tell
	Trailers     []string // the trailers that a person puts on nearly each commit (trailers)
	Examples     []string // the newest subjects
	Branches     []string // the prefixes that at least two branches share, such as feature/
}

// newest is how many commits show the style of the history.
const newest = 50

// conventional is the subject of a conventional commit. Its types are a closed list: "pump: ..." names a part of the project.
var conventional = regexp.MustCompile(`^(build|chore|ci|docs|feat|fix|perf|refactor|revert|style|test)(\([^)]*\))?!?: `)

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
	var lengths []int
	form := 0
	for i, c := range cs {
		subject, _, _ := strings.Cut(c.Message, "\n")
		if i < 3 {
			r.Examples = append(r.Examples, subject)
		}
		lengths = append(lengths, len([]rune(subject)))
		if conventional.MatchString(subject) {
			form++
		}
	}
	if len(cs) < fewest { // the examples show what there is; it is no habit yet
		return
	}
	slices.Sort(lengths)
	r.SubjectMax = lengths[(len(lengths)*9+9)/10-1]
	r.Conventional = form*10 >= len(cs)*8
	r.Trailers = trailers(cs)
}

// byATool is the subject of a merge or a release: a tool writes it, with trailers of its own.
var byATool = regexp.MustCompile(`^(?i:merge|integrate|release|bump|revert)\b`)

// fewest is how many commits show a habit.
const fewest = 5

// trailers gives the trailers for a person's next commit: three of four of their commits carry them. A key whose value
// is another one on most commits, such as Change-Id, is none, and neither is one that an agent's session sets itself.
func trailers(cs []sio.Commit) []string {
	made, count, values := 0, map[string]int{}, map[string]map[string]bool{}
	for _, c := range cs {
		if byATool.MatchString(c.Message) {
			continue
		}
		made++
		seen := map[string]bool{}
		for _, t := range c.Trailers {
			if !seen[t.Key] {
				seen[t.Key] = true
				count[t.Key]++
			}
			if values[t.Key] == nil {
				values[t.Key] = map[string]bool{}
			}
			values[t.Key][t.Value] = true
		}
	}
	if made < fewest {
		return nil
	}
	maps.DeleteFunc(count, func(k string, n int) bool {
		key := strings.ToLower(k)
		return len(values[k])*2 > n || key == "co-authored-by" || strings.HasSuffix(key, "-session")
	})
	return atLeast(count, (made*3+3)/4)
}

// atLeast gives the keys that count n or more, sorted.
func atLeast(count map[string]int, n int) []string {
	maps.DeleteFunc(count, func(_ string, c int) bool { return c < n })
	return slices.Sorted(maps.Keys(count))
}

// Text states the rules for the agent, and what the project gets (Output). It names the files and never copies them: the harness loads its own agent file.
func (r Rules) Text() string {
	lines := []string{"This project is foreign. Its house rules come first, over SE's guidance."}
	if len(r.Written) > 0 {
		lines = append(lines, "Read and follow "+strings.Join(r.Written, ", ")+".")
	}
	if len(r.Examples) > 0 {
		var style []string
		if r.Conventional {
			style = append(style, "type(scope): subject")
		}
		if r.SubjectMax > 0 {
			style = append(style, fmt.Sprintf("up to %d characters", r.SubjectMax))
		}
		if len(r.Trailers) > 0 {
			style = append(style, "with the trailer "+strings.Join(r.Trailers, " and "))
		}
		var quoted []string
		for _, e := range r.Examples {
			quoted = append(quoted, `"`+e+`"`)
		}
		as := "Write a commit subject as the history does"
		if len(r.Written) > 0 { // what the project wrote down counts more than what SE reads from its history
			as = "Where they say nothing of commits, write a subject as the history does"
		}
		if len(style) > 0 {
			as += ": " + strings.Join(style, ", ")
		}
		lines = append(lines, as+", such as "+strings.Join(quoted, ", ")+".")
	}
	if len(r.Branches) > 0 {
		lines = append(lines, "Name a branch as the others: "+strings.Join(r.Branches, ", ")+".")
	}
	lines = append(lines, "Follow the style that the code shows.")
	return strings.Join(append(lines, Output()...), "\n")
}
