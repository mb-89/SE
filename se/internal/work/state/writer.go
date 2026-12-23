package state

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// Name is the value the writer writes: the status summary (DEC-U17).
const Name = "work/state"

// Findings is the family of the findings. Its writers' counts make I, W, E and C, so no finding is read.
const Findings = "findings/*"

// checksName is the member of Findings that the checks of the tree write.
const checksName = "findings/checks"

// treePath is the path of the notes that a check of the whole tree leaves in checksName, one per rule that it left out
// (checks.TreePath).
const treePath = "the whole tree"

// Part says why the counts of the findings are not those of the whole tree with every rule; "" when they are, and when
// none is known: each ? says it by itself.
func Part(p sio.HubPort, counts map[string]any) (string, error) {
	known := false
	for _, l := range []string{"I", "W", "E", "C"} {
		known = known || counts[l] != nil && counts[l] != "?"
	}
	if !known {
		return "", nil
	}
	v, err := p.Read(checksName, treePath)
	switch {
	case err != nil:
		return "", fmt.Errorf("read %s: %w", checksName, err)
	case !v.Provided:
		return "findings of a part of the files only: se check --all checks them all", nil
	}
	switch n := len(v.Messages); n {
	case 0:
		return "", nil
	case 1:
		return "1 rule not checked", nil
	default:
		return fmt.Sprintf("%d rules not checked", n), nil
	}
}

// Counted are the values whose change changes only the counts of work/state, not the step states.
func Counted() []string { return []string{"work/packages", "notes/open", "trace/current", Findings} }

// Counts gives the counts of the status bar that the value v makes, "?" for a value no writer gave. A message of a
// newer version is refused with Q5.
func Counts(v sio.Value) (map[string]any, error) {
	if err := newer(v); err != nil {
		return nil, err
	}
	switch v.Name {
	case "work/packages":
		q, err := Queue(v)
		return map[string]any{"Q": q}, err
	case "notes/open":
		if v.Provided {
			return map[string]any{"N": len(v.Messages)}, nil
		}
		return map[string]any{"N": "?"}, nil
	case "trace/current":
		if !v.Provided {
			return map[string]any{"S": "?"}, nil
		}
		n := 0
		for _, m := range v.Messages {
			if tr, ok := m.(*msg.Trace); ok {
				n += len(tr.Orphans) + len(tr.Bare) + len(tr.Clipped)
				for _, s := range tr.Suspects {
					n += len(s)
				}
			}
		}
		return map[string]any{"S": n}, nil
	}
	out, all := map[string]any{}, Settled(v)
	for l, severity := range map[string]string{"I": "info", "W": "warning", "E": "error", "C": "critical"} {
		out[l] = "?"
		if n := v.Counts[severity]; n > 0 || all {
			out[l] = n
		}
	}
	return out, nil
}

// silent are the members of Findings that a workspace can be without after its start, so a count cannot wait for them:
// findings/se gets a fault of SE from the command that had it, findings/items comes with the item index, which a process
// with no daemon starts at the first ask, nothing writes findings/install yet, and findings/toolfile is written only in a
// project with a tool file.
func silent() []string {
	return []string{"findings/se", "findings/items", "findings/install", "findings/toolfile"}
}

// Settled says whether v, the family Findings, has the findings of each writer that gives them at the start of a
// workspace. Until then no count of them is a zero, and nobody can say that there is no finding.
func Settled(v sio.Value) bool {
	return v.Provided && !slices.ContainsFunc(v.Missing, func(m string) bool { return !slices.Contains(silent(), m) })
}

// Critical puts the count of the open critical findings into s as it is now. Each reader of work/state calls it: such a
// finding can say that the writer of work/state is down, and then nobody has counted it.
func Critical(p sio.HubPort, s *msg.State) error {
	v, err := p.Count(Findings)
	if err != nil {
		return fmt.Errorf("read %s: %w", Findings, err)
	}
	now, err := Counts(v)
	if err != nil || now["C"] == "?" {
		return err
	}
	vs := map[string]any{"C": now["C"]}
	for k, x := range s.Values {
		if k != "C" {
			vs[k] = x
		}
	}
	s.Values = vs
	return nil
}

// StepsOf gives the state of each step and of each gate that the value v of work/state holds; none when it has none.
func StepsOf(v sio.Value) (steps, gates map[string]string) {
	steps, gates = map[string]string{}, map[string]string{}
	if !v.Provided || len(v.Messages) != 1 {
		return steps, gates
	}
	s, _ := v.Messages[0].(*msg.State)
	if s == nil {
		return steps, gates
	}
	for key, to := range map[string]map[string]string{"steps": steps, "gates": gates} {
		switch m := s.Values[key].(type) {
		case map[string]any:
			for k, x := range m {
				to[k], _ = x.(string)
			}
		case map[string]string:
			maps.Copy(to, m)
		}
	}
	return steps, gates
}

// ReadCounts gives the counts of every value of Counted on the port.
func ReadCounts(p sio.HubPort) (map[string]any, error) {
	out := map[string]any{}
	for _, name := range Counted() {
		read := p.Count
		if name != Findings {
			read = func(name string) (sio.Value, error) { return p.Read(name) }
		}
		v, err := read(name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		c, err := Counts(v)
		if err != nil {
			return nil, err
		}
		maps.Copy(out, c)
	}
	return out, nil
}

// Writer writes work/state: the seven counts of the status bar, the step in work, each step's state and the
// out-of-date steps (W7).
type Writer struct {
	Port    sio.HubPort
	Counts  map[string]any         // the seven counts (ReadCounts, Counts)
	States  func() (States, error) // the derived states; nil: not known
	Project string                 // the project's name; "" leaves it out
	Part    string                 // why the counts of the findings are not whole (Part); "" leaves it out
	Flow    bool                   // se-flow manages the project: it has the next step, so no step of SE is in work
	Foreign string                 // a foreign project: its name; SE keeps no state there
	Queued  time.Time              // when the queue that Q counts was read from GitHub; zero leaves it out
}

// queuedKey is the value of work/state that says when the queue behind Q was read from GitHub.
const queuedKey = "queued"

// QueueAge says how old Q of s is, such as "Q is 12 min old"; "" when the time is not known.
func QueueAge(s *msg.State, now time.Time) (string, time.Duration) {
	text, _ := s.Values[queuedKey].(string)
	at, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return "", 0
	}
	age := max(now.Sub(at), 0)
	n, unit := int(age.Minutes()), "min"
	switch {
	case age >= 48*time.Hour:
		n, unit = int(age.Hours())/24, "days"
	case age >= 2*time.Hour:
		n, unit = int(age.Hours()), "h"
	}
	return fmt.Sprintf("Q is %d %s old", n, unit), age
}

// Write writes work/state and gives the message it wrote.
func (w Writer) Write() (*msg.State, error) {
	v := maps.Clone(w.Counts)
	if w.Project != "" {
		v["project"] = w.Project
	}
	if w.Part != "" && w.Foreign == "" {
		v["part"] = w.Part
	}
	if !w.Queued.IsZero() {
		v[queuedKey] = w.Queued.UTC().Format(time.RFC3339)
	}
	if w.Foreign != "" {
		v["foreign"] = w.Foreign
	}
	if w.States != nil && w.Foreign == "" {
		st, err := w.States()
		if err != nil {
			return nil, err
		}
		switch { // the step in work; between two steps, the next one: the status bar and the agent's guidance follow it
		case w.Flow:
			v["flow"] = true
		case len(st.Open) > 0:
			v["step"] = st.Open[0]
		case st.Next != "":
			v["step"] = st.Next
		}
		if len(st.OutOfDate) > 0 && !w.Flow {
			v["out_of_date"] = st.OutOfDate
		}
		if len(st.Of) > 0 {
			v["steps"] = st.Of
		}
		if len(st.Gate) > 0 {
			v["gates"] = st.Gate
		}
	}
	m := &msg.State{Type: "state", V: msg.Version("state"), Kind: "status", Values: v}
	if err := w.Port.Write(Name, m); err != nil {
		return nil, err
	}
	return m, nil
}

// Queue gives Q, the packages that wait for the person (input or output waiting), from work/packages; "?" when no
// writer provided it. A package of a newer version is refused with Q5.
func Queue(v sio.Value) (any, error) {
	if err := newer(v); err != nil {
		return nil, err
	}
	if !v.Provided {
		return "?", nil
	}
	n := 0
	for _, m := range v.Messages {
		if p, ok := m.(*msg.Package); ok && (p.State == "input waiting" || p.State == "output waiting") {
			n++
		}
	}
	return n, nil
}

// newer refuses a message of a newer major version than this build reads (MSG1 G2).
func newer(v sio.Value) error {
	for _, m := range v.Messages {
		name := msg.NameOf(m)
		if s := msg.StampOf(m); s.V > msg.Version(name) {
			return msg.Refuse(errid.MsgVersion,
				fmt.Sprintf("%s holds a %s message of version %d; this SE reads version %d", v.Name, name, s.V, msg.Version(name)),
				fmt.Sprintf("a %s message of version %d", name, msg.Version(name)),
				"update se, so that the Work queue reads the newer messages")
		}
	}
	return nil
}
