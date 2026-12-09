package learn

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
)

const (
	benchDir    = ".se/bench" // E9's local folder (C41 bench/1)
	benchFormat = "bench/1"
	// BenchSample is a Markdown file the bench checks (Vale on a changed file).
	BenchSample = benchDir + "/sample.md"
	// benchRepo is the scratch repository the bench commits in, so the project's own history stays as it is.
	benchRepo = benchDir + "/repo"
	// referenceTime is the time of the reference task on a normal machine: each use's time is given as its ratio
	// to the reference task of the same run, times this (CR-4 G-1: no machine factor).
	referenceTime = 2.0
)

// Use is one use of SE whose overhead the bench times, with its limit in seconds (Q1). Run nil: not built yet.
type Use struct {
	Name  string
	Limit float64
	Run   func(x sio.IO) error
}

// Bench is `se bench` (C31 use 3, Q1): the overhead per use, without an agent. It runs the reference task, then
// each use once, all timed by the clock (C40), and gives each time on the reference task's scale: "overhead per use
// (limit): hook 0.01 s (0.2), ...". A use over its limit, or one that failed, is a warning; a use not built yet is
// only named in the result. The run is kept in .se/bench/ (bench/1), for the retro. `se bench --agent` (C31 use 4)
// is not built yet. Only in an SE project: outside one, foreign is the se new that makes the place one
// (state.NewRemedy); "" in an SE project.
func Bench(x sio.IO, args []string, foreign string, uses []Use) cli.Answer {
	switch {
	case len(args) == 1 && args[0] == "--agent":
		return cli.Stub()
	case len(args) > 0:
		return cli.Refuse("unknown argument "+args[0], "se bench, or se bench --agent")
	case foreign != "":
		return cli.Refuse("foreign project: SE keeps no bench here", foreign)
	}
	start := x.Clock.Now()
	if err := x.Files.Write(BenchSample, []byte("# Sample\n\nThe bench checks this file as a changed file.\n"), owner); err != nil {
		return cli.Fail("cannot write "+BenchSample+" ("+err.Error()+")", "check "+benchDir+", then se bench again")
	}
	ref := x.Clock.Reference().Seconds()
	scale := 1.0
	if ref > 0 {
		scale = referenceTime / ref
	}
	type timed struct {
		Use     string   `json:"use"`
		Seconds *float64 `json:"seconds"` // on the reference scale; null: not timed
		Limit   float64  `json:"limit"`
		Note    string   `json:"note,omitempty"`
	}
	record := struct {
		Format    string  `json:"format"`
		Time      string  `json:"time"`
		Reference float64 `json:"reference_seconds"` // the reference task as measured
		Uses      []timed `json:"uses"`
	}{benchFormat, start.UTC().Format(time.RFC3339), ref, nil}
	var parts []string
	var a cli.Answer
	for _, u := range uses {
		limit := strconv.FormatFloat(u.Limit, 'f', -1, 64)
		t := timed{Use: u.Name, Limit: u.Limit}
		var err error
		s := 0.0
		if u.Run != nil {
			s = seconds(x, func() { err = u.Run(x) }) * scale
		}
		switch {
		case u.Run == nil: // no action for the user: the result says it, with no warning
			t.Note = "not built yet"
			parts = append(parts, fmt.Sprintf("%s not built yet (%s)", u.Name, limit))
		case err != nil:
			t.Note = err.Error()
			parts = append(parts, fmt.Sprintf("%s not timed (%s)", u.Name, limit))
			a = a.Warn(u.Name+" not timed ("+t.Note+")", "repair it, then se bench again")
		default:
			t.Seconds = &s
			parts = append(parts, fmt.Sprintf("%s %.2f s (%s)", u.Name, s, limit))
			if s > u.Limit {
				a = a.Warn(fmt.Sprintf("%s takes %.2f s per use, over its limit of %s s", u.Name, s, limit),
					"make it faster before you land the change")
			}
		}
		record.Uses = append(record.Uses, t)
	}
	p := benchDir + "/" + start.UTC().Format("20060102T150405Z") + ".json"
	b, err := json.MarshalIndent(record, "", " ")
	if err == nil {
		err = x.Files.Write(p, append(b, '\n'), owner)
	}
	if err != nil {
		return cli.Fail("cannot keep the bench in "+p+" ("+err.Error()+")", "check "+benchDir+", then se bench again")
	}
	a.Result = "overhead per use (limit): " + strings.Join(parts, ", ") +
		fmt.Sprintf("\nreference task %.2f s, scaled to %g s; kept in %s", ref, referenceTime, p)
	return a
}

// seconds gives the time f takes by the clock.
func seconds(x sio.IO, f func()) float64 {
	t := x.Clock.Now()
	f()
	return x.Clock.Now().Sub(t).Seconds()
}

// BenchCommit is the checkpoint use of the bench: one commit of one changed file with the trailers of a
// checkpoint (C02), in a scratch repository in .se/bench/ (made on the first run).
func BenchCommit(x sio.IO) error {
	g, err := x.Git.New(benchRepo)
	if err != nil {
		return err
	}
	f, err := x.Files.In(benchRepo)
	if err != nil {
		return err
	}
	const p = "docs/retros/bench.txt" // a path E9 owns, also in the scratch repository
	old, _ := f.Read(p)               // none on the first run
	n, _ := strconv.Atoi(strings.TrimSpace(string(old)))
	if err := f.Write(p, []byte(strconv.Itoa(n+1)+"\n"), owner); err != nil {
		return err
	}
	_, err = g.Commit("step bench", sio.Trailers{{Key: "SE-Step", Value: "bench"}}, []string{p})
	return err
}
