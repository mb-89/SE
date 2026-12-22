package forms

import (
	"encoding/json"
	"strings"
	"sync"

	"se/internal/io/browser"
	"se/internal/msg"
	"se/internal/pages/acts"
	"se/internal/pages/data"
	"se/process/pages/form"
)

// served answers the browser for the pages of the workspace.
type served struct {
	busy   *sync.Mutex
	pages  *data.List
	in     form.Input
	reader *Module
	acts   *acts.Module
}

// server gives the door for them.
func (s *served) server(touch func()) *browser.Server {
	return &browser.Server{Page: s.page, Post: s.post, Verbs: []string{"send", "arm", "confirm"}, Touch: touch}
}

func (s *served) page(name, item string) ([]byte, error) {
	p, ok := s.pages.Get(name)
	if !ok || p.Kind != data.Ready {
		return nil, browser.ErrNoPage
	}
	s.busy.Lock()
	defer s.busy.Unlock()
	return p.Bytes(data.Ask{Served: true}, map[string]string{form.Item: item})
}

// post takes what a page sent: the answers of a form, or the two presses of a decision (PG4).
func (s *served) post(name, verb string, body []byte) ([]byte, error) {
	p, ok := s.pages.Get(name)
	if !ok || (verb == "send") != (p.Decisions == nil) {
		return nil, browser.ErrNoPage
	}
	switch verb {
	case "arm":
		return s.arm(name, body)
	case "confirm":
		return s.confirm(p, body)
	}
	var in struct{ Page, To string }
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, err
	}
	s.busy.Lock()
	defer s.busy.Unlock()
	return json.Marshal(s.send(in.Page, in.To))
}

// sent is the answer of a Send: the page drawn again, with the file that holds the answers now, or only what SE says.
type sent struct {
	Page string `json:"page,omitempty"`
	Item string `json:"item,omitempty"`
	Says string `json:"says"`
}

// send takes the answers of the page and draws it again: each problem stands at its field, with what was typed.
func (s *served) send(page, to string) sent {
	no := func(err error) sent {
		says := err.Error()
		if r, ok := err.(*msg.Refusal); ok {
			says = r.Cause + ". " + strings.ToUpper(r.Remedy[:1]) + r.Remedy[1:] + "."
			if r.ID == "form/no-file" {
				says = "Name the file in the project first."
			}
		}
		return sent{Says: says}
	}
	res, err := s.reader.Read([]byte(page), to)
	if err != nil {
		return no(err)
	}
	d := form.Drawing{Served: true, Answers: res.Answers, Problems: res.Problems, Says: res.Says(), Failed: len(res.Problems) > 0, To: to}
	for _, t := range s.reader.Templates {
		if t.Ref() == res.Template {
			d.Template = t
		}
	}
	home := res.Item
	if home == "" {
		home = res.Home
	}
	if home != "" {
		e, err := s.in.Find(home)
		if err != nil {
			return no(err)
		}
		d.Existing = &e
	}
	b, err := form.Draw(d, s.in.Tokens)
	if err != nil {
		return no(err)
	}
	return sent{Page: string(b), Item: home, Says: res.Says()}
}

// Says gives the result for the line beside Send.
func (r Result) Says() string {
	return strings.TrimSuffix(r.Text(), ":") + map[bool]string{true: ".", false: ""}[len(r.Problems) > 0]
}
