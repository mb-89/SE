package forms

import (
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/pages/data"
	"se/internal/pages/frame"
	"se/internal/pages/review"
)

// This file sends a document of the project to readers without SE, and puts their comments back at their places (Story 15).

// document gives the page of the Markdown document p. The comments that came back before stand in it.
func (w *Workspace) document(p string) (data.Page, error) {
	b, err := w.Files.Read(p)
	if err != nil || path.IsAbs(p) || strings.HasPrefix(path.Clean(p), "..") {
		cause := "it is outside the project"
		if err != nil {
			cause = err.Error()
		}
		return data.Page{}, msg.Refuse(errid.PagesUnknown, "the document "+p+" cannot be read: "+cause, "a Markdown file of this project", "give its path from the top of the project, such as docs/shape.md")
	}
	return data.Page{Name: p, Kind: data.Vault, Document: true, Rule: data.HoldsAll{}, Content: func(data.Ask) (frame.Page, error) {
		page := review.Document(p, string(b))
		waits, err := w.waits()
		if err != nil {
			return page, err
		}
		page.Files, err = (&review.Intake{Store: w.comments(p)}).Shown(review.Page{Name: p}, waits)
		return page, err
	}}, nil
}

// waits says whether the note with the text is still open. The value of the open notes has their numbers and no text, and a number
// comes from the text. While nobody knows the open notes, each one waits.
func (w *Workspace) waits() (func(text string) bool, error) {
	v, err := w.Port.Read("notes/open")
	return func(text string) bool {
		return !v.Provided || slices.ContainsFunc(v.Messages, func(m msg.Message) bool {
			n, ok := m.(*msg.Note)
			return ok && n.ID == api.NoteID(n.Session, text)
		})
	}, err
}

// today gives the document p as it is now, with the places that a comment can have. Without obs the places are not known, and each
// comment stays at the one that it came with.
func (w *Workspace) today(p string) (review.Page, error) {
	out := review.Page{Name: p}
	d, err := w.document(p)
	if err != nil {
		return out, err
	}
	content, err := d.Content(data.Ask{})
	if err != nil {
		return out, err
	}
	b, err := w.Build(data.Place(data.Marker{Page: p, Made: w.Clock.Now()}, content))
	var r *msg.Refusal
	if errors.As(err, &r) && r.ID == errid.PagesObs {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Nodes = review.TodayNodes(b)
	return out, nil
}

// returned takes the comments of a copy of a document that came back, one note for each.
func (w *Workspace) returned(r *msg.Request, p string) ([]msg.Message, error) {
	return (&review.Importer{Today: w.today, Read: w.Files.Read,
		Intake: &review.Intake{Store: w.comments(p), Notes: review.HubNotes{Port: w.Port, Session: r.Session}}}).Answer(r)
}

// comments is the store of the comments on the document p: a folder of its own beside the copies, out of Git.
func (w *Workspace) comments(p string) folder {
	return folder{w.Files, data.ReviewDir + "comments/" + strings.ReplaceAll(p, "/", "-") + "/"}
}

// folder keeps the files of a review.Store.
type folder struct {
	files sio.Files
	dir   string
}

func (f folder) Read(name string) ([]byte, error) {
	b, err := f.files.Read(f.dir + name)
	if errors.Is(err, sio.ErrNotFound) {
		err = fs.ErrNotExist
	}
	return b, err
}

func (f folder) Write(name string, b []byte) error {
	if err := (ignored{f.files}).Exclude(data.ReviewDir); err != nil {
		return err
	}
	return f.files.Write(f.dir+name, b, pages.ModuleName)
}

func (f folder) List() ([]string, error) {
	names, err := f.files.List(f.dir)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	return names, err
}
