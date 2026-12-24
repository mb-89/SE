package part

// The requests of SE documents (SET1.1, D13): doc/create, doc/patch, doc/get, doc/render and doc/trust. Each write goes
// through the gate; a refused write changes nothing. Errors reach the caller as one hub refusal (Q5): the cause and
// the remedy name each wrong field with the allowed values, and detail.errors holds the list.

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"se/internal/derived"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs/quote"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/sedoc"
)

// Owner is the writer the files door records for a document's files.
const Owner = "SE documents"

// Owners gives the owner table of the service's files door: the default owners, and every other path of the
// project to SE documents. A document may not be written into another element's folder.
func Owners(def files.Owners) files.Owners {
	out := files.Owners{files.Root: Owner}
	for k, v := range def {
		out[k] = v
	}
	return out
}

// Service answers the requests for the project whose files and templates it reaches.
type Service struct {
	sedoc.Service
	Clock sio.Clock
	// Changed gives the files that differ from the last commit, new ones too, as Git sees them; nil: there is no Git.
	Changed func() ([]string, error)
	// Permit asks the sentinel for an action, and gives its refusal; nil: nobody asks here.
	Permit func(a *msg.Action) error
}

// Serve makes the service the responder of the requests on p, and gives the stop.
func (s *Service) Serve(p sio.HubPort) (func(), error) {
	var stops []func()
	stop := func() {
		for i := len(stops) - 1; i >= 0; i-- {
			stops[i]()
		}
	}
	for name, fn := range map[string]func(*msg.Request) (*msg.Answer, error){
		sedoc.CreateName: s.Create, sedoc.PatchName: s.Patch, sedoc.GetName: s.Get, sedoc.RenderName: s.Render, sedoc.TrustName: s.Trust, sedoc.MoveName: s.Move} {
		st, err := p.Answer(name, func(ask msg.Message) ([]msg.Message, error) {
			r, ok := ask.(*msg.Request)
			if !ok {
				return nil, msg.Refuse(errid.MsgType, name+" got no request", "a request message", "send a request")
			}
			a, err := fn(r)
			if err != nil {
				return nil, err
			}
			return []msg.Message{a}, nil
		})
		if err != nil {
			stop()
			return nil, err
		}
		stops = append(stops, st)
	}
	return stop, nil
}

// docArgs are the arguments of the requests; each request reads the ones it takes.
type docArgs struct {
	Template string   `json:"template"`
	Path     string   `json:"path"`
	State    string   `json:"state"`
	Instance any      `json:"instance"`
	Patch    any      `json:"patch"`
	From     string   `json:"from"`
	Out      string   `json:"out"`
	Adapter  string   `json:"adapter"`
	Module   string   `json:"module"`
	Version  string   `json:"version"`
	Paths    []string `json:"paths"`
	Write    bool     `json:"write"`
}

// args reads the request's arguments.
func args(r *msg.Request) (docArgs, error) {
	var a docArgs
	b, _ := json.Marshal(r.Args)
	if err := json.Unmarshal(b, &a); err != nil {
		return a, msg.Refuse(errid.DocArgs, r.Kind+": the arguments cannot be read: "+err.Error(),
			"the arguments of "+r.Kind+" as the contract names them", "se doc -h shows them")
	}
	return a, nil
}

// fromText decodes an argument that the shell gives as JSON text; any other value stays as it is.
func fromText(v *any, what, expectation, remedy string) error {
	txt, ok := (*v).(string)
	if !ok {
		return nil
	}
	*v = nil
	if err := json.Unmarshal([]byte(txt), v); err != nil {
		return msg.Refuse(errid.DocArgs, what+" is no JSON: "+err.Error(), expectation, remedy)
	}
	return nil
}

// home checks the path of a home: a Markdown file of the project.
func (s *Service) home(p string) (string, error) {
	if !strings.HasSuffix(p, ".md") {
		return "", msg.Refuse(errid.DocPath, "the home "+p+" is no Markdown file", "a document's home ends with .md",
			"give a path such as docs/decisions/transport.md")
	}
	rel, err := s.Files.Rel(p)
	if err != nil {
		return "", msg.Refuse(errid.DocPath, err.Error(), "a document lives in the project", "give a path in the project")
	}
	return rel, nil
}

// opened is a document of the project: its home and the bytes there, nil for a new one, what they say, and its last good snapshot.
type opened struct {
	sedoc.Doc
	path string
	old  []byte
	t    *sedoc.Template
	last *sedoc.Snapshot
	note string // what an answer says beside its text (sedoc.Service.Keep)
}

// Create writes a new document through the gate: doc/create {template, path, state, instance}.
func (s *Service) Create(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	if a.State == "" {
		a.State = sedoc.Draft
	}
	if err := fromText(&a.Instance, "the instance", "the instance as one JSON object",
		"give the instance as JSON, for example from a file with -"); err != nil {
		return nil, err
	}
	t, err := s.Template(a.Template)
	if err != nil {
		return nil, err
	}
	p, err := s.home(a.Path)
	if err != nil {
		return nil, err
	}
	if _, err := s.Files.Read(p); err == nil {
		return nil, exists(p)
	}
	d := &opened{path: p, t: t, Doc: sedoc.Doc{Template: t.Ref(), ID: strings.TrimSuffix(path.Base(p), ".md"), State: a.State, Instance: a.Instance}}
	if errs := t.Check(d.Instance, d.State); len(errs) > 0 {
		return nil, d.refused(errs)
	}
	seal(d)
	b, err := t.Home(d.Doc)
	if err != nil {
		return nil, err
	}
	h, err := s.write(r, d, nil, b, "create")
	if err != nil {
		return nil, err
	}
	return d.answer(fmt.Sprintf("created %s: %s, id %s, state %s, hash %s", p, d.Template, d.ID, d.State, h) + t.Next(d.Doc)), nil
}

func exists(p string) *msg.Refusal {
	return msg.Refuse(errid.DocExists, p+" exists", "doc/create makes a new document", "change it with doc/patch, or give another path")
}

// Patch applies a JSON Patch through the gate, all or nothing: doc/patch {path, patch, state}. A test of /_hash
// checks the base; state moves the document to draft or complete.
func (s *Service) Patch(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	if err := fromText(&a.Patch, "the patch", "a JSON Patch (RFC 6902): a list of operations",
		"give the patch as JSON"); err != nil {
		return nil, err
	}
	var ops []sedoc.Op
	b, _ := json.Marshal(a.Patch)
	if err := json.Unmarshal(b, &ops); err != nil || len(ops) == 0 {
		return nil, msg.Refuse(errid.DocArgs, "the patch is no list of operations", "a JSON Patch (RFC 6902)",
			`give [{"op": "replace", "path": "/title", "value": "..."}]`)
	}
	d, err := s.read(a.Path, r)
	if err != nil {
		return nil, err
	}
	was := d.Doc
	if d.Instance, err = sedoc.Apply(was.Instance, ops, sedoc.Hash(was.Instance)); err != nil {
		return nil, msg.Refuse(errid.DocPatch, "the patch of "+d.path+" is refused: "+err.Error()+"; nothing changed",
			"a patch applies all or nothing", "fix the operation and send the whole patch again")
	}
	if a.State != "" {
		d.State = a.State
	}
	d.last = nil // the home is good: a refusal of the patch names no snapshot
	if errs := d.t.Check(d.Instance, d.State); len(errs) > 0 {
		return nil, d.refused(errs)
	}
	seal(d)
	b, err = d.t.Over(d.old, was, d.Doc)
	var lost keep.Lost
	if errors.As(err, &lost) {
		return nil, msg.Refuse(errid.DocWrite, d.path+": "+err.Error(), "a patch keeps what a person wrote around the fields",
			"change these lines in "+d.path+" by hand, or patch another field; doc/get then reads the document")
	}
	if err != nil {
		return nil, err
	}
	h, err := s.write(r, d, was.Instance, b, "patch")
	if err != nil {
		return nil, err
	}
	return d.answer(fmt.Sprintf("patched %s: state %s, hash %s", d.path, d.State, h) + d.t.Next(d.Doc)), nil
}

// Get gives a document: doc/get {path} or {from: page.html}. A home that a person edited is read through the
// gate: a right edit is kept as a snapshot, a wrong one is refused with the last good snapshot.
func (s *Service) Get(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	if a.From == "" {
		d, err := s.read(a.Path, r)
		if err != nil {
			return nil, err
		}
		return d.answer("read " + d.path), nil
	}
	if strings.HasSuffix(a.From, ".md") { // the Markdown render is one too
		return nil, msg.Refuse(errid.DocPullPushonly, a.From+" is written by the adapter "+sedoc.Markdown+", which only pushes",
			"a pull reads a file of an adapter that pulls, such as an HTML page", "edit the home file")
	}
	b, err := s.Files.Read(a.From)
	if err != nil {
		return nil, msg.Refuse(errid.DocPage, "no page "+a.From+": "+err.Error(), "a page that doc/render wrote",
			"render the document first")
	}
	d, err := sedoc.Pull(b)
	if err != nil {
		return nil, msg.Refuse(errid.DocPage, a.From+": "+err.Error(), "a page that doc/render wrote", "render it again")
	}
	return (&opened{Doc: d}).answer("read " + a.From), nil
}

// Render writes the standalone page: doc/render {path, out, adapter}. The answer lists the content the page does not show.
func (s *Service) Render(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	d, err := s.read(a.Path, r)
	if err != nil {
		return nil, err
	}
	if a.Adapter == "" {
		a.Adapter = sedoc.HTML
	}
	extension := map[string]string{sedoc.HTML: ".html", sedoc.Markdown: ".render.md"}[a.Adapter] // a Markdown render is not the home, so it gets its own
	if extension == "" {
		return nil, msg.Refuse(errid.DocAdapter, "no adapter "+a.Adapter, "an adapter of SE: html or markdown", "give html or markdown")
	}
	out := a.Out
	if out == "" {
		out = strings.TrimSuffix(d.path, ".md") + extension
	}
	if out == d.path {
		return nil, msg.Refuse(errid.DocPath, "the page "+out+" is the home", "a render writes another file than the home", "give out")
	}
	var page []byte
	var cov []sedoc.Coverage
	if a.Adapter == sedoc.HTML {
		page, cov, err = d.t.Render(d.Doc)
	} else {
		page, err = d.t.Home(d.Doc) // the home has every field, so nothing is left to report
	}
	if err != nil {
		return nil, err
	}
	page = derived.Stamp(out, d.path, d.Template, page) // the document is its home, and no commit takes the page (PS2.4)
	if err := s.Files.Write(out, page, Owner); err != nil {
		return nil, msg.Refuse(errid.DocWrite, "the page "+out+" cannot be written: "+err.Error(), "SE writes the page",
			"give another path with out")
	}
	lines := make([]string, 0, len(cov))
	for _, c := range cov {
		lines = append(lines, c.String())
	}
	return &msg.Answer{Text: strings.Join(append([]string{"rendered " + d.path + " to " + out + d.note}, lines...), "; "), Lines: lines, Link: out}, nil
}

// read reads the home at the path given through the gate. An edit that a person made and that passes is kept as a snapshot.
func (s *Service) read(given string, r *msg.Request) (*opened, error) {
	p, err := s.home(given)
	if err != nil {
		return nil, err
	}
	b, err := s.Files.Read(p)
	if err != nil {
		return nil, msg.Refuse(errid.DocMissingHome, "no document "+p+": "+err.Error(), "a document that doc/create made",
			"create it with doc/create")
	}
	d := &opened{path: p, old: b, last: s.last(p)}
	if d.Doc, err = sedoc.ReadHome(b); err != nil {
		return nil, d.withLast(msg.Refuse(errid.DocRefused, p+": "+err.Error(), "a home with the front matter se: and one block ```se:<template>```",
			"repair "+p), ", or")
	}
	if d.t, err = s.Template(d.Template); err != nil {
		return nil, err
	}
	if errs := d.t.Check(d.Instance, d.State); len(errs) > 0 {
		return nil, d.refused(errs)
	}
	if h := sedoc.Hash(d.Instance); d.last == nil || d.last.Hash != h || d.last.State != d.State {
		if d.note, err = s.Keep(d.t, s.Changed); err != nil {
			return nil, err
		}
		actor := r.Actor
		if actor == "" {
			actor = "person"
		}
		if err := s.snapshot(d, h, actor, "edit"); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// write writes b as the home of d, whose instance was was, with its snapshot, and gives the hash. The sentinel judges a move into
// the backlog or out of it first.
func (s *Service) write(r *msg.Request, d *opened, was any, b []byte, cause string) (string, error) {
	if err := s.backlog(r, d.path, was, d.Instance); err != nil {
		return "", err
	}
	note, err := s.Keep(d.t, s.Changed)
	if err != nil {
		return "", err
	}
	d.note += note
	err = keep.Replace(s.Files, d.path, Owner, d.old, b)
	switch {
	case errors.Is(err, keep.ErrChanged) && d.old == nil:
		return "", exists(d.path)
	case errors.Is(err, keep.ErrChanged):
		return "", msg.Refuse(errid.DocWrite, d.path+": "+err.Error(), "a patch changes the document that it read", "send the patch again: it reads "+d.path+" anew")
	case err != nil:
		return "", msg.Refuse(errid.DocWrite, d.path+" cannot be written: "+err.Error(), "SE writes the document's home",
			"give a path that SE may write")
	}
	if d.last = nil; was != nil {
		d.last = &sedoc.Snapshot{Hash: sedoc.Hash(was)}
	}
	h := sedoc.Hash(d.Instance)
	return h, s.snapshot(d, h, r.Actor, cause)
}

// moveMark is the reserved act of putting an item into the backlog or taking it out (F53.a). The sentinel has it as sentinel.MoveMark.
const moveMark = "item/backlog"

// backlog asks the sentinel before a write moves the mark of the backlog: no hook sees the fields that a request writes.
func (s *Service) backlog(r *msg.Request, p string, was, now any) error {
	mark := func(instance any) string { // the reason of an item in the backlog, "" for any other
		m, _ := instance.(map[string]any)
		if m["state"] != "backlogged" {
			return ""
		}
		return fmt.Sprint("in: ", m["reason"])
	}
	if s.Permit == nil || r.Actor == "person" || mark(was) == mark(now) {
		return nil
	}
	return s.Permit(&msg.Action{Type: "action", V: msg.Version("action"), Actor: r.Actor, Via: "shell", Tool: "se " + strings.ReplaceAll(r.Kind, "/", " "),
		Args: []string{}, Paths: []string{p}, Act: moveMark, Session: r.Session})
}

// snapshot appends one line to the history of the home of d; the parent is the last one.
func (s *Service) snapshot(d *opened, h, actor, cause string) error {
	sn := sedoc.Snapshot{Hash: h, Template: d.Template, ID: d.ID, State: d.State, Actor: actor, Cause: cause, Instance: d.Instance}
	if d.last != nil {
		sn.Parent = d.last.Hash
	}
	if s.Clock != nil {
		sn.At = s.Clock.Now().UTC().Format(time.RFC3339)
	}
	line, err := json.Marshal(sn)
	if err != nil {
		return err
	}
	if err := s.Files.Append(sedoc.HistoryPath(d.path), string(line), Owner); err != nil {
		return msg.Refuse(errid.DocWrite, "the history of "+d.path+" cannot be written: "+err.Error(),
			"SE keeps a snapshot of each write", "check the folder of "+d.path)
	}
	return nil
}

// last gives the last snapshot of the home at p, or nil.
func (s *Service) last(p string) *sedoc.Snapshot {
	b, err := s.Files.Read(sedoc.HistoryPath(p))
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		var sn sedoc.Snapshot
		if json.Unmarshal([]byte(lines[i]), &sn) == nil && sn.Hash != "" {
			return &sn
		}
	}
	return nil
}

// answer gives the document with its hash.
func (d *opened) answer(text string) *msg.Answer {
	b, _ := json.Marshal(struct {
		sedoc.Doc
		Hash string `json:"hash"`
	}{d.Doc, sedoc.Hash(d.Instance)})
	return &msg.Answer{Text: text + d.note, Lines: []string{string(b)}}
}

// refused gives the refusal of a write or a read with the errors errs: each names its place, the observed value,
// the allowed values and its remedy.
func (d *opened) refused(errs []sedoc.Error) *msg.Refusal {
	var cause, remedy []string
	for _, e := range errs {
		switch e.Rule {
		case sedoc.RuleUnknown:
			cause = append(cause, e.Path+" is no field of "+d.t.Ref()+" (allowed there: "+e.Allowed+")")
		case sedoc.RuleMissing:
			cause = append(cause, e.Path+" is missing (allowed: "+e.Allowed+")")
		default:
			cause = append(cause, e.Path+" is "+e.Observed+"; allowed: "+e.Allowed)
		}
		remedy = append(remedy, e.Remedy)
	}
	return d.withLast(msg.Refuse(errid.DocRefused,
		fmt.Sprintf("%s: %d wrong field(s): %s", d.path, len(errs), strings.Join(cause, "; ")),
		"every field of a document has a value its template "+d.t.Ref()+" allows",
		strings.Join(remedy, "; ")).With(map[string]any{"errors": errs}), "; or")
}

// withLast adds the last good snapshot of d to the refusal r: in its detail, and as the remedy's alternative after sep.
// With no snapshot, r stays as it is.
func (d *opened) withLast(r *msg.Refusal, sep string) *msg.Refusal {
	if d.last == nil {
		return r
	}
	if r.Detail == nil {
		r.Detail = map[string]any{}
	}
	r.Detail["last_good"] = map[string]any{"hash": d.last.Hash, "state": d.last.State, "instance": d.last.Instance}
	r.Remedy += sep + " restore the last good snapshot " + d.last.Hash + " from " + sedoc.HistoryPath(d.path)
	return r
}

// seal makes the header of a document of the front-matter form agree with its instance: its ID is the instance's,
// and the instance names the template as the home does.
func seal(d *opened) {
	m, ok := d.Instance.(map[string]any)
	if d.t.HomeForm != sedoc.HomeFrontMatter || !ok {
		return
	}
	m["template"] = d.Template
	if id, ok := m["id"].(string); ok {
		d.ID = id
	}
}

// Trust gives the hash of a module's tree: doc/trust {module, version} or {module: <module>@<version>} (SET1.3, M6).
// The version is the one se.yaml names for the module. The person records the answer in se.yaml, under the module's
// entry; a code part loads only while that record's version and hash match the tree.
func (s *Service) Trust(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	if m, v, ok := strings.Cut(a.Module, "@"); ok {
		a.Module, a.Version = m, v
	}
	m, err := s.Component(a.Module)
	if err != nil {
		return nil, err
	}
	if a.Version == "" || a.Version != m.Component.Version {
		return nil, msg.Refuse(errid.DocTrust, "se.yaml names "+a.Module+" at "+m.Component.Version+", not at "+a.Version,
			"a trust for the version of the module's entry", "se trust "+quote.Word(a.Module+"@"+m.Component.Version))
	}
	rec, _ := json.Marshal(sedoc.Trust{Version: a.Version, Hash: m.Hash})
	return &msg.Answer{Text: "trust " + a.Module + "@" + a.Version + " " + m.Hash, Lines: []string{string(rec)}}, nil
}
