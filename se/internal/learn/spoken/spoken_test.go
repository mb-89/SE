package spoken

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// F22.b: what "heeded" means, for a form of a command and for a finding in a file.
func TestWhatBecomesOfAWarning(t *testing.T) {
	warn := func(turn int) Line {
		return Line{Session: "s", Kind: Warning, Rule: "shell.nested", Thing: "bash -c", Turn: turn}
	}
	other := func(turn int) Line { return Line{Session: "s", Kind: Warning, Rule: "tests.direct", Turn: turn} }
	open := func(turn int, p string) Line {
		return Line{Session: "s", Kind: Finding, Rule: "chk-031", Thing: p, Turn: turn}
	}
	closed := func(turn int, p, how string) Line {
		return Line{Session: "s", Kind: Closed, Rule: "chk-031", Thing: p, Turn: turn, How: how}
	}
	end := func(turn int) Line { return Line{Session: "s", Kind: End, Turn: turn} }
	for _, c := range []struct {
		name  string
		lines []Line
		want  string // given heeded ignored off not-known, turns
	}{
		{"once, and ten turns after it", []Line{warn(3), end(13)}, "1 1 0 0 0 [0]"},
		{"once, and the end before that", []Line{warn(3), end(12)}, "1 0 0 0 1 []"},
		{"three times, then no more", []Line{warn(1), warn(3), warn(6), end(20)}, "1 1 0 0 0 [5]"},
		{"again and again to the end", []Line{warn(1), warn(3), warn(6), end(8)}, "1 0 1 0 0 []"},
		{"again after eleven turns is a new one", []Line{warn(1), warn(12), end(30)}, "2 2 0 0 0 [0 0]"},
		{"settled by the line of another rule", []Line{warn(1), other(12)}, "1 1 0 0 0 [0]"},
		{"no end", []Line{warn(1)}, "1 0 0 0 1 []"},
		{"twice in one turn", []Line{warn(1), warn(1), end(2)}, "1 0 0 0 1 []"},
		{"a new daemon", []Line{warn(9), warn(1), end(20)}, "2 1 0 0 1 [0]"},
		{"a finding that closes", []Line{open(2, "a"), closed(5, "a", Fixed), end(9)}, "1 1 0 0 0 [3]"},
		{"a finding with its rule off", []Line{open(2, "a"), closed(5, "a", Off), end(9)}, "1 0 0 1 0 []"},
		{"a finding that stays", []Line{open(2, "a"), open(2, "b"), closed(3, "b", Fixed), end(9)}, "2 1 1 0 0 [1]"},
		{"a finding with no end", []Line{open(2, "a")}, "1 0 0 0 1 []"},
	} {
		r := Table(c.lines)
		i := slices.IndexFunc(r, func(r Row) bool { return r.Rule != "tests.direct" })
		if i < 0 {
			t.Errorf("%s: no row", c.name)
			continue
		}
		if got := fmt.Sprint(r[i].Given, r[i].Heeded, r[i].Ignored, r[i].Off, r[i].NotKnown, r[i].Turns); got != c.want {
			t.Errorf("%s: %s; want %s", c.name, got, c.want)
		}
	}
}

// The most ignored rule comes first, a session counts as one agent, and the share leaves out what nobody knows.
func TestTheTable(t *testing.T) {
	var lines []Line
	say := func(session, rule string, turns ...int) {
		for _, n := range turns {
			lines = append(lines, Line{Session: session, Kind: Warning, Rule: rule, Turn: n})
		}
	}
	say("a", "x", 1, 2, 4)
	lines = append(lines, Line{Session: "a", Kind: End, Turn: 5})
	say("b", "y", 1)
	lines = append(lines, Line{Session: "b", Kind: End, Turn: 30})
	say("c", "y", 1, 5)
	lines = append(lines, Line{Session: "c", Kind: End, Turn: 30})
	rows := Table(lines)
	if len(rows) != 2 || rows[0].Rule != "x" || rows[1].Agents != 2 {
		t.Fatalf("%+v", rows)
	}
	if middle, most := rows[1].Middle(); middle != 4 || most != 4 {
		t.Errorf("turns %d, %d", middle, most)
	}
	if part, ok := Part(rows); !ok || part < 0.66 || part > 0.67 {
		t.Errorf("heeded %v %v", part, ok)
	}
	if _, ok := Part(nil); ok {
		t.Error("a share of nothing")
	}
}

func TestLinesComeBack(t *testing.T) {
	a := Line{At: "2026-12-08T00:00:00Z", Session: "s", Kind: Refusal, Rule: "git.force-push", Thing: "git push --force", Turn: 3, Call: 7}
	b := a
	b.At = "2026-12-10T00:00:00Z"
	got := Read([]byte(strings.Join([]string{a.Text(), "no line", b.Text(), ""}, "\n")))
	if !slices.Equal(got, []Line{a, b}) {
		t.Fatalf("%+v", got)
	}
	now, before := Since(got, time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	if len(now) != 1 || len(before) != 1 || now[0] != b {
		t.Errorf("since: %+v, before: %+v", now, before)
	}
}
