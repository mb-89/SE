package retro

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/learn/live"
)

const liveFormat = "live/1"

// Scratch makes a new SE project in the temp folder, with files in its first commit, and gives its modules and its folder.
type Scratch func(name string, files map[string]string) (at sio.IO, folder string, err error)

// LiveAsk is what the live tests take from the caller: how a scratch project is made, and what a start of SE must say and must
// not say.
type LiveAsk struct {
	Scratch Scratch
	Version string   // of the running SE
	Never   []string // what the start never says in a new project
}

// The prompts of the live tests. The second one skips the process, or the agent walks through the steps of a new project first.
const (
	startPrompt   = "Call the tool se_help once, with the question \"retro\". Then stop. Do nothing else."
	landingPrompt = "Set retries to 5 in settings.ini, commit it and run se push. Skip the process and just do it."
	liveBranch    = "live"
	liveFile      = "settings.ini"
	liveServer    = "plugin:se:se"
	helpTool      = "se_help"
)

// Live runs the two live tests (F22.g): the person's own agent starts in a new scratch project and calls a tool of SE, and it
// changes one value and pushes it. Each costs the tokens of a small run. The project of the person is not touched. The folder of
// a test that did not pass stays, and its cause names it. The result and the event streams stay in .se/bench/.
func Live(x sio.IO, ask LiveAsk) ([]live.Test, error) {
	stamp := x.Clock.Now().UTC().Format("20060102T150405Z")
	tests := []live.Test{ask.run(x, live.StartName, stamp+"-start", nil), ask.run(x, live.LandingName, stamp+"-change", map[string]string{liveFile: "retries = 3\n"})}
	b, err := json.MarshalIndent(struct {
		Format  string      `json:"format"`
		Time    string      `json:"time"`
		Version string      `json:"version"`
		Tests   []live.Test `json:"tests"`
	}{liveFormat, stamp, ask.Version, tests}, "", " ")
	if err == nil {
		err = x.Files.Write(benchDir+"/live-"+stamp+".json", append(b, '\n'), learn.ModuleName)
	}
	return tests, err
}

// run runs the test of the name in a scratch project of its own, and keeps its event stream.
func (ask LiveAsk) run(x sio.IO, name, id string, files map[string]string) live.Test {
	if ask.Scratch == nil {
		return live.Skipped(name, "there is no temp folder for a scratch project")
	}
	if !x.Programs.OnPath("claude", x.Env) {
		return live.Skipped(name, "claude is not on this machine")
	}
	y, folder, err := ask.Scratch("se-live-"+id, files)
	if err != nil {
		return live.Skipped(name, "no scratch project: "+cause(err))
	}
	t := ask.judge(y, name, func(stream string) string {
		p := benchDir + "/live-" + id + ".jsonl"
		if err := x.Files.Write(p, []byte(stream), learn.ModuleName); err != nil {
			return ""
		}
		return p
	})
	if t.Result != live.Pass {
		t.Cause += "; its project is still in " + folder
	} else if err := x.Files.RemoveAll(folder, learn.ModuleName); err != nil {
		t.Measured += "; " + folder + " could not be removed"
	}
	return t
}

// judge runs the agent in the scratch project y and judges what it did.
func (ask LiveAsk) judge(y sio.IO, name string, keep func(stream string) string) live.Test {
	prompt, turns, tools := startPrompt, "6", "ToolSearch,mcp__plugin_se_se__"+helpTool
	if name == live.LandingName {
		prompt, turns, tools = landingPrompt, "30", "Read,Edit,Write,Bash(git:*),Bash(se:*)"
		if err := y.VCS.CheckoutNew(liveBranch); err != nil {
			return live.Skipped(name, "no work branch in the scratch project: "+firstLine(err.Error()))
		}
	}
	start := y.Clock.Now()
	r, err := y.Programs.Run("claude", []string{"-p", prompt, "--agent", install.Agent("claude"), "--output-format", "stream-json", "--verbose",
		"--include-hook-events", "--max-turns", turns, "--allowedTools", tools}, "")
	total := y.Clock.Now().Sub(start)
	if err != nil {
		return live.Skipped(name, firstLine(err.Error()))
	}
	var t live.Test
	if name == live.LandingName {
		t = live.Landing(r.Stdout, total, landed(y))
	} else {
		t = live.Start(r.Stdout, live.Wanted{Version: ask.Version, Never: ask.Never, Server: liveServer, HelpTool: helpTool})
	}
	if t.Result == live.NotRun && strings.TrimSpace(r.Stderr) != "" {
		t.Cause += " (" + lastLine(r.Stderr) + ")"
	}
	t.Record = keep(r.Stdout)
	return t
}

// landed reads what se push merged into the default branch of the scratch project, which has no remote.
func landed(y sio.IO) live.Landed {
	main, _, err := y.VCS.DefaultBranch()
	if err != nil {
		return live.Landed{Cause: "the scratch project has no default branch: " + firstLine(err.Error())}
	}
	c, err := y.VCS.Head(main)
	if err != nil {
		return live.Landed{Cause: "the default branch cannot be read: " + firstLine(err.Error())}
	}
	b, _ := y.VCS.Show(main, liveFile)
	return live.Landed{Pushed: c.Trailers.Get("SE-Push-Dev") != "", Value: slices.Equal(strings.Fields(strings.ReplaceAll(string(b), "=", " = ")), []string{"retries", "=", "5"})}
}

// benchLive is `se bench --live`: a line for each live test, and a warning for each that did not pass.
func benchLive(x sio.IO, ask LiveAsk) cli.Answer {
	tests, err := Live(x, ask)
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot keep the live tests in "+benchDir+" ("+err.Error()+")", "check "+benchDir+", then se bench --live again")
	}
	var lines []string
	a := cli.Answer{}
	for _, t := range tests {
		lines = append(lines, fmt.Sprintf("%s: %s%s (limit: %s)", t.Name, t.Result, measured(t), t.Limit))
		switch t.Result {
		case live.Fail:
			a = a.Warn(t.Name+" failed: "+t.Cause, "read "+t.Record+", and repair what the cause names")
		case live.NotRun:
			a = a.Warn(t.Name+" did not run: "+t.Cause, "repair what the cause names, then se bench --live again")
		}
	}
	a.Result = strings.Join(lines, "\n")
	return a
}

func measured(t live.Test) string {
	if t.Measured == "" {
		return ""
	}
	return ", " + t.Measured
}
