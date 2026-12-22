package app

import (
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
	c := x.Harness.Caller(x.Env)
	if c.By != "person" || c.Within || t.In == nil || x.Programs == nil || !x.Programs.Terminal(t.In) {
		return cli.Result(says).Warn("only the person gives the verdict of "+s.ID, "the person reads "+state.Places(s)+" and types se "+s.ID+" in a terminal of their own")
	}
	if !t.Confirm(says + "\n  report: " + state.Places(s) + "\nGive this verdict?") {
		return cli.Result("no verdict: " + s.ID + " waits; for another one, change the line Verdict in the report, then se " + s.ID)
	}
	return state.Verdict(x, s.ID, p.Word, p.Fixes)
}

// serveVerdict answers gate/verdict in the daemon, for a page of SE. The rung of the one who asks comes before all else: an
// agent proposes a verdict and never gives one.
func serveVerdict(p sio.HubPort, x sio.IO) (stop func(), err error) {
	if x.Files == nil || x.VCS == nil {
		return func() {}, nil
	}
	return p.Answer(verdictName, func(ask msg.Message) ([]msg.Message, error) {
		r, ok := ask.(*msg.Request)
		if !ok {
			return nil, &msg.Refusal{Cause: "the ask is no request", Expectation: "a request of " + verdictName, Remedy: "send one"}
		}
		if no := guard.Permit(r.Actor, r.Proof, verdictName); no != nil {
			return nil, no
		}
		gate, _ := r.Args["gate"].(string)
		word, _ := r.Args["verdict"].(string)
		a := state.Verdict(x, gate, word, texts(r.Args["fixes"]))
		if a.Kind != cli.Done {
			return nil, &msg.Refusal{Cause: a.Note.Cause, Expectation: "the verdict of the person on an open gate", Remedy: a.Note.Remedy}
		}
		derived(x)
		return []msg.Message{&msg.Verdict{Type: "verdict", V: msg.Version("verdict"), Allow: true, Reason: a.Result}}, nil
	})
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
