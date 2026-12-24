package module

import (
	"slices"

	sio "se/internal/io"
	"se/internal/module/host"
)

// Starter is a starter that a part gave Host.Each.
type Starter = func(top string, h sio.Hub) (stop func())

// Started are the starters that ran in one workspace, each once until Stop. The hub has one for the parts of the daemon, and
// the module host for its own. Its user holds a lock while it works.
type Started struct {
	// Broke hears of a starter or a stop that panicked: it ends no other part. nil: nobody does.
	Broke func(err error)
	ran   int
	stops []func()
}

// Run runs those of starters that did not run since the last Stop, in the workspace of top.
func (s *Started) Run(starters []Starter, top string, h sio.Hub) {
	for ; s.ran < len(starters); s.ran++ {
		s.caught(func() {
			if stop := starters[s.ran](top, h); stop != nil {
				s.stops = append(s.stops, stop)
			}
		})
	}
}

// Stop runs the stops, the last first.
func (s *Started) Stop() {
	stops := s.stops
	s.stops, s.ran = nil, 0
	for _, stop := range slices.Backward(stops) {
		s.caught(stop)
	}
}

func (s *Started) caught(fn func()) {
	if err := host.Caught(fn); err != nil && s.Broke != nil {
		s.Broke(err)
	}
}
