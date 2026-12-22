package bridgehead

import "sync"

// Missed counts the tool calls that passed with no verdict (DEC-U84: SE never stalls the agent), so that the person
// sees them. The bridgehead adds a call whose ask got no answer. A call made while no daemon ran is only in the
// transcript of its session: the count finds it there when the session's next event arrives.
type Missed struct {
	// Tell gets the count each time it grows.
	Tell func(n int)
	// Read counts the calls of a transcript from an offset on, and gives the next offset (harness.Unanswered).
	Read func(path string, from int64) (n int, next int64, err error)

	mu   sync.Mutex
	n    int
	read map[string]int64 // by transcript: the offset of the next read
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

// scan reads what is new in the transcript, for an event of its session: at the first event the daemon gets of the
// session, and at each event that is no tool call. A tool call waits for its answer, so it reads nothing more.
func (m *Missed) scan(transcript, event string) {
	if m == nil || m.Read == nil || transcript == "" {
		return
	}
	m.mu.Lock()
	from, seen := m.read[transcript]
	if seen && event == "PreToolUse" {
		m.mu.Unlock()
		return
	}
	if m.read == nil {
		m.read = map[string]int64{}
	}
	m.read[transcript] = from
	n, next, err := m.Read(transcript, from)
	if err == nil {
		m.read[transcript] = next
	}
	m.mu.Unlock()
	m.add(n)
}
