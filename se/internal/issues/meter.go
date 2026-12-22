package issues

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// GitHub counts the calls of one account together, so who spends them must be known (VC3.4). Each door counts in a Meter:
// the forge door counts each answer of GitHub, and the guard counts each command of an agent that asks GitHub.

// Rate is the rate limit of the account as GitHub reported it last; At is zero while it did not.
type Rate struct {
	Limit, Remaining, Used int
	At                     time.Time
}

// Call is one call to GitHub: who made it, by which way (forge, gh, curl), whether the door saw GitHub's
// answer, sent the ETag of an answer that it has, and got a 304, which costs nothing. The guard sees a command before it
// runs, and no answer. Repeats says that the call is a command that makes more calls
// than one: a loop, or all pages of a list. Rate is zero when the answer reported none.
type Call struct {
	Caller, Way                          string
	Answered, Conditional, Free, Repeats bool
	Rate                                 Rate
}

// count is what a Meter keeps of one caller and way.
type count struct{ calls, answered, conditional, free, repeats int }

func (c *count) add(o count) {
	c.calls, c.answered, c.conditional, c.free, c.repeats = c.calls+o.calls, c.answered+o.answered, c.conditional+o.conditional, c.free+o.free, c.repeats+o.repeats
}

// Meter counts the calls of the last hour, by the minute, the caller and the way. It is safe for many callers at once.
type Meter struct {
	now     func() time.Time
	mu      sync.Mutex
	minutes map[int64]map[[2]string]count // by the minute: by the caller and the way
	rate    Rate
}

// NewMeter gives an empty meter on the clock now.
func NewMeter(now func() time.Time) *Meter {
	return &Meter{now: now, minutes: map[int64]map[[2]string]count{}}
}

// hour is the number of minutes that a Meter counts.
const hour = 60

// Add counts one call. What is older than an hour goes.
func (m *Meter) Add(c Call) {
	m.mu.Lock()
	defer m.mu.Unlock()
	at := m.now()
	minute := at.Unix() / 60
	for old := range m.minutes {
		if old <= minute-hour {
			delete(m.minutes, old)
		}
	}
	if m.minutes[minute] == nil {
		m.minutes[minute] = map[[2]string]count{}
	}
	k, one := [2]string{c.Caller, c.Way}, count{calls: 1}
	for n, is := range map[*int]bool{&one.answered: c.Answered, &one.conditional: c.Conditional, &one.free: c.Free, &one.repeats: c.Repeats} {
		if is {
			*n = 1
		}
	}
	had := m.minutes[minute][k]
	had.add(one)
	m.minutes[minute][k] = had
	if c.Rate != (Rate{}) {
		m.rate = c.Rate
		m.rate.At = at
	}
}

// Text gives the calls of the last hour: a line with the sum, and one for each caller, the one with the most calls first.
func (m *Meter) Text() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now().Unix() / 60
	var all count
	by, ways := map[string]count{}, map[string]map[string]int{}
	for minute, calls := range m.minutes {
		if minute <= now-hour {
			continue
		}
		for k, c := range calls {
			sum := by[k[0]]
			sum.add(c)
			by[k[0]] = sum
			all.add(c)
			if ways[k[0]] == nil {
				ways[k[0]] = map[string]int{}
			}
			ways[k[0]][k[1]] += c.calls
		}
	}
	rate := "rate not reported"
	if !m.rate.At.IsZero() {
		rate = fmt.Sprintf("rate left %d of %d (used %d) at %s", m.rate.Remaining, m.rate.Limit, m.rate.Used, m.rate.At.Format("15:04"))
	}
	lines := []string{"GitHub, last hour: " + all.String() + "; " + rate}
	for _, who := range most(by, func(c count) int { return c.calls }) {
		var parts []string
		for _, w := range most(ways[who], func(n int) int { return n }) {
			parts = append(parts, fmt.Sprintf("%s %d", w, ways[who][w]))
		}
		lines = append(lines, "  "+who+": "+by[who].String()+" ("+strings.Join(parts, ", ")+")")
	}
	return strings.Join(lines, "\n")
}

// String gives "120 calls, 80 conditional, 75 free (304), 45 paid", and how many of them make more calls than one. What
// was free is said only of the calls whose answer a door saw.
func (c count) String() string {
	s := fmt.Sprintf("%d calls", c.calls)
	if c.calls == 1 {
		s = "1 call"
	}
	if c.answered < c.calls && c.answered > 0 {
		s += fmt.Sprintf("; %d with a known answer:", c.answered)
	} else if c.answered > 0 {
		s += ","
	}
	if c.answered > 0 {
		s += fmt.Sprintf(" %d conditional, %d free (304), %d paid", c.conditional, c.free, c.answered-c.free)
	}
	if c.repeats > 0 {
		s += fmt.Sprintf("; %d of them in a loop or for all pages, so GitHub got more", c.repeats)
	}
	return s
}

// most gives the keys of m, the one with the highest number first.
func most[T any](m map[string]T, n func(T) int) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b string) int { return cmp.Or(n(m[b])-n(m[a]), strings.Compare(a, b)) })
	return out
}
