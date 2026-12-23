package guard

import (
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/process/guards/shell"
	"se/internal/vc"
)

// Rung is a rung of the autonomy scale of the method, lowest first.
type Rung int

// The six rungs. An actor that the table does not name is at Blocked.
const (
	Blocked Rung = iota
	Mechanical
	Operational
	Tactical
	Strategic
	Ideation
	// Top is the rung of a reserved act (F64).
	Top = Ideation
)

// String gives the name of the rung.
func (r Rung) String() string {
	return []string{"blocked", "mechanical", "operational", "tactical", "strategic", "ideation"}[r]
}

// Defaults gives the rung of each actor (F64.b): only the person is at the top.
func Defaults() map[string]Rung {
	return map[string]Rung{"person": Top, "agent": Strategic, "worker": Strategic}
}

// Act is a reserved act (F64.a): its name, and the place where the person does it.
type Act struct{ Name, Place string }

// CloseIssue is the act of closing an issue on GitHub by hand. It is no request of SE: the guard reads it in the line.
const CloseIssue = "issue/close"

// CloseLook is the act of saying yes to a prepared look. It is no request of SE: the guard reads it in the line of a commit.
const CloseLook = "checks/fits"

// FitsTrailer begins each trailer of se fits; its own name is in checks, which the guard does not open.
const FitsTrailer = "SE-Fits"

// MoveMark is the act of putting an item into the backlog, or of taking it out: its mark is two lines in its file (F53.a). It
// is no request of SE: the hook reads it in the tool call. On the branch of an issue it is work that waits for the bless.
const MoveMark = "item/backlog"

// cockpit is where the person decides on the items of the project.
const cockpit = "in the cockpit (" + api.Cockpit + "), "

// Acts gives the reserved acts: each reserved request of contracts.cue by its name, the move of the mark of the backlog, and
// the close of an issue.
func Acts() []Act {
	return []Act{
		{"cfg/set", "se cfg set in a terminal"},
		{"cfg/renew", "se cfg renew in a terminal"},
		{"doc/trust", "se trust in a terminal"},
		{"work/bless", cockpit + `press "Bless" on the item`},
		{"plan/bless", cockpit + `press "Bless" on the plan`},
		{"release/confirm", "se release in a terminal, with the answer y"},
		{MoveMark, cockpit + `bless the issue that moves the mark on its branch work/<id>; in a project without the flow tool, ` +
			`write "state: backlogged" and "reason: <why>" into the front matter of the item, or take both lines out`},
		{CloseLook, "se fits --yes in a terminal"},
		{CloseIssue, `on the page of the issue on GitHub, press "Close issue"`},
	}
}

// Reserved is the sentinel rule of the reserved acts; the setting guard.acts.reserved gives its level, as for each rule.
const Reserved = "acts.reserved"

// Permit says whether the actor may do the reserved act: nil, or the refusal with the place where the person does it.
// The rung comes first: a proof makes no agent a person.
func Permit(actor, proof, act string) *msg.Refusal {
	if r := below(actor, act); r != nil {
		return r
	}
	if proof == "" {
		return msg.Refuse(errid.ProcessPersonOnly, "a reserved act without the proof of a person",
			"a reserved act carries a page button, a shell prompt or a typed command",
			"press the button on the page, or answer the shell prompt")
	}
	if place(act) == "" {
		return msg.Refuse(errid.ProcessAct, act+" is no reserved act", "the act of an action is a reserved act",
			"send the name of a reserved request as the act")
	}
	return nil
}

// below gives the refusal of an actor below the top rung; nil for one at the top.
func below(actor, act string) *msg.Refusal {
	rung := Defaults()[actor]
	if rung == Top {
		return nil
	}
	remedy := "the person does it"
	if p := place(act); p != "" {
		remedy += ": " + p
	}
	return msg.Refuse(errid.ProcessPersonOnly, act+" is a reserved act, and the "+actor+" is at the rung "+rung.String()+
		", below "+Top.String(), "only a person does a reserved act (F64)", remedy)
}

// place gives the place where the person does the act; "" for no reserved act.
func place(act string) string {
	for _, a := range Acts() {
		if a.Name == act {
			return a.Place
		}
	}
	return ""
}

// reserved gives the entry of the rule Reserved that the action a breaks: by the act it names, or by the close of an issue
// or a bless that one of its commands writes into a commit. nil: it has none, or the act applies. A person's act without a proof is a refusal
// of the ask.
func reserved(a *msg.Action, runs []shell.Run, at Place) (*line.Entry, error) {
	var r *msg.Refusal
	switch {
	case a.Act == MoveMark && at.card():
	case a.Act != "":
		if r = Permit(a.Actor, a.Proof, a.Act); r != nil && a.Proof == "" && below(a.Actor, a.Act) == nil {
			return nil, r
		}
	case closes(runs, at):
		r = below(a.Actor, CloseIssue)
	case slices.ContainsFunc(runs, func(r shell.Run) bool { return writes(r, vc.TrailerBlessed) }):
		r = below(a.Actor, "work/bless")
	case slices.ContainsFunc(runs, func(r shell.Run) bool { return writes(r, FitsTrailer) }):
		r = below(a.Actor, CloseLook)
	}
	if r == nil {
		return nil, nil
	}
	return &line.Entry{Rule: Reserved, Cause: r.Cause, Remedy: r.Remedy}, nil
}

// writes says whether the command makes a commit with the trailer by hand. Only the flow tool writes the trailer of a bless,
// when it merges what the person blessed (F61.d), and only se fits the one of a look (#2996).
func writes(r shell.Run, trailer string) bool {
	return shell.Program(r.Words[0]) == "git" &&
		slices.ContainsFunc(r.Words, func(w string) bool { return slices.Contains([]string{"commit", "commit-tree", "merge", "revert"}, w) }) &&
		(strings.Contains(r.Line, trailer) || strings.Contains(strings.Join(r.Words, "\n"), trailer))
}

// closes says whether one of the commands runs closes an issue by hand.
func closes(runs []shell.Run, at Place) bool {
	rules := shell.Rules{}
	if at.Files != nil {
		rules.Read = at.Files.Read
	}
	for _, r := range runs {
		if rules.Closes(r.Words, r.Line) {
			return true
		}
	}
	return false
}
