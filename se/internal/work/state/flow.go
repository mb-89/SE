package state

import (
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
)

// FlowTool is the tool of se-flow in a project: its setup commits the file, and the project's MCP server flow runs it.
const FlowTool = sio.FlowTool

// The words of SE where se-flow manages the project: the flow has the next step, and SE proposes none of its own.
const (
	FlowNext = "flow: se-flow has the next step of this project: to go on with it, call the tool how of the server flow " +
		"(mcp__flow__how) with role dispatcher"
	FlowRole = "in a shell: node " + FlowTool + " how dispatcher; a worker or an integrator of the flow goes on with its own role"
)

// lister lists the names in a folder.
type lister interface {
	List(dir string) ([]string, error)
}

// Below gives the folders in the folder of f that is says yes to: one deep, in their order, with no hidden one.
func Below(f lister, is func(dir string) bool) []string {
	names, _ := f.List(".") // a folder that cannot be listed has none to name
	return slices.DeleteFunc(slices.Clone(names), func(n string) bool { return strings.HasPrefix(n, ".") || !is(n) })
}

// FlowBelow is the word of SE in a folder above the checkouts, as a session with several repositories starts: it names the
// checkouts that se-flow manages, and how an agent goes on with one from there. "" where there is none. It looks one folder
// deep, starts no program, and is for a folder that is no repository.
func FlowBelow(f lister) string {
	if f == nil {
		return ""
	}
	found := Below(f, func(n string) bool { return FlowIn(f, n) })
	if len(found) == 0 {
		return ""
	}
	at := "<checkout>"
	if len(found) == 1 {
		at = found[0]
	}
	return "flow: se-flow manages these checkouts in this folder: " + strings.Join(found, ", ") + "\nnext: a session in this folder " +
		"has no server flow. When the person wants to go on with one of them, run node " + at + "/" + FlowTool +
		" how dispatcher in the shell, from this folder. Follow it, and ask no question before it"
}

// HasFlow says whether the working tree has the tool of the flow, so that a session here has the server flow. It asks the
// folder and starts no git: a hook may ask it. Whether a push or a merge belongs to the flow is another question, which the
// history answers (se/internal/state, Flow).
func HasFlow(f lister) bool { return f != nil && FlowIn(f, ".") }

// FlowIn is HasFlow for the folder dir of f.
func FlowIn(f lister, dir string) bool {
	names, err := f.List(path.Join(dir, path.Dir(FlowTool)))
	return err == nil && slices.Contains(names, path.Base(FlowTool))
}
