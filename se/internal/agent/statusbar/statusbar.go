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
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"se/internal/agent/agentname"
	"se/internal/errid"
	sio "se/internal/io"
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

// add puts text behind the state text.
func (f *Feed) add(text string) { f.Step = strings.TrimPrefix(f.Step+"; "+text, "; ") }

// stateOf gives the last state message of work/state; nil for none.
func stateOf(v sio.Value) (s *msg.State) {
	for _, m := range v.Messages {
		if st, ok := m.(*msg.State); ok {
			s = st
		}
	}
	return s
}

// Render gives the feed of the values work/state and install/record. A work/state of a newer major version is
// refused (Q5); the feed then says so and shows no count.
func Render(state, record sio.Value) (Feed, error) {
	f := Feed{V: 1, Version: releases.This(), Counts: map[string]int{}}
	for _, m := range record.Messages {
		if it, ok := m.(*msg.Item); ok && record.Provided {
			if v, ok := it.Fields["version"].(string); ok && v != "" {
				f.Version = v
			}
		}
	}
	s := stateOf(state)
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
	b, err := json.Marshal(s.Values) // as its writer made them, or as JSON gives them: one form for both
	if err != nil {
		return f, err
	}
	values := map[string]any{}
	_ = json.Unmarshal(b, &values)
	for _, k := range Letters() {
		if n, ok := values[k].(float64); ok && n >= 0 && n == math.Trunc(n) { // "?" is not known
			f.Counts[k] = int(n)
		}
	}
	_, f.Part = values["part"]
	steps, _ := values["steps"].(map[string]any)
	if step, ok := values["step"]; values["flow"] == true {
		f.Step = Flow
	} else if ok {
		f.Step = fmt.Sprint(step)
	} else if len(steps) > 0 && !slices.ContainsFunc(slices.Collect(maps.Values(steps)), func(s any) bool { return s != "green" }) {
		f.Step = "every step is green"
	}
	if old, _ := values["out_of_date"].([]any); len(old) > 0 {
		texts := make([]string, len(old))
		for i, x := range old {
			texts[i] = fmt.Sprint(x)
		}
		f.add("out of date: " + strings.Join(texts, ", "))
	}
	return f, nil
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
	if n.ReleaseDue {
		f.add("release due")
	}
	if n.RetroDue {
		f.add("retro due")
	}
}

// Refresh reads work/state and install/record on h, writes the feed to fs and gives it, with the notes n on the band (AB5.7), as
// it is at now. It writes only a feed that is not the one in fs: a write costs more than a read, most of all where a
// virus scanner reads each written file. With no hub, or a value it cannot read, the feed still holds SE's version, so
// the band shows from the session start; the error says what failed.
func Refresh(h sio.Hub, fs Files, now time.Time, n Notes) (Feed, error) {
	var state, record sio.Value
	var errs []error
	failed := func(err error) { errs = append(errs, err) }
	if h == nil {
		failed(errors.New("no hub"))
	} else if p, err := h.Port(Instance); err != nil {
		failed(err)
	} else {
		state, err = p.Read(StateName)
		failed(err)
		if s := stateOf(state); s != nil {
			failed(tally.Critical(p, s))
		}
		record, err = p.Read(RecordName)
		failed(err)
	}
	f, err := Render(state, record)
	failed(err)
	n.apply(&f)
	if s := stateOf(state); s != nil {
		if text, age := tally.QueueAge(s, now); age >= oldQueue {
			f.add(text)
		}
	}
	b, _ := json.Marshal(f)
	if old, err := fs.Read(File); err != nil || !bytes.Equal(old, b) {
		failed(fs.Write(File, b, Owner))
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

//go:embed mod/hooks mod/types
var mod embed.FS

// Mod gives the band's mod as it ships in the plugin: the hooks module and its types. The mod's own test
// (mod/band.test.tsx) stays in the source; the door suite runs it.
func Mod() fs.FS {
	sub, _ := fs.Sub(mod, "mod")
	return sub
}
