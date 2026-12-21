// Package module is what a module's part gets of the resident process (DEC-U46): its Host. The resident runs every
// part in the one process of the machine; each part has a life of its own there, which ends at its fault and starts
// again by itself (hub/parts.go).
package module

import (
	sio "se/internal/io"
	"se/internal/msg"
)

// Host is what a part gets of the resident.
type Host struct {
	// Workspace gives the hub of the workspace whose top folder is top, and opens it first when no one did; false
	// when that fails.
	Workspace func(top string) (sio.Hub, bool)
	// Touch marks a call through the part as activity: the resident does not stop idle under it (AB1.5 H11).
	Touch func()
	// Finding keeps a finding of the machine, such as a taken port (DEC-U81, HUB1.9). It goes into every workspace.
	// A finding with the ID of a kept one replaces it.
	Finding func(msg.Finding)
	// Clear removes the machine finding with the ID id from every workspace.
	Clear func(id string)
	// Session tells the resident that the harness session id is open (true) or ended (false). While a session is
	// open, the resident does not stop idle (HUB1.11).
	Session func(id string, open bool)
	// Each runs start for each workspace the resident opens, now and later, before a client's ask reaches it
	// (PS3.7). The stop that start gives runs when the part ends.
	Each func(start func(top string, h sio.Hub) (stop func()))
	// Env is the environment of the process.
	Env map[string]string
}

// Part is a module's part: its entry point Run(h Host) (MOD1.9.2 H2). stop ends the part.
type Part func(h Host) (stop func(), err error)
