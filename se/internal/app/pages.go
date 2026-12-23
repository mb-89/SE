package app

import (
	"strings"
	"sync"

	"se/internal/help"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/pages/data"
	"se/process/pages/docs"
	"se/process/pages/process"
)

// servePages answers pages/open with the cockpit's link and pages/snapshot with a page as a file, on the port p of the
// module pages, until stop.
func servePages(p sio.HubPort, x sio.IO) (stop func(), err error) {
	stopOpen, err := ServeCockpit(p, x.VCS)
	if err != nil {
		return nil, err
	}
	list := sync.OnceValues(func() (*data.List, error) { return pageList(p, x) }) // a workspace that asks for no page pays nothing
	stopSnap, err := p.Answer(data.SnapshotName, func(ask msg.Message) ([]msg.Message, error) {
		l, err := list()
		if err != nil {
			return nil, err
		}
		m := &data.Module{List: l, Snap: data.Doors{VCS: ignored{x.Files}, Clock: x.Clock,
			Write: func(p string, b []byte) error { return x.Files.Write(p, b, pages.ModuleName) }}}
		return m.Snapshot(ask)
	})
	if err != nil {
		stopOpen()
		return nil, err
	}
	return func() { stopSnap(); stopOpen() }, nil
}

// pageList gives the pages that SE makes. Each page package states its own page.
func pageList(p sio.HubPort, x sio.IO) (*data.List, error) {
	l := &data.List{}
	for _, page := range []data.Page{docs.Page(func(data.Ask) (docs.Input, error) { return docsInput(x.Files) }), process.Page(p)} {
		if err := l.Register(page); err != nil {
			return nil, err
		}
	}
	return l, nil
}

// docsInput gives what the documentation shows: each entry of se help, and the learning path where the project has one.
func docsInput(files sio.Files) (docs.Input, error) {
	es, err := help.EntriesOf(sio.Value{}) // the entries of the manifests built into SE: this SE's own documentation
	if err != nil {
		return docs.Input{}, err
	}
	ts, err := help.Templates()
	if err != nil {
		return docs.Input{}, err
	}
	in := docs.Input{Entries: append(append(es, help.TemplateEntries(ts)...), help.FieldEntries(ts)...)}
	if b, err := files.Read(docs.PathFile); err == nil && strings.Contains(string(b), "\n"+docs.PathKind+"\n") {
		in.Path = b
	}
	return in, nil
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
