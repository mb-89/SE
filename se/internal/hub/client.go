package hub

// The client of the resident (DEC-U86): an se process reaches the hub of its workspace through the local door, one
// post per operation. It reads, writes and calls; it neither watches nor answers, as the parts of the resident do
// that. The resident checks each operation against the wiring and the contracts, so a client loads neither.

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// Route is the route of the local door that serves the clients: a post on /bus/<operation>.
const Route = "bus"

// The operations of a client.
const (
	opPing   = "ping"
	opRead   = "read"
	opCount  = "count"
	opWrite  = "write"
	opChange = "change"
	opCall   = "call"
)

// ClientWait is how long a client waits for the resident. The resident bounds each ask itself, by the wait of its
// request in contracts.cue, so this is only longer than the longest of them.
const ClientWait = 11 * time.Minute

// TopEnv carries the top folder of the workspace to the programs se starts: a worker in another folder then still
// works in the workspace of the se that started it.
const TopEnv = "SE_WORKSPACE_TOP"

// ask is the body of an operation: the workspace's top folder, the instance whose port acts, the name, the
// groups of a set, and the messages.
type ask struct {
	Top      string            `json:"top"`
	Instance string            `json:"instance"`
	Name     string            `json:"name"`
	Groups   []string          `json:"groups,omitempty"`
	Messages []json.RawMessage `json:"messages,omitempty"`
}

// reply is the answer of an operation: the messages, the flags of a value, and the refusal or the error.
type reply struct {
	Messages []json.RawMessage `json:"messages,omitempty"`
	Counts   map[string]int    `json:"counts,omitempty"`
	Provided bool              `json:"provided,omitempty"`
	Missing  []string          `json:"missing,omitempty"`
	Unknown  bool              `json:"unknown,omitempty"`
	Fixture  string            `json:"fixture,omitempty"`
	Refused  *msg.Refusal      `json:"refused,omitempty"`
	Error    string            `json:"error,omitempty"`
}

// failed gives the reply of err: a *msg.Refusal as it is, any other error as its text.
func failed(err error) reply {
	var r *msg.Refusal
	if errors.As(err, &r) {
		return reply{Refused: r}
	}
	return reply{Error: err.Error()}
}

// encodeAll writes ms as raw JSON messages.
func encodeAll(ms []msg.Message) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, 0, len(ms))
	for _, m := range ms {
		b, err := msg.Encode(m)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

// decodeAll reads raw JSON messages.
func decodeAll(raw []json.RawMessage) ([]msg.Message, error) {
	out := make([]msg.Message, 0, len(raw))
	for _, b := range raw {
		m, err := msg.Decode(b)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// answerOf does the operation op of the ask a on the hub h: the resident's side of a client.
func answerOf(op string, a ask, h sio.Hub) reply {
	p, err := h.Port(a.Instance)
	if err != nil {
		return failed(err)
	}
	ms, err := decodeAll(a.Messages)
	if err != nil {
		return failed(err)
	}
	var v sio.Value
	switch op {
	case opRead:
		v, err = p.Read(a.Name, a.Groups...)
	case opCount:
		v, err = p.Count(a.Name)
	case opWrite:
		err = p.Write(a.Name, ms...)
	case opChange:
		err = p.Change(a.Name, a.Groups, func([]msg.Message) ([]msg.Message, error) { return ms, nil })
	case opCall:
		if len(ms) != 1 {
			return failed(errors.New("a call takes one ask"))
		}
		v.Messages, err = p.Call(a.Name, ms[0])
	default:
		err = errors.New("no operation " + op)
	}
	if err != nil {
		return failed(err)
	}
	raw, err := encodeAll(v.Messages)
	if err != nil {
		return failed(err)
	}
	return reply{Messages: raw, Counts: v.Counts, Provided: v.Provided, Unknown: v.Unknown, Missing: v.Missing,
		Fixture: v.Fixture}
}

// Client is the hub of one workspace through the local door. It starts the resident when none answers.
type Client struct {
	m     Machine
	clock sio.Clock
	top   string
	mu    sync.Mutex
	at    Standing
}

// NewClient gives the client for the project whose top folder is top; a program that se started keeps the workspace
// of its starter (env). It asks nothing yet: the first operation finds or starts the resident.
func NewClient(m Machine, c sio.Clock, env map[string]string, top string) *Client {
	if t := env[TopEnv]; t != "" {
		top = t
	}
	return &Client{m: m, clock: c, top: top}
}

// Port gives the port of instance. The resident checks the instance at each operation.
func (c *Client) Port(instance string) (sio.HubPort, error) { return clientPort{c, instance}, nil }

// Close does nothing: a client holds no connection.
func (c *Client) Close() {}

// ChildEnv gives TopEnv: a started program works in the workspace of its starter.
func (c *Client) ChildEnv() map[string]string { return map[string]string{TopEnv: c.top} }

// do posts one operation. When no resident answers, it starts or finds one and posts again, once: the first post
// reached no one.
func (c *Client) do(op string, a ask) (reply, error) {
	a.Top = c.top
	body := mustJSON(a)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.at.Port == 0 {
		c.at, _ = c.m.Standing()
	}
	b, err := c.m.Post(c.at, op, body)
	if errors.Is(err, ErrDown) {
		if c.at, err = ensure(c.m, c.clock); err != nil {
			return reply{}, err
		}
		b, err = c.m.Post(c.at, op, body)
	}
	if err != nil {
		return reply{}, refused("the resident did not answer "+op+" "+a.Name+": "+err.Error(),
			"the machine's resident answers while se runs", "run the command again: se starts the resident when none runs")
	}
	var r reply
	if err := json.Unmarshal(b, &r); err != nil {
		return reply{}, err
	}
	switch {
	case r.Refused != nil:
		return reply{}, r.Refused
	case r.Error != "":
		return reply{}, errors.New(r.Error)
	}
	return r, nil
}

// clientPort is an instance's port through the local door.
type clientPort struct {
	c        *Client
	instance string
}

func (p clientPort) Write(name string, ms ...msg.Message) error {
	return p.write(opWrite, ask{Name: name}, ms)
}

// write does op with the messages ms.
func (p clientPort) write(op string, a ask, ms []msg.Message) error {
	raw, err := encodeAll(ms)
	if err == nil {
		a.Instance, a.Messages = p.instance, raw
		_, err = p.c.do(op, a)
	}
	return err
}

// Change reads the groups, and writes what fn makes of them.
func (p clientPort) Change(name string, groups []string, fn func([]msg.Message) ([]msg.Message, error)) error {
	v, err := p.Read(name, groups...)
	if err != nil {
		return err
	}
	ms, err := fn(v.Messages)
	if err != nil {
		return err
	}
	return p.write(opChange, ask{Name: name, Groups: groups}, ms)
}

func (p clientPort) Read(name string, groups ...string) (sio.Value, error) {
	return p.value(opRead, ask{Name: name, Groups: groups})
}

func (p clientPort) Count(name string) (sio.Value, error) { return p.value(opCount, ask{Name: name}) }

// value does op and gives the value of its reply.
func (p clientPort) value(op string, a ask) (sio.Value, error) {
	a.Instance = p.instance
	r, err := p.c.do(op, a)
	if err != nil {
		return sio.Value{}, err
	}
	ms, err := decodeAll(r.Messages)
	return sio.Value{Name: a.Name, Messages: ms, Counts: r.Counts, Provided: r.Provided, Unknown: r.Unknown,
		Missing: r.Missing, Fixture: r.Fixture}, err
}

func (p clientPort) Call(name string, m msg.Message) ([]msg.Message, error) {
	raw, err := encodeAll([]msg.Message{m})
	if err != nil {
		return nil, err
	}
	r, err := p.c.do(opCall, ask{Instance: p.instance, Name: name, Messages: raw})
	if err != nil {
		return nil, err
	}
	return decodeAll(r.Messages)
}

func (p clientPort) Watch(name string, _ func(sio.Value)) (func(), error) {
	return nil, onlyParts("watches", name)
}

func (p clientPort) Answer(name string, _ func(msg.Message) ([]msg.Message, error)) (func(), error) {
	return nil, onlyParts("answers", name)
}

// onlyParts is the refusal of an operation that a client does not have.
func onlyParts(what, name string) error {
	return refused("a client of the resident "+what+" "+name, "only a part of the resident watches and answers",
		"do it in a part of the module")
}
