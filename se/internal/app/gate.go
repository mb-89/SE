package app

import (
	"cmp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// verdictName is the request with the verdict of the person on a gate (F61.d).
const verdictName = "gate/verdict"

// verdict asks the person for their verdict on the open gate s, in a terminal of their own: y confirms the proposal of the
// report. An agent, and a person who types inside a session, get the answer that the gate waits (F61.d).
func verdict(x sio.IO, s state.Step, t cli.Term) cli.Answer {
	p, _, err := wstate.Proposal(s.Holds, x.Files)
	if err != nil {
		return cli.Fail("cannot read the report of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	says := s.ID + ": waits for the verdict of the person; the reviewer proposes: " + strings.Join(append([]string{p.Word}, p.Fixes...), "\n  fix: ")
	if !ownTerminal(x, t) {
		return cli.Result(says).Warn("only the person gives the verdict of "+s.ID, "the person reads "+state.Places(s)+" and types se "+s.ID+" in a terminal of their own")
	}
	if !t.Confirm(says + "\n  report: " + state.Places(s) + "\nGive this verdict?") {
		return cli.Result("no verdict: " + s.ID + " waits; for another one, change the line Verdict in the report, then se " + s.ID)
	}
	var backlog []wstate.Answer
	if p.Word != wstate.Failed {
		items, err := backlogged(x)
		if err != nil {
			return cli.Fail("cannot read the backlogged items ("+err.Error()+")", "se "+s.ID+" again")
		}
		for _, it := range items { // each gate asks anew (F53.d)
			switch strings.ToLower(t.Ask(it.ID + " " + it.Title + ", reason: " + cmp.Or(it.Reason, "no reason given") + ". Keep it backlogged, or work on it? [k/w]")) {
			case "k", "keep":
				backlog = append(backlog, wstate.Answer{Item: it.ID, Path: it.Path})
			case "w", "work":
				backlog = append(backlog, wstate.Answer{Item: it.ID, Path: it.Path, Work: true})
			}
		}
	}
	return give(x, s, p.Word, p.Fixes, backlog)
}

// ownTerminal says whether a person typed the command in a terminal of their own: no agent, and nothing inside a session.
func ownTerminal(x sio.IO, t cli.Term) bool {
	c := x.Harness.Caller(x.Env)
	return c.By == "person" && !c.Within && t.In != nil && x.Programs != nil && x.Programs.Terminal(t.In)
}

// give records the verdict once nothing that somebody noted is left with no answer: "failed" needs none of that.
func give(x sio.IO, s state.Step, word string, fixes []string, backlog []wstate.Answer) cli.Answer {
	if word != wstate.Failed {
		if a := unsettled(x, s, backlog); a != nil {
			return *a
		}
	}
	return state.Verdict(x, s.ID, word, fixes, backlog)
}

// serveVerdict answers gate/verdict in the daemon, for a page of SE. The sentinel judges the one who asks before all else, at
// the level of its rule acts.reserved: an agent proposes a verdict and gives none.
func serveVerdict(p sio.HubPort, x sio.IO) (stop func(), err error) {
	if x.Files == nil || x.VCS == nil {
		return func() {}, nil
	}
	return p.Answer(verdictName, func(ask msg.Message) ([]msg.Message, error) {
		r, ok := ask.(*msg.Request)
		if !ok {
			return nil, &msg.Refusal{Cause: "the ask is no request", Expectation: "a request of " + verdictName, Remedy: "send one"}
		}
		if no := permitted(p, r); no != nil {
			return nil, no
		}
		gate, _ := r.Args["gate"].(string)
		word, _ := r.Args["verdict"].(string)
		model, err := state.Model(x.Files, x.VCS)
		if err != nil {
			return nil, err
		}
		s := state.Step{ID: gate} // state.Verdict refuses what is no gate
		if i := slices.IndexFunc(model, func(m state.Step) bool { return m.ID == gate }); i >= 0 {
			s = model[i]
		}
		a := give(x, s, word, texts(r.Args["fixes"]), nil)
		if a.Kind != cli.Done {
			return nil, &msg.Refusal{Cause: a.Note.Cause, Expectation: "the verdict of the person on an open gate", Remedy: a.Note.Remedy}
		}
		derived(x)
		return []msg.Message{&msg.Verdict{Type: "verdict", V: msg.Version("verdict"), Allow: true, Reason: a.Result}}, nil
	})
}

// permitted asks the sentinel about the reserved request r: nil, or its refusal. Where no sentinel answers, only the rung and
// the proof count.
func permitted(p sio.HubPort, r *msg.Request) error {
	ms, err := p.Call(guard.Name, &msg.Action{Actor: r.Actor, Via: "page", Tool: r.Kind, Args: []string{}, Paths: []string{}, Act: r.Kind, Proof: r.Proof, Session: r.Session})
	if err == nil && len(ms) == 1 {
		if v, ok := ms[0].(*msg.Verdict); ok {
			if v.Allow {
				return nil
			}
			return &msg.Refusal{Cause: v.Cause, Expectation: v.Expectation, Remedy: v.Remedy}
		}
	}
	if no := guard.Permit(r.Actor, r.Proof, r.Kind); no != nil {
		return no
	}
	return nil
}

// texts gives the texts of a list from JSON, or as its writer made it.
func texts(v any) []string {
	var out []string
	switch l := v.(type) {
	case []string:
		out = l
	case []any:
		for _, x := range l {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}
