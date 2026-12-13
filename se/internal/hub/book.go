package hub

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"se/internal/msg"
)

// book is the hub's token book: workspace to token. The hub keeps it in workspaces.json and reads it at start,
// so a workspace keeps its token when the hub is started again (SP1 finding).
type book map[string]string

// loadBook reads a book; an empty book when b is empty or broken.
func loadBook(b []byte) book {
	k := book{}
	if json.Unmarshal(b, &k) != nil {
		return book{}
	}
	return k
}

// bytes gives the book as JSON.
func (k book) bytes() []byte {
	b, _ := json.MarshalIndent(k, "", "  ")
	return b
}

// account gives the account of token: "ws-" and a hash of its workspace, so a path makes a valid account name.
func (k book) account(token string) (string, bool) {
	if token == "" {
		return "", false
	}
	for ws, t := range k {
		if t == token {
			h := sha256.Sum256([]byte(ws))
			return "ws-" + hex.EncodeToString(h[:8]), true
		}
	}
	return "", false
}

// register answers an ask {"workspace": ...} on hub.register with a msg.Reply: the workspace's token, made with
// newToken the first time. changed says whether the book got a new token.
func (k book) register(ask []byte, newToken func() string) (reply []byte, changed bool) {
	var a struct {
		Workspace string `json:"workspace"`
	}
	if json.Unmarshal(ask, &a) != nil || a.Workspace == "" {
		r, _ := json.Marshal(msg.Reply{Refused: refused("the ask on "+registerSubject+" names no workspace",
			`an ask {"workspace": "<the workspace's folder>"}`, "send the workspace's folder")})
		return r, false
	}
	t, ok := k[a.Workspace]
	if !ok {
		t = newToken()
		k[a.Workspace] = t
	}
	r, _ := json.Marshal(msg.Reply{Answer: t})
	return r, !ok
}
