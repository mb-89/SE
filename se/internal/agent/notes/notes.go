// Package notes is the Agent binding's notes artifact port (AB7). SE's own processes cannot call the artifact: only
// the agent's ArtifactData tool reaches it (SP8). So the answer to notes/artifact does not write. It puts the job
// into an outbox, and Hint gives the agent the outbox as one ready ArtifactData call, on a hook event that comes
// anyway. Seen reads the tool's result on PostToolUse and records which notes the artifact holds, in a mirror in
// memory. Nothing of a note reaches the disk here: the local store (LN1.2) stays the source until a write is proven.
package notes

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
)

// The names, settings and limits of the port.
const (
	ArtifactName = "notes/artifact"
	MirrorName   = "notes/mirror"      // the value the mirror is written to, for Learn (LN1.6)
	LinkVar      = "SE_NOTES_ARTIFACT" // the link in a cloud environment (A8)
	LinkSetting  = "notes.artifact"    // the link in the user settings (A8)
	Title        = "SE notes"          // the artifact's title (A9, A13)
	Collection   = "notes"             // one document per note (A4)
	MaxBatch     = 50                  // the most writes ArtifactData takes in one batch (A3)
	grace        = 3                   // tool results after a hint with no artifact result: the hint was ignored (A14)
	maxFails     = 3                   // failed writes in a session before it goes local (A11)
)

// Binding is the notes artifact port of one workspace (project).
type Binding struct {
	// OnLink is called with the link when Seen finds the one artifact titled "SE notes"; the host saves it with
	// cfg/set in the user settings (A8).
	OnLink func(link string)

	mu       sync.Mutex
	project  string
	link     string
	outbox   []job // in order of arrival
	mirror   map[string]*entry
	sessions map[string]*session
	refresh  bool // a query of the project's notes is due

	out      sio.HubPort // the port the mirror is written on; nil before Serve
	shown    string      // the mirror as last written to notes/mirror, as its ids and sessions
	shownSet bool        // notes/mirror was written once
	pubMu    sync.Mutex  // one write of notes/mirror at a time, in the order of the changes
}

// job is one write the agent has to send: a create of a note, or a pinned delete.
type job struct {
	op  string // "set" or "delete"
	doc Doc
}

// Doc is one note as the artifact holds it (A4).
type Doc struct {
	ID          string `json:"-"`
	Project     string `json:"project"`
	Session     string `json:"session"`
	Step        string `json:"step,omitempty"`
	Path        string `json:"path,omitempty"`
	Text        string `json:"text"`
	Disposition string `json:"disposition,omitempty"`
}

// entry is a note the hook client saw in the artifact.
type entry struct {
	doc     Doc
	version int  // 0: unknown
	changed bool // a pinned write found a newer version
}

// session is what the binding knows of one session of the agent (A14).
type session struct {
	local   bool   // no artifact tools, or no artifact: notes stay local, no hint
	proven  bool   // an ArtifactData or Artifact result was seen
	waiting bool   // a hint is out and no result came yet
	since   int    // tool results since the hint
	fails   int    // failed writes
	tell    string // one line for the person, given once
}

// New gives the port of the workspace project, with the artifact at link ("" when not known yet).
func New(project, link string) *Binding {
	return &Binding{project: project, link: link, mirror: map[string]*entry{}, sessions: map[string]*session{}}
}

// LinkFrom gives the artifact's link: the environment variable, else the user setting, else "" (A8).
func LinkFrom(env map[string]string, settings []msg.Message) string {
	if l := strings.TrimSpace(env[LinkVar]); l != "" {
		return l
	}
	for _, m := range settings {
		if s, ok := m.(*msg.Settings); ok && s.Key == LinkSetting {
			if l, ok := s.Value.(string); ok {
				return strings.TrimSpace(l)
			}
		}
	}
	return ""
}

// Link gives the artifact's link, or "".
func (b *Binding) Link() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.link
}

// Refresh asks for a query of the project's notes in the next hint, so the mirror holds what other sessions and
// machines wrote (for the collectors, LN1.4).
func (b *Binding) Refresh() {
	b.mu.Lock()
	b.refresh = true
	b.mu.Unlock()
}

// Serve answers notes/artifact on port until stop.
func (b *Binding) Serve(port sio.HubPort) (stop func(), err error) {
	b.mu.Lock()
	b.out = port
	b.mu.Unlock()
	return port.Answer(ArtifactName, b.Answer)
}

// publish writes the mirror to notes/mirror when it changed since the last write: each note's id and session,
// never its text (LN1.6). It runs with no lock held on mu, so a watcher of the value may call the binding.
func (b *Binding) publish() {
	b.pubMu.Lock()
	defer b.pubMu.Unlock()
	b.mu.Lock()
	port := b.out
	ids := slices.Sorted(maps.Keys(b.mirror))
	ms := make([]msg.Message, 0, len(ids))
	var key strings.Builder
	for _, id := range ids {
		n := &msg.Note{Type: "note", V: 1, ID: id, Session: b.mirror[id].doc.Session}
		ms = append(ms, n)
		key.WriteString(id + "\x00" + n.Session + "\x00")
	}
	same := b.shown == key.String() && b.shownSet
	b.mu.Unlock()
	if port == nil || same {
		return
	}
	if port.Write(MirrorName, ms...) == nil {
		b.mu.Lock()
		b.shown, b.shownSet = key.String(), true
		b.mu.Unlock()
	}
}

// noArtifacts is the contract's refusal where the session has no artifact tools (A10, A14).
func noArtifacts() *msg.Refusal {
	return &msg.Refusal{ID: "agent.artifact.none", Cause: "no artifacts here", Expectation: "the harness has artifact tools",
		Remedy: "keep the note with notes/local"}
}

// Answer answers one ask of notes/artifact: keep queues a create, return answers from the mirror, delete queues a
// pinned delete.
func (b *Binding) Answer(ask msg.Message) ([]msg.Message, error) {
	n, ok := ask.(*msg.Note)
	if !ok {
		return nil, &msg.Refusal{ID: "agent.artifact.ask", Cause: fmt.Sprintf("notes/artifact got a %s message", msg.NameOf(ask)),
			Expectation: "a note message with op keep, return or delete", Remedy: "send a note on notes/artifact"}
	}
	if n.ID == "" && n.Op != "refresh" {
		return nil, &msg.Refusal{ID: "agent.artifact.ask", Cause: "the note has no id", Expectation: "a note with its id",
			Remedy: "send the note's id (Learn makes it, LN1.1)"}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	switch n.Op {
	case "refresh":
		b.refresh = true
		return []msg.Message{}, nil
	case "keep":
		return b.keep(n)
	case "return":
		e := b.mirror[n.ID]
		if e == nil {
			return nil, &msg.Refusal{ID: "agent.artifact.unseen", Cause: "not seen in the notes artifact yet: " + n.ID,
				Expectation: "a note the agent wrote or read in the notes artifact",
				Remedy:      "keep the local copy; the note is written or read on a later step"}
		}
		return []msg.Message{e.note()}, nil
	case "delete":
		return b.remove(n.ID)
	}
	return nil, &msg.Refusal{ID: "agent.artifact.ask", Cause: fmt.Sprintf("the op %q is not one of keep, return, delete, refresh", n.Op),
		Expectation: "op keep, return, delete or refresh", Remedy: "send the note with one of the four ops"}
}

func (b *Binding) keep(n *msg.Note) ([]msg.Message, error) {
	if strings.TrimSpace(n.Text) == "" {
		return nil, &msg.Refusal{ID: "agent.artifact.ask", Cause: "the note to keep has no text", Expectation: "a keep with the note's text",
			Remedy: "send the text with the keep"}
	}
	if s := b.sessions[n.Session]; s != nil && s.local && !b.open() {
		return nil, noArtifacts()
	}
	kept := &msg.Note{Type: "note", V: 1, ID: n.ID, Session: n.Session}
	if b.mirror[n.ID] != nil || b.queued(n.ID) >= 0 {
		return []msg.Message{kept}, nil
	}
	b.outbox = append(b.outbox, job{op: "set", doc: Doc{ID: n.ID, Project: b.project, Session: n.Session,
		Step: n.Step, Path: n.Path, Text: n.Text, Disposition: n.Disposition}})
	return []msg.Message{kept}, nil
}

func (b *Binding) remove(id string) ([]msg.Message, error) {
	e := b.mirror[id]
	if e == nil {
		return nil, &msg.Refusal{ID: "agent.artifact.unread", Cause: "not seen in the notes artifact yet: " + id,
			Expectation: "a note the agent wrote or read in the notes artifact",
			Remedy:      "ask for a fresh read of the notes artifact, then delete"}
	}
	if e.changed {
		return nil, &msg.Refusal{ID: "agent.artifact.changed", Cause: "the note " + id + " changed in the notes artifact since SE read it",
			Expectation: "a delete pinned to the note's current version",
			Remedy:      "read the notes artifact again, check the note, then delete it"}
	}
	if b.queued(id) < 0 {
		b.outbox = append(b.outbox, job{op: "delete", doc: e.doc})
	}
	return []msg.Message{&msg.Note{Type: "note", V: 1, ID: id, Session: e.doc.Session}}, nil
}

// open tells whether some session can still take a hint: a note of a local session moves through it (LN1.2 S4).
func (b *Binding) open() bool {
	for _, s := range b.sessions {
		if !s.local {
			return true
		}
	}
	return false
}

// queued gives the place of id in the outbox, or -1.
func (b *Binding) queued(id string) int {
	return slices.IndexFunc(b.outbox, func(j job) bool { return j.doc.ID == id })
}

func (e *entry) note() *msg.Note {
	return &msg.Note{Type: "note", V: 1, ID: e.doc.ID, Session: e.doc.Session, Step: e.doc.Step,
		Path: e.doc.Path, Text: e.doc.Text, Disposition: e.doc.Disposition}
}

// sessionOf gives the session of ev, made on first sight: a harness other than Claude Code has no artifact tools.
func (b *Binding) sessionOf(ev sio.Event) *session {
	s := b.sessions[ev.Chat]
	if s == nil {
		s = &session{local: ev.Dialect != "claude"}
		b.sessions[ev.Chat] = s
	}
	return s
}

// Hint gives the text the hook client adds to the agent's context on ev (SessionStart, UserPromptSubmit,
// PostToolUse), or "". At most one hint is out per session; a probe the agent ignores makes the session local (A14).
func (b *Binding) Hint(ev sio.Event) string {
	if ev.Kind != "session-start" && ev.Kind != "prompt" && ev.Kind != "post-tool" {
		return ""
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.sessionOf(ev)
	if s.tell != "" {
		t := s.tell
		s.tell = ""
		return t
	}
	if s.local {
		return ""
	}
	if s.waiting {
		if ev.Kind == "post-tool" {
			s.since++
		}
		if s.since < grace {
			return ""
		}
		s.waiting = false
		if !s.proven {
			s.local = true // the probe was ignored: no artifact tools here
			return ""
		}
	}
	h := b.next()
	if h != "" {
		s.waiting, s.since = true, 0
	}
	return h
}

// next gives the next hint: find the artifact, else the queued writes, else a read for a pin, else a refresh.
func (b *Binding) next() string {
	if b.link == "" {
		return hint("SE notes: find the notes artifact once with this Artifact call; SE reads the result", map[string]any{
			"action": "list", "limit": 200})
	}
	var writes []map[string]any
	var get string
	for _, j := range b.outbox {
		if len(writes) == MaxBatch {
			break
		}
		if j.doc.Project != b.project {
			continue
		}
		w := map[string]any{"op": j.op, "collection": Collection, "doc_id": j.doc.ID}
		if j.op == "set" {
			w["data"] = j.doc
		} else {
			v := b.mirror[j.doc.ID].version
			if v == 0 {
				if get == "" {
					get = j.doc.ID
				}
				continue
			}
			w["if_version"] = v
		}
		writes = append(writes, w)
	}
	switch {
	case len(writes) > 0:
		return hint(fmt.Sprintf("SE notes: send this ArtifactData call once, as it is (%d notes); SE reads the result",
			len(writes)), map[string]any{"action": "batch", "url": b.link, "writes": writes})
	case get != "":
		return hint("SE notes: send this ArtifactData call once, as it is; SE reads the result", map[string]any{
			"action": "get", "url": b.link, "collection": Collection, "doc_id": get})
	case b.refresh:
		return hint("SE notes: send this ArtifactData call once, as it is; SE reads the result", map[string]any{
			"action": "query", "url": b.link, "collection": Collection,
			"query": map[string]any{"where": []any{[]any{"project", "eq", b.project}}, "limit": 1000}})
	}
	return ""
}

// hint gives one line of reason and the call as compact JSON.
func hint(why string, call map[string]any) string {
	var out strings.Builder
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(call)
	return why + ": " + strings.TrimSpace(out.String())
}

var (
	mismatchRe = regexp.MustCompile(`notes/(n-[0-9a-f]+)`)
	versionRe  = regexp.MustCompile(`version (\d+)`)
	linkRe     = regexp.MustCompile(`https://claude\.ai/(?:code/)?artifact/[A-Za-z0-9_-]+`)
	titleRe    = regexp.MustCompile(`(^|[^\w])` + regexp.QuoteMeta(Title) + `([^\w]|$)`)
)

// Seen reads the result of a tool call on PostToolUse. An ArtifactData result changes the outbox and the mirror;
// an Artifact list result gives the link. Any other event changes nothing.
func (b *Binding) Seen(ev sio.Event) {
	if ev.Kind != "post-tool" || ev.Name != "ArtifactData" && ev.Name != "Artifact" {
		return
	}
	var in struct {
		Action string           `json:"action"`
		DocID  string           `json:"doc_id"`
		Writes []map[string]any `json:"writes"`
	}
	_ = json.Unmarshal([]byte(ev.Args), &in)
	result := response(ev.Raw)
	defer b.publish() // after the unlock below: the defers run last in, first out
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.sessionOf(ev)
	s.proven, s.waiting, s.since = true, false, 0
	if ev.Name == "Artifact" {
		if in.Action == "list" && b.link == "" {
			b.found(s, result)
		}
		return
	}
	switch in.Action {
	case "batch", "set", "delete":
		ops := map[string]string{}
		for _, w := range in.Writes {
			id, _ := w["doc_id"].(string)
			op, _ := w["op"].(string)
			ops[id] = op
		}
		if in.Action != "batch" {
			ops[in.DocID] = in.Action
		}
		b.written(s, ops, result)
	case "get", "list", "query":
		b.read(result)
		if in.Action != "get" {
			b.refresh = false
		}
	}
}

// response gives the tool_response of a PostToolUse payload as text.
func response(raw []byte) string {
	var m struct {
		R json.RawMessage `json:"tool_response"`
	}
	if json.Unmarshal(raw, &m) != nil || len(m.R) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(m.R, &s) == nil {
		return s
	}
	return string(m.R)
}

// written applies the result of the writes ops (doc id to op) (A5, A6).
func (b *Binding) written(s *session, ops map[string]string, result string) {
	if strings.Contains(result, "version_mismatch") {
		m := mismatchRe.FindStringSubmatch(result)
		if m == nil || ops[m[1]] == "" {
			b.failed(s)
			return
		}
		id := m[1]
		i := b.queued(id)
		if i < 0 {
			return
		}
		j := b.outbox[i]
		b.outbox = slices.Delete(b.outbox, i, i+1)
		if ops[id] == "set" { // it exists already: a retry; never written twice
			b.mirror[id] = &entry{doc: j.doc}
		} else if e := b.mirror[id]; e != nil {
			e.changed = true
		}
		return
	}
	if !strings.Contains(result, "committed") {
		b.failed(s)
		return
	}
	version := 1
	if m := versionRe.FindStringSubmatch(result); m != nil && len(ops) == 1 {
		version, _ = strconv.Atoi(m[1])
	}
	for id, op := range ops {
		i := b.queued(id)
		if i < 0 {
			continue
		}
		j := b.outbox[i]
		b.outbox = slices.Delete(b.outbox, i, i+1)
		if op == "delete" {
			delete(b.mirror, id)
		} else {
			b.mirror[id] = &entry{doc: j.doc, version: version}
		}
	}
}

func (b *Binding) failed(s *session) {
	s.fails++
	if s.fails >= maxFails {
		s.local = true
	}
}

// read puts the documents of a get, list or query result into the mirror.
func (b *Binding) read(result string) {
	var v any
	if json.Unmarshal([]byte(result), &v) != nil {
		return
	}
	eachObject(v, func(t map[string]any) bool {
		id, _ := t["doc_id"].(string)
		data, ok := t["data"].(map[string]any)
		if id == "" || !ok {
			return true
		}
		raw, _ := json.Marshal(data)
		var d Doc
		_ = json.Unmarshal(raw, &d)
		d.ID = id
		ver, _ := t["version"].(float64)
		b.mirror[id] = &entry{doc: d, version: int(ver)}
		return false
	})
}

// eachObject calls f on each JSON object in x, depth first; when f gives true, it goes on into the object's members.
func eachObject(x any, f func(map[string]any) bool) {
	switch t := x.(type) {
	case []any:
		for _, y := range t {
			eachObject(y, f)
		}
	case map[string]any:
		if f(t) {
			for _, y := range t {
				eachObject(y, f)
			}
		}
	}
}

// found takes the link of the one artifact titled "SE notes" from an Artifact list result (A8, A9).
func (b *Binding) found(s *session, result string) {
	var links []string
	add := func(l string) {
		if l != "" && !slices.Contains(links, l) {
			links = append(links, l)
		}
	}
	var v any
	if json.Unmarshal([]byte(result), &v) == nil {
		eachObject(v, func(t map[string]any) bool {
			if t["title"] == Title {
				u, _ := t["url"].(string)
				add(u)
			}
			return true
		})
	} else {
		for _, line := range strings.Split(result, "\n") {
			if titleRe.MatchString(line) {
				add(linkRe.FindString(line))
			}
		}
	}
	switch len(links) {
	case 1:
		b.link = links[0]
		if b.OnLink != nil {
			b.OnLink(b.link)
		}
	case 0:
		s.local = true // no notes artifact for this account: local, with no message
	default:
		s.local = true
		s.tell = "SE notes: tell the person once: there are two artifacts titled \"" + Title + "\"; notes stay " +
			"local until the person sets " + LinkSetting + " to the right one"
	}
}
