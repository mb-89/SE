package forms

import (
	"slices"
	"strings"

	"se/internal/help"
	sio "se/internal/io"
	"se/internal/pages/data"
	"se/internal/pages/docs"
	"se/internal/pages/process"
)

// views gives the pages of the workspace that only show. Each page package states its own page.
func (w *Workspace) views() []data.Page {
	return []data.Page{docs.Page(func(data.Ask) (docs.Input, error) { return w.docs() }), process.Page(w.Port)}
}

// docs gives what the documentation shows: each entry of se help of this SE, and the learning path where the project has one.
func (w *Workspace) docs() (docs.Input, error) {
	es, err := help.EntriesOf(sio.Value{})
	if err != nil {
		return docs.Input{}, err
	}
	ts := w.in.Items
	in := docs.Input{Entries: slices.Concat(es, help.DocumentEntries(), help.TemplateEntries(ts), help.FieldEntries(ts))}
	if b, err := w.Files.Read(docs.PathFile); err == nil && strings.Contains(string(b), "\n"+docs.PathKind+"\n") {
		in.Path = b
	}
	return in, nil
}
