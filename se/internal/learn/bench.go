package learn

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/harness/chatwords"
)

const (
	benchDir    = ".se/bench" // E9's local folder (C41 bench/1)
	benchFormat = "bench/1"
	// BenchSample is a Markdown file the bench checks (the prose rules on a changed file, CR-13 #829).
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
// is benchAgent, and `se bench --live` runs the live tests of an overhaul (Live). Only in an SE project: outside one, foreign is the se new that makes the place one
// (state.NewRemedy); "" in an SE project.
func Bench(x sio.IO, args []string, foreign string, uses []Use, ask LiveAsk) cli.Answer {
	switch {
	case len(args) == 1 && args[0] == "--agent" && foreign == "":
		line, err := benchAgent(x)
		if err != nil {
			return cli.Fail(errid.LearnBenchFailed, "the reference task was not timed ("+err.Error()+")", "repair the harness, then se bench --agent")
		}
		return cli.Result(line)
	case len(args) == 1 && args[0] == "--live" && foreign == "":
		return benchLive(x, ask)
	case len(args) > 0 && args[0] != "--agent" && args[0] != "--live":
		return cli.Refuse(errid.CliUsage, "unknown argument "+args[0], "se bench, se bench --agent or se bench --live")
	case foreign != "":
		return cli.Refuse(errid.StateForeign, "foreign project: SE keeps no bench here", foreign)
	}
	start := x.Clock.Now()
	if err := x.Files.Write(BenchSample, []byte("# Sample\n\nThe bench checks this file as a changed file.\n"), ModuleName); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+BenchSample+" ("+err.Error()+")", "check "+benchDir+", then se bench again")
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
			t.Note = "not timed"
			parts = append(parts, fmt.Sprintf("%s not timed yet (%s)", u.Name, limit))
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
	stamp := start.UTC().Format("20060102T150405Z")
	p := benchDir + "/" + stamp + ".json"
	if err := keepRun(x, stamp, record); err != nil {
		return cli.Fail(errid.StateWrite, "cannot keep the bench in "+p+" ("+err.Error()+")", "check "+benchDir+", then se bench again")
	}
	a.Result = "overhead per use (limit): " + strings.Join(parts, ", ") +
		fmt.Sprintf("\nreference task %.2f s, scaled to %g s; kept in %s", ref, referenceTime, p)
	return a
}

// keepRun keeps the record of a run in .se/bench/, for the retro.
func keepRun(x sio.IO, name string, record any) error {
	b, err := json.MarshalIndent(record, "", " ")
	if err != nil {
		return err
	}
	return x.Files.Write(benchDir+"/"+name+".json", append(b, '\n'), ModuleName)
}

// referenceTask is the prompt of the agent bench: fixed work that reads the project and changes nothing.
const referenceTask = "List the files of this folder with one line each on what it holds. Change nothing."

// agentLimit is the most time the reference task may take with SE, in percent of the plain agent's time (Q1).
const agentLimit = 80

// benchAgent runs the reference task headless with the SE agent and with a plain agent, both timed by the clock
// (C31 use 4, F25): "reference task with SE: <n> % of the plain agent's time (limit 80 %)".
func benchAgent(x sio.IO) (string, error) {
	var times [2]float64
	for i, args := range [][]string{{"-p", referenceTask, "--agent", chatwords.Agent("claude")}, {"-p", referenceTask}} {
		var r sio.Result
		var err error
		times[i] = seconds(x, func() { r, err = x.Programs.Run("claude", args, "") })
		if err == nil && r.Exit != 0 {
			err = fmt.Errorf("claude %s exit %d: %s", strings.Join(args[2:], " "), r.Exit, strings.TrimSpace(r.Stderr))
		}
		if err != nil {
			return "", err
		}
	}
	share := "-"
	if times[1] > 0 {
		share = strconv.Itoa(int(times[0] * 100 / times[1]))
	}
	return fmt.Sprintf("reference task with SE: %s %% of the plain agent's time (limit %d %%)", share, agentLimit), nil
}

// seconds gives the time f takes by the clock.
func seconds(x sio.IO, f func()) float64 {
	t := x.Clock.Now()
	f()
	return x.Clock.Now().Sub(t).Seconds()
}

// benchFile is the file of the scratch repository that each run changes.
const benchFile = "commit.md"

// BenchCommit is the checkpoint use of the bench: one commit of one changed file with the trailers of a
// checkpoint (C02), in a scratch repository in .se/bench/ (made on the first run).
func BenchCommit(x sio.IO) error {
	g, err := x.VCS.New(benchRepo)
	if err != nil {
		return err
	}
	const p = benchRepo + "/" + benchFile
	old, _ := x.Files.Read(p) // none on the first run
	n, _ := strconv.Atoi(strings.TrimSpace(string(old)))
	if err := x.Files.Write(p, []byte(strconv.Itoa(n+1)+"\n"), ModuleName); err != nil {
		return err
	}
	_, err = g.Commit("step bench", sio.Trailers{{Key: "SE-Step", Value: "bench"}}, []string{benchFile})
	return err
}
