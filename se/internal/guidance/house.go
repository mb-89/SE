// Package guidance is E3 Guidance.
package guidance

import (
	"errors"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/process"
	"se/internal/state"
)

const (
	owner      = process.ModuleName
	agentsPath = "AGENTS.md"
	// seLine is SE's one line in AGENTS.md, for a harness with no session-start hook (C14, C25 error 1).
	seLine = "Run `se state` first in each session"
)

// HouseRules is `se house-rules` (C14): AGENTS.md holds the project's house rules and SE's line. The rules from the
// code and the history are the agent's work; SE adds its line, after the person confirms. Only in an SE project:
// in a foreign project the house rules are the project's own (C13, F13).
func HouseRules(x sio.IO, t cli.Term) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE writes no house rules here", "keep the project's own AGENTS.md")
	}
	old, err := x.Files.Read(agentsPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail(errid.StateRead, "cannot read "+agentsPath+" ("+err.Error()+")", "check the file and run se house-rules again")
	}
	if strings.Contains(string(old), seLine) {
		return cli.Result(agentsPath + " holds the SE line; nothing to change")
	}
	text := string(old)
	switch {
	case text == "":
		text = "# House rules\n"
	case !strings.HasSuffix(text, "\n"):
		text += "\n"
	}
	text += "\n- " + seLine + ".\n"
	if !t.Confirm("Add the line \"" + seLine + "\" to " + agentsPath + "?") {
		return cli.Refuse(errid.CliDeclined, agentsPath+" not changed: the person did not confirm", "the person runs se house-rules and answers y")
	}
	if err := x.Files.Write(agentsPath, []byte(text), owner); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+agentsPath+" ("+err.Error()+")", "check the file and run se house-rules again")
	}
	return cli.Result("wrote " + agentsPath)
}
