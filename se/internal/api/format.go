package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"se/internal/errid"
)

// Newer is a stored file in a newer major format than this SE reads (C41).
type Newer struct{ Format string }

func (e Newer) Error() string { _, c, r := e.Refusal(); return c + "; " + r }

// Refusal gives the ID, the cause and the remedy of the refusal (C43).
func (e Newer) Refusal() (id errid.ID, cause, remedy string) {
	return errid.StateNewer, e.Format + " is newer than this SE reads", "run RUNME --upgrade"
}

// CheckFormat checks the format a reader met (got, "findings/2") against the one it reads (want, "findings/1")
// (C41): a newer major is refused with Newer; an older major is read as it is; another name is an error.
func CheckFormat(got, want string) error {
	gn, gv, _ := strings.Cut(got, "/")
	wn, wv, _ := strings.Cut(want, "/")
	g, err := strconv.Atoi(gv)
	w, _ := strconv.Atoi(wv)
	switch {
	case gn != wn || err != nil:
		return fmt.Errorf("format %q is not %s", got, want)
	case g > w:
		return Newer{got}
	}
	return nil
}

// Unreadable is a stored file whose content SE cannot read: no format line, another format, a line it cannot
// parse (C41). The file is the cause, not SE: the command refuses (C43 use 2) and changes nothing.
type Unreadable struct{ Path, Format, Cause string }

func (e Unreadable) Error() string { return e.Path + ": " + e.Cause }

// Refusal gives the ID, the cause and the remedy of the refusal (C43).
func (e Unreadable) Refusal() (id errid.ID, cause, remedy string) {
	return errid.StateFormat, e.Path + " cannot be read (" + e.Cause + ")",
		"make it " + e.Format + " (its format line, then its content), or move it away; then run the command again"
}

// Format checks the format line of the stored file path (CheckFormat): a newer major is Newer; no format line, or
// another format, is Unreadable.
func Format(path, got, want string) error {
	err := CheckFormat(got, want)
	var nw Newer
	switch {
	case err == nil || errors.As(err, &nw):
		return err
	case got == "":
		return Unreadable{path, want, "no format line"}
	}
	return Unreadable{path, want, err.Error()}
}

// AsRefusal gives the ID, the cause and the remedy of an error that is a refusal (C43 use 2): a stored file that is newer
// than this SE reads (Newer) or that it cannot read (Unreadable).
func AsRefusal(err error) (id errid.ID, cause, remedy string, ok bool) {
	var r interface {
		Refusal() (errid.ID, string, string)
	}
	if errors.As(err, &r) {
		id, cause, remedy = r.Refusal()
		return id, cause, remedy, true
	}
	return errid.ID{}, "", "", false
}
