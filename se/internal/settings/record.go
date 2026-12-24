package settings

// This file is the one way in which SE writes a settings file: it records each write before the file changes. The record says which
// changes the person confirmed while a call of an agent ran, so that SE never undoes one of them (putback.go).

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/keep"
)

// Kept is the folder of the records, one for each settings file, and of the texts that SE took out of one.
const Kept = ".se/settings/"

// The kinds of a step.
const (
	DoSet   = "set"   // the key gets the value
	DoReset = "reset" // the key goes
	DoAdd   = "add"   // the text goes to the end, as new top keys
	DoNew   = "new"   // the text is the file, where none is
	doBack  = "back"  // SE put this text back
	doGone  = "gone"  // SE took the file away, for it was not there
)

// Step is one change of a settings file. The same step on the same text gives the same text.
type Step struct {
	Do     string   `json:"do"`
	Module string   `json:"module,omitempty"`
	Key    string   `json:"key,omitempty"`
	Old    []string `json:"old,omitempty"`  // the older names of the key, which go
	Text   []byte   `json:"text,omitempty"` // the value in YAML, or the text; as bytes, for a file can hold any
}

// apply gives the text b of the file p after the step; nil: no file.
func (s Step) apply(p string, b []byte) ([]byte, error) {
	switch s.Do {
	case DoAdd:
		return sio.AddKeys(b, string(s.Text))
	case DoNew:
		if b != nil {
			return nil, keep.ErrChanged
		}
		return append([]byte{}, s.Text...), nil
	case doBack:
		return append([]byte{}, s.Text...), nil
	case doGone:
		return nil, nil
	}
	now, err := without(b, s.Old)
	if err == nil && s.Do == DoReset {
		now, err = Unset(now, s.Module, s.Key)
	} else if err == nil {
		var doc yaml.Node
		switch err = yaml.Unmarshal(s.Text, &doc); {
		case err == nil && len(doc.Content) == 1:
			now, err = SetKey(now, s.Module, s.Key, doc.Content[0])
		case err == nil:
			err = errors.New("the value of " + s.Key + " is empty")
		}
	}
	if err != nil {
		return nil, unkept(p, err)
	}
	return now, nil
}

// write is one recorded write: its number, the sums of the text before and after it, and its steps.
type write struct {
	N     int    `json:"n"`
	Was   string `json:"was"`
	Now   string `json:"now"`
	Steps []Step `json:"steps"`
}

// record holds the last writes of one settings file. A record that was lost comes back with another ID.
type record struct {
	ID     string  `json:"id"`
	N      int     `json:"n"`
	Writes []write `json:"writes"`
}

// most is how many writes a record keeps. A call that ran through more of them gets nothing put back.
const most = 32

// recordOf gives the path of the record of the settings file p.
func recordOf(p string) string { return Kept + flat(p) + ".json" }

// flat gives the path p as the name of one file.
func flat(p string) string {
	return strings.ReplaceAll(p, Chats, "chat-")
}

// Sum names the text b of a settings file, whatever its line ends; "" for no file.
func Sum(b []byte) string {
	if b == nil {
		return ""
	}
	h := sha256.Sum256(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
	return hex.EncodeToString(h[:16])
}

// newRecord gives an empty record with an ID of its own.
func newRecord() *record {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return &record{ID: hex.EncodeToString(b[:])}
}

// errNoRecord says that a settings file has no record that reads.
var errNoRecord = errors.New("SE has no record of the confirmed changes")

// readRecord gives the record of the settings file p; errNoRecord where none is there, or what is there is none.
func readRecord(f sio.Files, p string) (*record, error) {
	b, err := f.Read(recordOf(p))
	if errors.Is(err, sio.ErrNotFound) {
		return nil, errNoRecord
	}
	if err != nil {
		return nil, err
	}
	r := &record{}
	if json.Unmarshal(b, r) != nil || r.ID == "" {
		return nil, errNoRecord
	}
	return r, nil
}

// add puts a write at the end of the record.
func (r *record) add(was, now []byte, steps []Step) {
	r.N++
	r.Writes = append(r.Writes, write{r.N, Sum(was), Sum(now), steps})
	r.Writes = r.Writes[max(0, len(r.Writes)-most):]
}

// save writes the record of the settings file p.
func (r *record) save(f sio.Files, p string) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return f.Write(recordOf(p), append(b, '\n'), ModuleName)
}

// unrecorded says that a change was not made, for it could not be recorded.
type unrecorded struct{ err error }

func (u unrecorded) Error() string {
	return "SE cannot record the change of the settings, so it did not make it: " + u.err.Error()
}
func (u unrecorded) Unwrap() error { return u.err }

// Change makes the steps, which are the person's or SE's own, in the settings file p, as one write of the module by. The record has them
// first: when SE ends between the two, the record says at most too much.
func Change(f sio.Files, p, by string, steps ...Step) error {
	n := 0
	err := f.Update(p, by, func(was []byte) ([]byte, error) {
		now, err := made(p, was, steps)
		if err != nil || now == nil || was == nil && p == ProjectFile { // no project yet: no call of an agent holds its text
			return now, err
		}
		r, err := readRecord(f, p)
		if errors.Is(err, errNoRecord) {
			r, err = newRecord(), nil
		}
		if err == nil {
			r.add(was, now, steps)
			err = r.save(f, p)
		}
		if err != nil {
			return nil, unrecorded{err}
		}
		n = r.N
		return now, nil
	})
	if err != nil && n > 0 {
		takeBack(f, p, by, n)
	}
	return err
}

// made gives the text b of the file p after the steps.
func made(p string, b []byte, steps []Step) (_ []byte, err error) {
	for _, s := range steps {
		if b, err = s.apply(p, b); err != nil {
			return nil, err
		}
	}
	return b, nil
}

// takeBack makes the write n of the record of p one that changed nothing, for the file did not change: the person heard that it failed.
func takeBack(f sio.Files, p, by string, n int) {
	_ = f.Update(p, by, func([]byte) ([]byte, error) {
		if r, err := readRecord(f, p); err == nil {
			for i := range r.Writes {
				if w := &r.Writes[i]; w.N == n {
					w.Now, w.Steps = w.Was, nil
				}
			}
			_ = r.save(f, p)
		}
		return nil, nil
	})
}
