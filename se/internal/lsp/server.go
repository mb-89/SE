// Package lsp is SE's language server (CK6.1, DEC-8b): an editor shows the findings that the daemon keeps, and what is wrong
// with the text of an item before it is saved. The editor starts `se lsp`, which forwards its messages to the route of this
// server in the daemon (localdoor.LSP), so many editors share one daemon. The server checks nothing that the daemon checks:
// it reads findings/*. Of a text that is not saved it runs the one check of the Items element (items.CheckText).
package lsp

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/io/localdoor"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/templates"
	"se/std"
)

const (
	// WaitTime is how long a post that waits stands open with no message for the editor.
	WaitTime = 25 * time.Second
	// Idle is the time after which a session with no post ends: its editor is gone.
	Idle = 2 * time.Minute
	// tries is how often the server asks for a workspace that does not open.
	tries = 5
)

// Place is the workspace of a folder: the top folder of its repository, its hub, and its files.
type Place struct {
	Top   string
	Hub   sio.Hub
	Files sio.Files // for the kept versions of the templates of the documents; nil: only those that SE brings
}

// Options are what the server needs of its host.
type Options struct {
	// At gives the workspace of a folder of the editor. ok is false when the folder is in none; again says that it may be in
	// one at the next ask.
	At func(dir string) (p Place, ok, again bool)
	// Templates gives the template set of the workspace at top; nil, or a nil set: no template check of a text.
	Templates func(top string) *templates.Set
	// Catalog gives the standard names and the modules of SE, for the offers in se.yaml; nil: no offer.
	Catalog func() (msg.Names, []*resolve.Manifest, error)
	Version string
	Clock   sio.Clock
	// Pause is the time between two reads of the findings: a check of the whole tree writes them many times.
	Pause time.Duration
}

// Server is the language server of the daemon: its sessions, one for each editor, and the workspaces that they show.
type Server struct {
	o        Options
	mu       sync.Mutex // guards the maps, and is never held while a session or a workspace is
	sessions map[string]*session
	spaces   map[string]*space // by the top folder
	closed   bool
	end      chan struct{}
	offers   offers
}

// New gives a server with no session.
func New(o Options) *Server {
	return &Server{o: o, sessions: map[string]*session{}, spaces: map[string]*space{}, end: make(chan struct{}), offers: offers{catalog: o.Catalog}}
}

// message is one JSON-RPC message.
type message struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *fault          `json:"error,omitempty"`
}

type fault struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// The error codes of JSON-RPC: a request that the server does not know, and one that it cannot read or do.
const (
	noMethod  = -32601
	badParams = -32602
)

// post is the body of a post of the forwarder, and reply its answer. Only a post that waits gets messages: one connection
// brings them, so they reach the editor in their order.
type post struct {
	Messages []json.RawMessage `json:"messages"`
	Wait     bool              `json:"wait"`
	Close    bool              `json:"close"`
}

type reply struct {
	Known    bool              `json:"known"`
	Messages []json.RawMessage `json:"messages"`
}

// Route answers one post of a forwarder: name is the id of its session (localdoor.Route).
func (s *Server) Route(name string, body []byte, _ func(string) string) []byte {
	var p post
	out := reply{Messages: []json.RawMessage{}}
	if name != "" && json.Unmarshal(body, &p) == nil {
		var ms []message
		for _, raw := range p.Messages {
			var m message
			if json.Unmarshal(raw, &m) == nil {
				ms = append(ms, m)
			}
		}
		if ses := s.session(name, len(ms) > 0 && ms[0].Method == "initialize"); ses != nil {
			out.Known = true
			ses.take(ms)
			switch {
			case p.Close:
				s.drop(ses)
			case p.Wait:
				out.Messages, out.Known = ses.wait()
			}
		}
	}
	b, _ := json.Marshal(out)
	return b
}

// session gives the session id. A message initialize begins one; nil: there is none.
func (s *Server) session(id string, begins bool) *session {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ses := s.sessions[id]; ses != nil || !begins || s.closed {
		return ses
	}
	ses := &session{s: s, id: id, docs: map[string]*document{}, told: map[string]string{}, uris: map[string]string{},
		wake: make(chan struct{}, 1), gone: make(chan struct{}), last: s.o.Clock.Now()}
	s.sessions[id] = ses
	go ses.watch()
	return ses
}

// drop ends the session, and the watch of each workspace that no other one shows.
func (s *Server) drop(ses *session) {
	s.mu.Lock()
	if s.sessions[ses.id] != ses {
		s.mu.Unlock()
		return
	}
	delete(s.sessions, ses.id)
	close(ses.gone)
	var ends []*space
	for top, sp := range s.spaces {
		if delete(sp.shows, ses); len(sp.shows) == 0 {
			delete(s.spaces, top)
			ends = append(ends, sp)
		}
	}
	s.mu.Unlock()
	for _, sp := range ends {
		sp.stop()
	}
}

// Close ends every session: a forwarder that waits hears at once that the daemon ends.
func (s *Server) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	close(s.end)
	all := s.sessions
	s.mu.Unlock()
	for _, ses := range all {
		s.drop(ses)
	}
}

// show gives the workspace of the place, which the session shows from now on.
func (s *Server) show(ses *session, p Place) *space {
	s.mu.Lock()
	sp := s.spaces[p.Top]
	if s.sessions[ses.id] != ses { // it ended meanwhile
		s.mu.Unlock()
		return nil
	}
	fresh := sp == nil
	if fresh {
		sp = &space{s: s, place: p, shows: map[*session]bool{}, by: map[string][]msg.Finding{}, wake: make(chan struct{}, 1),
			end: make(chan struct{}), docs: &sedoc.Service{Std: std.FS, Files: p.Files}}
		s.spaces[p.Top] = sp
	}
	sp.shows[ses] = true
	s.mu.Unlock()
	if fresh {
		sp.start()
	}
	return sp
}

// space is one workspace that a session shows: the findings of the daemon by the path of their file. The sessions that show
// it share its one watch.
type space struct {
	s     *Server
	place Place
	docs  *sedoc.Service
	shows map[*session]bool // guarded by the server
	wake  chan struct{}
	end   chan struct{}
	once  sync.Once

	mu      sync.Mutex
	by      map[string][]msg.Finding
	unwatch func()
	port    sio.HubPort
}

// findings is the family of the findings of every element.
const findings = "findings/*"

// start reads the findings and follows them until stop.
func (sp *space) start() {
	port, err := sp.place.Hub.Port(ModuleName)
	if err != nil {
		return
	}
	unwatch, err := port.Watch(findings, func(sio.Value) {
		select {
		case sp.wake <- struct{}{}:
		default: // a read is due already
		}
	})
	if err != nil {
		return
	}
	sp.mu.Lock()
	sp.port, sp.unwatch = port, unwatch
	sp.mu.Unlock()
	sp.read()
	go func() {
		for {
			select {
			case <-sp.end:
				unwatch()
				return
			case <-sp.wake:
				sp.read()
			}
			if sp.s.o.Pause > 0 {
				select {
				case <-sp.end:
				case <-sp.s.o.Clock.After(sp.s.o.Pause):
				}
			}
		}
	}()
}

func (sp *space) stop() { sp.once.Do(func() { close(sp.end) }) }

// read reads the findings anew, and publishes the paths whose findings changed. A watch of the set brings counts, no
// finding, so a change costs one read of the set.
func (sp *space) read() {
	v, err := sp.port.Read(findings)
	if err != nil {
		return // the next change reads again
	}
	now := map[string][]msg.Finding{}
	for _, m := range v.Messages {
		if f, ok := m.(*msg.Finding); ok && isFile(f.Path) {
			now[f.Path] = append(now[f.Path], *f)
		}
	}
	for _, fs := range now {
		slices.SortFunc(fs, func(a, b msg.Finding) int { return cmpFinding(a, b) })
	}
	sp.mu.Lock()
	was := sp.by
	sp.by = now
	sp.mu.Unlock()
	var changed []string
	for p, fs := range now {
		if !slices.EqualFunc(was[p], fs, func(a, b msg.Finding) bool { return a == b }) {
			changed = append(changed, p)
		}
	}
	for p := range was {
		if now[p] == nil {
			changed = append(changed, p)
		}
	}
	slices.Sort(changed)
	sp.s.mu.Lock()
	var to []*session
	for ses := range sp.shows {
		to = append(to, ses)
	}
	sp.s.mu.Unlock()
	for _, ses := range to {
		ses.publishAll(sp, changed)
	}
}

// of gives the findings of the daemon on the path.
func (sp *space) of(p string) []msg.Finding {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	return sp.by[p]
}

// leveled gives the findings of a text at the levels that the person set, as the daemon writes those of the file (ER1.7).
func (sp *space) leveled(fs []msg.Finding) []msg.Finding {
	sp.mu.Lock()
	port := sp.port
	sp.mu.Unlock()
	if port == nil || len(fs) == 0 {
		return fs
	}
	levels, _ := port.Read(settings.Name) // not to be read: the levels as they were found
	return api.Leveled(fs, levels)
}

// paths gives every path with a finding.
func (sp *space) paths() []string {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	var out []string
	for p := range sp.by {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

// isFile says whether the path of a finding is one of a file. SE's own findings stand on names such as "the whole tree"
// and "se state", which no editor can open.
func isFile(p string) bool {
	return p != "" && (!strings.Contains(p, " ") || strings.ContainsAny(p, "/."))
}

func cmpFinding(a, b msg.Finding) int {
	if a.Line != b.Line {
		return a.Line - b.Line
	}
	return strings.Compare(a.ID, b.ID)
}

// session is one editor.
type session struct {
	s    *Server
	id   string
	wake chan struct{} // something for the editor
	gone chan struct{} // closed at the end of the session

	mu      sync.Mutex
	folders []*folder
	begun   bool                 // the editor said initialized
	docs    map[string]*document // the open documents, by their URI
	uris    map[string]string    // "<top>\x00<path>" -> the URI that the editor gave the file
	told    map[string]string    // by URI: the diagnostics that the editor has, "" and none: no diagnostic
	queue   []json.RawMessage    // the messages to the editor
	last    time.Time            // of the last post
	waits   int                  // the posts that wait
}

// folder is one folder of the editor, and its workspace once that is open.
type folder struct {
	dir   string
	tries int
	space *space
}

// document is a file that the editor has open, with its text as it is there.
type document struct {
	uri     string
	version *int
	text    string
	space   *space // nil: in no workspace of the session
	path    string // in its workspace
}

// watch ends the session when no post came for Idle.
func (c *session) watch() {
	left := Idle
	for {
		select {
		case <-c.gone:
			return
		case <-c.s.o.Clock.After(left):
		}
		c.mu.Lock()
		quiet := c.s.o.Clock.Now().Sub(c.last)
		if c.waits > 0 {
			quiet = 0
		}
		c.mu.Unlock()
		if left = Idle - quiet; left <= 0 {
			c.s.drop(c)
			return
		}
	}
}

// wait gives the messages for the editor, once there is one or WaitTime is over. known is false when the session ends.
func (c *session) wait() (ms []json.RawMessage, known bool) {
	c.mu.Lock()
	c.waits++
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.waits--
		c.last = c.s.o.Clock.Now()
		c.mu.Unlock()
	}()
	over := c.s.o.Clock.After(WaitTime)
	for {
		c.mu.Lock()
		ms, c.queue = c.queue, nil
		c.mu.Unlock()
		if len(ms) > 0 {
			return ms, true
		}
		select {
		case <-c.wake:
		case <-over:
			return []json.RawMessage{}, true
		case <-c.gone:
			return []json.RawMessage{}, false
		}
	}
}

// send puts a message for the editor into the queue. The caller holds c.mu.
func (c *session) send(m message) {
	m.Version = "2.0"
	b, err := json.Marshal(m)
	if err != nil {
		return
	}
	c.queue = append(c.queue, b)
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// take takes the messages of one post in, in their order.
func (c *session) take(ms []message) {
	c.mu.Lock()
	c.last = c.s.o.Clock.Now()
	for _, m := range ms {
		switch {
		case m.Method == "": // an answer to a request, and the server sends none
		case len(m.ID) > 0:
			c.request(m)
		default:
			c.notice(m)
		}
	}
	c.mu.Unlock()
	c.open()
	for _, m := range ms {
		if m.Method == "exit" {
			c.s.drop(c)
		}
	}
}

// request answers a request of the editor. The caller holds c.mu.
func (c *session) request(m message) {
	switch m.Method {
	case "initialize":
		var p struct {
			Folders []struct {
				URI string `json:"uri"`
			} `json:"workspaceFolders"`
			Root string `json:"rootUri"`
			Path string `json:"rootPath"`
		}
		_ = json.Unmarshal(m.Params, &p)
		c.folders = nil
		for _, f := range p.Folders {
			c.folders = append(c.folders, &folder{dir: localdoor.PathOf(f.URI)})
		}
		if len(p.Folders) == 0 {
			if dir := localdoor.PathOf(p.Root); dir != "" {
				c.folders = append(c.folders, &folder{dir: dir})
			} else if p.Path != "" {
				c.folders = append(c.folders, &folder{dir: slashed(p.Path)})
			}
		}
		info, _ := json.Marshal(map[string]any{"capabilities": json.RawMessage(localdoor.LSPCapabilities),
			"serverInfo": map[string]string{"name": "se", "version": c.s.o.Version}})
		c.send(message{ID: m.ID, Result: info})
	case "shutdown":
		c.send(message{ID: m.ID, Result: json.RawMessage("null")})
	case "textDocument/completion":
		var p struct {
			Doc struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position position `json:"position"`
		}
		err := json.Unmarshal(m.Params, &p)
		list := []item{}
		if d := c.docs[p.Doc.URI]; err == nil && d != nil {
			if strings.HasSuffix(d.path, ".md") && !items.Planted(d.path) {
				list = c.fieldOffers(d, p.Position)
			} else {
				list, err = c.s.offers.complete(d.uri, d.text, p.Position)
			}
		}
		if err != nil {
			c.send(message{ID: m.ID, Error: &fault{Code: badParams, Message: m.Method + ": " + err.Error()}})
			return
		}
		b, _ := json.Marshal(list)
		c.send(message{ID: m.ID, Result: b})
	default:
		c.send(message{ID: m.ID, Error: &fault{Code: noMethod, Message: "SE's language server does not know " + m.Method}})
	}
}

// notice takes a notification of the editor in; an unknown one is nothing to the server. The caller holds c.mu.
func (c *session) notice(m message) {
	var p struct {
		Doc struct {
			URI     string `json:"uri"`
			Version *int   `json:"version"`
			Text    string `json:"text"`
		} `json:"textDocument"`
		Changes []struct {
			Text  string          `json:"text"`
			Range json.RawMessage `json:"range"`
		} `json:"contentChanges"`
	}
	_ = json.Unmarshal(m.Params, &p)
	switch m.Method {
	case "initialized":
		c.begun = true
	case "textDocument/didOpen":
		d := &document{uri: p.Doc.URI, version: p.Doc.Version, text: p.Doc.Text}
		c.docs[d.uri] = d
		c.place(d)
		c.publish(d.space, d.path)
	case "textDocument/didChange":
		d := c.docs[p.Doc.URI]
		if d == nil || len(p.Changes) == 0 || len(p.Changes[len(p.Changes)-1].Range) > 0 { // the server asked for whole texts
			return
		}
		d.version, d.text = p.Doc.Version, p.Changes[len(p.Changes)-1].Text
		c.publish(d.space, d.path)
	case "textDocument/didClose":
		if d := c.docs[p.Doc.URI]; d != nil {
			delete(c.docs, p.Doc.URI)
			c.publish(d.space, d.path)
		}
	}
}

// open opens the workspaces of the folders that are not open yet, once the editor is ready for messages. A workspace that
// does not open is asked for again with the next posts.
func (c *session) open() {
	c.mu.Lock()
	var due []*folder
	for _, f := range c.folders {
		if c.begun && f.space == nil && f.tries < tries && f.dir != "" {
			f.tries++
			due = append(due, f)
		}
	}
	c.mu.Unlock()
	for _, f := range due { // without the lock: git and the hub answer here
		p, ok, again := c.s.o.At(f.dir)
		if !ok {
			if !again {
				c.mu.Lock()
				f.tries = tries
				c.mu.Unlock()
			}
			continue
		}
		p.Top = slashed(p.Top)
		sp := c.s.show(c, p)
		if sp == nil {
			return
		}
		c.mu.Lock()
		f.space = sp
		for _, d := range c.docs {
			c.place(d)
		}
		c.mu.Unlock()
		c.publishAll(sp, sp.paths())
		c.mu.Lock()
		for _, d := range c.docs {
			if d.space == sp {
				c.publish(sp, d.path)
			}
		}
		c.mu.Unlock()
	}
}

// place finds the workspace of the document: the one with the longest top folder that holds it. The caller holds c.mu.
func (c *session) place(d *document) {
	file := localdoor.PathOf(d.uri)
	for _, f := range c.folders {
		if f.space == nil || d.space != nil && len(d.space.place.Top) >= len(f.space.place.Top) {
			continue
		}
		if p, ok := below(f.space.place.Top, file); ok {
			d.space, d.path = f.space, p
			key, uri := f.space.place.Top+"\x00"+p, localdoor.URIOf(f.space.place.Top, p)
			if c.uris[key] == "" && uri != d.uri && c.told[uri] != "" { // the editor writes this URI in another way
				c.tell(uri, nil, nil)
			}
			c.uris[key] = d.uri
		}
	}
}

// publishAll publishes the paths of the workspace.
func (c *session) publishAll(sp *space, paths []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.begun {
		return
	}
	for _, p := range paths {
		c.publish(sp, p)
	}
}

// publish tells the editor the diagnostics of the path: the findings of the daemon, and of an open document those of its
// text in place of the ones that the same check made of the file. The caller holds c.mu.
func (c *session) publish(sp *space, p string) {
	if sp == nil {
		return
	}
	uri := c.uris[sp.place.Top+"\x00"+p]
	if uri == "" {
		uri = localdoor.URIOf(sp.place.Top, p)
	}
	fs := sp.of(p)
	d := c.docs[uri]
	if d != nil && strings.HasSuffix(p, ".md") && !items.Planted(p) {
		var set *templates.Set
		if c.s.o.Templates != nil {
			set = c.s.o.Templates(sp.place.Top)
		}
		own := items.CheckText(p, []byte(d.text), set, sp.docs)
		// The set holds SE's own templates. An item can name one that nothing reads yet, and se check does not mark it: the
		// daemon alone says that a template is unknown.
		unknown := func(rule string) bool { return rule == items.RuleTemplateUnknown }
		own = slices.DeleteFunc(own, func(f msg.Finding) bool { return unknown(f.Rule) })
		own = sp.leveled(own)
		rules := slices.DeleteFunc(items.TextRules(), unknown)
		fs = append(slices.DeleteFunc(slices.Clone(fs), func(f msg.Finding) bool { return slices.Contains(rules, f.Rule) }), own...)
		slices.SortStableFunc(fs, cmpFinding)
	}
	c.tell(uri, d, fs)
}

// tell sends the diagnostics of the URI when they are not those that the editor has. The caller holds c.mu.
func (c *session) tell(uri string, d *document, fs []msg.Finding) {
	list := []diagnostic{}
	var lines []string
	if d != nil {
		lines = strings.Split(d.text, "\n")
	}
	for _, f := range fs {
		list = append(list, diagnosticOf(f, lines))
	}
	b, _ := json.Marshal(list)
	now := ""
	if len(list) > 0 {
		now = string(b)
	}
	if c.told[uri] == now {
		return
	}
	if c.told[uri] = now; now == "" {
		delete(c.told, uri)
	}
	out := map[string]any{"uri": uri, "diagnostics": list}
	if d != nil && d.version != nil {
		out["version"] = *d.version
	}
	params, _ := json.Marshal(out)
	c.send(message{Method: "textDocument/publishDiagnostics", Params: params})
}
