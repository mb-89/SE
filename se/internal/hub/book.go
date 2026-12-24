package hub

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"

	"se/internal/errid"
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
			return accountOf(ws), true
		}
	}
	return "", false
}

// register answers an ask {"workspace": ...} on hub.register with a msg.Reply: the workspace's token, made with
// newToken the first time. changed says whether the book got a new token.
func (k book) register(ask []byte, newToken func() string) (reply []byte, changed bool) {
	ws := readRegister(ask).Workspace
	if ws == "" {
		return refusedReply(refused(errid.HubAskInvalid, "the ask on "+registerSubject+" names no workspace",
			`an ask {"workspace": "<the workspace's folder>"}`, "send the workspace's folder")), false
	}
	_, ok := k[ws]
	if !ok {
		k[ws] = newToken()
	}
	return mustJSON(msg.Reply{Answer: k[ws]}), !ok
}

// newToken gives 32 random bytes in hex (HUB1 D3).
func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// accountOf gives the account of workspace ws: "ws-" and a hash of ws.
func accountOf(ws string) string {
	h := sha256.Sum256([]byte(ws))
	return "ws-" + hex.EncodeToString(h[:8])
}

// registerAsk is the ask on hub.register.
type registerAsk struct {
	Workspace string `json:"workspace"`
	Modules   string `json:"modules,omitempty"` // the folder of the workspace's own module builds (S6)
	Top       string `json:"top,omitempty"`     // its top folder, when it is known
	Wait      string `json:"wait,omitempty"`    // how long the client can wait for the module host; "": it does not say it
}

// readRegister reads an ask on hub.register; one that does not read names nothing.
func readRegister(ask []byte) registerAsk {
	var a registerAsk
	if json.Unmarshal(ask, &a) != nil {
		return registerAsk{}
	}
	return a
}

// tokenIn gives the token in the reply to a register, "" for a refusal.
func tokenIn(reply []byte) string {
	var r msg.Reply
	if json.Unmarshal(reply, &r) != nil || r.Refused != nil {
		return ""
	}
	token, _ := r.Answer.(string)
	return token
}

// accounts are the accounts of one hub: the token book, the admin token and the grants of module tokens. The
// daemon's auth binds a token to its account by them.
type accounts struct {
	mu     sync.Mutex
	admin  string
	book   book
	grants map[string]string // module token -> module account
}

func newAccounts(b book) *accounts {
	return &accounts{admin: newToken(), book: b, grants: map[string]string{}}
}

// of gives the account of token: a workspace's, a module's or the admin's.
func (a *accounts) of(token string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	acc, ok := a.book.account(token)
	if g, granted := a.grants[token]; granted && token != "" {
		acc, ok = g, true
	}
	if token == a.admin {
		acc, ok = adminAccount, true
	}
	return acc, ok
}

// grant lets token connect to account.
func (a *accounts) grant(token, account string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.grants[token] = account
}

// register answers an ask on hub.register. keep runs while the book is held, after the register: it keeps a
// changed book, and its error gives no answer, so that no token is given that a restart would lose. The
// supervisor sup, when there is one, then answers the workspace's module names.
func (a *accounts) register(ask []byte, keep func(changed bool) error, sup *Supervisor) []byte {
	a.mu.Lock()
	reply, changed := a.book.register(ask, newToken)
	err := keep(changed)
	a.mu.Unlock()
	if err != nil {
		return nil
	}
	if ws, modules, token, ok := registered(ask, reply); ok && sup != nil {
		acc, _ := a.of(token)
		if err := sup.Register(ws, acc, modules); err != nil {
			return refusedReply(asRefusal(err, registerSubject, "the hub"))
		}
	}
	return reply
}
