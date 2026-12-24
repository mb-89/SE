package bridgehead

import (
	"sync"

	"se/internal/module/host"
)

// Missed counts the tool calls that passed with no verdict (DEC-U84: SE never stalls the agent), so that the person
// sees them. The bridgehead adds a call whose ask got no answer. A call made while no daemon ran is only in the
// transcript of its session: the count finds it there when the session's next event arrives. An edit made then has had no
// check: the scan names its file.
type Missed struct {
	// Tell gets the count each time it grows.
	Tell func(n int)
	// Read counts the calls of a transcript from an offset on, and gives the files edited with no answer and the next
	// offset (harness.Unanswered).
	Read func(path string, from int64) (n int, edited []string, next int64, err error)
	// Broke gets a panic of the work what, which no hook waits for (host.Host.Broke); nil: nobody.
	Broke func(what string, err error)

	mu    sync.Mutex // one count at a time, so that Tell gets the largest last
	n     int
	reads sync.Mutex       // guards read
	read  map[string]int64 // by transcript: the offset of the next read; below 0 while a scan reads
	scans sync.WaitGroup
}

// add counts n more calls.
func (m *Missed) add(n int) {
	if m == nil || n == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.n += n
	m.Tell(m.n)
}

// reading is the offset of a transcript that a scan reads now.
const reading = -1

// scan reads what is new in the transcript, for an event of its session: at the first event the daemon gets of the
// session, and at each event that is no tool call. The event does not wait for it: the transcript of a long session
// is large, and an answer after the timeout of the hook would let the call pass. passed gets how many calls are new, if any, and
// edit each file that was edited with no answer of SE.
func (m *Missed) scan(transcript, event string, passed func(n int), edit func(file string)) {
	if m == nil || m.Read == nil || transcript == "" {
		return
	}
	m.reads.Lock()
	defer m.reads.Unlock()
	from, seen := m.read[transcript]
	if seen && (event == "PreToolUse" || event == "PostToolUse" || event == "PostToolUseFailure" || from == reading) {
		return
	}
	if m.read == nil {
		m.read = map[string]int64{}
	}
	m.read[transcript] = reading
	m.scans.Go(func() {
		n, edited, next, err := 0, []string(nil), from, error(nil)
		if broke := m.caught("the read of a transcript", func() { n, edited, next, err = m.Read(transcript, from) }); broke != nil {
			err = broke
		}
		if err != nil {
			next = from
		}
		m.reads.Lock()
		m.read[transcript] = next
		m.reads.Unlock()
		if err == nil {
			m.add(n)
			if n > 0 {
				passed(n)
			}
			for _, f := range edited {
				_ = m.caught("the check of an edit that no hook told", func() { edit(f) })
			}
		}
	})
}

// caught runs fn, the work what beside the hooks: a panic of it does not end the door, and Broke gets it.
func (m *Missed) caught(what string, fn func()) error {
	err := host.Caught(fn)
	if err != nil && m != nil && m.Broke != nil {
		m.Broke(what, err)
	}
	return err
}
