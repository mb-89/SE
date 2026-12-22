package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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
	var out []sio.Commit
	err := h.decode(map[string]any{"op": "log", "ref": ref}, "log", &out)
	return out, err
}

// Head gives the newest commit of ref, with no files (VC1.5): one commit, whatever the history.
func (h HubGit) Head(ref string) (sio.Commit, error) {
	var out sio.Commit
	err := h.decode(map[string]any{"op": "head", "ref": ref}, "head", &out)
	return out, err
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

// Files gives the paths of the files committed at ref.
func (h HubGit) Files(ref string) ([]string, error) {
	var out []string
	err := h.decode(map[string]any{"op": "files", "ref": ref}, "files", &out)
	return out, err
}

// Changed gives the paths where the working tree differs from base, untracked files included.
func (h HubGit) Changed(base string) ([]string, error) {
	var out []string
	err := h.decode(map[string]any{"op": "changed", "ref": base}, "changed", &out)
	return out, err
}

// decode asks vc/read with args and reads the field of the answer's item into out: the wire's commits (id, date,
// author, message, trailers, files) and lists are the JSON form of the Go values.
func (h HubGit) decode(args map[string]any, field string, out any) error {
	it, err := h.call(args)
	if err != nil {
		return err
	}
	b, err := json.Marshal(it.Fields[field])
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}
