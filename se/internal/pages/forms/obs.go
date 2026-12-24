package forms

import (
	"se/internal/errid"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/pages/frame"
)

// builder gives the door that makes one HTML file of a page of notes with obs and obs-html.
func builder(f frame.Frame, onPath func(program string) bool) func(frame.Page) ([]byte, error) {
	return func(p frame.Page) ([]byte, error) {
		missing := ""
		for _, program := range []string{"obs-document", "obs-html"} {
			if missing == "" && !onPath(program) {
				missing = program + " is not on the PATH"
			}
		}
		if missing == "" {
			switch err := frame.CheckStyle(f.Files, f.Style); {
			case gate.Refused(err):
				return nil, err
			case err != nil:
				missing = "the folder " + f.Style + " holds no style"
			}
		}
		if missing != "" {
			return nil, msg.Refuse(errid.PagesObs, missing, "obs-html and its style make this page", sio.GetObs)
		}
		out := f.Own() + ".html"
		defer func() { _ = f.Files.Remove(out, "") }()
		if err := f.Build(p, out); err != nil {
			return nil, err
		}
		return f.Files.Read(out)
	}
}
