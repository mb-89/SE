package hub

import (
	"cmp"
	"time"

	sio "se/internal/io"
	"se/internal/module/host"
	"se/internal/msg"
)

// Fault is a part that broke while it held an ask or a value: it panicked, or it is stuck. A slow one is no fault, and is told too.
type Fault struct {
	Name  string          // the standard name it served
	Stuck bool            // it has not come back within the limit of the name; false: it panicked and the part goes on
	Slow  bool            // it has not come back either, and it works
	Back  <-chan struct{} // of a stuck or a slow part: closed when it comes back after all
	Cause string
	From  time.Time // when it got the ask or the value
}

// stuckWait is how much longer than its declared wait a responder may take before it counts as stuck, when its contract
// says nothing: a big repository or a slow disk is no fault.
const stuckWait = 30 * time.Second

// slowMost is how long a part may work on one ask before it counts as stuck all the same. It is longer than what SE itself gives any
// program (vcs.Real.limitOf, a tool, a test run before a push), so only work that never ends gets there.
const slowMost = time.Hour

// stuckAfter gives how long the responder of n may take for one ask before it counts as stuck: the wait that the
// contract declares for its callers, and then its own time. So nothing is stuck while a caller may still wait for it.
func stuckAfter(n msg.Name) time.Duration { return n.Wait + cmp.Or(n.Stuck, stuckWait) }

// pauses is into how many waits the limit of a part is cut. A machine that slept, or a daemon that was stopped, finds one of them over when it
// goes on: a part that did nothing wrong has the time of the others.
const pauses = 4

// tend runs fn, which serves name, and gives a panic of it as an error. The bus's Fault hears of the panic, and of
// an fn that has not come back within its limit. Go cannot end a goroutine, so Fault decides what ends with it.
// A part that works is not stuck: who ends it only makes it begin again. It gets its time once more, as often as it takes. A name
// whose contract says when it is stuck has no more time than that: the sentinel, for a tool call waits for it.
func (b *Bus) tend(name string, n msg.Name, fn func()) error {
	if b.o.Fault != nil {
		limit, from := stuckAfter(n), b.clock.Now()
		done := make(chan struct{})
		defer close(done)
		over := b.clock.After(limit / pauses)
		go func() {
			var waited time.Duration
			for wait, told := limit/pauses, false; ; {
				for n := range pauses { // the first wait ends at once after a pause of the machine, and the part did not run then
					select {
					case <-done:
						return
					case <-over:
						waited += wait
					}
					if n < pauses-1 {
						over = b.clock.After(wait)
					}
				}
				select {
				case <-done: // it came back at the same moment
					return
				default:
				}
				if n.Stuck > 0 || waited >= slowMost || b.o.Works == nil || !b.o.Works(name, stuckWait) {
					b.o.Fault(Fault{Name: name, Stuck: true, Back: done, From: from, Cause: "it did not come back within " + waited.String()})
					return
				}
				if !told {
					told = true
					b.o.Fault(Fault{Name: name, Slow: true, Back: done, From: from, Cause: "it still works after " + waited.String()})
				}
				wait = stuckWait / pauses
				over = b.clock.After(wait)
			}
		}()
	}
	err := host.Caught(fn)
	if err != nil && b.o.Fault != nil {
		b.o.Fault(Fault{Name: name, Cause: err.Error()})
	}
	return err
}

// watched gives the watcher fn of name under tend. With nobody to hear of a fault, a panic stays a panic: nothing
// would tell of it.
func (b *Bus) watched(name string, n msg.Name, fn func(sio.Value)) func(sio.Value) {
	if b.o.Fault == nil {
		return fn
	}
	return func(v sio.Value) { _ = b.tend(name, n, func() { fn(v) }) }
}

// faultFinding gives the machine finding of a fault of what: rule names the kind, and severity is critical while the
// part does not serve, else warning.
func faultFinding(rule, what, severity, cause string) msg.Finding {
	return msg.Finding{ID: rule + "@" + what, Rule: rule, Severity: severity, Cause: cause,
		Expectation: "each part of SE serves while SE runs; SE starts a part again that ended or is stuck",
		Remedy:      "report this text as a fault of SE; if it stays, run RUNME setup repair", Link: "se help " + rule}
}
