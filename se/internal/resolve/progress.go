package resolve

import "time"

// Timer is the part of the clock port (sio.Clock) that progress needs.
type Timer interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

// The times of the progress reports (Q15): the first when an operation has run First, then one each Every.
const (
	First = time.Second
	Every = time.Minute
)

// Progress runs op and calls report with the time since the start at which each report came due, while op runs: at First, then at each whole
// Every (RG1.5, Q15). report runs in the caller's goroutine and never after Progress returns; a report that came
// due before op ended is given before Progress returns. A nil clock runs op with no report. It gives op's error.
func Progress(c Timer, report func(time.Duration), op func() error) error {
	if c == nil || report == nil {
		return op()
	}
	start := c.Now()
	due := First
	tick := c.After(due) // before op starts, so a fake clock that op moves fires it
	done := make(chan error, 1)
	go func() { done <- op() }()
	for {
		select {
		case err := <-done:
			select {
			case <-tick: // due before the end
				report(due)
			default:
			}
			return err
		case <-tick:
			came := due
			due = (c.Now().Sub(start)/Every + 1) * Every
			tick = c.After(start.Add(due).Sub(c.Now())) // before the report, so no report is lost while one is given
			report(came)
		}
	}
}
