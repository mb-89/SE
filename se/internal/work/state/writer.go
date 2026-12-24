package state

import (
	"maps"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/work/counts"
)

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
		v[counts.QueuedKey] = w.Queued.UTC().Format(time.RFC3339)
	}
	if w.Foreign != "" {
		v["foreign"] = w.Foreign
	}
	if w.States != nil && w.Foreign == "" {
		st, err := w.States()
		if err != nil {
			return nil, err
		}
		switch { // the step that se next names: the status bar and the agent's guidance say the same
		case w.Flow:
			v["flow"] = true
		case st.Next != "":
			v["step"] = st.Next
		case len(st.Open) > 0:
			v["step"] = st.Open[0]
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
	if err := w.Port.Write(counts.Name, m); err != nil {
		return nil, err
	}
	return m, nil
}
