// Package statusbar is SE's status band (AB5, DEC-U61). Its Go part renders the values work/state and
// install/record into the feed .se/status.json. The band's mod draws the feed above the prompt; it ships as data in
// SE's generated plugin (AB1.1), so it costs no model tokens and no process.
package statusbar

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"strings"
	"time"

	"se/internal/agent/agentname"
	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/io/releases"
	"se/internal/msg"
	"se/internal/tally"
)

// Instance is the element instance of the band in the wiring.
const Instance = agentname.ModuleName

// Owner is the element that writes the feed (files.Default).
const Owner = agentname.ModuleName

// File is the feed: the band's input, in the project. The mod reads it; only Refresh writes it.
const File = ".se/status.json"

// The values the band reads.
const (
	StateName  = "work/state"
	RecordName = "install/record"
)

// Names gives the values whose writes can change the feed. The findings are there for the count C, which the band reads
// itself (tally.Critical).
func Names() []string { return []string{StateName, RecordName, tally.Findings} }

// Letters gives the seven counts of the band, in their order (DEC-U17).
func Letters() []string { return []string{"Q", "N", "S", "I", "W", "E", "C"} }

// Feed is the content of File. A value that is not known is absent: the band shows ?? for it.
type Feed struct {
	V       int            `json:"v"`
	Version string         `json:"version,omitempty"` // the full SE version
	Date    string         `json:"date,omitempty"`    // the day of the commit that SE was installed from
	Counts  map[string]int `json:"counts"`            // the known counts, by letter
	Part    bool           `json:"part,omitempty"`    // the findings are not of the whole tree with every rule: the band shows + after them
	Step    string         `json:"step,omitempty"`    // the state text of line 2
	Door    int            `json:"door,omitempty"`    // the port of SE's local door: localdoor.Alive there says whether the daemon runs (AB5.4)
	// Projects are, in the feed of a folder above projects (Above), those projects: Counts is their sum.
	Projects []Project `json:"projects,omitempty"`
}

// Flow is the state text of a project that se-flow manages.
const Flow = "the flow has the next step"

// oldQueue is the age from which the band says how old Q is. se status says it always.
const oldQueue = time.Hour

// Files is what the band needs of the files port.
type Files interface {
	Read(p string) ([]byte, error)
	Write(p string, data []byte, by string) error
}

// Render gives the feed of the values work/state and install/record. A work/state of a newer major version is
// refused (Q5); the feed then says so and shows no count.
func Render(state, record sio.Value) (Feed, error) {
	f := Feed{V: 1, Version: releases.This(), Counts: map[string]int{}}
	if record.Provided {
		for _, m := range record.Messages {
			if it, ok := m.(*msg.Item); ok {
				if v, ok := it.Fields["version"].(string); ok && v != "" {
					f.Version = v
				}
			}
		}
	}
	var s *msg.State
	for _, m := range state.Messages {
		if st, ok := m.(*msg.State); ok {
			s = st
		}
	}
	if s == nil || !state.Provided {
		return f, nil
	}
	if s.V > msg.Version("state") {
		f.Step = "SE is older than the status: update se"
		return f, msg.Refuse(errid.AgentStatusNewer,
			fmt.Sprintf("%s holds a state message of version %d; this SE reads version %d", StateName, s.V, msg.Version("state")),
			fmt.Sprintf("a state message of version %d", msg.Version("state")),
			"update se, so that the status band reads the newer status")
	}
	if name, ok := s.Values["foreign"].(string); ok && name != "" {
		f.Step = msg.NoMarker
		return f, nil
	}
	for _, k := range Letters() {
		if n, ok := count(s.Values[k]); ok {
			f.Counts[k] = n
		}
	}
	_, f.Part = s.Values["part"]
	if s.Values["flow"] == true {
		f.Step = Flow
	} else if step, ok := s.Values["step"]; ok {
		f.Step = fmt.Sprint(step)
	} else if allGreen(s.Values["steps"]) {
		f.Step = "every step is green"
	}
	if old := texts(s.Values["out_of_date"]); len(old) > 0 {
		f.Step = strings.TrimPrefix(f.Step+"; out of date: "+strings.Join(old, ", "), "; ")
	}
	return f, nil
}

// allGreen says whether v, the state of each step, has steps and each is green. The value is read as JSON gives it, or
// as its writer made it.
func allGreen(v any) bool {
	switch m := v.(type) {
	case map[string]string:
		for _, s := range m {
			if s != "green" {
				return false
			}
		}
		return len(m) > 0
	case map[string]any:
		for _, s := range m {
			if s != "green" {
				return false
			}
		}
		return len(m) > 0
	}
	return false
}

// Notes are what the band shows beside the values (AB5.7): a retro or a release is due. The daemon's part
// reads them from the machine and the project, which the band's writer does not reach.
type Notes struct {
	RetroDue bool // the pushes since the last retro reach learn.retro_every: "; retro due" on line 2
	// ReleaseDue: a major change waits and the last release is a week old: "; release due" on line 2.
	ReleaseDue bool
	Door       int    // Feed.Door; 0: the daemon has no local door
	Date       string // Feed.Date
}

// apply adds the notes to the feed. A foreign project gets neither.
func (n Notes) apply(f *Feed) {
	f.Door, f.Date = n.Door, n.Date
	if f.Step == msg.NoMarker {
		return
	}
	for _, due := range []struct {
		on   bool
		what string
	}{{n.ReleaseDue, "release due"}, {n.RetroDue, "retro due"}} {
		if due.on {
			f.Step = strings.TrimPrefix(f.Step+"; "+due.what, "; ")
		}
	}
}

// Refresh reads work/state and install/record on h, writes the feed to fs and gives it, with the notes n on the band (AB5.7), as
// it is at now. It writes only a feed that is not the one in fs: a write costs more than a read, most of all where a
// virus scanner reads each written file. With no hub, or a value it cannot read, the feed still holds SE's version, so
// the band shows from the session start; the error says what failed.
func Refresh(h sio.Hub, fs Files, now time.Time, n Notes) (Feed, error) {
	var state, record sio.Value
	var errs []error
	if h == nil {
		errs = append(errs, errors.New("no hub"))
	} else if p, err := h.Port(Instance); err != nil {
		errs = append(errs, err)
	} else {
		if state, err = p.Read(StateName); err != nil {
			errs = append(errs, err)
		}
		for _, m := range state.Messages {
			if s, ok := m.(*msg.State); ok {
				errs = append(errs, tally.Critical(p, s))
			}
		}
		if record, err = p.Read(RecordName); err != nil {
			errs = append(errs, err)
		}
	}
	f, err := Render(state, record)
	n.apply(&f)
	for _, m := range state.Messages {
		if s, ok := m.(*msg.State); ok {
			if text, age := tally.QueueAge(s, now); age >= oldQueue {
				f.Step = strings.TrimPrefix(f.Step+"; "+text, "; ")
			}
		}
	}
	errs = append(errs, err)
	b, _ := json.Marshal(f)
	if old, err := fs.Read(File); err == nil && bytes.Equal(old, b) {
		return f, errors.Join(errs...)
	}
	if err := fs.Write(File, b, Owner); err != nil {
		errs = append(errs, err)
	}
	return f, errors.Join(errs...)
}

// Writer writes the feed with the daemon's clock (AB5.4). A nil Writer writes nothing. Notes, when set, gives the
// band's notes (AB5.7). Took, when set, gets each feed.
type Writer struct {
	Files Files
	Clock interface{ Now() time.Time }
	Notes func() Notes
	Took  func(Feed)
}

// Refresh writes the feed from h at the writer's time.
func (w *Writer) Refresh(h sio.Hub) error {
	var n Notes
	if w.Notes != nil {
		n = w.Notes()
	}
	f, err := Refresh(h, w.Files, w.Clock.Now(), n)
	if w.Took != nil {
		w.Took(f)
	}
	return err
}

// count gives a count of work/state as a number; "?" or anything else is not known.
func count(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, n >= 0
	case int64:
		return int(n), n >= 0
	case float64:
		return int(n), n >= 0 && n == math.Trunc(n)
	}
	return 0, false
}

// texts gives a list value as texts.
func texts(v any) []string {
	var out []string
	switch l := v.(type) {
	case []string:
		out = l
	case []any:
		for _, x := range l {
			out = append(out, fmt.Sprint(x))
		}
	}
	return out
}

//go:embed mod/hooks mod/types
var mod embed.FS

// Mod gives the band's mod as it ships in the plugin: the hooks module and its types. The mod's own test
// (mod/band.test.tsx) stays in the source; the door suite runs it.
func Mod() fs.FS {
	sub, _ := fs.Sub(mod, "mod")
	return sub
}
