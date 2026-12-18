package work

import (
	"errors"
	"fmt"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// HubGit reads version control through vc/read on the hub (N5): the log with its trailers, a file at a ref and
// the changed paths. It is what state.Read needs; the Work module owns no Git door.
type HubGit struct{ Port sio.HubPort }

// call asks vc/read with args and gives the item of the answer.
func (h HubGit) call(args map[string]any) (*msg.Item, error) {
	ms, err := h.Port.Call("vc/read", &msg.Request{Kind: "vc/read", Args: args, Actor: "agent"})
	if err != nil {
		return nil, err
	}
	if len(ms) != 1 {
		return nil, fmt.Errorf("vc/read %s gave %d messages, want one item", args["op"], len(ms))
	}
	it, ok := ms[0].(*msg.Item)
	if !ok {
		return nil, fmt.Errorf("vc/read %s gave a %s, want an item", args["op"], msg.NameOf(ms[0]))
	}
	return it, nil
}

// Log gives the commits of ref and its ancestors, newest first.
func (h HubGit) Log(ref string) ([]sio.Commit, error) {
	it, err := h.call(map[string]any{"op": "log", "ref": ref})
	if err != nil {
		return nil, err
	}
	list, _ := it.Fields["log"].([]any)
	out := make([]sio.Commit, 0, len(list))
	for _, e := range list {
		m, _ := e.(map[string]any)
		c := sio.Commit{ID: text(m, "id"), Author: text(m, "author"), Message: text(m, "message"), Files: texts(m["files"])}
		c.Date, _ = time.Parse("2006-01-02T15:04:05Z", text(m, "date"))
		ts, _ := m["trailers"].([]any)
		for _, t := range ts {
			tm, _ := t.(map[string]any)
			c.Trailers = append(c.Trailers, sio.Trailer{Key: text(tm, "key"), Value: text(tm, "value")})
		}
		out = append(out, c)
	}
	return out, nil
}

// Head gives the newest commit of ref, with no files (VC1.5): one commit, whatever the history.
func (h HubGit) Head(ref string) (sio.Commit, error) {
	it, err := h.call(map[string]any{"op": "head", "ref": ref})
	if err != nil {
		return sio.Commit{}, err
	}
	m, _ := it.Fields["head"].(map[string]any)
	c := sio.Commit{ID: text(m, "id"), Author: text(m, "author"), Message: text(m, "message")}
	c.Date, _ = time.Parse("2006-01-02T15:04:05Z", text(m, "date"))
	ts, _ := m["trailers"].([]any)
	for _, t := range ts {
		tm, _ := t.(map[string]any)
		c.Trailers = append(c.Trailers, sio.Trailer{Key: text(tm, "key"), Value: text(tm, "value")})
	}
	return c, nil
}

// Show gives the bytes of a file at ref, or sio.ErrNotFound when the ref does not hold it.
func (h HubGit) Show(ref, p string) ([]byte, error) {
	it, err := h.call(map[string]any{"op": "show", "ref": ref, "path": p})
	var r *msg.Refusal
	if errors.As(err, &r) && strings.Contains(r.Expectation, "a file the ref holds") {
		return nil, sio.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return []byte(it.Body), nil
}

// Changed gives the paths where the working tree differs from base, untracked files included.
func (h HubGit) Changed(base string) ([]string, error) {
	it, err := h.call(map[string]any{"op": "changed", "ref": base})
	if err != nil {
		return nil, err
	}
	return texts(it.Fields["changed"]), nil
}

func text(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

// texts gives the texts of a list of the wire.
func texts(v any) []string {
	if s, ok := v.([]string); ok {
		return s
	}
	list, _ := v.([]any)
	out := make([]string, 0, len(list))
	for _, e := range list {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
