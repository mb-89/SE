package agent

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/msg"
	"se/internal/msg/kit"
)

// The tests of AB2.4 (ch7/i2/packages/AB2.4.md). The transcript in testdata is made by hand in the shape of
// Claude Code's JSONL, with made-up content (T9).

func fixture(t *testing.T, name string) []string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n")
}

func read(t *testing.T, lines []string) ([]Entry, []Skip) {
	t.Helper()
	es, skips, err := Read("claude", lines)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return es, skips
}

// mark is a log line of the session at the time hh:mm:ss of the fixture's day, in step (empty: no step).
func mark(clock, step string) *msg.Log {
	return &msg.Log{Stamp: msg.Stamp{At: "2026-01-01T" + clock + ".000Z", Source: "work"}, Session: "s-1",
		Kind: "operation", Text: "a line", Step: step}
}

func at(clock string) time.Time {
	t, _ := time.Parse(time.RFC3339, "2026-01-01T"+clock+"Z")
	return t
}

// T-1, the card: a recorded transcript gives each step's time and tokens.
func TestRecordedTranscriptGivesStepTimeAndTokens(t *testing.T) {
	es, skips := read(t, fixture(t, "three-steps.jsonl"))
	if len(skips) != 0 {
		t.Errorf("skips = %v, want none (an unknown entry kind is skipped silently)", skips)
	}
	marks := []*msg.Log{
		mark("10:00:00", "7.1"), mark("10:00:40", "7.1"), mark("10:00:50", ""),
		mark("10:01:00", "7.2"), mark("10:03:00", "7.3"),
	}
	got := PerStep(es, marks)
	want := []StepCost{
		{Step: "7.1", Start: at("10:00:00"), End: at("10:01:00"), Duration: time.Minute,
			Usage: Usage{10, 20, 100, 1000}, Calls: []Call{{Tool: "Bash", Command: "go test ./..."}}},
		{Step: "7.2", Start: at("10:01:00"), End: at("10:03:00"), Duration: 2 * time.Minute,
			Usage: Usage{8, 57, 0, 4100}, Calls: []Call{{Tool: "Edit", Path: "se/example.go"}}},
		{Step: "7.3", Start: at("10:03:00"), End: at("10:04:00"), Duration: time.Minute,
			Usage: Usage{1, 2, 3, 4}, Calls: []Call{{Tool: "PowerShell", Command: "Get-ChildItem"}}},
	}
	if len(got) != len(want) {
		t.Fatalf("PerStep gives %d steps, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Step != w.Step || !g.Start.Equal(w.Start) || !g.End.Equal(w.End) || g.Duration != w.Duration ||
			g.Usage != w.Usage || !slices.Equal(g.Calls, w.Calls) {
			t.Errorf("step %d = %+v, want %+v", i, g, w)
		}
	}
	if n := got[1].Usage.Tokens(); n != 8+57+0+4100 {
		t.Errorf("tokens of step 7.2 = %d, want %d", n, 8+57+4100)
	}
}

// T-2: Claude Code writes one line per content block of a message, each with the message's usage.
func TestUsageCountedOncePerMessage(t *testing.T) {
	line := func(clock, text string) string {
		return `{"type":"assistant","timestamp":"2026-01-01T` + clock + `.000Z","message":{"id":"msg_x",` +
			`"content":[{"type":"text","text":"` + text + `"}],"usage":{"input_tokens":4,"output_tokens":6,` +
			`"cache_creation_input_tokens":10,"cache_read_input_tokens":300}}}`
	}
	es, _ := read(t, []string{line("10:00:01", "one"), line("10:00:02", "two"), line("10:00:03", "three")})
	var sum Usage
	for _, e := range es {
		sum.Input += e.Usage.Input
		sum.Output += e.Usage.Output
		sum.CacheWrite += e.Usage.CacheWrite
		sum.CacheRead += e.Usage.CacheRead
	}
	if want := (Usage{4, 6, 10, 300}); sum != want {
		t.Errorf("usage over the entries = %+v, want %+v (once per message)", sum, want)
	}
	if len(es) != 3 {
		t.Errorf("entries = %d, want 3", len(es))
	}
}

// T-3: a shell call gives its command; a file tool gives its path.
func TestToolCallsWithCommand(t *testing.T) {
	es, _ := read(t, []string{`{"type":"assistant","timestamp":"2026-01-01T10:00:01.000Z","message":{"id":"m",` +
		`"content":[{"type":"tool_use","name":"Bash","input":{"command":"git status"}},` +
		`{"type":"tool_use","name":"PowerShell","input":{"command":"Get-Item ."}},` +
		`{"type":"tool_use","name":"Read","input":{"file_path":"docs/a.md"}},` +
		`{"type":"tool_use","name":"Grep","input":{"pattern":"x"}}]}}`})
	if len(es) != 1 {
		t.Fatalf("entries = %d, want 1", len(es))
	}
	want := []Call{{Tool: "Bash", Command: "git status"}, {Tool: "PowerShell", Command: "Get-Item ."},
		{Tool: "Read", Path: "docs/a.md"}, {Tool: "Grep"}}
	if !slices.Equal(es[0].Calls, want) {
		t.Errorf("calls = %+v, want %+v", es[0].Calls, want)
	}
	if es[0].Kind != "assistant" || es[0].Line != 1 {
		t.Errorf("entry = kind %q line %d, want assistant line 1", es[0].Kind, es[0].Line)
	}
}

// T-4: a line that is not JSON and one with no time are named with their line numbers.
func TestBadLinesNamed(t *testing.T) {
	es, skips := read(t, []string{
		`{"type":"user","timestamp":"2026-01-01T10:00:01.000Z","message":{"content":"hi"}}`,
		`{"type":"assistant","timestamp":"2026-01-01T10:00:0`,
		`{"type":"assistant","message":{"id":"m","content":[]}}`,
		`{"type":"summary","summary":"an unknown kind is skipped silently"}`,
	})
	if len(es) != 1 {
		t.Errorf("entries = %d, want 1", len(es))
	}
	var lines []int
	for _, s := range skips {
		lines = append(lines, s.Line)
		if s.Why == "" {
			t.Errorf("skip of line %d has no reason", s.Line)
		}
	}
	if !slices.Equal(lines, []int{2, 3}) {
		t.Errorf("skipped lines = %v, want [2 3]", lines)
	}
}

// T-5: entries before the first mark count under step "-".
func TestEntriesBeforeFirstMark(t *testing.T) {
	es, _ := read(t, []string{
		`{"type":"assistant","timestamp":"2026-01-01T09:59:00.000Z","message":{"id":"a","content":[],"usage":{"input_tokens":1,"output_tokens":1}}}`,
		`{"type":"assistant","timestamp":"2026-01-01T10:00:30.000Z","message":{"id":"b","content":[],"usage":{"input_tokens":2,"output_tokens":2}}}`,
	})
	got := PerStep(es, []*msg.Log{mark("10:00:00", "1")})
	if len(got) != 2 {
		t.Fatalf("PerStep gives %d steps, want 2: %+v", len(got), got)
	}
	if g := got[0]; g.Step != "-" || !g.Start.Equal(at("09:59:00")) || !g.End.Equal(at("10:00:00")) ||
		g.Usage != (Usage{Input: 1, Output: 1}) {
		t.Errorf("first step = %+v, want step - from 09:59:00 to 10:00:00 with 1 in and 1 out", g)
	}
	if g := got[1]; g.Step != "1" || g.Usage != (Usage{Input: 2, Output: 2}) || g.Duration != 30*time.Second {
		t.Errorf("second step = %+v, want step 1 of 30s with 2 in and 2 out", g)
	}
}

// T-6: each line of LogLines meets #Log (kit check).
func TestLogLinesMeetTheKit(t *testing.T) {
	es, _ := read(t, fixture(t, "three-steps.jsonl"))
	costs := PerStep(es, []*msg.Log{mark("10:00:00", "7.1"), mark("10:01:00", "7.2"), mark("10:03:00", "7.3")})
	lines := LogLines("s-1", costs)
	if len(lines) != 3 {
		t.Fatalf("LogLines gives %d lines, want 3", len(lines))
	}
	for i, l := range lines {
		if l.Kind != "operation" || l.Step != costs[i].Step || l.Tokens == nil || *l.Tokens != costs[i].Usage.Tokens() ||
			l.Text != "tokens of step "+costs[i].Step {
			t.Errorf("line %d = %+v, want an operation of step %s with %d tokens", i, l, costs[i].Step,
				costs[i].Usage.Tokens())
		}
		kit.Sends(t, l, "log/an-operation.yaml")
	}
}

// T-7: only Claude Code's transcript is read (T8); another harness is refused with Q5.
func TestOtherHarnessRefused(t *testing.T) {
	_, _, err := Read("copilot", []string{`{}`})
	r := kit.Refused(t, err)
	if r != nil && !strings.Contains(r.Cause, "copilot") {
		t.Errorf("cause %q does not name the harness", r.Cause)
	}
}
