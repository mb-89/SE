package items

// This file is IT1.6: the index as its own module. The module answers items/get, items/query and items/put as the
// endpoints of one micro service, items (HUB1.6). It answers at once, also while it starts: a request during the
// start gets the refusal "starting" (X8). The index is the module's private state; only contract types leave it
// (X3). A query is kept until the index changes (X4), and the watcher writes items/changed after each burst (X5).

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/filter"
	sio "se/internal/io"
	"se/internal/msg"
)

// QueryName is the request of the items of a template that a filter matches (DEC-U5).
const QueryName = "items/query"

// ModuleOptions are what the module needs.
type ModuleOptions struct {
	Port    sio.HubPort // the port of the instance items
	Tree    sio.Files   // the working tree
	Store   Store       // the saved index: a file of the module that nobody else reads (X6)
	Root    string      // the repository's path, kept in the saved index
	Session string      // the session of the asks; "" gives "se"
	Check   Check       // the template check of a put; nil allows every answer
	// Source is the file watcher door; nil runs no watcher. Clock times its bursts, Window is their length.
	Source  sio.Watcher
	Clock   sio.Clock
	Window  time.Duration
	OnBurst func(Burst) // tests: told after each burst

	armed chan<- struct{} // tests: told when a burst's timer is armed
}

// Module is the index as its own module.
type Module struct {
	o     ModuleOptions
	ready chan struct{}
	stop  func() // the stop of the three endpoints

	mu      sync.Mutex
	x       *Index // nil until the start is done
	srv     *Server
	w       *Watcher
	stats   Stats
	err     error // the failed start
	queries int   // the queries computed, not taken from the cache (T3)
	once    sync.Once
}

// StartModule serves items/get, items/query and items/put on o.Port at once, then starts the index in the
// background. Ready is closed when the start is done.
func StartModule(o ModuleOptions) (*Module, error) {
	if o.Port == nil || o.Tree == nil || o.Store == nil {
		return nil, fmt.Errorf("items: the module needs a port, the working tree and a store")
	}
	if o.Source != nil && o.Clock == nil {
		return nil, fmt.Errorf("items: the watcher of the module needs a clock")
	}
	m := &Module{o: o, ready: make(chan struct{})}
	var stops []func()
	for _, name := range []string{GetName, PutName, QueryName} {
		stop, err := o.Port.Answer(name, m.ask)
		if err != nil {
			for _, s := range stops {
				s()
			}
			return nil, err
		}
		stops = append(stops, stop)
	}
	m.stop = func() {
		for _, s := range stops {
			s()
		}
	}
	go m.start()
	return m, nil
}

// start builds or reconciles the index, then starts the watcher.
func (m *Module) start() {
	defer close(m.ready)
	x, s, err := Start(Options{Port: m.o.Port, Tree: m.o.Tree, Store: m.o.Store, Root: m.o.Root, Session: m.o.Session})
	var srv *Server
	var w *Watcher
	if err == nil {
		srv = NewServer(x, m.o.Tree, m.o.Check)
		srv.attach(m.o.Port)
		if m.o.Source != nil {
			w, err = Watch(x, WatchOptions{Port: m.o.Port, Tree: m.o.Tree, Session: m.o.Session, Source: m.o.Source,
				Clock: m.o.Clock, Window: m.o.Window, Reporter: srv.rep, OnBurst: m.o.OnBurst, armed: m.o.armed})
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stats, m.err = s, err
	if err == nil {
		m.x, m.srv, m.w = x, srv, w
	}
}

// Ready is closed when the start is done, well or not.
func (m *Module) Ready() <-chan struct{} { return m.ready }

// Stats tell what the start did, and its error. Read them after Ready.
func (m *Module) Stats() (Stats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stats, m.err
}

// Close stops the endpoints, waits for the start and stops the watcher. A second Close does nothing.
func (m *Module) Close() {
	m.once.Do(func() {
		m.stop()
		<-m.ready
		m.mu.Lock()
		w := m.w
		m.mu.Unlock()
		if w != nil {
			w.Close()
		}
	})
}

// computed gives the number of queries computed so far.
func (m *Module) computed() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.queries
}

// ask answers one request: "starting" while the index starts (X8), then from the index.
func (m *Module) ask(a msg.Message) ([]msg.Message, error) {
	m.mu.Lock()
	x, srv, err := m.x, m.srv, m.err
	m.mu.Unlock()
	switch {
	case err != nil:
		return nil, &msg.Refusal{Cause: "the index of items did not start: " + err.Error(),
			Expectation: "the module items reads the repository at its start",
			Remedy:      "fix the cause, then restart the module items"}
	case x == nil:
		return nil, &msg.Refusal{Cause: "the index of items is starting",
			Expectation: "a request after the module's start", Remedy: "ask again in a moment"}
	}
	if r, ok := a.(*msg.Request); ok && r.Kind == QueryName {
		return m.query(x, r)
	}
	return srv.Ask(a)
}

// queryResult is a kept query: the items, or the refusal of a filter that does not parse.
type queryResult struct {
	items []*msg.Item
	err   error
}

// query answers items/query: the items of the template that the filter matches, sorted by path. The answer is
// kept until the next change of the index (X4).
func (m *Module) query(x *Index, r *msg.Request) ([]msg.Message, error) {
	if err := args(r, []string{"template"}, []string{"filter"}); err != nil {
		return nil, err
	}
	text, ok := r.Args["filter"].(string)
	if _, has := r.Args["filter"]; has && !ok {
		return nil, refuse("the filter is not a text", "the contract of items/query takes the filter as a text",
			"give the filter as a text, or leave it out")
	}
	template := r.Args["template"].(string)
	v := x.State("query\x00"+template+"\x00"+text, func() any {
		m.mu.Lock()
		m.queries++
		m.mu.Unlock()
		f, err := filter.Parse(text)
		if err != nil {
			return queryResult{err: refuse("the filter "+text+" does not parse: "+err.Error(),
				"a filter in SE's filter language (DEC-U5)", "fix the filter, for example kind: Interface")}
		}
		var out []*msg.Item
		for _, e := range x.All() {
			if (e.Template == template || strings.HasPrefix(e.Template, template+"/")) && f.Match(row{e}) {
				out = append(out, x.derived(e))
			}
		}
		slices.SortFunc(out, func(a, b *msg.Item) int { return strings.Compare(a.Path, b.Path) })
		return queryResult{items: out}
	}).(queryResult)
	if v.err != nil {
		return nil, v.err
	}
	out := make([]msg.Message, 0, len(v.items))
	for _, it := range v.items {
		c := *it // the bus stamps a message in place: each answer gets its own copy
		out = append(out, &c)
	}
	return out, nil
}

// row is an entry as the filter reads it: a bare word searches the path, the id and the body; a field is a front
// matter field, or path, id or template.
type row struct{ e Entry }

func (r row) Haystack() string { return r.e.Path + "\n" + r.e.ID + "\n" + r.e.Body }

func (r row) Detail() string { s, _ := r.Field("title"); return s }

func (r row) Field(name string) (string, bool) {
	switch name {
	case "path":
		return r.e.Path, true
	case "id":
		return r.e.ID, true
	case "template":
		return r.e.Template, true
	}
	v, ok := r.e.Fields[name]
	if !ok {
		return "", false
	}
	if l, isList := v.([]any); isList {
		parts := make([]string, 0, len(l))
		for _, x := range l {
			parts = append(parts, fmt.Sprint(x))
		}
		return strings.Join(parts, ", "), true
	}
	return fmt.Sprint(v), true
}
