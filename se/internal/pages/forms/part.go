package forms

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"runtime"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/io/browser"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/pages/acts"
	"se/internal/pages/data"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/process/pages/decide"
	"se/process/pages/form"
	"se/std"
)

// The requests of the pages that SE draws itself. pages/open is the cockpit's, which the daemon answers.
const (
	Name     = "pages/form" // takes a returned form
	ShowName = "pages/show" // serves a page
)

// Part gives the part of the module pages (PG2.2, PG2.3, PG4): in each workspace that the hub opens, it serves the form
// pages and the pages of decisions, makes their snapshots and takes the forms that come back. The program hands in the
// decisions of other modules: each of more gives pages of the workspace at top.
func Part(more ...func(h module.Host, top string) []data.Page) module.Part {
	return func(h module.Host) (func(), error) { return run(h, more) }
}

func run(h module.Host, more []func(h module.Host, top string) []data.Page) (func(), error) {
	owned := resolve.BuiltinTable()
	h.Each(func(top string, hb sio.Hub) func() {
		p, err := hb.Port(pages.ModuleName)
		if err != nil {
			return func() {}
		}
		w := &Workspace{Port: p, Files: files.Real{Root: top, Memory: h.Memory, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local}}, Touch: h.Touch, Clock: clock.Real{},
			Browse: func(url string) bool { return browser.Open(runtime.GOOS, h.Env, url) }}
		w.Name = func() string { name, _, _ := vcs.RealIdentity{Dir: top}.Identity(); return name }
		for _, f := range more {
			w.More = append(w.More, f(h, top)...)
		}
		stop, err := w.Serve()
		if err != nil {
			return func() {}
		}
		return stop
	})
	return func() {}, nil
}

// Workspace is what the pages of one workspace need.
type Workspace struct {
	Port   sio.HubPort
	Files  sio.Files
	Touch  func()
	Clock  sio.Clock
	Name   func() string         // the person as Git knows them; nil: nobody asks
	More   []data.Page           // the pages of decisions
	Browse func(url string) bool // opens an address in the person's browser; false: there is none

	mu    sync.Mutex
	list  *data.List
	in    form.Input
	serve *browser.Server

	templates []form.Template
	busy      sync.Mutex // one form at a time: a template of CUE is not for several goroutines at once
}

// Serve answers pages/show, pages/snapshot and pages/form until stop. The templates load at the first of them, so a
// workspace that uses no form pays nothing.
func (w *Workspace) Serve() (stop func(), err error) {
	var stops []func()
	stopAll := func() {
		for _, s := range stops {
			s()
		}
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.serve != nil {
			w.serve.Close()
		}
	}
	for name, answer := range map[string]func(r *msg.Request) (*msg.Answer, error){Name: w.take, ShowName: w.show, data.SnapshotName: w.snapshot} {
		s, err := w.Port.Answer(name, func(ask msg.Message) ([]msg.Message, error) {
			r, ok := ask.(*msg.Request)
			if !ok {
				return nil, refuse("ask", name+" got a "+msg.NameOf(ask), "a request", "send a request on "+name)
			}
			if err := w.load(); err != nil {
				return nil, err
			}
			w.busy.Lock()
			defer w.busy.Unlock()
			a, err := answer(r)
			if err != nil {
				return nil, err
			}
			return []msg.Message{a}, nil
		})
		if err != nil {
			stopAll()
			return nil, err
		}
		stops = append(stops, s)
	}
	return stopAll, nil
}

// load makes the page list once.
func (w *Workspace) load() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.list != nil {
		return nil
	}
	in, err := Shipped(w.Files)
	if err != nil {
		return err
	}
	in.Find = w.find
	if w.templates, err = form.Templates(in); err != nil {
		return err
	}
	ps, err := form.Pages(in)
	if err != nil {
		return err
	}
	for _, p := range w.More {
		ps = append(ps, decide.Page(p, in.Tokens))
	}
	list := &data.List{}
	for _, p := range ps {
		if err := list.Register(p); err != nil {
			return err
		}
	}
	w.list, w.in = list, in
	w.serve = (&served{&w.busy, list, in, w.reader(&msg.Request{Actor: "person", Proof: "page button"}),
		&acts.Module{Page: list.Get, Name: w.Name, Clock: w.Clock, Log: w.log}}).server(w.Touch)
	return nil
}

// log writes one line in the log for a press on a page.
func (w *Workspace) log(text string) error {
	_, err := w.Port.Call("log/append", &msg.Log{Session: "page", Kind: "operation", Text: text})
	return err
}

// Shipped gives the templates that have a form: each folder of se-std with a content.cue, the items by their bare names,
// and those of the project whose files these are.
func Shipped(project sio.Files) (form.Input, error) {
	in := form.Input{Items: (&sedoc.Service{Std: std.FS, Files: project}).ItemTemplates()}
	err := fs.WalkDir(std.FS, ".", func(p string, _ fs.DirEntry, err error) error {
		if err != nil || path.Base(p) != "content.cue" || strings.HasPrefix(p, "item/") {
			return err
		}
		t, err := sedoc.Load(std.FS, path.Dir(p))
		if err != nil {
			return err
		}
		in.Docs, in.Tokens = append(in.Docs, t), t.Tokens
		return nil
	})
	return in, err
}

// reader gives the reader of forms that asks the hub for whoever sent by.
func (w *Workspace) reader(by *msg.Request) *Module {
	return &Module{Templates: w.templates, Call: func(name string, args map[string]any) (msg.Message, error) {
		ms, err := w.Port.Call(name, &msg.Request{Kind: name, Args: args, Actor: by.Actor, Proof: by.Proof, Session: by.Session})
		if err != nil {
			return nil, err
		}
		if len(ms) != 1 {
			return nil, refuse("answer", name+" gave no answer", "one answer", "try again")
		}
		return ms[0], nil
	}}
}

// find gives the document or the item of the file home.
func (w *Workspace) find(home string) (form.Existing, error) {
	m := w.reader(&msg.Request{Actor: "person", Proof: "page button"})
	a, docErr := m.Call(sedoc.GetName, map[string]any{"path": home})
	if x, ok := a.(*msg.Answer); docErr == nil && ok && len(x.Lines) > 0 {
		e := form.Existing{Home: home}
		return e, json.Unmarshal([]byte(x.Lines[0]), &e)
	}
	it, err := m.item(home)
	if err != nil {
		return form.Existing{}, err
	}
	if it.Template == "" {
		return form.Existing{}, errors.Join(docErr, errors.New("the file names no template"))
	}
	id, _ := it.Fields["id"].(string)
	if id == "" {
		id = strings.TrimSuffix(path.Base(home), ".md")
	}
	return form.Existing{Home: home, Template: it.Template, ID: id, State: sedoc.Draft, Instance: Answers(it)}, nil
}

func text(r *msg.Request, name string) string { s, _ := r.Args[name].(string); return s }

// show answers pages/show: it serves the page and opens it in the browser.
func (w *Workspace) show(r *msg.Request) (*msg.Answer, error) {
	name, item := text(r, "page"), text(r, form.Item)
	p, ok := w.list.Get(name)
	if !ok {
		return nil, refuse("no-page", "no page "+name, "a page of SE", "ask for one of: "+strings.Join(w.list.Names(), ", "))
	}
	if _, err := p.Bytes(data.Ask{Served: true}, map[string]string{form.Item: item}); err != nil {
		return nil, err // a wrong item is refused here, not in the browser
	}
	if item == form.New {
		item = ""
	}
	person := r.Actor == "person" && r.Session == "" && !r.Within
	if p.Decisions != nil && !person && w.Browse == nil {
		return nil, ownTerminal(name)
	}
	link, err := w.serve.Address(name, item)
	if err != nil {
		return nil, refuse("serve", "the page cannot be served: "+err.Error(), "a free port of this machine", "make a file with se snapshot "+name)
	}
	shown := w.Browse != nil && w.Browse(link)
	if p.Decisions != nil && !person { // the address has the key of the buttons, and an agent reads this answer (F64)
		if !shown {
			return nil, ownTerminal(name)
		}
		return &msg.Answer{Text: "opened " + name + " in the browser of the person, who decides there"}, nil
	}
	if shown {
		return &msg.Answer{Text: "opened " + name, Link: link}, nil
	}
	return &msg.Answer{Text: name + " is at " + link + ". SE cannot open a browser here; on another machine, take a file: se snapshot " + name, Link: link}, nil
}

// ownTerminal refuses the address of a page of decisions to anybody but a person outside a session.
func ownTerminal(name string) *msg.Refusal {
	return refuse("own-terminal", "SE cannot open a browser here, and gives the address of the page "+name+" to a person only",
		"a person decides on the page (F64)", "the person types se open "+name+" in a terminal of their own")
}

// snapshot answers pages/snapshot.
func (w *Workspace) snapshot(r *msg.Request) (*msg.Answer, error) {
	m := &data.Module{List: w.list, Snap: data.Doors{VCS: ignored{w.Files}, Clock: w.Clock,
		Write: func(p string, b []byte) error { return w.Files.Write(p, b, pages.ModuleName) }}}
	ms, err := m.Snapshot(r)
	if err != nil {
		return nil, err
	}
	return ms[0].(*msg.Answer), nil
}

// ignored keeps the folder of the snapshots out of Git by a .gitignore in it, so no Git has to run.
type ignored struct{ files sio.Files }

func (i ignored) Exclude(dir string) error {
	p := dir + ".gitignore"
	if _, err := i.files.Read(p); err == nil {
		return nil
	}
	return i.files.Write(p, []byte("*\n"), pages.ModuleName)
}

// take answers pages/form: it reads the returned file, in the project or outside it.
func (w *Workspace) take(r *msg.Request) (*msg.Answer, error) {
	file := text(r, "file")
	b, err := w.Files.Read(file)
	if err != nil {
		return nil, refuse("no-form", "no file "+file+": "+err.Error(), "the file that came back", "check the path of the file")
	}
	res, err := w.reader(r).Read(b, text(r, "to"))
	if err != nil {
		return nil, err
	}
	return res.Answer(), nil
}

// Answer gives the result as the answer of pages/form: a line for each problem, with its rule and its place.
func (r Result) Answer() *msg.Answer {
	a := &msg.Answer{Text: r.Text(), Link: r.Item}
	for _, p := range r.Problems {
		a.Lines = append(a.Lines, Rule+" "+strings.TrimPrefix(p.Pointer, "/")+": "+p.Text)
	}
	return a
}
