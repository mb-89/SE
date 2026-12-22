package data

import (
	"fmt"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// OpenName and SnapshotName are the requests Pages answers here.
const (
	OpenName     = "pages/open"
	SnapshotName = "pages/snapshot"
)

// Module is the Pages module's answer to pages/open and pages/snapshot in one workspace. Repo is the workspace's
// GitHub repository, owner/name, which the cockpit's link names; "" for none.
type Module struct {
	List      *List
	Workspace string
	Repo      string
	Open      OpenDoors
	Snap      Doors
}

// Serve answers pages/open and pages/snapshot on the port of the instance pages until stop.
func (m *Module) Serve(p sio.HubPort) (stop func(), err error) {
	stopOpen, err := p.Answer(OpenName, m.open)
	if err != nil {
		return nil, err
	}
	stopSnap, err := p.Answer(SnapshotName, m.snapshot)
	if err != nil {
		stopOpen()
		return nil, err
	}
	return func() { stopSnap(); stopOpen() }, nil
}

// open answers pages/open: page defaults to the cockpit (D1). The cockpit is se-flow's page (the person, 21 Dec):
// its answer is the link, and no server starts.
func (m *Module) open(ask msg.Message) ([]msg.Message, error) {
	r, err := request(ask, OpenName)
	if err != nil {
		return nil, err
	}
	name, _ := r.Args["page"].(string)
	if name == "" || name == "cockpit" {
		return OpenCockpit(m.Repo), nil
	}
	o, err := Open(m.List, m.Open, Ask{Workspace: m.Workspace}, name)
	if err != nil {
		return nil, err
	}
	return []msg.Message{&msg.Answer{Text: o.Text, Link: o.Link}}, nil
}

// snapshot answers pages/snapshot: the path of the file, or the rule's questions as lines (D13).
func (m *Module) snapshot(ask msg.Message) ([]msg.Message, error) {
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
			a.Lines = append(a.Lines, fmt.Sprintf("--choices %s=%s: %s", q.Key, strings.Join(q.Options, "|"), q.Text))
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
			return nil, &msg.Refusal{ID: "pages.choice", Cause: fmt.Sprintf("the choice %q has no key=value form", pair),
				Expectation: "choices as key=value pairs split by commas", Remedy: "write the choice as key=value"}
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out, nil
}

// request gives ask as a request, or refuses it.
func request(ask msg.Message, name string) (*msg.Request, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, &msg.Refusal{ID: "msg.type", Cause: fmt.Sprintf("%s got a %s message", name, msg.NameOf(ask)),
			Expectation: "a request message", Remedy: "send a request on " + name}
	}
	return r, nil
}

// OpenCockpit is the answer of pages/open for the cockpit: se-flow's link for the repository owner/name.
func OpenCockpit(repo string) []msg.Message {
	link := CockpitLink(repo)
	return []msg.Message{&msg.Answer{Text: "the cockpit is se-flow's page: " + link, Link: link}}
}
