package part

import (
	"encoding/json"
	"path/filepath"
	"sync"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/agent/doors"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/state"
)

// handed is what the two programs of the module hand to each other over the hub (module.Host.Hand): a post at the door that the
// guard does not judge, or a word between them.
type handed struct {
	Route   string            `json:"route"` // hook or lsp: a post; else one of the words below
	Name    string            `json:"name,omitempty"`
	Body    []byte            `json:"body,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// The words.
const (
	judged = "judged" // to the module host: a tool call, which the guard judges
	ask    = "port"   // to the guard: which port has the door?
	news   = "news"   // to the guard: something changed that the status bands show
)

// wordWait is how long a word waits for its answer: nothing that a person waits for hangs on it.
const wordWait = 500 * time.Millisecond

// editorWait is how long a post of an editor may take: longer than one that waits stands open (lsp.WaitTime).
const editorWait = 40 * time.Second

// Judge is what the door needs to judge a tool call.
type Judge struct {
	// Foreign gives the judge of a call from a folder of no SE project.
	Foreign func(x sio.IO) func(a *msg.Action) *msg.Verdict
	// Mark reads the mark of the backlog on a page (F53.a).
	Mark doors.Reader
}

// Door gives the part of the program of the guard. socket is that of the door, with the handle that the hub gave. The door opens
// last, for its first hook asks the sentinel, and closes first. A tool call it judges with the guard beside it. Every other post
// goes to the module host: no work but the verdict runs here.
func Door(c Judge, socket *localdoor.Socket) module.Part {
	return func(h module.Host) (func(), error) {
		if err := h.Take(func(b []byte) []byte {
			var x handed
			if json.Unmarshal(b, &x) == nil {
				switch x.Route {
				case ask:
					b, _ := json.Marshal(socket.Port())
					return b
				case news:
					socket.News()
				}
			}
			return []byte("{}")
		}); err != nil {
			return nil, err
		}
		b := c.bridge(h)
		h.Last(func() (func(), error) {
			stop, err := localdoor.OpenReal(h.Env, socket, files.WritePrivate, map[string]localdoor.Route{"hook": hooks(h, b), "lsp": over(h, "lsp")},
				h.Touch, func(r *msg.Refusal) { h.Finding(machineFinding(r)) })
			return func() { stop(); socket.Free() }, err // the hub holds the socket; one that this part opened itself is free then
		})
		return func() {}, nil
	}
}

// hooks is the hook route of the door.
func hooks(h module.Host, b bridgehead.Bridge) localdoor.Route {
	return func(name string, body []byte, header func(string) string) []byte {
		event := localdoor.Event(body)
		if event == "PreToolUse" {
			go func() { _, _ = hand(h, module.HostName, handed{Route: judged, Name: name, Body: body}, wordWait) }()
			return b.Route(name, body, header)
		}
		if !bridgehead.Caught(event) {
			return []byte("{}")
		}
		x := handed{Route: "hook", Name: name, Body: body, Headers: headers(header)}
		a, err := hand(h, module.HostName, x, localdoor.Wait(event)-100*time.Millisecond) // the module host says before that what was late
		if err != nil {
			return bridgehead.Unfinished(name, event, msg.First(err.Error()), body)
		}
		return a
	}
}

// over is a route of the module host.
func over(h module.Host, route string) localdoor.Route {
	return func(name string, body []byte, header func(string) string) []byte {
		a, err := hand(h, module.HostName, handed{Route: route, Name: name, Body: body, Headers: headers(header)}, editorWait)
		if err != nil {
			return []byte("{}") // the editor's forwarder asks again
		}
		return a
	}
}

// headers gives what a route may ask of a post.
func headers(header func(string) string) map[string]string {
	out := map[string]string{}
	for k := range localdoor.Headers() {
		if v := header(k); v != "" {
			out[k] = v
		}
	}
	return out
}

func hand(h module.Host, to string, x handed, limit time.Duration) ([]byte, error) {
	b, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return h.Hand(to, b, limit)
}

// taker answers in the module host what the door hands over: the posts, and the word of a tool call.
func taker(b bridgehead.Bridge, editors localdoor.Route) func([]byte) []byte {
	return func(data []byte) []byte {
		var x handed
		if json.Unmarshal(data, &x) != nil {
			return []byte("{}")
		}
		header := func(k string) string { return x.Headers[k] }
		switch x.Route {
		case "hook":
			return b.Route(x.Name, x.Body, header)
		case "lsp":
			return editors(x.Name, x.Body, header)
		case judged:
			go func() { _ = module.Caught(func() { b.Follow(x.Name, x.Body) }) }()
		}
		return []byte("{}")
	}
}

// News gives what says to the guard's door that something changed which the status bands show.
func News(h module.Host) func() {
	return func() { go func() { _, _ = hand(h, module.GuardName, handed{Route: news}, wordWait) }() }
}

// doorOf gives the port of the door, which the program of the guard knows; 0: not now. A port stays while SE runs, so it is
// asked again only while there is none, and each minute.
func doorOf(h module.Host) func() int {
	var mu sync.Mutex
	var port int
	var at time.Time
	return func() int {
		mu.Lock()
		defer mu.Unlock()
		if now := (clock.Real{}).Now(); port == 0 || now.Sub(at) > time.Minute {
			b, err := hand(h, module.GuardName, handed{Route: ask}, wordWait)
			var n int
			if err == nil && json.Unmarshal(b, &n) == nil {
				port, at = n, now
			}
		}
		return port
	}
}

// bridge gives the hook route that judges a tool call, and does nothing else.
func (c Judge) bridge(h module.Host) bridgehead.Bridge {
	env := h.Env
	// The manifests load once, at the first call from a folder of no SE project.
	foreign := sync.OnceValue(func() func(*msg.Action) *msg.Verdict {
		return c.Foreign(sio.IO{Files: world.Disk(h.Memory, env, ""), Env: env})
	})
	var places sync.Map // by cwd: git is read once per folder
	at := func(cwd string) (bridgehead.Place, bool) {
		if cwd == "" {
			return bridgehead.Place{}, false
		}
		if p, ok := places.Load(cwd); ok {
			return p.(bridgehead.Place), true
		}
		g := vcs.In(h.Memory, cwd)
		top := g.Dir
		var hb sio.Hub
		ok := false
		if g.Known() { // else git did not say in time which workspace it is, and the next call asks again
			hb, ok = h.Workspace(top)
		}
		if !ok && top == "" {
			return bridgehead.Place{}, false
		}
		in := world.Git(h.Memory, top)
		p := bridgehead.Place{Top: filepath.ToSlash(top), Files: world.Disk(h.Memory, env, top), InRepo: untilYes(func() bool { return state.InRepo(in) }),
			Foreign: func(a *msg.Action) *msg.Verdict { return foreign()(a) }, Mark: c.Mark}
		if ok { // else not kept: the next call tries again, and the hook says that this one was not checked
			p.Hub = hb
			places.Store(cwd, p)
		}
		return p, true
	}
	return bridgehead.Bridge{Env: env, Clock: clock.Real{}, Session: h.Session, Paths: new(sync.Map),
		Missed: &bridgehead.Missed{Tell: func(n int) { h.Finding(unanswered(n, "@"+module.GuardName)) }},
		Holder: world.Disk(h.Memory, env, "").Holder, Folder: world.Disk(h.Memory, env, "").Folder, At: at}
}
