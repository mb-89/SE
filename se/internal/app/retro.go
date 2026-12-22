package app

import (
	"errors"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/msg"
)

// The answer of retro/run (LN2): se retro in the shell and the agent's se_retro. The part
// Answers of the resident answers it.

// retroRequest is the request; retroInstance is the module of the wiring that answers it.
const (
	retroRequest  = "retro/run"
	retroInstance = learn.ModuleName
)

// runRetro answers one ask of retro/run with the report's place and its bottom line.
func runRetro(x sio.IO) func(msg.Message) ([]msg.Message, error) {
	return func(ask msg.Message) ([]msg.Message, error) {
		q, ok := ask.(*msg.Request)
		if !ok {
			return nil, &msg.Refusal{Cause: retroRequest + " got a " + msg.NameOf(ask) + " message", Expectation: "a request message", Remedy: "se retro"}
		}
		if why := foreign(x); why != "" {
			return nil, &msg.Refusal{Cause: "foreign project: SE keeps no retro here", Expectation: "an SE project", Remedy: why}
		}
		asked, _ := q.Args["overhaul"].(bool)
		r, err := learn.RunRetro(x, learn.Ask{Overhaul: asked, Rules: switchable()})
		var refused *msg.Refusal
		switch {
		case errors.As(err, &refused):
			return nil, refused
		case err != nil:
			return nil, &msg.Refusal{Cause: "the retro did not finish: " + err.Error(), Expectation: "a report in the local store of SE",
				Remedy: "repair what the cause names, then se retro again"}
		}
		link := r.Page
		if link == "" {
			link = r.Dir + "/manifest.md"
		}
		return []msg.Message{&msg.Answer{Text: r.Text, Link: link}}, nil
	}
}

// switchable gives the ids of the rules a person may switch off: the project's rules, not SE's own failures (se-...).
func switchable() []string {
	var rules []string
	for k := range checks.Settings() {
		if id, ok := strings.CutPrefix(k, "rule."); ok && strings.HasSuffix(id, ".on") {
			if id = strings.TrimSuffix(id, ".on"); id != "all" && !strings.HasPrefix(id, "se-") {
				rules = append(rules, id)
			}
		}
	}
	slices.Sort(rules)
	return rules
}

// serveRetro starts the answer to retro/run on the hub of x. It gives the requests it answers and the stop. With no
// hub, it answers none.
func serveRetro(x sio.IO) (answered []string, stop func(), err error) {
	if x.Hub == nil {
		return nil, func() {}, nil
	}
	if hub.Resident(x.Hub) {
		return []string{retroRequest}, func() {}, nil
	}
	p, err := x.Hub.Port(retroInstance)
	if err != nil {
		return nil, nil, err
	}
	s, err := p.Answer(retroRequest, runRetro(x))
	if err != nil {
		return nil, nil, err
	}
	return []string{retroRequest}, s, nil
}
