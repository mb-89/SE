package issues

import (
	"fmt"
	sio "se/internal/io"
	"strings"

	"se/internal/msg"
)

// Text gives the report as the tool's answer: the counts first, then what is for the person (DEC-U62: no count
// that is 0).
func (r Report) Text() string {
	type count struct {
		n          int
		dry, wrote string
	}
	counts := []count{
		{r.Created, "to create", "created"}, {r.Updated, "to update", "updated"}, {r.Linked, "to link", "linked"},
		{r.Unlinked, "to unlink", "unlinked"}, {r.Closed, "to close", "closed"}, {r.Made, "labels to make", "labels made"},
	}
	var parts []string
	for _, c := range counts {
		if c.n == 0 {
			continue
		}
		if r.Dry {
			parts = append(parts, fmt.Sprintf("%d %s", c.n, c.dry))
		} else {
			parts = append(parts, fmt.Sprintf("%d %s", c.n, c.wrote))
		}
	}
	head := fmt.Sprintf("%s, iteration %s: ", r.Repo, r.Iter)
	if r.Dry {
		head = "Dry run, nothing written. " + head
	}
	var b strings.Builder
	switch {
	case len(parts) == 0:
		b.WriteString(head + "in step with the plan, no write.")
	case r.Dry:
		fmt.Fprintf(&b, "%s%s; %d writes, about %d s at one write a second.", head, strings.Join(parts, ", "), r.Writes, r.Writes)
	default:
		fmt.Fprintf(&b, "%s%s; %d writes.", head, strings.Join(parts, ", "), r.Writes)
	}
	if r.Waited > 0 {
		fmt.Fprintf(&b, " Waited %s for GitHub's rate limit.", r.Waited)
	}
	if r.Stopped != "" {
		fmt.Fprintf(&b, "\nStopped for GitHub's rate limit. Run plan publish again from %s; it goes on where it stopped.", r.Stopped)
	}
	if len(r.Notes) > 0 {
		b.WriteString("\nFor the person:")
		for _, n := range r.Notes {
			ref := n.ID
			if n.Issue != "" {
				ref = n.Issue + " (" + n.ID + ")"
			}
			b.WriteString("\n- " + ref + ": " + n.Why)
		}
	}
	return b.String()
}

// Publish answers the agent tool `plan publish` (request plan/publish): a dry run unless args write is true.
// repos is the setting plan.repos. A refusal is a *msg.Refusal.
func Publish(d Deps, args map[string]any, repos []string) (*msg.Answer, error) {
	o := Options{Repos: repos}
	o.Write, _ = args["write"].(bool)
	o.Iter, _ = args["iter"].(string)
	o.Cut, _ = args["cut"].(string)
	r, err := Write(d, o)
	if err != nil {
		return nil, err
	}
	return &msg.Answer{Text: r.Text(), NeedsPerson: len(r.Notes) > 0}, nil
}

// Publisher is the binding of plan/publish on the hub (MSG1.6 D7): the instance work answers it with Publish.
// Repos is the setting plan.repos.
type Publisher struct {
	Deps  Deps
	Repos []string
}

// Serve answers plan/publish on the port of the instance work until stop.
func (p *Publisher) Serve(port sio.HubPort) (stop func(), err error) {
	return port.Answer("plan/publish", p.Ask)
}

// Raw answers the JSON bytes of an ask. A newer major version is refused before anything is read.
func (p *Publisher) Raw(ask []byte) ([]msg.Message, error) {
	m, err := msg.Decode(ask)
	if err != nil {
		return nil, err
	}
	return p.Ask(m)
}

// Ask answers one ask of plan/publish. An ask outside assume ({write?: bool, iter?: text, cut?: text}) is refused
// and nothing is read or written.
func (p *Publisher) Ask(ask msg.Message) ([]msg.Message, error) {
	req, ok := ask.(*msg.Request)
	if !ok || req.Kind != "plan/publish" {
		return nil, &msg.Refusal{Cause: "the ask is not a request of plan/publish", Expectation: "the Work queue answers plan/publish here",
			Remedy: "ask the element that answers it"}
	}
	contract := "the contract of plan/publish takes write (bool), iter and cut (texts)"
	for k, v := range req.Args {
		switch k {
		case "write":
			if _, ok := v.(bool); ok {
				continue
			}
		case "iter", "cut":
			if s, ok := v.(string); ok && s != "" {
				continue
			}
		default:
			return nil, &msg.Refusal{Cause: "plan/publish takes no arg " + k, Expectation: contract, Remedy: "leave out " + k}
		}
		return nil, &msg.Refusal{Cause: fmt.Sprintf("the arg %s is %v", k, v), Expectation: contract,
			Remedy: "give " + k + " in its type, or leave it out"}
	}
	a, err := Publish(p.Deps, req.Args, p.Repos)
	if err != nil {
		return nil, err
	}
	return []msg.Message{a}, nil
}
