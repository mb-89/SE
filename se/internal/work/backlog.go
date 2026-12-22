package work

import (
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/guard"
	"se/internal/items"
	"se/internal/msg"
)

// The requests that put an item into the backlog and take it out (F53.a). Only the person's act does either.
const (
	BacklogName   = "work/backlog"
	UnbacklogName = "work/unbacklog"
	queryName     = "items/query"
)

// Backlog answers work/backlog: it marks the item with the person's reason.
func (m *Module) Backlog(ask msg.Message) ([]msg.Message, error) {
	return m.mark(ask, BacklogName, &msg.Verdict{Type: "verdict", V: msg.Version("verdict"), Allow: true})
}

// Unbacklog answers work/unbacklog: it takes the mark off the item. What the person put into the backlog below it has a mark
// of its own, and stays there (F53.e).
func (m *Module) Unbacklog(ask msg.Message) ([]msg.Message, error) {
	return m.mark(ask, UnbacklogName, &msg.Answer{Type: "answer", V: msg.Version("answer")})
}

// mark does the act on the item that the ask names, and gives done.
func (m *Module) mark(ask msg.Message, act string, done msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, &msg.Refusal{Cause: act + " got a " + msg.NameOf(ask), Expectation: act + " answers a request", Remedy: "send a request"}
	}
	if no := guard.Permit(r.Actor, r.Proof, act); no != nil {
		return nil, no
	}
	id, _ := r.Args["item"].(string)
	reason, _ := r.Args["reason"].(string)
	if reason = strings.TrimSpace(reason); act == BacklogName && reason == "" {
		return nil, &msg.Refusal{Cause: "no reason is given", Expectation: "an item goes into the backlog with the person's reason",
			Remedy: "say why " + id + " waits"}
	}
	p, no, err := m.fileOf(id)
	if err != nil {
		return nil, err
	}
	if no != nil {
		return nil, no
	}
	return []msg.Message{done}, m.Files.Update(p, m.Files.Owner(p), func(old []byte) ([]byte, error) {
		if _, in := items.Backlog(old); !in && act == UnbacklogName {
			return nil, nil
		}
		return items.SetBacklog(old, reason)
	})
}

// fileOf gives the file that is the item with the ID, or the refusal of an ID that no file has for itself.
func (m *Module) fileOf(id string) (string, *msg.Refusal, error) {
	all, err := m.Port.Call(queryName, &msg.Request{Kind: queryName, Args: map[string]any{}, Actor: "agent"})
	if err != nil {
		return "", nil, err
	}
	var ids []string
	page := "" // a page that defines it beside other items
	for _, a := range all {
		it, ok := a.(*msg.Item)
		if !ok || items.Planted(it.Path) {
			continue
		}
		own, _ := it.Fields["id"].(string)
		if doc, _ := it.Fields["se"].(map[string]any); own == "" { // a document from a template of SE
			own, _ = doc["id"].(string)
		}
		if own == id {
			return it.Path, nil, nil
		}
		if own != "" {
			ids = append(ids, own)
		}
		if page == "" && slices.ContainsFunc(items.Definitions(it.Path, []byte(it.Body)), func(d items.Requirement) bool { return d.ID == id }) {
			page = it.Path
		}
	}
	const want = "the ID of an item with a file of its own"
	if page != "" {
		return "", &msg.Refusal{Cause: id + " stands in " + page + " with other items", Expectation: want, Remedy: "give it a file of its own"}, nil
	}
	remedy := "give the item its ID in the front matter of a Markdown file (id: " + id + ")"
	if near := cli.Closest(id, ids); len(near) > 0 {
		remedy = "use " + strings.Join(near, " or ")
	}
	return "", &msg.Refusal{Cause: "nothing has the ID " + id, Expectation: want, Remedy: remedy}, nil
}
