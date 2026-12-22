package guard

import (
	"strings"

	"se/internal/issues"
	"se/internal/msg"
	"se/internal/process/guards/shell"
)

// CallsName is the request for the calls to GitHub of the last hour, by who made them (VC3.4).
const CallsName = "github/calls"

// Counting makes the element count each command of an agent that asks GitHub in m, under the chat and its folder, and
// answer CallsName. One meter serves all workspaces of the machine: GitHub counts the calls of one account together.
func (e *Element) Counting(m *issues.Meter) *Element {
	e.meter = m
	return e
}

// count counts what the action a, which goes on, asks GitHub. It reads the line again only when it names a way to GitHub.
func (e *Element) count(a *msg.Action) {
	line := strings.Join(a.Args, " ")
	if e.meter == nil || !strings.Contains(a.Tool, "mcp__") && !strings.Contains(line, "gh") && !strings.Contains(line, "github") && !strings.Contains(line, "flow.html") {
		return
	}
	who := a.Actor
	if a.Session != "" {
		who = "chat " + a.Session
	}
	if a.Cwd != "" {
		who += " in " + a.Cwd
	}
	loops := shell.Shell(a.Tool) && shell.Loops(line)
	for _, r := range simple(a, nil) {
		if way, repeats := shell.GitHub(r.Words); way != "" {
			e.meter.Add(issues.Call{Caller: who, Way: way, Repeats: repeats || loops})
		}
	}
}

// calls answers CallsName.
func (e *Element) calls(msg.Message) ([]msg.Message, error) {
	return []msg.Message{&msg.Answer{Text: e.meter.Text() + "\n" + unseen}}, nil
}

// unseen says what the counts of this machine do not hold.
const unseen = "Counted are the commands of agents in SE projects on this machine since SE's hub started. Not seen: what a script asks inside, " +
	"se-flow's page and its programs, GitHub Actions, and other machines on the same account."
