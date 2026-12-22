package guard

import (
	"strings"

	"se/internal/msg"
	"se/internal/process/guards/shell"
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

// Defaults gives the rung of each actor (F64.b): only the person is at the top. No setting changes it.
func Defaults() map[string]Rung {
	return map[string]Rung{"person": Top, "agent": Strategic, "worker": Strategic}
}

// Act is a reserved act (F64.a): its name, and the place where the person does it.
type Act struct{ Name, Place string }

// CloseIssue is the act of closing an issue on GitHub by hand. It is no request of SE: the guard reads it in the line.
const CloseIssue = "issue/close"

// cockpit is where the person decides on the items of the project.
const cockpit = "in the cockpit (https://mb-89.github.io/se-flow/dev/), "

// Acts gives the reserved acts: each reserved request of contracts.cue by its name, and the close of an issue.
func Acts() []Act {
	return []Act{
		{"cfg/set", "se cfg set in a terminal"},
		{"doc/trust", "se trust in a terminal"},
		{"work/backlog", cockpit + `press "Backlog" on the item`},
		{"work/unbacklog", cockpit + `press "Work on it" on the item`},
		{"work/bless", cockpit + `press "Bless" on the item`},
		{"plan/bless", cockpit + `press "Bless" on the plan`},
		{"gate/verdict", cockpit + `press "Bless" on the gate`},
		{"release/confirm", "se release in a terminal, with the answer y"},
		{CloseIssue, `on the page of the issue on GitHub, press "Close issue"`},
	}
}

// rungGuard names the check in a verdict and in the log. It is no sentinel rule, so no setting switches it off.
const rungGuard = "rung"

// Permit says whether the actor may do the reserved act: nil, or the refusal with the place where the person does it.
// The rung comes first: a proof makes no agent a person.
func Permit(actor, proof, act string) *msg.Refusal {
	if r := below(actor, act); r != nil {
		return r
	}
	if proof == "" {
		return &msg.Refusal{Cause: "a reserved act without the proof of a person",
			Expectation: "a reserved act carries a page button, a shell prompt or a typed command",
			Remedy:      "press the button on the page, or answer the shell prompt"}
	}
	if place(act) == "" {
		return &msg.Refusal{Cause: act + " is no reserved act", Expectation: "the act of an action is a reserved act",
			Remedy: "send the name of a reserved request as the act"}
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
	return &msg.Refusal{Cause: act + " is a reserved act, and the " + actor + " is at the rung " + rung.String() +
		", below " + Top.String(), Expectation: "only a person does a reserved act (F64)", Remedy: remedy}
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

// reserved judges the reserved act of the action a: the one it names, or the close of an issue that one of its commands
// runs does. nil, nil: it has none, or the act applies. A person's act without a proof is a refusal of the ask.
func (e *Element) reserved(a *msg.Action, runs []shell.Run, at Place) (*msg.Verdict, error) {
	act, r := a.Act, (*msg.Refusal)(nil)
	switch {
	case act != "":
		if r = Permit(a.Actor, a.Proof, act); r != nil && a.Proof == "" && below(a.Actor, act) == nil {
			return nil, r
		}
	case closes(a, runs, at):
		act = CloseIssue
		r = below(a.Actor, act)
	}
	if r == nil {
		return nil, nil
	}
	e.log("finding", rungGuard, " "+act+" by "+a.Actor, a)
	return &msg.Verdict{Allow: false, Guard: rungGuard, Cause: r.Cause, Expectation: r.Expectation, Remedy: r.Remedy}, nil
}

// closes says whether one of the commands runs of the action closes an issue by hand.
func closes(a *msg.Action, runs []shell.Run, at Place) bool {
	rules, line := shell.Rules{}, strings.Join(a.Args, " ")
	if at.Files != nil {
		rules.Read = at.Files.Read
	}
	for _, r := range runs {
		if rules.Closes(r.Words, line) {
			return true
		}
	}
	return false
}
