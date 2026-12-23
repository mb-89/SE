package testsel

import (
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/state"
)

// This file lets the passed tests travel with the history (F15.a, CK3.5): se push writes them as a note beside the commit
// that it pushes, and se test in another checkout reads the notes of its history. A pass holds there for the same reason as
// here: the hashes of all that the test reads are the same. The notes are of one toolchain, since that is no file.

const (
	// BaselineKey is the setting that switches the shared passes on.
	BaselineKey = "tests.baseline"
	// baselineNote is the name of the notes.
	baselineNote   = "se-results"
	baselineFormat = "baseline/1"
	// shared begins the name of the results that came with the notes: "shared-<the remote's commit>".
	shared = "shared-"
	// baselineCommits is how far back in the history the notes count.
	baselineCommits = 500
)

// baseline is one note: the passed tests of one push.
type baseline struct {
	Format string  `json:"format"`
	On     string  `json:"on"` // the toolchain (toolchain)
	Passed []block `json:"passed"`
}

// block is the passed tests with the same inputs and rest: the names, by test file.
type block struct {
	Inputs string              `json:"inputs"`
	Rest   string              `json:"rest,omitempty"`
	Tests  map[string][]string `json:"tests"`
}

// baselineOn says whether the project shares its passed tests: a setting of the project, for every checkout alike.
func baselineOn(x sio.IO) bool {
	if state.Mode(x) != "SE" {
		return false
	}
	v, _ := state.Read(x, state.Schema{BaselineKey: "off"}, "").Get(BaselineKey)
	return v.Value == "on" || v.Value == true
}

// toolchain names what a result depends on beside the files: the version of go, the system, and go's flags.
func toolchain(x sio.IO) (string, error) {
	r, err := x.Programs.Run("go", []string{"env", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS", "GOEXPERIMENT"}, "")
	if err != nil {
		return "", err
	}
	if r.Exit != 0 || strings.TrimSpace(r.Stdout) == "" {
		return "", errors.New("go env gives no version: " + strings.TrimSpace(r.Stderr))
	}
	return strings.Join(strings.Fields(r.Stdout), " "), nil
}

// readBaseline keeps the shared passes for this checkout, as results beside its own. It asks the remote once for each
// commit of the remote's default branch that this checkout has seen, also when that fails: a run of the tests never waits
// for it again. The note says why there are none.
func readBaseline(x sio.IO) *cli.Note {
	if !baselineOn(x) {
		return nil
	}
	main, remote, err := x.VCS.DefaultBranch()
	if err != nil || remote == "" {
		return nil
	}
	tip, err := x.VCS.Tip(remote + "/" + main)
	if err != nil {
		return nil
	}
	name := shared + tip
	if _, err := x.Files.Read(resultsDir + name + ".json"); err == nil {
		return nil
	}
	r := Results{Format: resultsFormat, Tree: name}
	notes, err := x.VCS.Annotations(remote, baselineNote, "HEAD", baselineCommits)
	on := ""
	if err == nil && len(notes) > 0 {
		on, err = toolchain(x)
	}
	for _, n := range notes {
		r.Tests = append(r.Tests, passesOf(n, on)...)
	}
	r.Passed = len(r.Tests)
	b, _ := json.Marshal(r)
	if e := x.Files.Write(resultsDir+name+".json", append(b, '\n'), owner); e != nil {
		err = errors.Join(err, e)
	} else {
		names, _ := x.Files.List(resultsDir)
		for _, o := range names { // each has the notes of the ones before it
			if o = path.Base(o); strings.HasPrefix(o, shared) && o != name+".json" {
				_ = x.Files.Remove(resultsDir+o, owner)
			}
		}
	}
	if err != nil {
		return &cli.Note{Cause: "the passed tests of other checkouts cannot be read (" + vcs.Line(err) + "), so they run here", Remedy: "none needed: SE asks again after the next change of " + main}
	}
	return nil
}

// passesOf gives the passed tests of a note, those of the toolchain on. Each line that reads is one push; two machines can
// write beside one commit.
func passesOf(note, on string) []Result {
	var out []Result
	for l := range strings.Lines(note) {
		var b baseline
		if json.Unmarshal([]byte(l), &b) != nil || b.Format != baselineFormat || b.On != on {
			continue
		}
		for _, p := range b.Passed {
			for file, names := range p.Tests {
				for _, n := range names {
					if p.Inputs != "" {
						out = append(out, Result{ID: file + "::" + n, Result: "pass", Inputs: p.Inputs, Rest: p.Rest})
					}
				}
			}
		}
	}
	return out
}

// Share writes the passed tests of the kept trees beside the commit id, which is on the remote. A test whose case skipped
// itself stays out: another machine may be able to run that case. The note says why nothing was shared.
func Share(x sio.IO, remote, id string, trees ...string) *cli.Note {
	if remote == "" || !baselineOn(x) {
		return nil
	}
	b := baseline{Format: baselineFormat}
	at := map[[2]string]int{}
	for _, tree := range trees {
		r, err := ResultsFor(x.Files, tree)
		if err != nil {
			continue // no test ran on it
		}
		for _, t := range r.Tests {
			if t.Result != "pass" || t.Inputs == "" || t.Flaky || t.Part {
				continue
			}
			k := [2]string{t.Inputs, t.Rest}
			i, ok := at[k]
			if !ok {
				i = len(b.Passed)
				at[k], b.Passed = i, append(b.Passed, block{Inputs: t.Inputs, Rest: t.Rest, Tests: map[string][]string{}})
			}
			file, name, _ := strings.Cut(t.ID, "::")
			if !slices.Contains(b.Passed[i].Tests[file], name) {
				b.Passed[i].Tests[file] = append(b.Passed[i].Tests[file], name)
			}
		}
	}
	if len(b.Passed) == 0 {
		return nil
	}
	var err error
	if b.On, err = toolchain(x); err == nil {
		text, _ := json.Marshal(b)
		err = x.VCS.Annotate(remote, baselineNote, id, string(text))
	}
	if err != nil {
		return &cli.Note{Cause: "the passed tests are not shared, so another checkout runs them again (" + vcs.Line(err) + ")",
			Remedy: "let " + remote + " take refs/notes/" + baselineNote + ", or set " + BaselineKey + " to off for the project"}
	}
	return nil
}
