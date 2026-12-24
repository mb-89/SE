package work

import (
	"encoding/json"
	"errors"
	"fmt"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/port"
	"se/internal/msg"
)

// HubGit reads version control through vc/read on the hub (N5): the checkpoints, the files of a commit and the
// changed paths. It is what state.Read needs; the Work module owns no Git door.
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

// Behind gives what the remote's default branch had more at the last fetch, in words; "" for nothing.
func (h HubGit) Behind() (string, error) {
	var out string
	err := h.decode(map[string]any{"op": "behind"}, "behind", &out)
	return out, err
}

// Log gives the commits of ref with their files, newest first; a range "a..b" gives the commits of b that a lacks.
func (h HubGit) Log(ref string) ([]sio.Commit, error) {
	var out []sio.Commit
	err := h.decode(map[string]any{"op": "log", "ref": ref}, "log", &out)
	return out, err
}

// Show gives the file p at ref, or sio.ErrNotFound.
func (h HubGit) Show(ref, p string) ([]byte, error) {
	it, err := h.call(map[string]any{"op": "show", "ref": ref, "path": p})
	if err != nil {
		return nil, unheld(err)
	}
	return []byte(it.Body), nil
}

// Head gives the newest commit of ref, with no files (VC1.5): one commit, whatever the history. A ref with no commit
// gives sio.ErrNotFound.
func (h HubGit) Head(ref string) (sio.Commit, error) {
	c, _, err := h.newest(ref)
	return c, err
}

// newest is Head, and the mark of where the history is cut (sio.VersionControl.Cut).
func (h HubGit) newest(ref string) (c sio.Commit, cut string, err error) {
	it, err := h.call(map[string]any{"op": "head", "ref": ref})
	var r *msg.Refusal
	if errors.As(err, &r) && r.ID == errid.VcRefUnknown {
		return c, "", port.ErrNotFound
	}
	if err != nil {
		return c, "", err
	}
	return c, cut, errors.Join(field(it, "head", &c), field(it, "cut", &cut))
}

// unheld gives sio.ErrNotFound for the refusal of a path that the ref does not hold, else err.
func unheld(err error) error {
	var r *msg.Refusal
	if errors.As(err, &r) && r.ID == errid.VcPathUnknown {
		return port.ErrNotFound
	}
	return err
}

// Changed gives the paths where the working tree differs from base, untracked files included.
func (h HubGit) Changed(base string) ([]string, error) {
	var out []string
	err := h.decode(map[string]any{"op": "changed", "ref": base}, "changed", &out)
	return out, err
}

// Unmerged gives the files that a merge left with a conflict.
func (h HubGit) Unmerged() ([]string, error) {
	var out []string
	err := h.decode(map[string]any{"op": "unmerged"}, "unmerged", &out)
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
