package data

import (
	"fmt"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

// OpenName and SnapshotName are the requests Pages answers here.
const (
	OpenName     = "pages/open"
	SnapshotName = "pages/snapshot"
)

// Module answers pages/snapshot in one workspace.
type Module struct {
	List      *List
	Workspace string
	Snap      Doors
}

// Snapshot answers pages/snapshot: the path of the file, or the rule's questions as lines (D13).
func (m *Module) Snapshot(ask msg.Message) ([]msg.Message, error) {
	r, err := request(ask, SnapshotName)
	if err != nil {
		return nil, err
	}
	name, _ := r.Args["page"].(string)
	text, _ := r.Args["choices"].(string)
	choices, err := Choices(text)
	if err != nil {
		return nil, err
	}
	res, err := Snapshot(m.List, m.Snap, Ask{Workspace: m.Workspace}, name, choices)
	if err != nil {
		return nil, err
	}
	if len(res.Questions) > 0 {
		a := &msg.Answer{Text: "the snapshot of " + name + " needs your choice", NeedsPerson: true}
		for _, q := range res.Questions {
			options := strings.Join(q.Options, "|")
			if options == "" {
				options = "..."
			}
			a.Lines = append(a.Lines, fmt.Sprintf("--choices %s=%s: %s", q.Key, options, q.Text))
		}
		return []msg.Message{a}, nil
	}
	return []msg.Message{&msg.Answer{Text: "snapshot of " + name, Link: res.Path}}, nil
}

// Choices reads the choices of a snapshot ask: key=value pairs split by commas.
func Choices(text string) (map[string]string, error) {
	out := map[string]string{}
	for _, pair := range strings.Split(text, ",") {
		if pair = strings.TrimSpace(pair); pair == "" {
			continue
		}
		k, v, ok := strings.Cut(pair, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, msg.Refuse(errid.PagesChoice, fmt.Sprintf("the choice %q has no key=value form", pair),
				"choices as key=value pairs split by commas", "write the choice as key=value")
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out, nil
}

// request gives ask as a request, or refuses it.
func request(ask msg.Message, name string) (*msg.Request, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, fmt.Sprintf("%s got a %s message", name, msg.NameOf(ask)),
			"a request message", "send a request on "+name)
	}
	return r, nil
}

// AnswerOpen is the one answer of pages/open: the link of the cockpit, se-flow's page, for the repository owner/name.
// No other page has a link (DEC-U90), so each other name is refused; a form has its own way (se form, DEC-U91).
func AnswerOpen(repo string, ask msg.Message) ([]msg.Message, error) {
	r, err := request(ask, OpenName)
	if err != nil {
		return nil, err
	}
	name, _ := r.Args["page"].(string)
	if name = strings.TrimSpace(name); name != "" && name != "cockpit" {
		return nil, msg.Refuse(errid.PagesUnknown, "SE opens no page "+name, "the page cockpit", "se cockpit")
	}
	link := CockpitLink(repo)
	return []msg.Message{&msg.Answer{Text: "the cockpit is se-flow's page: " + link, Link: link}}, nil
}
