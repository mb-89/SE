package state

import (
	"fmt"

	sio "se/internal/io"
	"se/internal/msg"
)

// Name is the value the writer writes: the status summary (DEC-U17).
const Name = "work/state"

// findingNames are the values whose open findings make I, W, E and C.
func findingNames() []string {
	return []string{"findings/checks", "findings/items", "findings/process", "findings/install"}
}

// Writer writes work/state: the seven counts of the status bar from the values it reads, the step in work, each
// step's state and the out-of-date steps (W7). A count with no source is "?".
type Writer struct {
	Port      sio.HubPort
	States    func() (States, error) // the derived states; nil: not known
	Project   string                 // the project's name; "" leaves it out
	Iteration int                    // 0 leaves it out
	Foreign   string                 // a foreign project: its name; SE keeps no state there
}

// Write reads the inputs, writes work/state and gives the message it wrote.
func (w Writer) Write() (*msg.State, error) {
	v := map[string]any{"Q": "?", "N": "?", "S": "?", "I": "?", "W": "?", "E": "?", "C": "?"}
	read := func(name string) (sio.Value, error) {
		val, err := w.Port.Read(name)
		if err != nil {
			return sio.Value{}, fmt.Errorf("read %s: %w", name, err)
		}
		if err := newer(val); err != nil {
			return sio.Value{}, err
		}
		return val, nil
	}
	val, err := read("work/packages")
	if err != nil {
		return nil, err
	}
	if v["Q"], err = Queue(val); err != nil {
		return nil, err
	}
	if val, err = read("notes/open"); err != nil {
		return nil, err
	} else if val.Provided {
		v["N"] = len(val.Messages)
	}
	if val, err = read("trace/current"); err != nil {
		return nil, err
	} else if val.Provided {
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
	by, provided := map[string]int{}, false
	for _, name := range findingNames() {
		if val, err = read(name); err != nil {
			return nil, err
		}
		if !val.Provided {
			continue
		}
		provided = true
		for _, m := range val.Messages {
			if f, ok := m.(*msg.Finding); ok {
				by[f.Severity]++
			}
		}
	}
	if provided {
		v["I"], v["W"], v["E"], v["C"] = by["info"], by["warning"], by["error"], by["critical"]
	}
	if w.Project != "" {
		v["project"] = w.Project
	}
	if w.Iteration > 0 {
		v["iteration"] = w.Iteration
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
	m := &msg.State{Stamp: msg.Stamp{Type: "state", V: msg.Version("state")}, Kind: "status", Values: v}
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
		if s, ok := m.(interface{ Stamped() *msg.Stamp }); ok && s.Stamped().V > msg.Version(name) {
			return &msg.Refusal{
				Cause:       fmt.Sprintf("%s holds a %s message of version %d; this SE reads version %d", v.Name, name, s.Stamped().V, msg.Version(name)),
				Expectation: fmt.Sprintf("a %s message of version %d", name, msg.Version(name)),
				Remedy:      "update se, so that the Work queue reads the newer messages",
			}
		}
	}
	return nil
}
