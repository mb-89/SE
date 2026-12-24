// Package process is the process view (PG8): where the project stands, by chapter, with the state of each step and each gate.
// It reads the hub and derives no state of its own. The page only shows: a gate is passed where the person blesses it.
package process

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/api/phrase"
	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/frame"
	"se/internal/process/processname"
)

// Name is the name of the page, se snapshot process: that of the module whose steps it shows.
const Name = processname.ModuleName

// The values of the hub that the page reads.
const (
	stepsName = "steps/resolved"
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
	Now             bool     // the step in work
	Chapter         string   // "" for a step of no chapter
	Waits           []string // the inputs that hold it up
	Changes         []string // the change requests placed in it
}

// Page gives the entry of the page list.
func Page(p sio.HubPort) data.Page {
	return data.Page{Name: Name, Kind: data.Vault, Rule: data.HoldsAll{},
		Content: func(data.Ask) (frame.Page, error) {
			m, err := Read(p)
			if err != nil {
				return frame.Page{}, err
			}
			return Content(m), nil
		}}
}

// Read joins the definitions of the steps with their states.
func Read(p sio.HubPort) (Model, error) {
	defs, err := definitions(p)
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
	gate := texts(of["gates"]) // the Work queue derives the state of a gate too
	at := map[string]string{}  // the state that a reader of the step sees
	for _, d := range defs {
		s := cmp.Or(states[d.ID], unread)
		if s == unread && d.Repeatable && m.Known {
			s = asNeeded
		}
		if d.Kind == "gate" {
			s = cmp.Or(gate[d.ID], unread)
		}
		at[d.ID] = s
	}
	for _, d := range defs {
		s := Step{ID: d.ID, Name: d.Name, State: at[d.ID], Now: !m.Flow && d.ID == text(of["step"]),
			Chapter: chapter(d), Changes: d.Changes}
		if s.State == unknown || s.State == notReady {
			for _, in := range d.Inputs {
				if v := at[in]; v != green && v != passed && v != asNeeded {
					s.Waits = append(s.Waits, in)
				}
			}
		}
		m.Steps = append(m.Steps, s)
	}
	return m, nil
}

func definitions(p sio.HubPort) ([]*msg.Step, error) {
	v, err := p.Read(stepsName)
	if err != nil {
		return nil, err
	}
	var out []*msg.Step
	for _, m := range v.Messages {
		s, ok := m.(*msg.Step)
		if !ok {
			return nil, wrong(stepsName, m, "steps")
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

// Content gives the page as Markdown notes. The first one has the title, the chapter of the step that the title is about, and how
// far each chapter is; then comes a note for each chapter.
func Content(m Model) frame.Page {
	title, about := m.head()
	now := frame.Note{Slug: Name, Title: title}
	page := frame.Page{Title: title}
	var order []string
	parts := map[string][]Step{}
	count := map[string]int{}
	at := ""
	if m.Foreign == "" {
		for _, s := range m.Steps {
			if _, ok := parts[s.Chapter]; !ok {
				order = append(order, s.Chapter)
			}
			parts[s.Chapter] = append(parts[s.Chapter], s)
			count[s.State]++
			if s.ID == about {
				at = s.Chapter
			}
		}
	}
	var b strings.Builder
	var facts []string
	for _, s := range []string{outOfDate, unknown} {
		if count[s] > 0 {
			facts = append(facts, fmt.Sprintf("%d %s", count[s], s))
		}
	}
	if len(facts) > 0 {
		b.WriteString(strings.Join(facts, " · ") + "\n\n")
	}
	if s, ok := m.first(func(s Step) bool { return s.State == open && s.ID == about }); ok {
		if m.Flow {
			b.WriteString("Bless it in [the cockpit](" + phrase.Cockpit + ").\n\n")
		} else {
			b.WriteString("Tell the agent to go on, or type in your terminal: `se " + s.ID + "`\n\n")
		}
	}
	if len(order) == 1 {
		b.WriteString(table(parts[order[0]]))
	} else if len(order) > 1 {
		if about != "" {
			b.WriteString("## " + chapterTitle(at) + "\n\n" + table(parts[at]) + "\n## Chapters\n\n")
		}
		b.WriteString("| Chapter | Done |\n|---|:-:|\n")
		for _, c := range order {
			done := 0
			for _, s := range parts[c] {
				if s.done() {
					done++
				}
			}
			fmt.Fprintf(&b, "| [[%s\\|%s]] | %d/%d |\n", chapterSlug(c), chapterTitle(c), done, len(parts[c]))
		}
	}
	now.Body = b.String()
	page.Views = []frame.View{{Note: now}}
	if len(order) > 1 {
		for _, c := range order {
			page.Views = append(page.Views, frame.View{Note: frame.Note{Slug: chapterSlug(c), Title: chapterTitle(c), Body: table(parts[c])}})
		}
	}
	return page
}

func chapterTitle(c string) string {
	if c == "" {
		return "Other steps"
	}
	return "Chapter " + c
}

func chapterSlug(c string) string {
	return strings.ToLower(strings.ReplaceAll(chapterTitle(c), " ", "-"))
}

// table gives the steps as a table of two columns, so that it fits a phone.
func table(steps []Step) string {
	var b strings.Builder
	b.WriteString("| Step | State |\n|---|---|\n")
	for _, s := range steps {
		name := cell(s.label())
		if s.Now {
			name = "**" + name + "**" // the step in work
		}
		state := dot(s.State) + " " + s.State
		if w := s.held(); w != "" {
			state += ", " + cell(w)
		}
		if len(s.Changes) > 0 {
			state += ", changed by " + cell(strings.Join(s.Changes, ", "))
		}
		b.WriteString("| " + name + " | " + state + " |\n")
	}
	return b.String()
}

// dot gives the coloured dot of a state. The word stands beside it, so no state is a colour alone.
func dot(state string) string {
	switch state {
	case green, passed:
		return "🟢"
	case outOfDate:
		return "🟠"
	case open:
		return "🔵"
	}
	return "⚪"
}

// cell writes a text so that a table shows it as it is.
func cell(s string) string {
	return strings.NewReplacer("|", "\\|", "<", "\\<", "*", "\\*", "_", "\\_", "`", "\\`", "[", "\\[").Replace(s)
}
