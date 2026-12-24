package hub

import (
	"time"

	sio "se/internal/io"
)

// What only the tests of the hub ask of it.

// Faults gives the faults of a module version within the last minute.
func (s *Supervisor) Faults(name, version string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.mods[name+"@"+version]
	if !ok {
		return 0
	}
	return len(recent(m.faults, s.c.Clock.Now()))
}

// Workspace gives the bus's workspace.
func (b *Bus) Workspace() string { return b.workspace }

// StartModules is Start for a workspace in editable mode: modules is the folder of its own module builds, with
// their install record (S6); "" for none.
func StartModules(m Machine, c sio.Clock, workspace, modules string) (Conn, string, error) {
	return startAt(m, c, workspace, modules, "", time.Time{})
}
