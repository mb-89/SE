package work

import (
	"encoding/json"
	"errors"
	"fmt"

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

// Trailed gives the commits of ref with a checkpoint's trailer, newest first, and where ref begins. vc/read knows the key.
func (h HubGit) Trailed(ref, _ string) (cs []sio.Commit, from []string, err error) {
	it, err := h.call(map[string]any{"op": "trailed", "ref": ref})
	if err != nil {
		return nil, nil, err
	}
	return cs, from, errors.Join(field(it, "trailed", &cs), field(it, "from", &from))
}

// Files gives the paths of the files at ref, sorted, or sio.ErrNotFound for a path that the commit does not hold.
func (h HubGit) Files(ref string) ([]string, error) {
	var out []string
	err := h.decode(map[string]any{"op": "files", "ref": ref}, "files", &out)
	return out, unheld(err)
}

// Head gives the newest commit of ref, with no files (VC1.5): one commit, whatever the history. A ref with no commit
// gives sio.ErrNotFound.
func (h HubGit) Head(ref string) (sio.Commit, error) {
	var out sio.Commit
	err := h.decode(map[string]any{"op": "head", "ref": ref}, "head", &out)
	var r *msg.Refusal
	if errors.As(err, &r) && r.ID == "vc.ref.unknown" {
		return out, sio.ErrNotFound
	}
	return out, err
}

// Show gives the bytes of a file at ref, or sio.ErrNotFound when the ref does not hold it.
func (h HubGit) Show(ref, p string) ([]byte, error) {
	it, err := h.call(map[string]any{"op": "show", "ref": ref, "path": p})
	if err != nil {
		return nil, unheld(err)
	}
	return []byte(it.Body), nil
}

// unheld gives sio.ErrNotFound for the refusal of a path that the ref does not hold, else err.
func unheld(err error) error {
	var r *msg.Refusal
	if errors.As(err, &r) && r.ID == "vc.path.unknown" {
		return sio.ErrNotFound
	}
	return err
}

// Changed gives the paths where the working tree differs from base, untracked files included.
func (h HubGit) Changed(base string) ([]string, error) {
	var out []string
	err := h.decode(map[string]any{"op": "changed", "ref": base}, "changed", &out)
	return out, err
}

// decode asks vc/read with args and reads the field of the answer's item into out: the wire's commits (id, date,
// author, message, trailers, files) and lists are the JSON form of the Go values.
func (h HubGit) decode(args map[string]any, name string, out any) error {
	it, err := h.call(args)
	if err != nil {
		return err
	}
	return field(it, name, out)
}

func field(it *msg.Item, name string, out any) error {
	b, err := json.Marshal(it.Fields[name])
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}
