package land

import (
	"errors"
	"slices"
	"strings"

	"se/internal/checks"
	doors "se/internal/gate"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/items/index"
	"se/internal/state"
	"se/internal/testsel"
)

// The tests of a release run in a clean copy of the commit, beside the folder of the person, and the checks run there once more. What Git does
// not know, and an edit that Git does not show, make nothing green there. A commit or an edit that comes meanwhile stops the release (moved).

// resultsDir is the folder in which the runs of the tests keep what they found.
const resultsDir = ".se/results/"

// copied is the files of the clean copy, which keeps the results of the tests in the folder of the person: the copy goes.
type copied struct {
	sio.Files
	home sio.Files
}

func (c copied) at(p string) sio.Files {
	if strings.HasPrefix(p+"/", resultsDir) {
		return c.home
	}
	return c.Files
}

func (c copied) Read(p string) ([]byte, error)             { return c.at(p).Read(p) }
func (c copied) List(p string) ([]string, error)           { return c.at(p).List(p) }
func (c copied) Remove(p, by string) error                 { return c.at(p).Remove(p, by) }
func (c copied) Write(p string, b []byte, by string) error { return c.at(p).Write(p, b, by) }

// CopyKey is the setting that keeps the tests of a release in the folder of the person.
const CopyKey = "release.copy"

// ran is what the tests of a release gave, and where they ran.
type ran struct {
	testsel.Outcome
	open    []checks.Finding // what the checks found in the copy
	missing string           // for the remedy of a red test: what stands in the folder and not in the copy; "" for nothing
	covers  covers           // what it looked at, to compare it with the last release
	inPlace string           // for the report: they ran in the folder itself, with what Git does not have; "" for a copy
	env     string           // for the report: the variables that the project names for them; "" for none
}

// suite runs the tests of a release, and the checks, on the files of the commit tip in a clean copy. With the setting off in that commit, and
// where Git makes no copy, as in a world in memory, the tests run in the folder itself, where the checks ran already.
func suite(x sio.IO, schema state.Schema, files []string, tip string) (r ran, err error) {
	run := testsel.All
	if !state.ByPerson(x) { // an agent could write a pass into the kept results
		run = testsel.AllAnew
	}
	left, err := unknown(x, files)
	if err != nil {
		return r, err
	}
	g, ok := doors.As[interface {
		Apart(id string) (dir string, end func() error, err error)
	}](x.VCS, doors.Call{Thing: "vcs", Name: "Apart", Changes: true})
	among := func(y, set sio.IO) (_ sio.IO, err error) { // y with the variables that the settings of set name; what the release looks at is known then
		var out []string
		if r.covers, err = settingsOf(set, schema); err != nil {
			return y, err
		}
		if len(r.covers.env) > 0 {
			r.env = "the tests got these variables too (" + EnvKey + "): " + strings.Join(r.covers.env, ", ")
		}
		if y, out = known(y, r.covers.env); len(out) > 0 {
			r.missing += "; of the environment the tests get the usual variables alone; one that they need is named in " + EnvKey
		}
		return y, nil
	}
	over := func(y sio.IO) (ran, error) { // the suite in the folder of y
		if r.Outcome, err = run(y, files, tip); err != nil {
			return r, err
		}
		r.covers.Covered, err = r.Outcome.Covers(y, files)
		return r, err
	}
	if !ok || x.At == nil {
		if x, err = among(x, x); err != nil {
			return r, err
		}
		return over(x)
	}
	dir, end, err := g.Apart(tip)
	if err != nil {
		return r, err
	}
	defer func() { err = errors.Join(err, end()) }()
	t := NoChat(x.At(dir))
	t.Files, t.Hub = copied{t.Files, x.Files}, nil // the copy is no project of its own for the hub
	way, err := ofProject(state.Read(t, schema, ""), schema, CopyKey)
	if err != nil {
		return r, err
	}
	if way == "off" {
		if x, err = among(x, t); err != nil {
			return r, err
		}
		r.inPlace = "the tests ran in the folder itself (" + CopyKey + ")"
		if len(left) > 0 {
			r.inPlace += ", with what Git does not have: " + strings.Join(left, ", ")
		}
		return over(x)
	}
	if slices.Contains(files, ".gitmodules") {
		left = append(left, "the files of the submodules")
	}
	if len(left) > 0 {
		r.missing += "; the tests ran in a clean copy of the commit, without what Git does not have: " + strings.Join(left, ", ") +
			"; does the project need that, let a test make it, or run them in the folder: /se:cfg set " + CopyKey + ` off --project --why "<why>"`
	}
	ids, err := index.Of(t.Files, files)
	if err != nil {
		return r, err
	}
	seen, err := checks.Copied(t, files, func(ask []string) items.IDs { return ids.IDs("", ask) })
	if err != nil {
		return r, err
	}
	r.open = seen.Found
	if t, err = among(t, t); err != nil {
		return r, err
	}
	return over(t)
}

// also adds to the open findings of the folder those that only the copy has: Git does not show there what hides them.
func (r ran) also(open []checks.Finding) []checks.Finding {
	for _, f := range r.open {
		if f.Severity != "info" && !slices.ContainsFunc(open, func(o checks.Finding) bool { return o.Rule == f.Rule && o.Path == f.Path && o.Line == f.Line }) {
			f.Remedy += "; the folder does not show it: an edit there that Git does not tell of, or a file that Git ignores, hides it"
			open = append(open, f)
		}
	}
	return open
}

// unknown gives what stands at the top of the folder and in no commit: what Git ignores, and what nobody committed. SE's own state is none,
// and the packages of npm are in the copy too.
func unknown(x sio.IO, files []string) ([]string, error) {
	names, err := x.Files.List(".")
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(names, func(n string) bool {
		return n == ".git" || n == ".se" || n == "node_modules" || slices.ContainsFunc(files, func(p string) bool { return p == n || strings.HasPrefix(p, n+"/") })
	}), nil
}
