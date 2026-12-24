package wild

import (
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
)

// odd gives pieces that are no part of a sound file, or mean another thing than they look.
func odd() []string {
	return []string{"null", "~", "[]", "{}", "[", "{", "]", "}", "&a [*a]", "&a", "*a", "<<: *a\n", "!!binary x", "!!float x", ".nan", "-.inf", "1e999", "99999999999999999999999",
		"-1", "0", "\x00", "\xff\xfe", "\ufeff", "\u2028", "'", `"`, "`", "```", "~~~", "|", "|\n", ">-\n", "---\n", "...\n", "- ", "#", "$(", "${", "<<E\n", "@'", "..", "/", `\`, "[[", "]]", "%", "%!s", "true",
		"2026-13-45", "? ", ": ", ":", "\t", "\r\n", "\r", "\n", " ", ",", "^", "(", ")", "*", "+", "=", ";", "&&", "é", "\U0010ffff", "\\u0000", "\\ud800"}
}

// Bent gives s with one to four faults at any place: a part cut out, said again or taken from elsewhere, an odd piece put in or in place of a word.
func (m *Maker) Bent(s string) string {
	for range 1 + m.IntN(4) {
		at := m.IntN(len(s) + 1)
		to := min(len(s), at+m.IntN(1+m.IntN(40)))
		switch m.IntN(7) {
		case 0:
			s = s[:at]
		case 1:
			s = s[:at] + s[to:]
		case 2:
			s = s[:to] + strings.Repeat(s[at:to], 1+m.IntN(3)) + s[to:]
		case 3:
			from := m.IntN(len(s) + 1)
			s = s[:at] + s[from:min(len(s), from+m.IntN(60))] + s[to:]
		case 4:
			s = m.Form(s)
		default:
			o := odd()
			s = s[:at] + o[m.IntN(len(o))] + s[to:]
		}
	}
	return s
}

// Bytes gives fn n bent forms of the samples, for a reader of what comes from outside: a text at which it breaks is named, and the test ends.
func Bytes(t *testing.T, seed uint64, n int, samples []string, fn func(s string)) {
	t.Helper()
	m, s := New(seed), ""
	defer func() {
		if broke := recover(); broke != nil {
			t.Errorf("%v\non %.2000q\n%s", broke, s, debug.Stack())
		}
	}()
	for i := range n {
		s = m.Bent(samples[i%len(samples)])
		fn(s)
	}
}

// Takes gives the megabytes that fn asks for, all that it gave back included. Work that grows faster than its text shows in it, and no
// clock is read.
func Takes(fn func()) uint64 {
	var was, is runtime.MemStats
	runtime.ReadMemStats(&was)
	fn()
	runtime.ReadMemStats(&is)
	return (is.TotalAlloc - was.TotalAlloc) >> 20
}
