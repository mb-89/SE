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

// Sleep waits d.
func (Real) Sleep(d time.Duration) { time.Sleep(d) }

// After gives a channel that receives the time once d has passed.
func (Real) After(d time.Duration) <-chan time.Time { return time.After(d) }

// Reference runs the reference task of the bench (C31 use 3): fixed work for the processor (a chain of FNV-1a
// steps), about 2 s on a normal machine, and gives the time it took.
func (Real) Reference() time.Duration {
	start := time.Now()
	h := uint64(14695981039346656037)
	for i := range uint64(2_000_000_000) {
		h = (h ^ i) * 1099511628211
	}
	if h == 0 { // uses the result, so the compiler cannot drop the work
		return 0
	}
	return time.Since(start)
}

// Fake is a clock that stands still until Advance, Set or Sleep. Its reference task does no work: it moves the clock
// by the reference time (2 s unless SetReference changes it).
type Fake struct {
	mu    sync.Mutex
	t     time.Time
	ref   time.Duration
	waits []wait
}

// wait is a channel of After and the time it fires at.
type wait struct {
	at time.Time
	c  chan time.Time
}

// NewFake starts the clock at t (in UTC).
func NewFake(t time.Time) *Fake { return &Fake{t: t.UTC(), ref: 2 * time.Second} }

func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.t
}

// Advance moves the clock forward by d.
func (f *Fake) Advance(d time.Duration) { f.move(func(t time.Time) time.Time { return t.Add(d) }) }

// move puts the clock where to says, and wakes who waits for that time.
func (f *Fake) move(to func(time.Time) time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.t = to(f.t)
	f.fire()
}

// After gives a channel that receives the time once the clock has moved by d.
func (f *Fake) After(d time.Duration) <-chan time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.waits = append(f.waits, wait{f.t.Add(d), make(chan time.Time, 1)})
	c := f.waits[len(f.waits)-1].c
	f.fire()
	return c
}

// fire sends the time to each channel of After that is due (f.mu held).
func (f *Fake) fire() {
	left := f.waits[:0]
	for _, w := range f.waits {
		if w.at.After(f.t) {
			left = append(left, w)
		} else {
			w.c <- f.t
		}
	}
	f.waits = left
}

// Sleep moves the clock forward by d at once.
func (f *Fake) Sleep(d time.Duration) { f.Advance(d) }

// Set puts the clock at t (in UTC).
func (f *Fake) Set(t time.Time) { f.move(func(time.Time) time.Time { return t.UTC() }) }

// SetReference sets the time the reference task takes.
func (f *Fake) SetReference(d time.Duration) {
	f.mu.Lock()
	f.ref = d
	f.mu.Unlock()
}

// Reference moves the clock by the reference time and gives it.
func (f *Fake) Reference() time.Duration {
	f.mu.Lock()
	d := f.ref
	f.mu.Unlock()
	f.Advance(d)
	return d
}
