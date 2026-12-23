package runner

import (
	"path"
	"slices"
	"sort"
	"strings"
	"time"

	"se/internal/testkit/cost"
)

// Result is a run's answer.
type Result struct {
	Exit           int
	Stdout, Stderr string
	Transcript     string // an agent run's transcript (stream-json lines)
	Value          any    // an api call's answer
	Err            error  // an api call's error
	// Elapsed is the run's wall time, measured by a real world for the want "within" (overhaul tier). The runner
	// reads no clock (AT1.1 A4); in memory it stays 0.
	Elapsed   time.Duration
	Agent     *cost.AgentRun // the record of an agent run: each step with its time and the guidance that it loaded
	StepFails []string       // the steps before the last whose exit is not the one they state
}

// Ref is a ref of the world: the commit it names, that commit's message, and its history.
type Ref struct {
	ID, Msg string
	Log     string            // every message of its history, as git log --format=%B
	IDs     map[string]bool   // every commit of its history
	Tree    map[string]string // the files its commit holds, path to text
}

// State is what a case can see of the world: taken before the run and after it.
type State struct {
	Files  map[string]string // the work tree (no .git), path to text
	Refs   map[string]Ref    // full ref names and HEAD
	Head   string            // the checked-out branch; "HEAD" when detached; "" with no repository
	Remote map[string]Ref    // "<remote>/<branch>": the branches on the far side of each remote
	RTags  map[string]Ref    // "<remote>/<tag>": the tags on the far side of each remote
	Home   map[string]string // the scratch home: read by a files want "{home}/<path>" only
	Inst   map[string]string // the installed SE (C01): read by a files want "{install}/<path>" only
}

// NewState gives an empty state.
func NewState() *State {
	return &State{Files: map[string]string{}, Refs: map[string]Ref{}, Remote: map[string]Ref{}, RTags: map[string]Ref{},
		Home: map[string]string{}, Inst: map[string]string{}}
}

// Find gives a ref by the name a case uses: a full name, HEAD, a branch, a remote branch or a tag.
func (s *State) Find(name string) (Ref, bool) {
	for _, n := range []string{name, "refs/heads/" + name, "refs/remotes/" + name, "refs/tags/" + name} {
		if r, ok := s.Refs[n]; ok {
			return r, true
		}
	}
	return Ref{}, false
}

// File gives a file of the work tree, or of the scratch home for a path "{home}/<path>".
func (s *State) File(p string) (string, bool) {
	m, rel := s.Place(p)
	t, ok := m[rel]
	return t, ok
}

// Place gives the map that holds a path of a want, and the path in it.
func (s *State) Place(p string) (map[string]string, string) {
	if h, ok := strings.CutPrefix(p, "{home}/"); ok {
		return s.Home, h
	}
	if h, ok := strings.CutPrefix(p, "{install}/"); ok {
		return s.Inst, h
	}
	return s.Files, p
}

// Under says whether a file lies in the folder p of a want.
func (s *State) Under(p string) bool {
	m, rel := s.Place(strings.TrimSuffix(p, "/"))
	for k := range m {
		if strings.HasPrefix(k, rel+"/") {
			return true
		}
	}
	return false
}

// Changed lists what differs between two states: paths of the work tree, refs by full name, HEAD and remote
// branches as "<remote>/<branch>".
func Changed(a, b *State) []string {
	var out []string
	for p, x := range b.Files {
		if y, ok := a.Files[p]; !ok || x != y {
			out = append(out, p)
		}
	}
	for p := range a.Files {
		if _, ok := b.Files[p]; !ok {
			out = append(out, p)
		}
	}
	refs := func(x, y map[string]Ref) {
		for n, r := range y {
			if o, ok := x[n]; !ok || o.ID != r.ID {
				out = append(out, n)
			}
		}
		for n := range x {
			if _, ok := y[n]; !ok {
				out = append(out, n)
			}
		}
	}
	refs(a.Refs, b.Refs)
	refs(a.Remote, b.Remote)
	refs(a.RTags, b.RTags)
	if a.Head != b.Head && !slices.Contains(out, "HEAD") {
		out = append(out, "HEAD")
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// Allowed says whether a change is in the list of an "unchanged" want: the same name, a path in a named folder, or
// a match of a pattern.
func Allowed(change string, list []string) bool {
	for _, a := range list {
		d := strings.TrimSuffix(a, "/")
		if change == d || strings.HasPrefix(change, d+"/") {
			return true
		}
		if change == "refs/remotes/"+d { // a remote branch moves its tracking ref with it
			return true
		}
		if ok, _ := path.Match(a, change); ok {
			return true
		}
	}
	return false
}
