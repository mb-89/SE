package forms

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"se/internal/errid"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/pages/data"
	"se/internal/pages/frame"
	"se/internal/pages/review"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/process/pages/form"
	"se/std"
)

// Name is the request that takes a returned form.
const Name = "pages/form"

// Run is the part of the module pages (PG2.2, PG2.3): in each workspace that the hub opens, it makes the pages as files and
// takes the forms that come back.
func Run(h host.Host) (func(), error) {
	owned, home := resolve.BuiltinTable(), sio.Home(h.Env)
	h.Each(func(top string, hb sio.Hub) func() {
		p, err := hb.Port(pages.ModuleName)
		if err != nil {
			return func() {}
		}
		// a form comes back into the folder of downloads or of uploads: in the home folder, or in the temp folder
		x := gate.For(pages.ModuleName, sio.IO{Refused: h.Refused, Home: home, Install: home + "/.se", Files: files.Real{Root: top, Clock: clock.Real{}, Memory: h.Memory, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local,
			Temp: sio.Temp(h.Env), Install: home + "/.se", Home: home}}})
		build := builder(frame.Frame{Programs: func(env []string) frame.Runner {
			return gate.For(pages.ModuleName, sio.IO{Refused: h.Refused, Programs: programs.Real{Dir: top, Works: h.Memory.AtWork().Program, Env: append(environ(h.Env), env...)}}).Programs
		},
			Files: x.Files, Clock: clock.Real{}, Style: sio.ObsStyle(h.Env), Temp: sio.Temp(h.Env)},
			func(program string) bool { return programs.Real{}.OnPath(program, h.Env) })
		stop, err := (&Workspace{Port: p, Files: x.Files, Clock: clock.Real{}, Build: build, Away: away(h.Env), Owners: files.Owners(owned.Items)}).Serve()
		if err != nil {
			return func() {}
		}
		return stop
	})
	return func() {}, nil
}

// environ gives the environment env as a program takes it.
func environ(env map[string]string) []string {
	out := make([]string, 0, len(env))
	for k, v := range env {
		out = append(out, k+"="+v)
	}
	return out
}

// Workspace is what the pages of one workspace need.
type Workspace struct {
	Port   sio.HubPort
	Files  sio.Files
	Clock  sio.Clock
	Build  func(frame.Page) ([]byte, error) // makes the file of a page of notes
	Owners files.Owners                     // who owns the files of the items; nil: nobody asks
	Away   string                           // why the browser of the person does not reach this computer; "" when it does

	mu    sync.Mutex       // one form at a time: a template of CUE is not for several goroutines at once
	in    form.Input       // the templates of documents
	items *sedoc.Service   // the templates of items
	live  map[string]*live // the forms that a person has open, by the key of the address
}

// Serve answers pages/snapshot, pages/form and the requests of an open form until stop. The templates load at the first of them, so a workspace that
// uses no form pays nothing.
func (w *Workspace) Serve() (stop func(), err error) {
	var stops []func()
	stopAll := func() {
		for _, s := range stops {
			s()
		}
	}
	gone := make(chan struct{}) // ends each wait for a person
	stops = append(stops, sync.OnceFunc(func() { close(gone) }))
	for name, answer := range map[string]func(r *msg.Request) ([]msg.Message, error){Name: w.take, data.SnapshotName: w.snapshot, ServedName: w.served,
		FilledName: func(r *msg.Request) ([]msg.Message, error) { return w.filled(r, gone) }} {
		s, err := w.Port.Answer(name, func(ask msg.Message) ([]msg.Message, error) {
			r, ok := ask.(*msg.Request)
			if !ok {
				return nil, msg.Refuse(errid.MsgType, name+" got a "+msg.NameOf(ask), "a request", "send a request on "+name)
			}
			if name == FilledName { // it waits for a person, and locks for itself
				return answer(r)
			}
			w.mu.Lock()
			defer w.mu.Unlock()
			if err := w.load(); err != nil {
				return nil, err
			}
			return answer(r)
		})
		if err != nil {
			stopAll()
			return nil, err
		}
		stops = append(stops, s)
	}
	return stopAll, nil
}

// load reads the templates: those of SE at the first call, and those of the project as they are now.
func (w *Workspace) load() error {
	if w.items == nil {
		in, err := Shipped()
		if err != nil {
			return err
		}
		w.in, w.items = in, &sedoc.Service{Std: std.FS, Files: w.Files}
	}
	w.in.Items = w.items.ItemTemplates()
	return nil
}

// Shipped gives the templates that SE ships: each folder of se-std with a content.cue, and the ones of items.
func Shipped() (form.Input, error) {
	in := form.Input{Items: (&sedoc.Service{Std: std.FS}).ItemTemplates()}
	err := fs.WalkDir(std.FS, ".", func(p string, _ fs.DirEntry, err error) error {
		if _, item := sedoc.ItemName(sedoc.Module + "/" + path.Dir(p)); err != nil || path.Base(p) != "content.cue" || item {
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
	return &Module{Docs: w.items, Call: func(name string, args map[string]any) (msg.Message, error) {
		ms, err := w.call(by, name, args)
		if err != nil {
			return nil, err
		}
		if len(ms) != 1 {
			return nil, msg.Refuse(errid.MsgType, name+" gave no answer", "one answer", "try again")
		}
		return ms[0], nil
	}}
}

func (w *Workspace) call(by *msg.Request, name string, args map[string]any) ([]msg.Message, error) {
	return w.Port.Call(name, &msg.Request{Kind: name, Args: args, Actor: by.Actor, Proof: by.Proof, Session: by.Session})
}

var idForm = regexp.MustCompile(`^[\w.-]+$`)

// fileOf gives the file of the document or item with the ID id. What is no ID is a file already.
func (w *Workspace) fileOf(by *msg.Request, id string) (string, error) {
	if !idForm.MatchString(id) || strings.HasSuffix(id, ".md") {
		return id, nil
	}
	ms, err := w.call(by, "items/query", map[string]any{"filter": "id: " + id})
	if err != nil {
		return "", err
	}
	var at []string
	for _, m := range ms {
		if it, ok := m.(*msg.Item); ok && it.Fields["id"] == id {
			at = append(at, it.Path)
		}
	}
	switch len(at) {
	case 0:
		return "", errors.New("nothing in the project has this ID")
	case 1:
		return at[0], nil
	}
	return "", errors.New("more than one file has this ID: " + strings.Join(at, ", "))
}

// find gives the document or the item with the ID, or the file, id.
func (w *Workspace) find(by *msg.Request, id string) (form.Existing, error) {
	home, err := w.fileOf(by, id)
	if err != nil {
		return form.Existing{}, err
	}
	m := w.reader(by)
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
	name, _ := it.Fields["id"].(string)
	if name == "" {
		name = strings.TrimSuffix(path.Base(home), ".md")
	}
	return form.Existing{Home: home, Template: it.Template, ID: name, State: sedoc.Draft, Instance: Answers(it)}, nil
}

// snapshot answers pages/snapshot: it makes the file of a page.
func (w *Workspace) snapshot(r *msg.Request) ([]msg.Message, error) {
	in := w.in
	in.Find = func(id string) (form.Existing, error) { return w.find(r, id) }
	ps, err := form.Pages(in)
	if err != nil {
		return nil, err
	}
	ps = append(ps, w.views()...)
	if name, _ := r.Args["page"].(string); strings.HasSuffix(name, ".md") {
		p, err := w.document(name)
		if err != nil {
			return nil, err
		}
		ps = append(ps, p)
	}
	list := &data.List{}
	for _, p := range ps {
		if err := list.Register(p); err != nil {
			return nil, err
		}
	}
	return (&data.Module{List: list, Snap: data.Doors{Build: w.Build, VCS: ignored{w.Files}, Clock: w.Clock,
		Write: func(p string, b []byte) error { return w.Files.Write(p, b, pages.ModuleName) }}}).Snapshot(r)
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

// take answers pages/form: it reads the returned file, in the project or outside it, or gives the form of what file names.
func (w *Workspace) take(r *msg.Request) ([]msg.Message, error) {
	file, _ := r.Args["file"].(string)
	to, _ := r.Args["to"].(string)
	b, err := w.Files.Read(file)
	if page, item := w.asked(file, err == nil); page != "" || item != "" {
		return w.show(r, page, item, to)
	}
	if err != nil {
		return nil, msg.Refuse(errid.PagesFormNone, "the form cannot be read: "+err.Error(), "the file that came back", "check the path; it lies in the project, or in a folder of the person")
	}
	if p := review.CopyPage(b); strings.HasSuffix(p, ".md") {
		return w.returned(r, p)
	}
	res, err := w.reader(r).Read(b, to)
	if err != nil {
		return nil, err
	}
	return []msg.Message{res.Answer()}, nil
}

// Answer gives the result as the answer of pages/form: a line for each problem, with its error and its place. A bad
// answer never gets into the project, so it is no open finding.
func (r Result) Answer() *msg.Answer {
	a := &msg.Answer{Text: r.Text(), Link: r.Item}
	for _, p := range r.Problems[:min(maxShown, len(r.Problems))] {
		a.Lines = append(a.Lines, errid.PagesFormAnswer.String()+" "+shown(strings.TrimPrefix(p.Pointer, "/"))+": "+p.Text)
	}
	if more := len(r.Problems) - maxShown; more > 0 {
		a.Lines = append(a.Lines, strconv.Itoa(more)+" more")
	}
	return a
}
