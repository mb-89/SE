package acts

import (
	"errors"
	"maps"

	"se/internal/msg"
	"se/internal/pages/data"
)

// Request is a decision whose yes is a request on the hub, such as the verdict on a gate.
type Request struct {
	data.Decision
	Name string         // the request, such as "gate/verdict"
	Args map[string]any // what the page fixes
	Text string         // the argument that takes what the person typed; "" for none
}

// Requests makes the two functions of a page from its requests: a yes asks the hub, as the person with the proof of the
// button. The part that answers decides whether it may be.
func Requests(list func(data.Ask) ([]Request, error), ask func(name string, r *msg.Request) (msg.Message, error)) (func(data.Ask) ([]data.Decision, error), func(data.Who, []data.Answer) ([]data.Outcome, error)) {
	decisions := func(a data.Ask) (out []data.Decision, err error) {
		rs, err := list(a)
		for _, r := range rs {
			r.Acts, r.Press = []string{data.ActBless}, true
			out = append(out, r.Decision)
		}
		return out, err
	}
	return decisions, func(who data.Who, answers []data.Answer) ([]data.Outcome, error) {
		if r := who.Refused(); r != nil {
			return nil, r
		}
		rs, err := list(data.Ask{Served: true})
		if err != nil {
			return nil, err
		}
		var out []data.Outcome
		for _, a := range answers {
			for _, r := range rs {
				if r.ID != a.ID {
					continue
				}
				args := maps.Clone(r.Args)
				if args == nil {
					args = map[string]any{}
				}
				if r.Text != "" && a.Text != "" {
					args[r.Text] = a.Text
				}
				o := data.Outcome{ID: a.ID, Text: r.Did(a)}
				got, err := ask(r.Name, &msg.Request{Kind: r.Name, Args: args, Actor: who.Actor, Proof: who.Proof})
				var no *msg.Refusal
				switch {
				case errors.As(err, &no):
					o.Refusal = no
				case err != nil:
					o.Refusal = refuse("ask", r.Name+": "+err.Error(), "an answer to the request", "try again")
				default:
					switch x := got.(type) {
					case *msg.Answer:
						o.Text = x.Text
					case *msg.Verdict:
						if !x.Allow {
							o.Refusal = refuse("verdict", x.Cause, x.Expectation, x.Remedy)
						}
					}
				}
				out = append(out, o)
			}
		}
		return out, nil
	}
}
