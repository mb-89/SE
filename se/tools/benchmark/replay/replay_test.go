package replay

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/hub"
	"se/internal/io/clock"
	selog "se/internal/log"
	"se/internal/msg"
)

// The element tests of BM1.1 (ch7/i2/packages/BM1.1.md, P1 to P7). Each runs in memory: the recording is a map
// file system, the clocks are fakes, the hub is the static router of HUB1.3.

// at is the fake time of the tests.
var at = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

// events gives AB1.2's recorded session (B10): three tool calls, toolu_1 (Bash "git status"), toolu_2
// (ToolSearch) and toolu_3 (mcp__se__se_ping), among eleven other hook events.
func events(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("../../../internal/agent/bridgehead/testdata/session.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// logOf gives a session log of s-41 in the format se-log/1 with the lines given (time, source, kind, text).
func logOf(lines ...[4]string) string {
	var b strings.Builder
	b.WriteString("# format: se-log/1\n")
	for _, l := range lines {
		b.WriteString(l[0] + "\ts-41\t" + l[1] + "\t" + l[2] + "\t" + l[3] + "\n")
	}
	return b.String()
}

// recording gives the recording folder of the session with the log file given.
func recording(t *testing.T, log string) fstest.MapFS {
	t.Helper()
	return fstest.MapFS{"events.jsonl": {Data: events(t)}, "s-41.log": {Data: []byte(log)}}
}

// sentinel gives a responder of sentinel/check that refuses each tool in refuse by the rule, and allows the rest.
func sentinel(rule string, refuse ...string) Responder {
	return func(b *hub.Bus) (func(), error) {
		p, err := b.Port("sentinel") // the responder of sentinel/check in the wiring
		if err != nil {
			return nil, err
		}
		return p.Answer("sentinel/check", func(ask msg.Message) ([]msg.Message, error) {
			a := ask.(*msg.Action)
			for _, r := range refuse {
				if a.Tool == r {
					return []msg.Message{&msg.Verdict{Type: "verdict", V: 1, Cause: "the rule refuses " + r,
						Expectation: "no " + r, Remedy: "do without " + r, Reason: "a test", Rule: rule}}, nil
				}
			}
			return []msg.Message{&msg.Verdict{Type: "verdict", V: 1, Allow: true, Reason: "no rule objects"}}, nil
		})
	}
}

// steps is a clock that moves by the next of its steps between the start and the end of each hook call: each
// second Now moves it. The replay reads the clock twice per hook call.
type steps struct {
	*clock.Fake
	d []time.Duration
	n int
}

func (s *steps) Now() time.Time {
	s.n++
	if s.n%2 == 0 {
		d := 10 * time.Millisecond
		if k := s.n/2 - 1; k < len(s.d) {
			d = s.d[k]
		}
		s.Fake.Advance(d)
	}
	return s.Fake.Now()
}

// options gives the options of a test replay: fake clocks, a fake log stream, version 0.4.0.
func options(rs ...Responder) (Options, hub.Stream) {
	conn := hub.NewStatic(clock.NewFake(at)).Conn()
	store, err := selog.OpenStream(conn, "replay")
	if err != nil {
		panic(err)
	}
	return Options{Clock: &steps{Fake: clock.NewFake(at)}, BusClock: clock.NewFake(at), Store: store,
		Version: "0.4.0", Responders: rs}, store
}

// replay runs the recording with o and gives the report; it fails the test on an error.
func replay(t *testing.T, fsys fstest.MapFS, o Options) *Report {
	t.Helper()
	rec, err := Load(fsys)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	r, err := Run(rec, o)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return r
}

// The refusal of the recorded call toolu_2, as the sentinel logs it (B4): the name of the rule and the action.
const refusedToolSearch = `test.rule ToolSearch`

// P1 (the card): the recorded session with its log replays with the same verdicts; exit 0. The log records one
// refusal, and today's sentinel refuses the same call; an allowed call has no line.
func TestSameVerdicts(t *testing.T) {
	log := logOf(
		[4]string{"2026-12-14T09:12:03.120Z", "agent", "operation", "session start"},
		[4]string{"2026-12-14T09:12:05.000Z", "process", "finding", refusedToolSearch},
		[4]string{"2026-12-14T09:12:06.000Z", "settings", "finding", "chk-002"},
	)
	o, store := options(sentinel("test.rule", "ToolSearch"))
	r := replay(t, recording(t, log), o)
	if len(r.Differences) != 0 || r.Code() != 0 {
		t.Errorf("differences %+v, exit %d; want none and exit 0", r.Differences, r.Code())
	}
	if r.ToolCalls != 3 || r.Refused.Recorded != 1 || r.Refused.Today != 1 || r.Unwatched {
		t.Errorf("tool calls %d, refused %+v, unwatched %v; want 3, 1 and 1, false", r.ToolCalls, r.Refused, r.Unwatched)
	}
	if r.Events != 14 {
		t.Errorf("events %d; want the 14 of the recording", r.Events)
	}
	// B9: one log/append line records the replay, as an operation.
	var f string
	_ = store.Read(selog.Subject("replay-s-41"), func(l string) error { f += l + "\n"; return nil })
	if n := strings.Count(f, "\toperation\t"); n != 1 || !strings.Contains(f, "replay of s-41") {
		t.Errorf("the replay's log: %q; want one operation line that names the replay of s-41", f)
	}
}

// P2: a log that records a refusal where today's SE allows gives one difference with the tool call's place, the old
// and the new verdict; exit 1.
func TestChangedVerdictIsADifference(t *testing.T) {
	log := logOf([4]string{"2026-12-14T09:12:05.000Z", "process", "finding", refusedToolSearch})
	o, _ := options(sentinel("test.rule"))
	r := replay(t, recording(t, log), o)
	if len(r.Differences) != 1 || r.Code() != 1 {
		t.Fatalf("differences %+v, exit %d; want one and exit 1", r.Differences, r.Code())
	}
	d := r.Differences[0]
	if d.Call != 2 || d.ToolUse != "toolu_2" || d.Tool != "ToolSearch" || d.Recorded != "refused by test.rule" ||
		d.Today != "allowed" {
		t.Errorf("the difference %+v; want call 2, toolu_2, ToolSearch, refused by test.rule, allowed", d)
	}
}

// P3: a call that passed in the session because its rule was switched off passes in the replay too. Today's sentinel refuses
// ToolSearch and the ping; the session refused ToolSearch, and the ping passed with the rule off. A warning is no refusal.
func TestOverrideReplayed(t *testing.T) {
	refusal := [4]string{"2026-12-14T09:12:05.000Z", "sentinel", "finding", refusedToolSearch}
	warned := [4]string{"2026-12-14T09:12:20.000Z", "sentinel", "finding", "test.rule (warn) mcp__se__se_ping"}
	for _, text := range []string{"test.rule mcp__se__se_ping", "test.rule (ping: the ping is safe) mcp__se__se_ping"} {
		o, _ := options(sentinel("test.rule", "ToolSearch", "mcp__se__se_ping"))
		off := [4]string{"2026-12-14T09:12:30.000Z", "sentinel", "override", text}
		if r := replay(t, recording(t, logOf(refusal, off)), o); len(r.Differences) != 0 || r.Overrides != 1 || r.Code() != 0 {
			t.Errorf("with the override %q: differences %+v, %d overrides, exit %d; want none, 1 and 0", text, r.Differences, r.Overrides, r.Code())
		}
	}
	for _, log := range []string{logOf(refusal), logOf(refusal, warned)} {
		o, _ := options(sentinel("test.rule", "ToolSearch", "mcp__se__se_ping"))
		r := replay(t, recording(t, log), o)
		if len(r.Differences) != 1 || r.Differences[0].ToolUse != "toolu_3" || r.Differences[0].Today != "refused by test.rule" {
			t.Errorf("without the override: differences %+v; want toolu_3, refused by test.rule today", r.Differences)
		}
	}
}

// P4: with nothing that answers sentinel/check, the report's first line says so, and the report says what it cannot see.
func TestNoSentinelIsReported(t *testing.T) {
	o, _ := options()
	r := replay(t, recording(t, logOf()), o)
	if !r.Unwatched {
		t.Errorf("unwatched %v; want true", r.Unwatched)
	}
	first, _, _ := strings.Cut(string(r.YAML()), "\n")
	if !strings.HasPrefix(first, "# ") || !strings.Contains(first, "no sentinel answered") {
		t.Errorf("the first line %q; want a comment that says no sentinel answered", first)
	}
	if len(r.CannotSee) == 0 || !strings.Contains(strings.ToLower(strings.Join(r.CannotSee, " ")), "no model") {
		t.Errorf("cannot_see %q; want the limits of the replay, no model among them", r.CannotSee)
	}
	if !strings.Contains(strings.ToLower(strings.Join(r.Found, " ")), "no sentinel") {
		t.Errorf("found %q; want a line that says no sentinel answered", r.Found)
	}
}

// P5: with a fake clock that gives 60 ms for one call, the report shows one call over the 50 ms budget, and the
// median and maximum.
func TestTimesAgainstBudget(t *testing.T) {
	o, _ := options(sentinel("test.rule"))
	s := o.Clock.(*steps)
	s.d = make([]time.Duration, 14)
	for i := range s.d {
		s.d[i] = 10 * time.Millisecond
	}
	s.d[5] = 60 * time.Millisecond // the sixth event: the PreToolUse of ToolSearch
	r := replay(t, recording(t, logOf()), o)
	pt, ok := r.Times["pre-tool"]
	if !ok {
		t.Fatalf("times %+v; want the kind pre-tool", r.Times)
	}
	if pt.Count != 3 || pt.MedianMS != 10 || pt.MaxMS != 60 || pt.OverBudget != 1 {
		t.Errorf("pre-tool %+v; want 3 calls, median 10, max 60, 1 over budget", pt)
	}
	if len(r.Slow) != 1 || r.Slow[0].Event != 6 || r.Slow[0].MS != 60 {
		t.Errorf("slow %+v; want event 6 at 60 ms", r.Slow)
	}
	if r.Code() != 0 {
		t.Errorf("exit %d; want 0: over budget is not a failure (B8)", r.Code())
	}
	if !strings.Contains(strings.Join(r.Found, " "), "over the 50 ms budget") {
		t.Errorf("found %q; want a line about the call over budget", r.Found)
	}
}

// P6: the report parses as replay/1 and names the version and the session.
func TestReportFormat(t *testing.T) {
	o, _ := options(sentinel("test.rule"))
	r := replay(t, recording(t, logOf()), o)
	var m map[string]any
	if err := yaml.Unmarshal(r.YAML(), &m); err != nil {
		t.Fatalf("the report is no YAML: %v\n%s", err, r.YAML())
	}
	if m["format"] != "replay/1" || m["version"] != "0.4.0" || m["session"] != "s-41" {
		t.Errorf("format %v, version %v, session %v; want replay/1, 0.4.0, s-41", m["format"], m["version"], m["session"])
	}
	for _, k := range []string{"found", "cannot_see", "events", "tool_calls", "differences", "budget_ms", "times"} {
		if _, ok := m[k]; !ok {
			t.Errorf("the report has no %s:\n%s", k, r.YAML())
		}
	}
}

// P7: a missing events.jsonl, an unreadable event line, or a missing log is refused with cause, expectation and
// remedy; exit 2.
func TestBadRecording(t *testing.T) {
	ok := recording(t, logOf())
	for name, fsys := range map[string]fstest.MapFS{
		"no events":    {"s-41.log": ok["s-41.log"]},
		"a bad line":   {"events.jsonl": {Data: append(events(t), []byte("{\"hook_event_name\": \n")...)}, "s-41.log": ok["s-41.log"]},
		"no log":       {"events.jsonl": ok["events.jsonl"]},
		"empty events": {"events.jsonl": {Data: []byte("\n")}, "s-41.log": ok["s-41.log"]},
	} {
		o, _ := options()
		var out, errs bytes.Buffer
		code := Command(fsys, o, &out, &errs)
		if code != 2 || out.Len() != 0 {
			t.Errorf("%s: exit %d, stdout %q; want exit 2 and no report", name, code, out.String())
		}
		e := errs.String()
		if !strings.Contains(e, "cause:") || !strings.Contains(e, "expected:") || !strings.Contains(e, "remedy:") {
			t.Errorf("%s: stderr %q; want cause, expected and remedy", name, e)
		}
	}
	o, _ := options(sentinel("test.rule"))
	var out, errs bytes.Buffer
	if code := Command(ok, o, &out, &errs); code != 0 || !strings.HasPrefix(out.String(), "format: replay/1") {
		t.Errorf("a good recording: exit %d, stdout %q, stderr %q; want exit 0 and the report", code, out.String(), errs.String())
	}
}
