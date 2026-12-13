package private

import (
	"fmt"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// Door is the Learn element's way out of a session (P5): its caller ports items/put, person/ask and programs/run,
// with the private check in front. Port is the port of the instance learn; Actor and Session go on every ask.
type Door struct {
	Port    sio.HubPort
	List    *List
	Actor   string
	Session string
}

// Put writes an item through items/put. An item of template note is refused and nothing is sent. The body and
// every text in the fields are scrubbed first. A refusal of the responder reaches the caller unchanged.
func (d Door) Put(path, template string, fields map[string]any, body string) (*msg.Item, error) {
	if template == KindNote || strings.HasPrefix(template, KindNote+"/") {
		return nil, noteRefusal()
	}
	clean, _ := d.List.Scrub(body)
	args := map[string]any{"path": path, "template": template, "fields": d.scrubAll(fields).(map[string]any)}
	if body != "" {
		args["body"] = clean
	}
	ms, err := d.call("items/put", args)
	if err != nil {
		return nil, err
	}
	it, ok := ms[0].(*msg.Item)
	if !ok {
		return nil, fmt.Errorf("items/put gave a %s, not an item", msg.NameOf(ms[0]))
	}
	return it, nil
}

// Ask puts a question to the person through person/ask. The question and the answer stay in the session, so they
// pass unchanged.
func (d Door) Ask(question string, choices []string) (*msg.Answer, error) {
	args := map[string]any{"question": question}
	if len(choices) > 0 {
		cs := make([]any, len(choices))
		for i, c := range choices {
			cs[i] = c
		}
		args["choices"] = cs
	}
	return d.answer("person/ask", args)
}

// Run runs a program through programs/run. The ask is sent unchanged; the answer's text and lines are scrubbed,
// because program output goes into findings.
func (d Door) Run(program string, args []string) (*msg.Answer, error) {
	as := make([]any, len(args))
	for i, a := range args {
		as[i] = a
	}
	a, err := d.answer("programs/run", map[string]any{"program": program, "args": as})
	if err != nil {
		return nil, err
	}
	a.Text, _ = d.List.Scrub(a.Text)
	for i, l := range a.Lines {
		a.Lines[i], _ = d.List.Scrub(l)
	}
	return a, nil
}

// call sends one ask of kind name and gives the answer; it fails on an empty answer.
func (d Door) call(name string, args map[string]any) ([]msg.Message, error) {
	ms, err := d.Port.Call(name, &msg.Request{Kind: name, Args: args, Actor: d.Actor, Session: d.Session})
	if err != nil {
		return nil, err
	}
	if len(ms) == 0 {
		return nil, fmt.Errorf("%s gave no answer", name)
	}
	return ms, nil
}

// answer sends one ask of kind name and gives its answer message.
func (d Door) answer(name string, args map[string]any) (*msg.Answer, error) {
	ms, err := d.call(name, args)
	if err != nil {
		return nil, err
	}
	a, ok := ms[0].(*msg.Answer)
	if !ok {
		return nil, fmt.Errorf("%s gave a %s, not an answer", name, msg.NameOf(ms[0]))
	}
	return a, nil
}

// scrubAll gives a copy of v with every text scrubbed, through maps and lists.
func (d Door) scrubAll(v any) any {
	switch x := v.(type) {
	case nil:
		return map[string]any{}
	case string:
		s, _ := d.List.Scrub(x)
		return s
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = d.scrubAll(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = d.scrubAll(e)
		}
		return out
	case []string:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = d.scrubAll(e)
		}
		return out
	}
	return v
}
