package state

import (
	"bytes"
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/vc"
)

// FlowTool is the tool of se-flow in a project: its setup commits the file, and the project's MCP server flow runs it.
const FlowTool = ".flow/flow.html"

// The words of SE where se-flow manages the project: the flow has the next step, and SE names its own after it (FlowStep).
const (
	FlowNext = "flow: se-flow has the next step of this project: to go on with it, call the tool how of the server flow " +
		"(mcp__flow__how) with role dispatcher"
	FlowRole = "in a shell: node " + FlowTool + " how dispatcher; a worker or an integrator of the flow goes on with its own role"
)

// FlowStep names the step of SE that comes next in a project of the flow, for the agent that works a card of it; why says why it is not
// green, "" for not known.
func FlowStep(label, why string) string {
	if why != "" {
		label += " (" + why + ")"
	}
	return "the step of SE that comes next, for the card of the flow that does it: " + label
}

// lister lists the names in a folder.
type lister interface {
	List(dir string) ([]string, error)
}

// FlowBelow is the word of SE in a folder above the checkouts, as a session with several repositories starts: it names the
// checkouts that se-flow manages, and how an agent goes on with one from there. "" where there is none. It looks one folder
// deep, starts no program, and is for a folder that is no repository.
func FlowBelow(f lister) string {
	if f == nil {
		return ""
	}
	found := sio.Below(f, func(n string) bool { return FlowIn(f, n) })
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

// NoIssue says why no issue can carry the yes of the person here, and "" when one can (F61.d): the flow tool merges by a yes on GitHub,
// its merge has to say whose yes it was (vc.TrailerBlessedBy), and it has to leave a no on the branch of the issue (vc.TrailerFailed). remotes are those of the repository.
func NoIssue(f sio.Files, remotes []sio.Remote) string {
	if !HasFlow(f) {
		return "this project has no flow tool, so its chapters are no issues"
	}
	hub := slices.ContainsFunc(remotes, func(r sio.Remote) bool { return r.Name == "origin" && onGitHub.MatchString(r.URL) })
	if !hub {
		return "the remote origin of this project is not on GitHub, so its chapters are no issues"
	}
	b, err := f.Read(FlowTool)
	if err != nil || !bytes.Contains(b, []byte(vc.TrailerBlessedBy)) {
		return "the flow tool of this project is too old: its merge does not say whether the yes is the person's own; a newer " + FlowTool + " says it"
	}
	if !bytes.Contains(b, []byte(vc.TrailerFailed)) { // a no that nobody sees is lost, and the work goes on over it
		return "the flow tool of this project is too old: it does not say when you send a gate back; a newer " + FlowTool + " says it"
	}
	return ""
}

// onGitHub is the address of a repository on github.com, by HTTPS or by SSH.
var onGitHub = regexp.MustCompile(`(?i)(?:^|[/@.])github\.com(?::\d+)?[/:]`)

// HasFlow says whether the working tree has the tool of the flow, so that a session here has the server flow. It asks the
// folder and starts no git: a hook may ask it. Whether a push or a merge belongs to the flow is another question, which the
// history answers (se/internal/state, Flow).
func HasFlow(f lister) bool { return f != nil && FlowIn(f, ".") }

// FlowIn is HasFlow for the folder dir of f.
func FlowIn(f lister, dir string) bool {
	names, err := f.List(path.Join(dir, path.Dir(FlowTool)))
	return err == nil && slices.Contains(names, path.Base(FlowTool))
}
