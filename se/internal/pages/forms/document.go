package forms

import (
	"errors"
	"io/fs"
	"path"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/port"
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
		number, err := w.number()
		if err != nil {
			return page, err
		}
		waits := func(text string) bool { return number == nil || number(text) != "" }
		if page.Files, err = (&review.Intake{Store: w.comments(p)}).Shown(review.Page{Name: p}, waits); err == nil {
			page.Files["cfg.json"] = wholeCells
		}
		return page, err
	}}, nil
}

// wholeCells is the setting of obs-html for a page whose tables show each cell whole: a reader comments on what they see.
const wholeCells = `{"artifact":{"tableRowsOneLine":false}}` + "\n"

// number gives the function that says the number of the open note with a text, "" for none. The value of the open notes has their
// numbers and no text, and a number comes from the text. While nobody knows the open notes the function is nil.
func (w *Workspace) number() (func(text string) string, error) {
	v, err := w.Port.Read("notes/open")
	if err != nil || !v.Provided {
		return nil, err
	}
	return func(text string) string {
		for _, m := range v.Messages {
			if n, ok := m.(*msg.Note); ok && n.ID == api.NoteID(n.Session, text) {
				return n.ID
			}
		}
		return ""
	}, nil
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
	return (&review.Importer{Today: w.today, Read: w.Files.Read, Number: w.number,
		Intake: &review.Intake{Store: w.comments(p), Notes: review.HubNotes{Port: w.Port, Session: r.Session, Path: p}}}).Answer(r)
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
	if errors.Is(err, port.ErrNotFound) {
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
	if errors.Is(err, port.ErrNotFound) {
		return nil, nil
	}
	return names, err
}
