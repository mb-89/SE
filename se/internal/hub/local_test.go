package hub

import (
	"testing"
	"time"

	sio "se/internal/io/port"
)

// newLocal gives a machine in this process with no hub, and ends it with the test.
func newLocal(t *testing.T, c sio.Clock) *Local {
	t.Helper()
	m := NewLocal(c, t.TempDir())
	t.Cleanup(m.Close)
	return m
}

// Refused gives the errors that the daemons ended with, such as that of the hub lock.
func (m *Local) Refused() []error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]error(nil), m.refused...)
}

// HoldClaim makes another caller hold the start claim, taken at the time at.
func (m *Local) HoldClaim(at time.Time) {
	_ = m.Disk(localDir, nil).Seed(claimFile, []byte(claimLine(at, "")+"\n"))
}
