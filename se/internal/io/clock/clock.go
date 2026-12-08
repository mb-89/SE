// Package clock is the clock I/O module (C40). Real reads the system clock in UTC. Fake moves only when the test
// moves it, so no test sleeps (C6).
package clock

import (
	"sync"
	"time"
)

// Real is the system clock, in UTC.
type Real struct{}

func (Real) Now() time.Time { return time.Now().UTC() }

// Fake is a clock that stands still until Advance or Set.
type Fake struct {
	mu sync.Mutex
	t  time.Time
}

// NewFake starts the clock at t (in UTC).
func NewFake(t time.Time) *Fake { return &Fake{t: t.UTC()} }

func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.t
}

// Advance moves the clock forward by d.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	f.t = f.t.Add(d)
	f.mu.Unlock()
}

// Set puts the clock at t (in UTC).
func (f *Fake) Set(t time.Time) {
	f.mu.Lock()
	f.t = t.UTC()
	f.mu.Unlock()
}
