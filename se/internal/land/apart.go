package land

import (
	"errors"
	"slices"
	"strings"

	doors "se/internal/gate"
	sio "se/internal/io"
	"se/internal/state"
	"se/internal/testsel"
)

// The tests of a release run in a clean copy of the commit, beside the folder of the person. What Git does not know, an edit, and what comes
// while they run touch no test there, and the person goes on working.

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
	missing string // for the remedy of a red test: what stands in the folder and not in the copy; "" for nothing
	inPlace string // for the report: they ran in the folder itself, with what Git does not have; "" for a copy
}

// suite runs the tests of a release on the files of the commit tip in a clean copy; with the setting off, and where Git makes no copy, as in a
// world in memory, in the folder itself.
func suite(x sio.IO, schema state.Schema, files []string, tip string) (r ran, err error) {
	left, err := unknown(x, files)
	if err != nil {
		return r, err
	}
	way, err := ofProject(state.Read(x, schema, ""), schema, CopyKey)
	if err != nil {
		return r, err
	}
	g, ok := doors.As[interface {
		Apart(id string) (dir string, end func() error, err error)
	}](x.VCS, doors.Call{Thing: "vcs", Name: "Apart", Changes: true})
	if way == "off" || !ok || x.At == nil {
		if way == "off" {
			r.inPlace = "the tests ran in the folder itself (" + CopyKey + ")"
			if len(left) > 0 {
				r.inPlace += ", with what Git does not have: " + strings.Join(left, ", ")
			}
		}
		r.Outcome, err = testsel.All(x, files, tip)
		return r, err
	}
	dir, end, err := g.Apart(tip)
	if err != nil {
		return r, err
	}
	defer func() { err = errors.Join(err, end()) }()
	t := NoChat(x.At(dir))
	t.Files, t.Hub = copied{t.Files, x.Files}, nil // the copy is no project of its own for the hub
	if slices.Contains(files, ".gitmodules") {
		left = append(left, "the files of the submodules")
	}
	if len(left) > 0 {
		r.missing = "; the tests ran in a clean copy of the commit, without what Git does not have: " + strings.Join(left, ", ") +
			"; does the project need that, let a test make it, or run them in the folder: /se:cfg set " + CopyKey + ` off --project --why "<why>"`
	}
	r.Outcome, err = testsel.All(t, files, tip)
	return r, err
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
