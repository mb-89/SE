package state

import (
	"fmt"

	sio "se/internal/io"
	"se/internal/msg"
)

// Name is the value the writer writes: the status summary (DEC-U17).
const Name = "work/state"

// Writer writes work/state: the seven counts of the status bar from the values it reads, the step in work, each
// step's state and the out-of-date steps (W7). A count with no source is "?".
type Writer struct {
	Port    sio.HubPort
	States  func() (States, error) // the derived states; nil: not known
	Project string                 // the project's name; "" leaves it out
	Foreign string                 // a foreign project: its name; SE keeps no state there
}

// Write reads the inputs, writes work/state and gives the message it wrote.
func (w Writer) Write() (*msg.State, error) {
	v := map[string]any{"Q": "?", "N": "?", "S": "?", "I": "?", "W": "?", "E": "?", "C": "?"}
	vals := map[string]sio.Value{}
	for _, name := range []string{"work/packages", "notes/open", "trace/current", "findings/*", "findings/checks"} {
		val, err := w.Port.Read(name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		if err := newer(val); err != nil {
			return nil, err
		}
		vals[name] = val
	}
	var err error
	if v["Q"], err = Queue(vals["work/packages"]); err != nil {
		return nil, err
	}
	if val := vals["notes/open"]; val.Provided {
		v["N"] = len(val.Messages)
	}
	if val := vals["trace/current"]; val.Provided {
		n := 0
		for _, m := range val.Messages {
			if tr, ok := m.(*msg.Trace); ok {
				n += len(tr.Orphans) + len(tr.Clipped)
				for _, s := range tr.Suspects {
					n += len(s)
				}
			}
		}
		v["S"] = n
	}
	// The open findings of the family findings/*, every writer present (MOD1 D13), make I, W, E and C. A zero needs a
	// check of the whole tree: another writer, or a check of some files, says nothing about the rest.
	by := map[string]int{}
	whole := vals["findings/checks"].Provided
	for _, m := range vals["findings/*"].Messages {
		switch f, ok := m.(*msg.Finding); {
		case ok && f.Rule == sio.NotCheckedRule:
			whole = false
		case ok:
			by[f.Severity]++
		}
	}
	for l, severity := range map[string]string{"I": "info", "W": "warning", "E": "error", "C": "critical"} {
		if n := by[severity]; n > 0 || whole {
			v[l] = n
		}
	}
	if w.Project != "" {
		v["project"] = w.Project
	}
	if w.Foreign != "" {
		v["foreign"] = w.Foreign
	}
	if w.States != nil && w.Foreign == "" {
		st, err := w.States()
		if err != nil {
			return nil, err
		}
		if len(st.Open) > 0 {
			v["step"] = st.Open[0]
		}
		if len(st.OutOfDate) > 0 {
			v["out_of_date"] = st.OutOfDate
		}
		if len(st.Of) > 0 {
			v["steps"] = st.Of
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
			return &msg.Refusal{
				Cause:       fmt.Sprintf("%s holds a %s message of version %d; this SE reads version %d", v.Name, name, s.V, msg.Version(name)),
				Expectation: fmt.Sprintf("a %s message of version %d", name, msg.Version(name)),
				Remedy:      "update se, so that the Work queue reads the newer messages",
			}
		}
	}
	return nil
}
