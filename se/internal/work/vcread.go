package work

import (
	"encoding/json"
	"errors"
	"fmt"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// HubGit reads version control through vc/read on the hub (N5): the checkpoints, the files of a commit and the
// changed paths. It is what state.Read needs; the Work module owns no Git door.
type HubGit struct{ Port sio.HubPort }

// ask asks vc/read the op on ref and the path p, "" for none, and reads each field of the answer that fields names into its
// value: the commits and lists of the wire are the JSON form of the Go values. It gives the text of the answer too, and
// sio.ErrNotFound for a ref or a path that is not there.
func (h HubGit) ask(op, ref, p string, fields map[string]any) (string, error) {
	args := map[string]any{"op": op}
	for k, v := range map[string]string{"ref": ref, "path": p} {
		if v != "" {
			args[k] = v
		}
	}
	ms, err := h.Port.Call("vc/read", &msg.Request{Kind: "vc/read", Args: args, Actor: "agent"})
	if r := (*msg.Refusal)(nil); errors.As(err, &r) && (r.ID == errid.VcRefUnknown || r.ID == errid.VcPathUnknown) {
		return "", sio.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	var it *msg.Item
	if len(ms) == 1 {
		it, _ = ms[0].(*msg.Item)
	}
	if it == nil {
		return "", fmt.Errorf("vc/read %s did not give one item", op)
	}
	for name, to := range fields {
		b, err := json.Marshal(it.Fields[name])
		if err == nil {
			err = json.Unmarshal(b, to)
		}
		if err != nil {
			return "", err
		}
	}
	return it.Body, nil
}

// Trailed gives the commits of ref with a checkpoint's trailer, newest first, and where ref begins. vc/read knows the key.
func (h HubGit) Trailed(ref, _ string) (cs []sio.Commit, from []string, err error) {
	_, err = h.ask("trailed", ref, "", map[string]any{"trailed": &cs, "from": &from})
	return cs, from, err
}

// Files gives the paths of the files at ref, sorted, or sio.ErrNotFound for a path that the commit does not hold.
func (h HubGit) Files(ref string) (ps []string, err error) {
	_, err = h.ask("files", ref, "", map[string]any{"files": &ps})
	return ps, err
}

// Behind gives what the remote's default branch had more at the last fetch, in words; "" for nothing.
func (h HubGit) Behind() (says string, err error) {
	_, err = h.ask("behind", "", "", map[string]any{"behind": &says})
	return says, err
}

// Log gives the commits of ref with their files, newest first; a range "a..b" gives the commits of b that a lacks.
func (h HubGit) Log(ref string) (cs []sio.Commit, err error) {
	_, err = h.ask("log", ref, "", map[string]any{"log": &cs})
	return cs, err
}

// Show gives the file p at ref, or sio.ErrNotFound.
func (h HubGit) Show(ref, p string) ([]byte, error) {
	text, err := h.ask("show", ref, p, nil)
	if err != nil {
		return nil, err
	}
	return []byte(text), nil
}

// Head gives the newest commit of ref, with no files (VC1.5): one commit, whatever the history. A ref with no commit
// gives sio.ErrNotFound.
func (h HubGit) Head(ref string) (c sio.Commit, err error) {
	_, err = h.ask("head", ref, "", map[string]any{"head": &c})
	return c, err
}

// tip is a state of the history: its head commit ("": none), and the mark of where a shallow clone is cut
// (sio.VersionControl.Cut).
type tip struct{ head, cut string }

func (h HubGit) tip() (at tip, err error) {
	var c sio.Commit
	_, err = h.ask("head", "HEAD", "", map[string]any{"head": &c, "cut": &at.cut})
	if errors.Is(err, sio.ErrNotFound) {
		return tip{}, nil
	}
	at.head = c.ID
	return at, err
}

// Changed gives the paths where the working tree differs from base, untracked files included.
func (h HubGit) Changed(base string) (ps []string, err error) {
	_, err = h.ask("changed", base, "", map[string]any{"changed": &ps})
	return ps, err
}

// Unmerged gives the files that a merge left with a conflict.
func (h HubGit) Unmerged() (ps []string, err error) {
	_, err = h.ask("unmerged", "", "", map[string]any{"unmerged": &ps})
	return ps, err
}
