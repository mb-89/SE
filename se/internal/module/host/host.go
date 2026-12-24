// Package host is what the parts of the modules know of the process that they run in: the daemon of the hub, or the module
// host. How the module host reaches the hub is the matter of se/internal/module, so a change there reaches no part.
package host

import (
	"errors"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
)

// Host is what a part gets: in the daemon, from the daemon itself; in the module host, from the forwarded
// subjects (Remote). One part runs in either place.
type Host struct {
	// Workspace gives the hub of the workspace whose top folder is top. A workspace the hub has not seen is
	// registered first; false when that fails.
	Workspace func(top string) (sio.Hub, bool)
	// Touch marks a call through the part as activity: the hub does not stop idle under it (AB1.5 H11).
	Touch func()
	// Finding keeps a finding of the machine, such as a taken port (DEC-U81, HUB1.9). The daemon writes its machine
	// findings into every workspace it opens. A finding with the ID of a kept one replaces it.
	Finding func(msg.Finding)
	// Clear removes the machine finding with the ID id from every workspace.
	Clear func(id string)
	// Session tells the daemon that the harness session id is open (true) or ended (false). While a session is open,
	// the daemon does not stop idle (HUB1.11).
	Session func(id string, open bool)
	// Each runs start for each workspace bus the daemon opens, now and later, before the bus is given out (PS3.7).
	// The stop that start gives runs before start runs again for the workspace, whose folder or values are new, and in
	// the daemon also at its end.
	Each func(start func(top string, h sio.Hub) (stop func()))
	// Last runs start once every part of the process has started, and its stop before the stop of any part: a door that
	// takes calls from outside, for the others answer them. nil in the daemon, whose parts take none (MOD1.12).
	Last func(start func() (stop func(), err error))
	// AtWork takes the question whether the process works in the project at top, or did within the time (WorksSubject); nil in the daemon.
	AtWork func(works func(top string, within time.Duration) bool)
	// Env is the environment of the part's process (MOD1.9.2).
	Env map[string]string
	// Memory is what the process remembers of the files of the projects; nil: nothing.
	Memory *files.Memory
}

// Refused keeps what the gate refused a part (gate.For) as a finding of the machine: a part has no answer that a person reads.
func (h Host) Refused(err error) {
	var r *msg.Refusal
	if h.Finding == nil || !errors.As(err, &r) {
		return
	}
	what, _, _ := strings.Cut(r.Cause, ", ")
	h.Finding(FindingOf(r.ID.String(), strings.ReplaceAll(what, " ", "-"), r))
}

// Broke keeps the panic err of the work what, which no ask waits for, as a finding of the machine: the part goes on with its next work.
func (h Host) Broke(what string, err error) {
	if h.Finding == nil {
		return
	}
	id := errid.HubPartPanic.String()
	h.Finding(msg.Finding{ID: id + "@" + what, Rule: id, Severity: "warning", Cause: what + " broke: " + err.Error(),
		Expectation: "each part of SE serves while SE runs, and no work of one ends another", Remedy: "report this text as a fault of SE; if it stays, run RUNME setup repair",
		Link: "se help " + id})
}

// FindingOf gives the refusal r as a warning of rule about what.
func FindingOf(rule, what string, r *msg.Refusal) msg.Finding {
	return msg.Finding{ID: rule + "@" + what, Rule: rule, Severity: "warning",
		Cause: r.Cause, Expectation: r.Expectation, Remedy: r.Remedy, Link: "se help " + rule}
}

// Settings is the value with the levels that the person set for the findings.
const Settings = "settings/effective"

// WriteFindings makes fs, at the levels that the person set, the value name of the port p.
func WriteFindings(p sio.HubPort, name string, fs []msg.Finding) error {
	levels, _ := p.Read(Settings) // not to be read: the levels as they are
	ms := make([]msg.Message, 0, len(fs))
	for _, f := range api.Leveled(fs, levels) {
		f.Type, f.V = "finding", msg.Version("finding")
		ms = append(ms, &f)
	}
	return p.Write(name, ms...)
}

// IsProject says whether top holds an SE project (C13), by what the process remembers of its files.
func (h Host) IsProject(top string) bool {
	return sio.IsProject(files.Real{Root: top, Memory: h.Memory})
}

// Part is a module's part: its entry point Run(h Host) (MOD1.9.2 H2). stop ends the part with its process.
type Part func(h Host) (stop func(), err error)
