package hub

import (
	"encoding/json"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// Way is the way of a program that only asks (MOD2): it joins the hub, or starts it, and sends a request to the modules. It
// loads no contracts and no manifests: the responder checks each ask, and the answer comes from the hub's own modules.
type Way struct {
	conn      *lasting
	workspace string
	token     string
}

// OpenWay opens the way for the project whose top folder is top. A program that SE started joins with the workspace token of
// env; any other one starts or joins the hub. until is Options.Until.
func OpenWay(m Machine, c sio.Clock, env map[string]string, top string, until time.Time) (*Way, error) {
	w := &Way{workspace: Workspace(top), token: env[TokenEnv]}
	dial := func() (conn Conn, err error) {
		conn, w.token, err = startAt(m, c, w.workspace, "", top, until)
		return conn, err
	}
	if w.token != "" {
		if ws := env[WorkspaceEnv]; ws != "" {
			w.workspace = ws
		}
		if err := inSubject(w.workspace); err != nil {
			return nil, err
		}
		dial = func() (Conn, error) { return Join(m, c, env, until) }
	}
	conn, err := lastingOver(m, c, dial)
	if err != nil {
		return nil, err
	}
	w.conn = conn
	return w, nil
}

// ChildEnv gives the variables with which a program joins the workspace of w (Bus.ChildEnv).
func (w *Way) ChildEnv() map[string]string {
	return map[string]string{TokenEnv: w.token, WorkspaceEnv: w.workspace}
}

// Close ends the connection.
func (w *Way) Close() { w.conn.Close() }

// Ask sends the request ask on its name and reads the one message of the answer into out. A refusal is a *msg.Refusal. limit
// is how long the answer may take.
func (w *Way) Ask(ask *msg.Request, out msg.Message, limit time.Duration) error {
	subject, err := Subject(w.workspace, ask.Kind)
	if err != nil {
		return err
	}
	data, err := msg.Encode(ask)
	if err != nil {
		return err
	}
	raw, err := w.conn.Request(subject, data, limit)
	if err != nil {
		return err
	}
	var r struct {
		Answer  json.RawMessage `json:"answer"`
		Refused *msg.Refusal    `json:"refused"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return brokenReply(ask.Kind, err)
	}
	if r.Refused != nil {
		return r.Refused
	}
	var many []json.RawMessage // a reply holds one message or a list
	if json.Unmarshal(r.Answer, &many) == nil && len(many) > 0 {
		r.Answer = many[0]
	}
	if err := msg.DecodeInto(r.Answer, out); err != nil {
		return brokenReply(ask.Kind, err)
	}
	return nil
}
