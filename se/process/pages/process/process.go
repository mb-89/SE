// Package process is the process view (PG8): where the project stands, by chapter, with the state of each step and each gate.
// It reads the hub and derives no state of its own. The page only shows: a gate is passed where the person blesses it.
package process

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/sheet"
	steps "se/internal/process"
)

// Name is the name of the page, se snapshot process: that of the module whose steps it shows.
const Name = steps.ModuleName

// The values of the hub that the page reads.
const (
	stepsName = "steps/resolved"
	gatesName = "steps/gates"
	stateName = "work/state"
)

// The states on the page. A step whose state nobody gave is unread, never green.
const (
	green     = "green"
	unknown   = "unknown"
	outOfDate = "out of date"
	asNeeded  = "as needed" // a step that repeats and is not green: nothing waits for it
	notReady  = "not ready"
	open      = "open"
	passed    = "passed"
	failed    = "failed"
	unread    = "?"
)

// Model is what the page shows.
type Model struct {
	Foreign string // the folder of a project that is not SE's
	Flow    bool   // the project's issues lead the work (se-flow)
	Known   bool   // somebody gave the states of the steps
	Steps   []Step // in the order of the process
}

// Step is one step or gate.
type Step struct {
	ID, Name, State string
	Gate, Now       bool     // Now: the step in work
	Chapter         string   // "" for a step of no chapter
	Waits           []string // the inputs that hold it up
	Writes          []string // the files that it owns
	Points          int      // the open points of a gate
	Fixes, Changes  []string
}

// Page gives the entry of the page list.
func Page(p sio.HubPort) data.Page {
	return data.Page{Name: Name, Kind: data.Ready, Rule: data.HoldsAll{},
		Bytes: func(data.Ask, map[string]string) ([]byte, error) {
			m, err := Read(p)
			if err != nil {
				return nil, err
			}
			return Content(m).HTML(), nil
		}}
}

// Read joins the definitions of the steps with their states.
func Read(p sio.HubPort) (Model, error) {
	defs, err := read(p, stepsName)
	if err != nil {
		return Model{}, err
	}
	of, err := state(p)
	if err != nil {
		return Model{}, err
	}
	m := Model{Foreign: text(of["foreign"]), Flow: of["flow"] == true}
	states := texts(of["steps"])
	m.Known = len(states) > 0
	gate, err := gates(p, of)
	if err != nil {
		return Model{}, err
	}
	at := map[string]string{} // the state that a reader of the step sees
	for _, d := range defs {
		s := cmp.Or(states[d.ID], unread)
		if s == unread && d.Repeatable && m.Known {
			s = asNeeded
		}
		if d.Kind == "gate" {
			s = cmp.Or(gate[d.ID].State, unread)
		}
		at[d.ID] = s
	}
	for _, d := range defs {
		s := Step{ID: d.ID, Name: d.Name, State: at[d.ID], Gate: d.Kind == "gate", Now: !m.Flow && d.ID == text(of["step"]),
			Chapter: chapter(d), Writes: d.Owns, Changes: d.Changes}
		if s.State == unknown || s.State == notReady {
			for _, in := range d.Inputs {
				if v := at[in]; v != green && v != passed && v != asNeeded {
					s.Waits = append(s.Waits, in)
				}
			}
		}
		if g, ok := gate[d.ID]; ok && s.Gate {
			s.Fixes = g.Fixes
			if g.OpenPoints != nil {
				s.Points = *g.OpenPoints
			}
		}
		m.Steps = append(m.Steps, s)
	}
	return m, nil
}

// gates gives each gate with its state, its open points and its fixes. The state is the one that the Work queue derived; the
// value steps/gates adds what only the gate's own report says. No other code of the page reads a gate.
func gates(p sio.HubPort, of map[string]any) (map[string]msg.Step, error) {
	out := map[string]msg.Step{}
	v, err := p.Read(gatesName)
	if err != nil {
		return nil, err
	}
	if v.Provided {
		ms, err := stepsOf(v, gatesName)
		if err != nil {
			return nil, err
		}
		for _, g := range ms {
			out[g.ID] = *g
		}
	}
	for id, s := range texts(of["gates"]) {
		g := out[id]
		if g.State != failed || s == passed { // a failed gate is open for the one who only knows its steps
			g.State = s
		}
		out[id] = g
	}
	return out, nil
}

func read(p sio.HubPort, name string) ([]*msg.Step, error) {
	v, err := p.Read(name)
	if err != nil {
		return nil, err
	}
	return stepsOf(v, name)
}

func stepsOf(v sio.Value, name string) ([]*msg.Step, error) {
	var out []*msg.Step
	for _, m := range v.Messages {
		s, ok := m.(*msg.Step)
		if !ok {
			return nil, wrong(name, m, "steps")
		}
		out = append(out, s)
	}
	return out, nil
}

// state gives the values of work/state, none while nobody wrote it.
func state(p sio.HubPort) (map[string]any, error) {
	v, err := p.Read(stateName)
	if err != nil || !v.Provided || len(v.Messages) == 0 {
		return nil, err
	}
	s, ok := v.Messages[0].(*msg.State)
	if !ok {
		return nil, wrong(stateName, v.Messages[0], "a state")
	}
	return s.Values, nil
}

func wrong(name string, m msg.Message, want string) error {
	return msg.Refuse(errid.MsgType, name+" holds a "+msg.NameOf(m), name+" holds "+want, "check the writer of "+name)
}

func text(v any) string { s, _ := v.(string); return s }

// texts gives a map of texts, as this process or the wire holds it.
func texts(v any) map[string]string {
	switch m := v.(type) {
	case map[string]string:
		return m
	case map[string]any:
		out := map[string]string{}
		for k, x := range m {
			out[k] = text(x)
		}
		return out
	}
	return nil
}

// chapter gives the chapter of a step: its parameter, else the number before the first dot of its ID.
func chapter(s *msg.Step) string {
	if c, ok := s.Parameters["chapter"]; ok {
		return fmt.Sprint(c)
	}
	n, _, dotted := strings.Cut(s.ID, ".")
	if _, err := strconv.Atoi(n); err == nil && dotted {
		return n
	}
	return ""
}

// label is what a person calls the step: its number and its name. An ID that is a word says no more than the name.
func (s Step) label() string {
	if s.Name == "" || s.ID != "" && s.ID[0] >= '0' && s.ID[0] <= '9' {
		return strings.TrimSpace(s.ID + " " + s.Name)
	}
	return s.Name
}

// held says in one line what holds the step up; "" for nothing.
func (s Step) held() string {
	switch n := len(s.Waits); n {
	case 0:
		return ""
	case 1:
		return "waits for " + s.Waits[0]
	default:
		return fmt.Sprintf("waits for %s and %d more", s.Waits[0], n-1)
	}
}

func (s Step) done() bool { return s.State == green || s.State == passed || s.State == asNeeded }

// first gives the first step that is one.
func (m Model) first(is func(Step) bool) (Step, bool) {
	if i := slices.IndexFunc(m.Steps, is); i >= 0 {
		return m.Steps[i], true
	}
	return Step{}, false
}

// head gives the one thing that matters now, and the step that it is about.
func (m Model) head() (title, id string) {
	is := func(state string) func(Step) bool { return func(s Step) bool { return s.State == state } }
	switch {
	case m.Foreign != "":
		return "SE keeps no step states in " + m.Foreign, ""
	case !m.Known:
		return "SE does not know the step states yet", ""
	}
	if s, ok := m.first(is(open)); ok {
		return s.label() + " waits for your bless", s.ID
	}
	if s, ok := m.first(is(failed)); ok {
		return s.label() + " failed", s.ID
	}
	if m.Flow {
		return "The issues lead this project", ""
	}
	if s, ok := m.first(is(outOfDate)); ok {
		return "Next: " + s.label(), s.ID
	}
	if s, ok := m.first(func(s Step) bool { return !s.done() }); ok {
		return s.label() + " is " + s.State, s.ID
	}
	return "Every step is green", ""
}

// Content gives the page.
func Content(m Model) sheet.Page {
	title, about := m.head()
	p := sheet.Page{Title: title}
	if m.Foreign != "" || !m.Known && len(m.Steps) == 0 {
		return p
	}
	count := map[string]int{}
	var order []string
	parts := map[string][]Step{}
	for _, s := range m.Steps {
		count[s.State]++
		if _, ok := parts[s.Chapter]; !ok && s.Chapter != "" {
			order = append(order, s.Chapter)
		}
		parts[s.Chapter] = append(parts[s.Chapter], s)
	}
	for _, s := range []string{outOfDate, unknown} {
		if count[s] > 0 {
			p.Under = append(p.Under, fmt.Sprintf("%d %s", count[s], s))
		}
	}
	if len(parts[""]) > 0 {
		order = append(order, "")
	}
	names := slices.Collect(maps.Keys(parts))
	for _, c := range order {
		ss := parts[c]
		part := sheet.Part{Slug: "chapter-" + c, Title: "Chapter " + c}
		if c == "" {
			part.Slug, part.Title = "other-steps", "Other steps"
			if len(names) == 1 {
				part.Title = "Steps"
			}
		}
		done := 0
		for _, s := range ss {
			if s.done() {
				done++
			}
			// The chapter of the title is open, and one with a step that asks for something.
			part.Open = part.Open || s.ID == about || s.Now || s.State == open || s.State == failed
			part.Rows = append(part.Rows, m.row(s))
		}
		part.Count = fmt.Sprintf("%d/%d", done, len(ss))
		p.Parts = append(p.Parts, part)
	}
	return p
}

// row gives the row of one step.
func (m Model) row(s Step) sheet.Row {
	tones := map[string]string{green: sheet.OK, passed: sheet.OK, outOfDate: sheet.Warn, open: sheet.Now, failed: sheet.Bad}
	r := sheet.Row{Slug: "step-" + s.ID, Name: s.label(), Text: s.held(), State: s.State, Tone: tones[s.State]}
	if s.Now {
		r.Mark = "in work"
	}
	var b strings.Builder
	fact := func(name string, values []string, show func(string) string) {
		if len(values) == 0 {
			return
		}
		out := make([]string, len(values))
		for i, v := range values {
			out[i] = show(v)
		}
		b.WriteString("<p><span class=\"how\">" + name + "</span> " + strings.Join(out, ", ") + "</p>\n")
	}
	if s.State == open {
		if s.Points > 0 {
			fact("Open points", []string{strconv.Itoa(s.Points)}, sheet.Text)
		}
		if m.Flow {
			fact("Bless it in", []string{"cockpit"}, func(string) string { return "<a href=\"" + api.Cockpit + "\">the cockpit</a>" })
		} else {
			fact("Type in your terminal", []string{"se " + s.ID}, code)
		}
	}
	fact("Waits for", s.Waits, func(id string) string { return "<a href=\"#step-" + sheet.Text(id) + "\">" + sheet.Text(id) + "</a>" })
	fact("Fixes", s.Fixes, sheet.Text)
	fact("Changes", s.Changes, sheet.Text)
	fact("Writes", s.Writes, code)
	r.Body = b.String()
	return r
}

func code(s string) string { return "<code>" + sheet.Text(s) + "</code>" }
