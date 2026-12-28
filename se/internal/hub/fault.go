package hub

import (
	"cmp"
	"time"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// Fault is a part that broke while it held an ask or a value: it panicked, or it is stuck.
type Fault struct {
	Name  string          // the standard name it served
	Stuck bool            // it has not come back within the limit of the name; false: it panicked and the part goes on
	Back  <-chan struct{} // of a stuck part: closed when it comes back after all
	Cause string
	Again time.Duration // of a stuck part: the time in which its new starts are counted (againWithin)
}

// stuckWait is how much longer than its declared wait a responder may take before it counts as stuck, when its contract
// says nothing: a big repository or a slow disk is no fault.
const stuckWait = 30 * time.Second

// againAfter is the time in which a part that is stuck again and again is started again once only (partHost.fault), and the hub
// for the same part of its own maxFaults times (StuckEnv). A part with work longer than its limit looks stuck too, and a new
// process begins the work from its start: so the second time it may come to its end. A good answer in between does not count:
// a part can answer short asks and hang at the long work each time.
const againAfter = time.Hour

// againWithin gives the time in which the new starts for the stuck responder of n are counted. The hour is for work that can be long. A part
// whose contract gives it less time of its own (stuck), as the guard, begins none: its hang must heal within a minute, for until then each
// call is refused, also the ones that would repair SE. How long its callers wait says nothing about that.
func againWithin(n msg.Name) time.Duration {
	if n.Stuck > 0 && n.Stuck < stuckWait {
		return faultWindow
	}
	return againAfter
}

// stuckAfter gives how long the responder of n may take for one ask before it counts as stuck: the wait that the
// contract declares for its callers, and then its own time. So nothing is stuck while a caller may still wait for it.
func stuckAfter(n msg.Name) time.Duration { return n.Wait + cmp.Or(n.Stuck, stuckWait) }

// tend runs fn, which serves name, and gives a panic of it as an error. The bus's Fault hears of the panic, and of
// an fn that has not come back within its limit. Go cannot end a goroutine, so Fault decides what ends with it.
func (b *Bus) tend(name string, n msg.Name, fn func()) error {
	if b.o.Fault != nil {
		limit := stuckAfter(n)
		done := make(chan struct{})
		defer close(done)
		late := b.clock.After(limit)
		go func() {
			select {
			case <-done:
			case <-late:
				select {
				case <-done: // it came back at the same moment, as after a pause of the machine
				default:
					b.o.Fault(Fault{Name: name, Stuck: true, Again: againWithin(n), Back: done, Cause: "it did not come back within " + limit.String()})
				}
			}
		}()
	}
	err := module.Caught(fn)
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
