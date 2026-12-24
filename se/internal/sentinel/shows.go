package sentinel

import (
	"slices"
	"strings"

	"se/internal/msg"
	"se/internal/sentinel/shell"
)

// What a tool call does to a claim of the agent that something is done, green or live (F32.i).
const (
	Looked  = "looked"  // it shows how things stand: a test, a check, a page, a file
	Changed = "changed" // it changes them, and shows nothing
)

// quiet are the tools of the harness that neither look nor change: its lists, its questions and its messages.
func quiet() []string {
	return []string{"TodoWrite", "TaskCreate", "TaskUpdate", "TaskList", "TaskGet", "AskUserQuestion", "ToolSearch", "Skill",
		"EnterPlanMode", "ExitPlanMode", "SendMessage"}
}

// Shows says what the call a does: Looked, Changed, or "" for neither. In doubt it looked, for a wrong doubt in the agent costs more
// than a claim that nobody doubts. So the start of an agent and each tool of a server count as a look.
func Shows(a *msg.Action) string {
	switch {
	case slices.Contains(writeTools(), a.Tool):
		return Changed
	case slices.Contains(quiet(), a.Tool):
		return ""
	case !shell.Shell(a.Tool):
		return Looked
	}
	parts, err := shell.Split(strings.Join(a.Args, " "), shell.Program(a.Tool) == "pwsh")
	if err != nil {
		return Looked
	}
	out := ""
	for _, p := range parts {
		switch does(p) {
		case Looked:
			return Looked
		case Changed:
			out = Changed
		}
	}
	return out
}

// does is Shows for one simple command.
func does(p shell.Simple) string {
	if len(p.Words) == 0 {
		return ""
	}
	is := func(words, w string) bool { return slices.Contains(strings.Fields(words), w) }
	prog := shell.Program(p.Words[0])
	writes := len(p.Redirects) > 0
	switch {
	case is("cp mv ln rm rmdir mkdir touch chmod chown tee truncate", prog),
		prog == "sed" && slices.ContainsFunc(p.Words, func(w string) bool { return strings.HasPrefix(w, "-i") || w == "--in-place" }),
		is("cat echo printf", prog) && writes:
		return Changed
	case is("cd echo printf export set unset true sleep wait", prog):
		return ""
	case prog == "git" && len(p.Words) > 1 && is("add commit push switch checkout stash tag mv rm restore", p.Words[1]):
		return "" // it records the work, and looks at none of it
	}
	return Looked
}
