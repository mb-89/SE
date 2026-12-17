package retro

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// recorded reads the recorded session log of testdata.
func recorded(t *testing.T) []*msg.Log {
	t.Helper()
	b, err := os.ReadFile("testdata/session-s-41.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var raws []map[string]any
	if err := yaml.Unmarshal(b, &raws); err != nil {
		t.Fatal(err)
	}
	var out []*msg.Log
	for _, r := range raws {
		j, _ := json.Marshal(r)
		m, err := msg.Decode(j)
		if err != nil {
			t.Fatalf("a line of the recorded log: %v", err)
		}
		out = append(out, m.(*msg.Log))
	}
	return out
}

// byStep gives the measures by step.
func byStep(ms []StepMeasure) map[string]StepMeasure {
	out := map[string]StepMeasure{}
	for _, m := range ms {
		out[m.Step] = m
	}
	return out
}

// M-T1, the card: a recorded session gives its measures.
func TestRecordedSessionGivesMeasures(t *testing.T) {
	ms := Measure(recorded(t))
	if len(ms) != 3 {
		t.Fatalf("the measures: %+v; want three steps", ms)
	}
	if got := []string{ms[0].Step, ms[1].Step, ms[2].Step}; !slices.Equal(got, []string{"3.1", "3.2", "3.3"}) {
		t.Errorf("the steps %v; want 3.1, 3.2, 3.3 in order", got)
	}
	s := byStep(ms)
	want := map[string]struct {
		d      time.Duration
		cmds   []string
		tokens int
	}{
		"3.1": {5 * time.Minute, []string{"se status", "/se:check"}, 1000},
		"3.2": {25 * time.Minute, []string{"se push"}, 5000},
		"3.3": {10 * time.Minute, []string{"se test"}, -1},
	}
	for step, w := range want {
		m := s[step]
		if m.Duration != w.d || !slices.Equal(m.Commands, w.cmds) || m.Tokens != w.tokens || m.Runs != 1 ||
			m.Session != "s-41" {
			t.Errorf("step %s: %+v; want %v, %v, tokens %d, one run of s-41", step, m, w.d, w.cmds, w.tokens)
		}
	}
	if s["3.1"].Start.Format(time.RFC3339) != "2026-12-14T09:00:00Z" || s["3.3"].End.Format(time.RFC3339) !=
		"2026-12-14T09:40:00Z" {
		t.Errorf("start of 3.1 %v, end of 3.3 %v", s["3.1"].Start, s["3.3"].End)
	}
}

// M-T2: a step that comes back counts two runs, with their times added.
func TestStepComingBackCountsTwoRuns(t *testing.T) {
	line := func(at, step, text string) *msg.Log {
		return &msg.Log{Stamp: msg.Stamp{At: at}, Session: "s-41", Kind: "operation", Text: text, Step: step}
	}
	ms := Measure([]*msg.Log{
		line("2026-12-14T09:00:00.000Z", "3.1", "se status"),
		line("2026-12-14T09:10:00.000Z", "3.2", "se push"),
		line("2026-12-14T09:15:00.000Z", "3.1", "se check"),
		line("2026-12-14T09:18:00.000Z", "3.1", "edit"),
	})
	s := byStep(ms)
	if m := s["3.1"]; m.Runs != 2 || m.Duration != 13*time.Minute || !slices.Equal(m.Commands, []string{"se status",
		"se check"}) {
		t.Errorf("step 3.1: %+v; want 2 runs, 13m, two commands", m)
	}
	if m := s["3.2"]; m.Runs != 1 || m.Duration != 5*time.Minute {
		t.Errorf("step 3.2: %+v; want one run of 5m", m)
	}
}

// M-T3: no token line: tokens unknown (-1), never 0.
func TestNoTokenLineTokensUnknown(t *testing.T) {
	s := byStep(Measure(recorded(t)))
	if s["3.3"].Tokens != -1 {
		t.Errorf("tokens of 3.3: %d; want -1 (unknown)", s["3.3"].Tokens)
	}
	zero := 0
	ms := Measure([]*msg.Log{
		{Stamp: msg.Stamp{At: "2026-12-14T09:00:00.000Z"}, Session: "s-41", Kind: "operation", Text: "se status", Step: "3.1"},
		{Stamp: msg.Stamp{At: "2026-12-14T09:01:00.000Z"}, Session: "s-41", Kind: "operation", Text: "tokens of step 3.1",
			Step: "3.1", Tokens: &zero},
	})
	if len(ms) != 1 || ms[0].Tokens != 0 {
		t.Errorf("a token line of 0: %+v; want tokens 0", ms)
	}
}

// logRead is the scripted log/read of session, answered with lines.
func logRead(t *testing.T, session string, lines []*msg.Log) fakehub.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"args": map[string]any{"session": session}})
	var ans []json.RawMessage
	for _, l := range lines {
		b, _ := msg.Encode(l)
		ans = append(ans, b)
	}
	reply, _ := json.Marshal(map[string]any{"answer": ans})
	return fakehub.Call{Name: "log/read", Ask: ask, Reply: reply}
}

// M-T4: sessions since a time. Of two ended sessions, the one whose log ends before the time is not measured; a
// session that has not ended is not read.
func TestSessionsSinceATime(t *testing.T) {
	h := fakehub.New(t, "learn")
	h.GivenMessages("session/events",
		&msg.Session{Event: "end", Session: "s-40", Role: "main", Harness: "claude-code"},
		&msg.Session{Event: "end", Session: "s-41", Role: "main", Harness: "claude-code"},
		&msg.Session{Event: "start", Session: "w-12", Role: "worker", Package: "WP-12", Harness: "claude-code"})
	early := []*msg.Log{{Stamp: msg.Stamp{At: "2026-12-14T08:00:00.000Z", Source: "log"}, Session: "s-40",
		Kind: "operation", Text: "se status", Step: "2.1"}}
	h.Script(logRead(t, "s-40", early), logRead(t, "s-41", recorded(t)))
	ms, err := Sessions(h.Port(), time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Sessions: %v", err)
	}
	if len(ms) != 3 || ms[0].Session != "s-41" || ms[1].Duration != 25*time.Minute {
		t.Errorf("the measures: %+v; want the three steps of s-41, with their times", ms)
	}
	h.Done()
}

// The retro's line "most time" names the step with the most time across the measures, with its share.
func TestMostTime(t *testing.T) {
	if got := MostTime(nil); got != "most time: no step measured" {
		t.Errorf("no measures: %q", got)
	}
	if got := MostTime(Measure(recorded(t))); got != "most time: 3.2 (62 %)" {
		t.Errorf("the recorded session: %q; want most time: 3.2 (62 %%)", got)
	}
}
