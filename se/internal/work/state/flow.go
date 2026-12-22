package state

import (
	"path"
	"slices"
)

// FlowTool is the tool of se-flow in a project: its setup commits the file, and the project's MCP server flow runs it.
const FlowTool = ".flow/flow.html"

// The words of SE where se-flow manages the project: the flow has the next step, and SE proposes none of its own.
const (
	FlowNext = "flow: se-flow has the next step of this project: to go on with it, call the tool how of the server flow " +
		"(mcp__flow__how) with role dispatcher"
	FlowRole = "in a shell: node " + FlowTool + " how dispatcher; a worker or an integrator of the flow goes on with its own role"
)

// HasFlow says whether the working tree has the tool of the flow, so that a session here has the server flow. It asks the
// folder and starts no git: a hook may ask it. Whether a push or a merge belongs to the flow is another question, which the
// history answers (se/internal/state, Flow).
func HasFlow(f interface {
	List(dir string) ([]string, error)
}) bool {
	if f == nil {
		return false
	}
	names, err := f.List(path.Dir(FlowTool))
	return err == nil && slices.Contains(names, path.Base(FlowTool))
}
