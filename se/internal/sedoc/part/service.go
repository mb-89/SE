package part

// The four requests of SE documents (SET1.1, D13): doc/create, doc/patch, doc/get and doc/render. Each write goes
// through the gate; a refused write changes nothing. Errors reach the caller as one hub refusal (Q5): the cause and
// the remedy name each wrong field with the allowed values, and detail.errors holds the list.

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"se/internal/derived"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/sedoc/templates"
	"se/internal/work/state"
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

// Documents answers the requests for the project whose files it reaches.
type Documents struct {
	templates.Service // the templates, and the files of the project
	Clock             sio.Clock
	// Changed gives the files that differ from the last commit, new ones too, as Git sees them; nil: there is no Git.
	Changed func() ([]string, error)
	// Permit asks the sentinel for an action, and gives its refusal; nil: nobody asks here.
	Permit func(a *msg.Action) error
}

// file is a document in its file.
type file struct {
	sedoc.Doc
	at   string // its path in the project
	text []byte // what it holds; nil for a file that is not there yet
	kind *sedoc.Template
	note string // what the answer says beside its text (keep)
}

// Serve makes s the responder of the requests on p, and gives the stop.
func (s *Documents) Serve(p sio.HubPort) (func(), error) {
	var stops []func()
	stop := func() {
		for i := len(stops) - 1; i >= 0; i-- {
			stops[i]()
		}
	}
	for name, fn := range map[string]func(*msg.Request) (*msg.Answer, error){
		sedoc.CreateName: s.Create, sedoc.PatchName: s.Patch, sedoc.GetName: s.Get, sedoc.RenderName: s.Render, sedoc.TrustName: s.Trust} {
		st, err := p.Answer(name, func(ask msg.Message) ([]msg.Message, error) {
			r, ok := ask.(*msg.Request)
			if !ok {
				return nil, msg.Refuse(errid.MsgType, name+" got no request", "a request message",
					"send a request")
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

// docArgs are the arguments of the four requests; each request reads the ones it takes.
type docArgs struct {
	Template string `json:"template"`
	Path     string `json:"path"`
	State    string `json:"state"`
	Instance any    `json:"instance"`
	Patch    any    `json:"patch"`
	From     string `json:"from"`
	Out      string `json:"out"`
	Adapter  string `json:"adapter"`
	Module   string `json:"module"`
	Version  string `json:"version"`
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
	var x any
	if err := json.Unmarshal([]byte(txt), &x); err != nil {
		return msg.Refuse(errid.DocArgs, what+" is no JSON: "+err.Error(), expectation, remedy)
	}
	*v = x
	return nil
}

// home checks the path of a home: a Markdown file of the project.
func (s *Documents) home(p string) (string, error) {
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

// Create writes a new document through the gate: doc/create {template, path, state, instance}.
func (s *Documents) Create(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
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
	id := strings.TrimSuffix(path.Base(p), ".md")
	return s.store(r, &file{Doc: sedoc.Doc{Template: t.Ref(), ID: id}, at: p, kind: t}, a.Instance, cmp.Or(a.State, sedoc.Draft))
}

func exists(p string) *msg.Refusal {
	return msg.Refuse(errid.DocExists, p+" exists", "doc/create makes a new document", "change it with doc/patch, or give another path")
}

// Patch applies a JSON Patch through the gate, all or nothing: doc/patch {path, patch, state}. A test of /_hash
// checks the base; state moves the document to draft or complete.
func (s *Documents) Patch(r *msg.Request) (*msg.Answer, error) {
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
	f, err := s.read(a.Path, r.Actor)
	if err != nil {
		return nil, err
	}
	inst, err := sedoc.Apply(f.Instance, ops, sedoc.Hash(f.Instance)) // a copy: f stays as it was
	if err != nil {
		return nil, msg.Refuse(errid.DocPatch, "the patch of "+f.at+" is refused: "+err.Error()+"; nothing changed",
			"a patch applies all or nothing", "fix the operation and send the whole patch again")
	}
	return s.store(r, f, inst, cmp.Or(a.State, f.State))
}

// store puts the instance inst into the file f through the gate, and gives the answer. A new file has no text yet.
func (s *Documents) store(r *msg.Request, f *file, inst any, state string) (*msg.Answer, error) {
	if errs := f.kind.Check(inst, state); len(errs) > 0 {
		return nil, refused(f.at, f.kind, errs, nil)
	}
	was := f.Doc
	f.Instance, f.State = inst, state
	f.kind.Seal(&f.Doc)
	isNew := f.text == nil
	write, parent, cause, did := f.kind.Home, "", "create", "created "+f.at+": "+f.Template+", id "+f.ID+", "
	if !isNew {
		write = func(d sedoc.Doc) ([]byte, error) { return f.kind.Over(f.text, was, d) }
		parent, cause, did = sedoc.Hash(was.Instance), "patch", "patched "+f.at+": "
	}
	b, err := write(f.Doc)
	var lost keep.Lost
	if errors.As(err, &lost) {
		return nil, msg.Refuse(errid.DocWrite, f.at+": "+err.Error(), "a patch keeps what a person wrote around the fields",
			"change these lines in "+f.at+" by hand, or patch another field; doc/get then reads the document")
	}
	if err != nil {
		return nil, err
	}
	if err := s.backlog(r, f.at, was.Instance, f.Instance); err != nil {
		return nil, err
	}
	if err := s.keep(f); err != nil {
		return nil, err
	}
	switch err := keep.Replace(s.Files, f.at, Owner, f.text, b); {
	case errors.Is(err, keep.ErrChanged) && isNew:
		return nil, exists(f.at)
	case errors.Is(err, keep.ErrChanged):
		return nil, msg.Refuse(errid.DocWrite, f.at+": "+err.Error(), "a patch changes the document that it read", "send the patch again: it reads "+f.at+" anew")
	case err != nil:
		return nil, msg.Refuse(errid.DocWrite, f.at+" cannot be written: "+err.Error(), "SE writes the document's home",
			"give a path that SE may write")
	}
	if err := s.snapshot(f, parent, r.Actor, cause); err != nil {
		return nil, err
	}
	return f.answer(did + "state " + state + ", hash " + sedoc.Hash(inst) + f.kind.Next(f.Doc)), nil
}

// Get gives a document: doc/get {path} or {from: page.html}. A home that a person edited is read through the
// gate: a right edit is kept as a snapshot, a wrong one is refused with the last good snapshot.
func (s *Documents) Get(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	if a.From == "" {
		f, err := s.read(a.Path, r.Actor)
		if err != nil {
			return nil, err
		}
		return f.answer("read " + f.at), nil
	}
	if strings.HasSuffix(a.From, ".md") {
		return nil, msg.Refuse(errid.DocPullPushonly, a.From+" is written by the adapter markdown, which only pushes",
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
	return (&file{Doc: d}).answer("read " + a.From), nil
}

// Render writes the standalone page: doc/render {path, out}. The answer lists the content the page does not show.
func (s *Documents) Render(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	f, err := s.read(a.Path, r.Actor)
	if err != nil {
		return nil, err
	}
	ext, page, cov := ".html", []byte(nil), []sedoc.Coverage(nil)
	switch a.Adapter {
	case "html", "":
		page, cov, err = f.kind.Render(f.Doc)
	case "markdown": // the document as its home has it, whole; it is not the home, so it gets a name of its own
		ext = ".render.md"
		page, err = f.kind.Home(f.Doc)
	default:
		return nil, msg.Refuse(errid.DocAdapter, "no adapter "+a.Adapter, "an adapter of SE: html or markdown", "give html or markdown")
	}
	if err != nil {
		return nil, err
	}
	out := cmp.Or(a.Out, strings.TrimSuffix(f.at, ".md")+ext)
	if out == f.at {
		return nil, msg.Refuse(errid.DocPath, "the page "+out+" is the home", "a render writes another file than the home",
			"give out")
	}
	page = derived.Stamp(out, f.at, f.Template, page) // the document is its home, and no commit takes the page (PS2.4)
	if err := s.Files.Write(out, page, Owner); err != nil {
		return nil, msg.Refuse(errid.DocWrite, "the page "+out+" cannot be written: "+err.Error(), "SE writes the page",
			"give another path with out")
	}
	text := "rendered " + f.at + " to " + out + f.note
	lines := make([]string, 0, len(cov))
	for _, c := range cov {
		lines = append(lines, c.String())
	}
	if len(lines) > 0 {
		text += "; " + strings.Join(lines, "; ")
	}
	return &msg.Answer{Text: text, Lines: lines, Link: out}, nil
}

// read reads the document at the path given through the gate. An edit that a person made and that passes is kept as a snapshot.
func (s *Documents) read(given, actor string) (*file, error) {
	p, err := s.home(given)
	if err != nil {
		return nil, err
	}
	b, err := s.Files.Read(p)
	if err != nil {
		return nil, msg.Refuse(errid.DocMissingHome, "no document "+p+": "+err.Error(), "a document that doc/create made",
			"create it with doc/create")
	}
	last := s.last(p)
	d, err := sedoc.ReadHome(b)
	if err != nil {
		return nil, withLast(msg.Refuse(errid.DocRefused, p+": "+err.Error(), "a home with the front matter se: and one block ```se:<template>```",
			"repair "+p), p, last, ", or")
	}
	t, err := s.Template(d.Template)
	if err != nil {
		return nil, err
	}
	if errs := t.Check(d.Instance, d.State); len(errs) > 0 {
		return nil, refused(p, t, errs, last)
	}
	f := &file{Doc: d, at: p, text: b, kind: t}
	if last == nil {
		last = &Snapshot{}
	}
	if last.Hash == sedoc.Hash(d.Instance) && last.State == d.State {
		return f, nil
	}
	if err := s.keep(f); err != nil {
		return nil, err
	}
	return f, s.snapshot(f, last.Hash, cmp.Or(actor, "person"), "edit")
}

// moveMark is the reserved act of putting an item into the backlog or taking it out (F53.a). The sentinel has it as sentinel.MoveMark.
const moveMark = "item/backlog"

// backlog asks the sentinel before a write moves the mark of the backlog: no hook sees the fields that a request writes.
func (s *Documents) backlog(r *msg.Request, p string, was, now any) error {
	parked := func(instance any) (bool, any) {
		m, _ := instance.(map[string]any)
		in := m["state"] == "backlogged"
		if !in {
			return false, nil
		}
		return true, m["reason"]
	}
	in, why := parked(was)
	is, said := parked(now)
	if s.Permit == nil || r.Actor == "person" || in == is && fmt.Sprint(why) == fmt.Sprint(said) {
		return nil
	}
	return s.Permit(&msg.Action{Type: "action", V: msg.Version("action"), Actor: r.Actor, Via: "shell", Tool: "se " + strings.ReplaceAll(r.Kind, "/", " "),
		Args: []string{}, Paths: []string{p}, Act: moveMark, Session: r.Session})
}

// HistoryPath gives the history file of the home at p: <home without .md>.history.jsonl (D11).
func HistoryPath(p string) string { return strings.TrimSuffix(p, ".md") + state.HistorySuffix }

// Snapshot is one line of a document's history (D11).
type Snapshot struct {
	Hash     string `json:"hash"`
	Parent   string `json:"parent"`
	Template string `json:"template"`
	ID       string `json:"id"`
	State    string `json:"state"`
	Actor    string `json:"actor"`
	Cause    string `json:"cause"` // create, patch or edit
	At       string `json:"at"`
	Instance any    `json:"instance"`
}

// snapshot appends one line to the history of the document f.
func (s *Documents) snapshot(f *file, parent, actor, cause string) error {
	at := ""
	if s.Clock != nil {
		at = s.Clock.Now().UTC().Format(time.RFC3339)
	}
	line, err := json.Marshal(Snapshot{Hash: sedoc.Hash(f.Instance), Parent: parent, Template: f.Template, ID: f.ID, State: f.State,
		Actor: actor, Cause: cause, At: at, Instance: f.Instance})
	if err != nil {
		return err
	}
	if err := s.Files.Append(HistoryPath(f.at), string(line), Owner); err != nil {
		return msg.Refuse(errid.DocWrite, "the history of "+f.at+" cannot be written: "+err.Error(),
			"SE keeps a snapshot of each write", "check the folder of "+f.at)
	}
	return nil
}

// last gives the last snapshot of the home at p, or nil.
func (s *Documents) last(p string) *Snapshot {
	b, _ := s.Files.Read(HistoryPath(p)) // no history: no line
	for _, l := range slices.Backward(strings.Split(string(b), "\n")) {
		var sn Snapshot
		if json.Unmarshal([]byte(l), &sn) == nil && sn.Hash != "" {
			return &sn
		}
	}
	return nil
}

// answer gives the document f with its hash.
func (f *file) answer(text string) *msg.Answer {
	b, _ := json.Marshal(struct {
		sedoc.Doc
		Hash string `json:"hash"`
	}{f.Doc, sedoc.Hash(f.Instance)})
	return &msg.Answer{Text: text + f.note, Lines: []string{string(b)}}
}

// refused gives the refusal of a write or a read with the errors errs: each names its place, the observed value,
// the allowed values and its remedy. last is the last good snapshot of a broken home.
func refused(p string, t *sedoc.Template, errs []sedoc.Error, last *Snapshot) *msg.Refusal {
	var cause, remedy []string
	for _, e := range errs {
		switch e.Rule {
		case sedoc.RuleUnknown:
			cause = append(cause, e.Path+" is no field of "+t.Ref()+" (allowed there: "+e.Allowed+")")
		case sedoc.RuleMissing:
			cause = append(cause, e.Path+" is missing (allowed: "+e.Allowed+")")
		default:
			cause = append(cause, e.Path+" is "+e.Observed+"; allowed: "+e.Allowed)
		}
		remedy = append(remedy, e.Remedy)
	}
	r := msg.Refuse(errid.DocRefused,
		fmt.Sprintf("%s: %d wrong field(s): %s", p, len(errs), strings.Join(cause, "; ")),
		"every field of a document has a value its template "+t.Ref()+" allows",
		strings.Join(remedy, "; ")).With(map[string]any{"errors": errs})
	return withLast(r, p, last, "; or")
}

// withLast adds the last good snapshot of the home at p to the refusal r: in its detail, and as the remedy's
// alternative after sep. With no snapshot, r stays as it is.
func withLast(r *msg.Refusal, p string, last *Snapshot, sep string) *msg.Refusal {
	if last == nil {
		return r
	}
	if r.Detail == nil {
		r.Detail = map[string]any{}
	}
	r.Detail["last_good"] = map[string]any{"hash": last.Hash, "state": last.State, "instance": last.Instance}
	r.Remedy += sep + " restore the last good snapshot " + last.Hash + " from " + HistoryPath(p)
	return r
}

// Trust gives the hash of a module's tree: doc/trust {module, version} or {module: <module>@<version>} (SET1.3, M6).
// The version is the one se.yaml names for the module. The person records the answer in se.yaml, under the module's
// entry; a code part loads only while that record's version and hash match the tree.
func (s *Documents) Trust(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	if m, v, ok := strings.Cut(a.Module, "@"); ok {
		a.Module, a.Version = m, v
	}
	m, err := s.Module(a.Module)
	if err != nil {
		return nil, err
	}
	if a.Version == "" || a.Version != m.Component.Version {
		return nil, msg.Refuse(errid.DocTrust, "se.yaml names "+a.Module+" at "+m.Component.Version+", not at "+a.Version,
			"a trust for the version of the module's entry", "se trust "+a.Module+"@"+m.Component.Version)
	}
	text := "trust " + a.Module + "@" + a.Version + " " + m.Hash
	rec, _ := json.Marshal(templates.Trust{Version: a.Version, Hash: m.Hash})
	return &msg.Answer{Text: text, Lines: []string{string(rec)}}, nil
}
