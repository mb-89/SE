package retro

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/msg"
)

// Proposal is one class of a retro report by its number, and what became of it (LN2.4, F22.e).
type Proposal struct {
	Number   string    `json:"number"` // "2" of this machine, "G2" of the report of GitHub
	Name     string    `json:"name"`
	Findings []Finding `json:"findings"`
	Accepted bool      `json:"accepted,omitempty"`
	Issue    int       `json:"issue,omitempty"` // 0: none yet
}

// stepsRepeat is the class whose action is a tool.
const stepsRepeat = "Steps that repeat"

// Proposals numbers the classes of a report from 1, in their order.
func Proposals(cs []Class) []Proposal {
	var out []Proposal
	for i, c := range cs {
		out = append(out, Proposal{Number: strconv.Itoa(i + 1), Name: c.Name, Findings: c.Findings})
	}
	return out
}

// Accept marks the proposal number of ps as accepted; with an issue above 0 it records the issue. A proposal has one
// issue: accepted again, it gives that one.
func Accept(ps []Proposal, number string, issue int) (Proposal, error) {
	number = strings.ToUpper(strings.TrimSpace(number))
	i := slices.IndexFunc(ps, func(p Proposal) bool { return p.Number == number })
	if i < 0 {
		var all []string
		for _, p := range ps {
			all = append(all, p.Number+" ("+p.Name+")")
		}
		have := "the proposals are " + strings.Join(all, ", ")
		if len(all) == 0 {
			have = "the report proposes nothing"
		}
		return Proposal{}, &msg.Refusal{Cause: "the retro has no proposal " + number + "; " + have,
			Expectation: "the number of a class in the chapter \"What we change\"", Remedy: "name one of these numbers"}
	}
	p := &ps[i]
	switch {
	case issue < 0:
		return Proposal{}, &msg.Refusal{Cause: fmt.Sprintf("%d is no issue", issue), Expectation: "the number of the issue", Remedy: "give the number that se-flow answered"}
	case issue > 0 && !p.Accepted:
		return Proposal{}, &msg.Refusal{Cause: "nobody accepted the proposal " + number + " (" + p.Name + ")",
			Expectation: "a person accepts a proposal before it gets an issue", Remedy: "ask the person; then se retro --accept " + number}
	case issue > 0 && p.Issue > 0 && p.Issue != issue:
		return Proposal{}, &msg.Refusal{Cause: fmt.Sprintf("the proposal %s (%s) has the issue #%d already", number, p.Name, p.Issue),
			Expectation: "one issue for a proposal", Remedy: fmt.Sprintf("go on with #%d, and close #%d", p.Issue, issue)}
	}
	p.Accepted = true
	if issue > 0 {
		p.Issue = issue
	}
	return *p, nil
}

// Record is the command that tells SE the issue of a proposal.
func Record(retro int, number string) string {
	return fmt.Sprintf("se retro --accept %s --of %d --issue <number>", number, retro)
}

// Brief gives what the session needs to write the issue of the accepted proposal p of the retro.
func Brief(retro int, p Proposal) string {
	var s strings.Builder
	fmt.Fprintf(&s, "accepted: proposal %s of retro %d, %s", p.Number, retro, p.Name)
	for _, f := range p.Findings {
		fmt.Fprintf(&s, "\n- %s: %s; %s", f.What, f.Evidence, f.Action)
	}
	if p.Issue > 0 {
		fmt.Fprintf(&s, "\nIts issue is #%d.", p.Issue)
		return s.String()
	}
	helps := "the requirement that the change helps"
	if p.Name == stepsRepeat {
		helps += ", and F22.e, for it builds a tool"
		s.WriteString("\nThe tool names this step under `replaces:` in its manifest.")
	}
	fmt.Fprintf(&s, "\nWrite one issue for all of it. It names %s, and retro %d, proposal %s in its refs. "+
		"It fixes every instance of the class. No measured time goes into it.", helps, retro, p.Number)
	s.WriteString("\n1. node .flow/flow.html new work-item <file>\n2. " + Record(retro, p.Number))
	return s.String()
}
