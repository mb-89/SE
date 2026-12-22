package hub

// The hub's side of the module host (MOD1.9.2 P1): in the module host's own account, the hub serves the subjects
// of package module and does each operation on the workspace's bus, as the instance the ask names. The bus checks
// each operation against the wiring, as it does for a part in the daemon. The module host reaches no workspace
// account (HUB1.4).

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// forward serves the module host's account conn for the daemon's host h.
type forward struct {
	conn  Conn
	host  Host
	mu    sync.Mutex
	wss   map[string]opened   // workspace -> its top folder and bus
	stops map[string]func()   // the id of a watch or a responder -> its stop
	subs  map[string][]func() // workspace -> the stops of its subscriptions
}

// newForward serves the subjects of the module host on conn, for the daemon's host h; the starter of each
// workspace comes from f.starter, which the caller gives h.Each.
func newForward(conn Conn, h Host) (*forward, error) {
	f := &forward{conn: conn, host: h, wss: map[string]opened{}, stops: map[string]func(){},
		subs: map[string][]func(){}}
	serve := map[string]func([]byte) []byte{
		module.ListSubject: func([]byte) []byte { return mustJSON(f.list()) },
		module.OpenSubject: f.openTop,
		module.TouchSubject: func([]byte) []byte {
			h.Touch()
			return nil
		},
		module.FindingSubject: func(b []byte) []byte {
			var x msg.Finding
			if json.Unmarshal(b, &x) == nil && x.ID != "" {
				h.Finding(x)
			}
			return nil
		},
		module.ClearSubject: func(b []byte) []byte { h.Clear(string(b)); return nil },
		module.SessionSubject: func(b []byte) []byte {
			var s module.Session
			if json.Unmarshal(b, &s) == nil && s.ID != "" {
				h.Session(s.ID, s.Open)
			}
			return nil
		},
	}
	for subject, fn := range serve {
		if _, err := conn.Subscribe(subject, fn); err != nil {
			return nil, err
		}
	}
	return f, conn.Flush()
}

// list gives the workspaces open now.
func (f *forward) list() []module.Opened {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]module.Opened, 0, len(f.wss))
	for ws, o := range f.wss {
		out = append(out, module.Opened{Top: o.top, Workspace: ws, Waits: waitsOf(o.h)})
	}
	return out
}

// openTop opens the workspace of the top folder the ask names.
func (f *forward) openTop(b []byte) []byte {
	var o module.Opened
	if json.Unmarshal(b, &o) != nil || o.Top == "" {
		return mustJSON(module.Opened{})
	}
	h, ok := f.host.Workspace(o.Top)
	if !ok {
		return mustJSON(module.Opened{})
	}
	return mustJSON(module.Opened{Top: o.Top, Workspace: Workspace(o.Top), Waits: waitsOf(h)})
}

// waitsOf gives the waits that the contracts of the hub h declare, by request.
func waitsOf(h sio.Hub) map[string]time.Duration {
	k, ok := h.(keptBus)
	if !ok {
		return nil
	}
	out := map[string]time.Duration{}
	for name, n := range k.b.names {
		if n.Wait > 0 {
			out[name] = n.Wait
		}
	}
	return out
}

// starter serves the operations of the workspace of top on its bus h, then names the workspace to the module host
// and waits for its starters. With no module host the ask ends at once.
func (f *forward) starter(top string, h sio.Hub) func() {
	ws := Workspace(top)
	var stops []func()
	for _, op := range module.Ops() {
		serve := f.conn.Subscribe
		if op == module.OpCall { // a call can take minutes: it does not hold the calls behind it
			serve = func(subject string, fn func([]byte) []byte) (func(), error) { return answerEach(f.conn, subject, fn) }
		}
		stop, err := serve(module.OpSubject(op, ws), f.handler(op, h))
		if err == nil {
			stops = append(stops, stop)
		}
	}
	_ = f.conn.Flush()
	f.mu.Lock()
	f.wss[ws] = opened{top: top, h: h}
	f.subs[ws] = stops
	f.mu.Unlock()
	_, _ = f.conn.Request(module.WorkspacesSubject, mustJSON(module.Opened{Top: top, Workspace: ws, Waits: waitsOf(h)}), module.HostWait)
	return func() {
		f.mu.Lock()
		subs := f.subs[ws]
		delete(f.subs, ws)
		delete(f.wss, ws)
		f.mu.Unlock()
		for _, s := range subs {
			s()
		}
	}
}

// handler gives the handler of op on the bus h.
func (f *forward) handler(op string, h sio.Hub) func([]byte) []byte {
	return func(b []byte) []byte {
		var o module.Op
		if err := json.Unmarshal(b, &o); err != nil {
			return mustJSON(module.ErrorReply(err))
		}
		r, err := f.do(op, o, h)
		if err != nil {
			return mustJSON(module.ErrorReply(err))
		}
		return mustJSON(r)
	}
}

// do does the operation op of the ask o on the bus h, as the instance o names.
func (f *forward) do(op string, o module.Op, h sio.Hub) (module.OpReply, error) {
	if op == module.OpUnwatch || op == module.OpUnanswer {
		f.mu.Lock()
		stop := f.stops[o.ID]
		delete(f.stops, o.ID)
		f.mu.Unlock()
		if stop != nil {
			stop()
		}
		return module.OpReply{}, nil
	}
	p, err := h.Port(o.Instance)
	if err != nil {
		return module.OpReply{}, err
	}
	switch op {
	case module.OpRead, module.OpCount:
		read := p.Count
		if op == module.OpRead {
			read = func(name string) (sio.Value, error) { return p.Read(name, o.Groups...) }
		}
		v, err := read(o.Name)
		if err != nil {
			return module.OpReply{}, err
		}
		return module.ValueReply(v), nil
	case module.OpWrite, module.OpChange:
		ms, err := module.DecodeAll(o.Messages)
		if err != nil {
			return module.OpReply{}, err
		}
		if op == module.OpChange {
			return module.OpReply{}, p.Change(o.Name, o.Groups, func([]msg.Message) ([]msg.Message, error) { return ms, nil })
		}
		return module.OpReply{}, p.Write(o.Name, ms...)
	case module.OpCall:
		ms, err := module.DecodeAll(o.Messages)
		if err != nil {
			return module.OpReply{}, err
		}
		if len(ms) != 1 {
			return module.OpReply{}, errors.New("a call takes one ask")
		}
		out, err := p.Call(o.Name, ms[0])
		if err != nil {
			return module.OpReply{}, err
		}
		raw, err := module.EncodeAll(out)
		return module.OpReply{Messages: raw}, err
	case module.OpWatch:
		id := o.ID
		stop, err := p.Watch(o.Name, func(v sio.Value) {
			_ = f.conn.Publish(module.EventSubject(id), mustJSON(module.ValueReply(v)))
		})
		if err != nil {
			return module.OpReply{}, err
		}
		f.keep(id, stop)
		return module.OpReply{}, nil
	case module.OpAnswer:
		id := o.ID
		stop, err := p.Answer(o.Name, func(ask msg.Message) ([]msg.Message, error) {
			b, err := msg.Encode(ask)
			if err != nil {
				return nil, err
			}
			rb, err := f.conn.Request(module.AskSubject(id), b, max(waitsOf(h)[o.Name], PartWait))
			if err != nil {
				return nil, err
			}
			var r module.OpReply
			if err := json.Unmarshal(rb, &r); err != nil {
				return nil, err
			}
			if err := r.Err(); err != nil {
				return nil, err
			}
			return module.DecodeAll(r.Messages)
		})
		if err != nil {
			return module.OpReply{}, err
		}
		f.keep(id, stop)
		return module.OpReply{}, nil
	}
	return module.OpReply{}, errors.New("no operation " + op)
}

// keep keeps the stop of the watch or responder id; an id given twice stops the first.
func (f *forward) keep(id string, stop func()) {
	f.mu.Lock()
	old := f.stops[id]
	f.stops[id] = stop
	f.mu.Unlock()
	if old != nil {
		old()
	}
}

// close stops every watch and responder of the module host.
func (f *forward) close() {
	f.mu.Lock()
	stops := f.stops
	f.stops = map[string]func(){}
	f.mu.Unlock()
	for _, s := range stops {
		s()
	}
}
