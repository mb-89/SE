package forms

import (
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/templates"
	"se/std"
)

// Name is the request that takes a returned form.
const Name = "pages/form"

// Run is the part of the module pages (PG2.2): in each workspace that the hub opens, it answers pages/form.
func Run(h module.Host) (func(), error) {
	set, _ := templates.Load(templates.Default()) // its own test reports a finding; what loads is there
	h.Each(func(top string, hb sio.Hub) func() {
		p, err := hb.Port(pages.ModuleName)
		if err != nil {
			return func() {}
		}
		stop, err := Serve(p, files.Real{Root: top, Memory: h.Memory}.Read, set)
		if err != nil {
			return func() {}
		}
		return stop
	})
	return func() {}, nil
}

// Serve answers pages/form on the port p until stop. read reads the returned file, in the project or outside it.
func Serve(p sio.HubPort, read func(path string) ([]byte, error), set *templates.Set) (stop func(), err error) {
	return p.Answer(Name, func(ask msg.Message) ([]msg.Message, error) {
		r, ok := ask.(*msg.Request)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, Name+" got a "+msg.NameOf(ask), "a request", "send a request on "+Name)
		}
		file, _ := r.Args["file"].(string)
		to, _ := r.Args["to"].(string)
		b, err := read(file)
		if err != nil {
			return nil, msg.Refuse(errid.PagesFormNone, "no file "+file+": "+err.Error(), "the file that came back", "check the path of the file")
		}
		m := For(p, r, set)
		res, err := m.Read(b, to)
		if err != nil {
			return nil, err
		}
		return []msg.Message{res.Answer()}, nil
	})
}

// For gives the reader of forms that asks the hub on the port p for whoever sent by.
func For(p sio.HubPort, by *msg.Request, set *templates.Set) *Module {
	return &Module{Std: std.FS, Items: set, Call: func(name string, args map[string]any) (msg.Message, error) {
		ms, err := p.Call(name, &msg.Request{Kind: name, Args: args, Actor: by.Actor, Proof: by.Proof, Session: by.Session})
		if err != nil {
			return nil, err
		}
		if len(ms) != 1 {
			return nil, msg.Refuse(errid.MsgType, name+" gave no answer", "one answer", "try again")
		}
		return ms[0], nil
	}}
}

// Answer gives the result as the answer of pages/form: a line for each problem, with its error and its place. A bad
// answer never gets into the project, so it is no open finding.
func (r Result) Answer() *msg.Answer {
	a := &msg.Answer{Text: r.Text(), Link: r.Item}
	for _, p := range r.Problems {
		a.Lines = append(a.Lines, errid.PagesFormAnswer.String()+" "+strings.TrimPrefix(p.Pointer, "/")+": "+p.Text)
	}
	return a
}
