package sedoc

// The four requests of SE documents (SET1.1, D13): doc/create, doc/patch, doc/get and doc/render. Each write goes
// through the gate; a refused write changes nothing. Errors reach the caller as one hub refusal (Q5): the cause and
// the remedy name each wrong field with the allowed values, and detail.errors holds the list.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/derived"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/settings"
)

// ownRecord is the record that a setup writes after it built the editable components of this clone: only then a change of
// their templates counts.
const ownRecord = ".se/modules/components.json"

// The names of the requests.
const (
	CreateName = "doc/create"
	PatchName  = "doc/patch"
	GetName    = "doc/get"
	RenderName = "doc/render"
	TrustName  = "doc/trust"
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

// Service answers the requests for the project whose files it reaches.
type Service struct {
	Files sio.Files
	Clock sio.Clock
	Std   fs.FS   // the data module se-std
	Top   string  // the project's top folder, absolute: a relative editable tag begins there
	Fetch Fetcher // fetches a module of se.yaml's components; GitFetch when nil (SET1.3)
	// Changed gives the files that differ from the last commit, new ones too, as Git sees them; nil: there is no Git.
	Changed func() ([]string, error)
	// Permit asks the sentinel for an action, and gives its refusal; nil: nobody asks here.
	Permit func(a *msg.Action) error

	mu        sync.Mutex
	templates map[string]*Template
	own       *ownSet   // the project's own templates; nil: not read yet (SET1.5)
	reg       *Registry // the registry of the se.yaml read last
	regSrc    string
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
		CreateName: s.Create, PatchName: s.Patch, GetName: s.Get, RenderName: s.Render, TrustName: s.Trust, MoveName: s.Move} {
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

// template gives the template named by ref: pugh, se-std/pugh, se-std/pugh@1.0.0, or acme/risk@1.0.0 of a module that
// the components of se.yaml name (SET1.3).
func (s *Service) template(ref string) (*Template, error) {
	mod, name, version := splitRef(ref)
	s.mu.Lock()
	defer s.mu.Unlock()
	if mod == ProjectSet {
		s.readOwn()
	}
	if version != "" && version != s.now(mod, name) { // a document stays on the version it started with (PS2.3)
		if t, _ := (archive{s.Files}).load(ref0(mod, name)+"@"+version, s.Std); t != nil {
			return t, nil
		}
		if t := older(name, version, s.Std); t != nil && mod == Module {
			return t, nil
		}
	}
	if mod == Module {
		t, err := s.standard(name)
		if err != nil {
			return nil, refuse(errid.DocTemplate, "no template "+ref+": "+err.Error(),
				"a template of "+Module+", such as pugh", "name the template pugh")
		}
		return t, check(t, ref)
	}
	if mod == ProjectSet {
		t, err := s.ownTemplate(name)
		if err != nil {
			return nil, err
		}
		return t, check(t, ref)
	}
	reg, err := s.registry()
	if err != nil {
		return nil, err
	}
	key := ref0(mod, name)
	if t, ok := s.templates[key]; ok {
		return t, check(t, ref)
	}
	t, err := reg.Template(mod, name, version)
	if err != nil {
		return nil, err
	}
	s.keepLoaded(key, t)
	return t, nil
}

// standard gives the template name of se-std, loaded on first use. It holds s.mu.
func (s *Service) standard(name string) (*Template, error) {
	key := ref0(Module, name)
	if t, ok := s.templates[key]; ok {
		return t, nil
	}
	t, err := Load(s.Std, name)
	if err != nil {
		return nil, err
	}
	s.keepLoaded(key, t)
	return t, nil
}

func (s *Service) keepLoaded(key string, t *Template) {
	if s.templates == nil {
		s.templates = map[string]*Template{}
	}
	s.templates[key] = t
}

func ref0(mod, name string) string { return mod + "/" + name }

// splitRef splits a template reference into module, path and version; a bare name is a template of se-std.
func splitRef(ref string) (mod, name, version string) {
	ref, version, _ = strings.Cut(ref, "@")
	mod, name, ok := strings.Cut(ref, "/")
	if !ok {
		return Module, ref, version
	}
	return mod, name, version
}

// registry gives the registry of the components in se.yaml; a changed se.yaml makes a new one, and the company
// templates are read again.
func (s *Service) registry() (*Registry, error) {
	if s.Files == nil { // SE's own templates alone
		return &Registry{Std: s.Std}, nil
	}
	b, _ := s.Files.Read("se.yaml")
	local, _ := s.Files.Read(settings.LocalFile) // the folders that stand for a component in this clone (ST1.7)
	record, _ := s.Files.Read(ownRecord)
	src := string(b) + "\x00" + string(local) + "\x00" + string(record)
	if s.reg != nil && s.regSrc == src {
		return s.reg, nil
	}
	cs, err := ReadComponents(b)
	if err != nil {
		return nil, refuse(errid.SettingsComponentList, err.Error(), "a se.yaml whose components are modules", "repair se.yaml")
	}
	if tags, bad := settings.Tags(sio.IO{Files: s.Files}); len(bad) == 0 {
		for name, p := range tags {
			if c, ok := cs[name]; ok {
				if !filepath.IsAbs(filepath.FromSlash(p)) && s.Top != "" {
					p = filepath.Join(s.Top, filepath.FromSlash(p))
				}
				c.Dev, c.Path = true, p
				cs[name] = c
			}
		}
	}
	for k := range s.templates {
		if !strings.HasPrefix(k, Module+"/") && !strings.HasPrefix(k, ProjectSet+"/") {
			delete(s.templates, k)
		}
	}
	s.reg, s.regSrc = &Registry{Std: s.Std, Components: cs, Fetch: s.Fetch}, src
	return s.reg, nil
}

// check refuses a reference to another version of t.
func check(t *Template, ref string) error {
	if _, v, ok := strings.Cut(ref, "@"); ok && v != t.Version {
		return otherVersion(ref, t.Version, "update SE: the document is of a newer one")
	}
	return nil
}

// docArgs are the arguments of the four requests; each request reads the ones it takes.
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
		return a, refuse(errid.DocArgs, r.Kind+": the arguments cannot be read: "+err.Error(),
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
	x, err := decode([]byte(txt))
	if err != nil {
		return refuse(errid.DocArgs, what+" is no JSON: "+err.Error(), expectation, remedy)
	}
	*v = x
	return nil
}

// home checks the path of a home: a Markdown file of the project.
func (s *Service) home(p string) (string, error) {
	if !strings.HasSuffix(p, ".md") {
		return "", refuse(errid.DocPath, "the home "+p+" is no Markdown file", "a document's home ends with .md",
			"give a path such as docs/decisions/transport.md")
	}
	rel, err := s.Files.Rel(p)
	if err != nil {
		return "", refuse(errid.DocPath, err.Error(), "a document lives in the project", "give a path in the project")
	}
	return rel, nil
}

// Create writes a new document through the gate: doc/create {template, path, state, instance}.
func (s *Service) Create(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	if a.State == "" {
		a.State = Draft
	}
	if err := fromText(&a.Instance, "the instance", "the instance as one JSON object",
		"give the instance as JSON, for example from a file with -"); err != nil {
		return nil, err
	}
	t, err := s.template(a.Template)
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
	inst := clone(a.Instance)
	if errs := t.Check(inst, a.State); len(errs) > 0 {
		return nil, refused(p, t, errs, nil)
	}
	d := Doc{Template: t.Ref(), ID: idOf(p), State: a.State, Instance: inst}
	t.seal(&d)
	b, err := t.Home(d)
	if err != nil {
		return nil, err
	}
	if err := s.backlog(r, p, nil, inst); err != nil {
		return nil, err
	}
	h, err := s.write(t, p, nil, b, &d, "", r.Actor, "create")
	if err != nil {
		return nil, err
	}
	return answer(fmt.Sprintf("created %s: %s, id %s, state %s, hash %s", p, d.Template, d.ID, d.State, h)+t.next(d), d, h), nil
}

// next gives the end of the answer to a write of a draft: the first field that a complete document still needs, with what the
// template allows there and an example, so that the one who fills it in tries nothing out. "" for a complete document.
func (t *Template) next(d Doc) string {
	if d.State != Draft {
		return ""
	}
	all := t.Check(clone(d.Instance), Complete)
	open := slices.DeleteFunc(slices.Clone(all), func(e Error) bool { return e.Rule != RuleMissing })
	if len(open) == 0 && len(all) > 0 { // a rule over several fields: each has its value, and they do not fit together
		return "; every field has a value, but not this yet: " + all[0].Path + ": " + all[0].Allowed + "; " + all[0].Remedy
	}
	if len(open) == 0 {
		return "; nothing is open: doc/patch with the state complete ends it"
	}
	order := fieldNames(t.schema) // a field can rest on one that the template has before it
	top := func(e Error) int {
		name, _, _ := strings.Cut(strings.TrimPrefix(e.Path, "/"), "/")
		return slices.Index(order, name)
	}
	slices.SortStableFunc(open, func(a, b Error) int { return top(a) - top(b) })
	e := open[0]
	text := "; next: " + e.Path + ", which takes " + e.Allowed
	if e.Example != "" {
		text += ", such as " + e.Example
	}
	if n := len(open) - 1; n > 0 {
		text += fmt.Sprintf("; %d more open after it", n)
	}
	return text
}

func exists(p string) *msg.Refusal {
	return refuse(errid.DocExists, p+" exists", "doc/create makes a new document", "change it with doc/patch, or give another path")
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
	var ops []Op
	b, _ := json.Marshal(a.Patch)
	if err := json.Unmarshal(b, &ops); err != nil || len(ops) == 0 {
		return nil, refuse(errid.DocArgs, "the patch is no list of operations", "a JSON Patch (RFC 6902)",
			`give [{"op": "replace", "path": "/title", "value": "..."}]`)
	}
	p, old, d, t, err := s.read(a.Path, r.Actor)
	if err != nil {
		return nil, err
	}
	was := d
	was.Instance = clone(d.Instance) // seal changes the instance of d in place
	base := Hash(d.Instance)
	inst, err := Apply(d.Instance, ops, base)
	if err != nil {
		return nil, refuse(errid.DocPatch, "the patch of "+p+" is refused: "+err.Error()+"; nothing changed",
			"a patch applies all or nothing", "fix the operation and send the whole patch again")
	}
	state := d.State
	if a.State != "" {
		state = a.State
	}
	if errs := t.Check(inst, state); len(errs) > 0 {
		return nil, refused(p, t, errs, nil)
	}
	d.Instance, d.State = inst, state
	t.seal(&d)
	b, err = t.Over(old, was, d)
	var lost keep.Lost
	if errors.As(err, &lost) {
		return nil, refuse(errid.DocWrite, p+": "+err.Error(), "a patch keeps what a person wrote around the fields",
			"change these lines in "+p+" by hand, or patch another field; doc/get then reads the document")
	}
	if err != nil {
		return nil, err
	}
	if err := s.backlog(r, p, was.Instance, d.Instance); err != nil {
		return nil, err
	}
	h, err := s.write(t, p, old, b, &d, base, r.Actor, "patch")
	if err != nil {
		return nil, err
	}
	return answer(fmt.Sprintf("patched %s: state %s, hash %s", p, d.State, h)+t.next(d), d, h), nil
}

// Get gives a document: doc/get {path} or {from: page.html}. A home that a person edited is read through the
// gate: a right edit is kept as a snapshot, a wrong one is refused with the last good snapshot.
func (s *Service) Get(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	if a.From != "" {
		if ad := s.adapterOf(a.From); ad != nil && ad.Direction == "push" {
			return nil, refuse(errid.DocPullPushonly, a.From+" is written by the adapter "+ad.Name+", which only pushes",
				"a pull reads a file of an adapter that pulls, such as an HTML page", "edit the home file")
		}
		b, err := s.Files.Read(a.From)
		if err != nil {
			return nil, refuse(errid.DocPage, "no page "+a.From+": "+err.Error(), "a page that doc/render wrote",
				"render the document first")
		}
		d, err := Pull(b)
		if err != nil {
			return nil, refuse(errid.DocPage, a.From+": "+err.Error(), "a page that doc/render wrote", "render it again")
		}
		return answer("read "+a.From, d, Hash(d.Instance)), nil
	}
	p, _, d, _, err := s.read(a.Path, r.Actor)
	if err != nil {
		return nil, err
	}
	return answer("read "+p, d, Hash(d.Instance)), nil
}

// Render writes the standalone page: doc/render {path, out}. The answer lists the content the page does not show.
func (s *Service) Render(r *msg.Request) (*msg.Answer, error) {
	a, err := args(r)
	if err != nil {
		return nil, err
	}
	p, _, d, t, err := s.read(a.Path, r.Actor)
	if err != nil {
		return nil, err
	}
	if a.Adapter == "" {
		a.Adapter = "html"
	}
	as, err := Adapters(s.Std)
	if err != nil {
		return nil, err
	}
	ad := as[a.Adapter]
	if ad == nil {
		return nil, refuse(errid.DocAdapter, "no adapter "+a.Adapter, "an adapter of SE: html or markdown", "give html or markdown")
	}
	out := a.Out
	if out == "" {
		out = strings.TrimSuffix(p, ".md") + extension(ad.Output)
	}
	if out == p {
		return nil, refuse(errid.DocPath, "the page "+out+" is the home", "a render writes another file than the home",
			"give out")
	}
	page, cov, err := t.RenderWith(d, ad)
	if err != nil {
		return nil, err
	}
	page = derived.Stamp(out, p, d.Template, page) // the document is its home, and no commit takes the page (PS2.4)
	if err := s.Files.Write(out, page, Owner); err != nil {
		return nil, refuse(errid.DocWrite, "the page "+out+" cannot be written: "+err.Error(), "SE writes the page",
			"give another path with out")
	}
	text := "rendered " + p + " to " + out + d.note
	lines := make([]string, 0, len(cov))
	for _, c := range cov {
		lines = append(lines, c.String())
	}
	if len(lines) > 0 {
		text += "; " + strings.Join(lines, "; ")
	}
	return &msg.Answer{Text: text, Lines: lines, Link: out}, nil
}

// extension gives the file extension of an output; a Markdown render is not the home, so it gets its own.
func extension(output string) string {
	return map[string]string{"html": ".html", "markdown": ".render.md"}[output]
}

// adapterOf gives the adapter whose output a file of that name is: by its extension.
func (s *Service) adapterOf(p string) *Adapter {
	as, err := Adapters(s.Std)
	if err != nil {
		return nil
	}
	for _, a := range as {
		if strings.HasSuffix(p, extension(a.Output)) || (a.Output == "markdown" && strings.HasSuffix(p, ".md")) {
			return a
		}
	}
	return nil
}

// Patches says whether doc/patch can change the data of the file p: a document with its data in one block, which holds good
// values. Any other file changes by an edit alone. It writes nothing.
func (s *Service) Patches(p string) bool {
	if !strings.HasSuffix(p, ".md") { // before the read: a log can be long
		return false
	}
	b, err := s.Files.Read(p)
	if err != nil || !bytes.Contains(b, []byte("\n```se:")) {
		return false
	}
	d, err := ReadHome(b)
	if err != nil {
		return false
	}
	t, err := s.template(d.Template)
	return err == nil && t.HomeForm != HomeFrontMatter && len(t.Check(d.Instance, d.State)) == 0
}

// read reads the home at the path given through the gate, and gives its path in the project and its bytes. An edit that a
// person made and that passes is kept as a snapshot.
func (s *Service) read(given, actor string) (string, []byte, Doc, *Template, error) {
	p, err := s.home(given)
	if err != nil {
		return "", nil, Doc{}, nil, err
	}
	b, err := s.Files.Read(p)
	if err != nil {
		return "", nil, Doc{}, nil, refuse(errid.DocMissingHome, "no document "+p+": "+err.Error(), "a document that doc/create made",
			"create it with doc/create")
	}
	last, _ := s.last(p)
	d, err := ReadHome(b)
	if err != nil {
		return "", nil, Doc{}, nil, refusedHome(p, err.Error(), last)
	}
	t, err := s.template(d.Template)
	if err != nil {
		return "", nil, Doc{}, nil, err
	}
	if errs := t.Check(d.Instance, d.State); len(errs) > 0 {
		return "", nil, Doc{}, nil, refused(p, t, errs, last)
	}
	if h := Hash(d.Instance); last == nil || last.Hash != h || last.State != d.State {
		parent := ""
		if last != nil {
			parent = last.Hash
		}
		if err := s.keep(t, &d); err != nil {
			return "", nil, Doc{}, nil, err
		}
		if err := s.snapshot(p, d, h, parent, orPerson(actor), "edit"); err != nil {
			return "", nil, Doc{}, nil, err
		}
	}
	return p, b, d, t, nil
}

func orPerson(actor string) string {
	if actor == "" {
		return "person"
	}
	return actor
}

// write writes b, the home of d, in the place of was (nil: a new one) with its snapshot, and gives the hash.
func (s *Service) write(t *Template, p string, was, b []byte, d *Doc, parent, actor, cause string) (string, error) {
	if err := s.keep(t, d); err != nil {
		return "", err
	}
	err := keep.Replace(s.Files, p, Owner, was, b)
	if errors.Is(err, keep.ErrChanged) && was == nil {
		return "", exists(p)
	}
	if errors.Is(err, keep.ErrChanged) {
		return "", refuse(errid.DocWrite, p+": "+err.Error(), "a patch changes the document that it read", "send the patch again: it reads "+p+" anew")
	}
	if err != nil {
		return "", refuse(errid.DocWrite, p+" cannot be written: "+err.Error(), "SE writes the document's home",
			"give a path that SE may write")
	}
	h := Hash(d.Instance)
	return h, s.snapshot(p, *d, h, parent, actor, cause)
}

// moveMark is the reserved act of putting an item into the backlog or taking it out (F53.a). The sentinel has it as sentinel.MoveMark.
const moveMark = "item/backlog"

// backlog asks the sentinel before a write moves the mark of the backlog: no hook sees the fields that a request writes.
func (s *Service) backlog(r *msg.Request, p string, was, now any) error {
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

// snapshot appends one line to the history of the home at p.
func (s *Service) snapshot(p string, d Doc, h, parent, actor, cause string) error {
	at := ""
	if s.Clock != nil {
		at = s.Clock.Now().UTC().Format(time.RFC3339)
	}
	line, err := json.Marshal(Snapshot{Hash: h, Parent: parent, Template: d.Template, ID: d.ID, State: d.State,
		Actor: actor, Cause: cause, At: at, Instance: d.Instance})
	if err != nil {
		return err
	}
	if err := s.Files.Append(HistoryPath(p), string(line), Owner); err != nil {
		return refuse(errid.DocWrite, "the history of "+p+" cannot be written: "+err.Error(),
			"SE keeps a snapshot of each write", "check the folder of "+p)
	}
	return nil
}

// last gives the last snapshot of the home at p, or nil.
func (s *Service) last(p string) (*Snapshot, error) {
	b, err := s.Files.Read(HistoryPath(p))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		var sn Snapshot
		if json.Unmarshal([]byte(lines[i]), &sn) == nil && sn.Hash != "" {
			return &sn, nil
		}
	}
	return nil, errors.New("no snapshot")
}

// idOf gives a document's ID: the name of its home without .md.
func idOf(p string) string { return strings.TrimSuffix(path.Base(p), ".md") }

func answer(text string, d Doc, h string) *msg.Answer {
	b, _ := json.Marshal(struct {
		Doc
		Hash string `json:"hash"`
	}{d, h})
	return &msg.Answer{Text: text + d.note, Lines: []string{string(b)}}
}

func refuse(id errid.ID, cause, expectation, remedy string) *msg.Refusal {
	return msg.Refuse(id, cause, expectation, remedy)
}

// refused gives the refusal of a write or a read with the errors errs: each names its place, the observed value,
// the allowed values and its remedy. last is the last good snapshot of a broken home.
func refused(p string, t *Template, errs []Error, last *Snapshot) *msg.Refusal {
	var cause, remedy []string
	for _, e := range errs {
		switch e.Rule {
		case RuleUnknown:
			cause = append(cause, e.Path+" is no field of "+t.Ref()+" (allowed there: "+e.Allowed+")")
		case RuleMissing:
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

// refusedHome refuses a home that cannot be read, with the last good snapshot.
func refusedHome(p, cause string, last *Snapshot) *msg.Refusal {
	r := refuse(errid.DocRefused, p+": "+cause, "a home with the front matter se: and one block ```se:<template>```",
		"repair "+p)
	return withLast(r, p, last, ", or")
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

// seal makes the header of a document of the front-matter form agree with its instance: its ID is the instance's,
// and the instance names the template as the home does.
func (t *Template) seal(d *Doc) {
	m, ok := d.Instance.(map[string]any)
	if t.HomeForm != HomeFrontMatter || !ok {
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
	s.mu.Lock()
	reg, err := s.registry()
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	m, err := reg.Module(a.Module)
	if err != nil {
		return nil, err
	}
	if a.Version == "" || a.Version != m.Component.Version {
		return nil, refuse(errid.DocTrust, "se.yaml names "+a.Module+" at "+m.Component.Version+", not at "+a.Version,
			"a trust for the version of the module's entry", "se trust "+a.Module+"@"+m.Component.Version)
	}
	text := "trust " + a.Module + "@" + a.Version + " " + m.Hash
	rec, _ := json.Marshal(Trust{Version: a.Version, Hash: m.Hash})
	return &msg.Answer{Text: text, Lines: []string{string(rec)}}, nil
}
