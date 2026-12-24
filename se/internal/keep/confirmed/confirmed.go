// Package confirmed writes the settings files of a project, se.yaml and the file of each chat: every writer of SE goes through it. It records
// each write before the file changes. The record says which changes the person confirmed while a call of an agent ran, so that SE never
// undoes one of them (settings, putback.go).
package confirmed

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	sio "se/internal/io"
	"se/internal/keep"
)

// Kept is the folder of the records, one for each settings file, and of the texts that SE took out of one.
const Kept = ".se/settings/"

// The kinds of a step.
const (
	DoSet   = "set"   // the key gets the value
	DoReset = "reset" // the key goes
	DoRenew = "renew" // each old key gets its name of now
	DoAdd   = "add"   // the text goes to the end, as new top keys
	DoNew   = "new"   // the text is the file, where none is
	DoBack  = "back"  // SE put this text back
	DoGone  = "gone"  // SE took the file away, for it was not there
)

// Step is one change of a settings file. The same step on the same text gives the same text.
type Step struct {
	Do     string   `json:"do"`
	Module string   `json:"module,omitempty"`
	Key    string   `json:"key,omitempty"`
	Old    []string `json:"old,omitempty"`  // the older names of the key, which go
	Text   []byte   `json:"text,omitempty"` // the value in YAML, or the text; as bytes, for a file can hold any
}

// Edit makes a step of the owner of the settings, DoSet, DoReset or DoRenew, on the text b of the file p.
type Edit func(p string, b []byte, s Step) ([]byte, error)

// Apply gives the text b of the file p after the step; nil: no file. A nil edit: it is a step of another part of SE.
func (s Step) Apply(p string, b []byte, edit Edit) ([]byte, error) {
	switch s.Do {
	case DoAdd:
		return sio.AddKeys(b, string(s.Text))
	case DoNew:
		if b != nil {
			return nil, keep.ErrChanged
		}
		return append([]byte{}, s.Text...), nil
	case DoBack:
		return append([]byte{}, s.Text...), nil
	case DoGone:
		return nil, nil
	}
	if edit == nil {
		return nil, errors.New("only the owner of the settings makes the step " + s.Do)
	}
	return edit(p, b, s)
}

// Write is one recorded write: its number, the sums of the text before and after it, and its steps.
type Write struct {
	N     int    `json:"n"`
	Was   string `json:"was"`
	Now   string `json:"now"`
	Steps []Step `json:"steps"`
}

// Record holds the last writes of one settings file. A record that was lost comes back with another ID.
type Record struct {
	ID     string  `json:"id"`
	N      int     `json:"n"`
	Writes []Write `json:"writes"`
}

// Most is how many writes a record keeps. A call that ran through more of them gets nothing put back.
const Most = 32

// PathOf gives the path of the record of the settings file p.
func PathOf(p string) string { return Kept + Flat(p) + ".json" }

// Flat gives the path p as the name of one file.
func Flat(p string) string {
	return strings.ReplaceAll(strings.TrimPrefix(p, ".se/"), "/", "-")
}

// Sum names the text b of a settings file, whatever its line ends; "" for no file.
func Sum(b []byte) string {
	if b == nil {
		return ""
	}
	h := sha256.Sum256(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
	return hex.EncodeToString(h[:16])
}

// New gives an empty record with an ID of its own.
func New() *Record {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return &Record{ID: hex.EncodeToString(b[:])}
}

// ErrNone says that a settings file has no record that reads.
var ErrNone = errors.New("SE has no record of the confirmed changes")

// Read gives the record of the settings file p; ErrNone where none is there, or what is there is none.
func Read(f sio.Files, p string) (*Record, error) {
	b, err := f.Read(PathOf(p))
	if errors.Is(err, sio.ErrNotFound) {
		return nil, ErrNone
	}
	if err != nil {
		return nil, err
	}
	r := &Record{}
	if json.Unmarshal(b, r) != nil || r.ID == "" {
		return nil, ErrNone
	}
	return r, nil
}

// Add puts a write at the end of the record.
func (r *Record) Add(was, now []byte, steps []Step) {
	r.N++
	r.Writes = append(r.Writes, Write{r.N, Sum(was), Sum(now), steps})
	r.Writes = r.Writes[max(0, len(r.Writes)-Most):]
}

// Save writes the record of the settings file p.
func (r *Record) Save(f sio.Files, p string) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return f.Write(PathOf(p), append(b, '\n'), f.Owner(PathOf(p)))
}

// Unrecorded says that a change was not made, for it could not be recorded.
type Unrecorded struct{ err error }

func (u Unrecorded) Error() string {
	return "SE cannot record the change of the settings, so it did not make it: " + u.err.Error()
}
func (u Unrecorded) Unwrap() error { return u.err }

// Change makes the steps, which are the person's or SE's own, in the settings file p, as one write of the module by; edit makes those of the
// owner of the settings. The record has them first: when SE ends between the two, the record says at most too much.
func Change(f sio.Files, p, by string, edit Edit, steps ...Step) error {
	n := 0
	err := f.Update(p, by, func(was []byte) ([]byte, error) {
		now, err := Made(p, was, edit, steps)
		if err != nil || now == nil || was == nil && p == sio.ProjectFile { // no project yet: no call of an agent holds its text
			return now, err
		}
		r, err := Read(f, p)
		if errors.Is(err, ErrNone) {
			r, err = New(), nil
		}
		if err == nil {
			r.Add(was, now, steps)
			err = r.Save(f, p)
		}
		if err != nil {
			return nil, Unrecorded{err}
		}
		n = r.N
		return now, nil
	})
	if err != nil && n > 0 {
		TakeBack(f, p, by, n)
	}
	return err
}

// Made gives the text b of the file p after the steps.
func Made(p string, b []byte, edit Edit, steps []Step) (_ []byte, err error) {
	for _, s := range steps {
		if b, err = s.Apply(p, b, edit); err != nil {
			return nil, err
		}
	}
	return b, nil
}

// TakeBack makes the write n of the record of p one that changed nothing, for the file did not change: the person heard that it failed.
func TakeBack(f sio.Files, p, by string, n int) {
	_ = f.Update(p, by, func([]byte) ([]byte, error) {
		if r, err := Read(f, p); err == nil {
			for i := range r.Writes {
				if w := &r.Writes[i]; w.N == n {
					w.Now, w.Steps = w.Was, nil
				}
			}
			_ = r.Save(f, p)
		}
		return nil, nil
	})
}
