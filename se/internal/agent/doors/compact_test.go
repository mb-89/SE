package doors

import (
	"os"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// state gives a work/state with the step, the out-of-date steps and Q.
func state(step string, out []string, q any) *msg.State {
	v := map[string]any{"Q": q, "N": 0, "S": 0, "I": 0, "W": 0, "E": 0, "C": 0}
	if step != "" {
		v["step"] = step
	}
	if out != nil {
		v["out_of_date"] = out
	}
	return &msg.State{Type: "state", V: 1, Kind: "status", Values: v}
}

// finding gives an open finding of rule and severity at path and line.
func finding(id, rule, severity, path string, line int) *msg.Finding {
	return &msg.Finding{Type: "finding", V: 1, ID: id, Rule: rule, Severity: severity, Path: path,
		Line: line, Cause: "c", Expectation: "e", Remedy: "r", Link: "se help " + rule}
}

// restate gives the lines of the agent's port on h, failing t on an error.
func restate(t *testing.T, h *fakehub.Hub, source, pkg string) []string {
	t.Helper()
	lines, err := Restate(h.Port(), source, pkg, clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)))
	if err != nil {
		t.Fatalf("Restate: %v", err)
	}
	return lines
}

// same fails t unless got are the lines want.
func same(t *testing.T, what string, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s:\ngot  %q\nwant %q", what, got, want)
	}
}

// T1 (the card, in the module): the four lines of D4.
func TestCompactionLines(t *testing.T) {
	h := fakehub.New(t, "agent")
	h.GivenMessages("work/state", state("3.2 done, next 3.3", []string{"3.3"}, 3))
	h.GivenMessages("findings/checks", finding("a", "links.missing", "error", "docs/plan.md", 14),
		finding("b", "prose.long", "warning", "docs/plan.md", 2))
	h.GivenMessages("findings/process", finding("c", "guard.secret", "critical", "docs/x.md", 3))
	same(t, "after a compaction", restate(t, h, "compact", "AB4.3"), []string{
		"[SE] state after compaction: package AB4.3",
		"step: 3.2 done, next 3.3; out of date: 3.3",
		"waiting for you: 3 items",
		"open: critical guard.secret docs/x.md:3; error links.missing docs/plan.md:14",
	})
}

// T2: a resume has its own head; with no package the head has none.
func TestResumeHead(t *testing.T) {
	h := fakehub.New(t, "agent")
	h.GivenMessages("work/state", state("3.2 done, next 3.3", nil, 0))
	same(t, "after a resume", restate(t, h, "resume", ""), []string{
		"[SE] state after resume",
		"step: 3.2 done, next 3.3",
	})
}

// Q can be days old: se-flow counts it, not SE. The line says how old it is, as se status does.
func TestTheRestateSaysHowOldQIs(t *testing.T) {
	h := fakehub.New(t, "agent")
	st := state("", nil, 5)
	st.Values["queued"] = "2026-12-10T09:00:00Z"
	h.GivenMessages("work/state", st)
	same(t, "after a resume", restate(t, h, "resume", ""), []string{
		"[SE] state after resume",
		"waiting for you: 5 items (Q is 4 days old)",
	})
}

// T3: the person's change at bless: no setting key or value in the lines.
func TestNoSettings(t *testing.T) {
	h := fakehub.New(t, "agent")
	h.GivenMessages("work/state", state("3.2 done, next 3.3", nil, 0))
	h.GivenMessages("settings/effective",
		&msg.Settings{Type: "settings", V: 1, Key: "finding.no-example", Value: "warn", Source: "session", By: "person"},
		&msg.Settings{Type: "settings", V: 1, Key: "rule.links.level", Value: "warning", Source: "project", By: "person"})
	got := strings.Join(restate(t, h, "compact", ""), "\n")
	for _, s := range []string{"finding.no-example", "rule.links.level", "warn", "setting"} {
		if strings.Contains(got, s) {
			t.Errorf("the restate names %q:\n%s", s, got)
		}
	}
}

// T4: the most severe first, at most 3, then a count; no warning or info.
func TestOpenMostSevereFirstCapped(t *testing.T) {
	h := fakehub.New(t, "agent")
	h.GivenMessages("work/state", state("", nil, 0))
	h.GivenMessages("findings/checks", finding("e1", "links.missing", "error", "b.md", 2),
		finding("e2", "links.missing", "error", "a.md", 0), finding("w1", "prose.long", "warning", "a.md", 1),
		finding("i1", "prose.tip", "info", "a.md", 1))
	h.GivenMessages("findings/items", finding("e3", "item.field", "error", "f.md", 1),
		finding("e4", "item.anchor", "error", "", 0), finding("w2", "item.style", "warning", "f.md", 1))
	h.GivenMessages("findings/install", finding("c1", "install.gone", "critical", "", 0))
	same(t, "seven open findings", restate(t, h, "compact", ""), []string{
		"[SE] state after compaction",
		"open: critical install.gone; error item.anchor; error item.field f.md:1; and 2 more",
	})
}

// T5: parts with no value are left out (DEC-U62): only the head.
func TestEmptyPartsLeftOut(t *testing.T) {
	h := fakehub.New(t, "agent")
	h.GivenMessages("work/state", state("", []string{}, 0))
	h.GivenMessages("findings/checks", finding("w", "prose.long", "warning", "a.md", 1))
	same(t, "nothing to restate", restate(t, h, "compact", "AB4.3"), []string{"[SE] state after compaction: package AB4.3"})
	h2 := fakehub.New(t, "agent")
	h2.GivenMessages("work/state", state("", nil, "?"))
	same(t, "Q not known", restate(t, h2, "compact", ""), []string{"[SE] state after compaction"})
}

// T6: no writer of any value: one line that says so, with the remedy.
func TestNothingProvided(t *testing.T) {
	h := fakehub.New(t, "agent")
	same(t, "no writer", restate(t, h, "compact", "AB4.3"), []string{
		"[SE] state after compaction: package AB4.3; not known; remedy: run se once in the project to start SE's elements",
	})
}

// T8: the largest restate the caps allow stays under 200 tokens (800 characters).
func TestUnderTwoHundredTokens(t *testing.T) {
	long := strings.Repeat("x", 400)
	out := make([]string, 30)
	for i := range out {
		out[i] = long
	}
	h := fakehub.New(t, "agent")
	h.GivenMessages("work/state", state(long, out, 99))
	var fs []msg.Message
	for i := range 10 {
		fs = append(fs, finding(long+string(rune('a'+i)), long, "critical", long, 9999))
	}
	h.GivenMessages("findings/checks", fs...)
	got := strings.Join(restate(t, h, "compact", long), "\n")
	if n := len([]rune(got)); n > 800 {
		t.Errorf("the largest restate has %d characters; want at most 800:\n%s", n, got)
	}
	if !strings.Contains(got, "…") || !strings.Contains(got, "and 7 more") {
		t.Errorf("the largest restate is not cut with … and a count:\n%s", got)
	}
}

// T9: restate.cue alone, on JSON input, gives the lines: no word and no filter lives in Go. Restate takes the severities
// it hands over from the rule.
func TestRestateCUE(t *testing.T) {
	rule, err := os.ReadFile("restate.cue")
	if err != nil {
		t.Fatal(err)
	}
	in := map[string]any{"source": "compact", "package": "", "known": true,
		"state": map[string]any{"values": map[string]any{"step": "3.2 done, next 3.3", "Q": 0}},
		"findings": []map[string]any{{"rule": "b.rule", "severity": "error"}, {"rule": "a.rule", "severity": "error", "path": "p.md"},
			{"rule": "w.rule", "severity": "warning"}}}
	got, err := Rule(rule, in)
	if err != nil {
		t.Fatalf("Rule: %v", err)
	}
	same(t, "the rule alone", got, []string{"[SE] state after compaction", "step: 3.2 done, next 3.3",
		"open: error a.rule p.md; error b.rule"})
	changed := strings.Replace(string(rule), "state after ", "status after ", 1)
	got, err = Rule([]byte(changed), in)
	if err != nil || len(got) == 0 || !strings.HasPrefix(got[0], "[SE] status after compaction") {
		t.Errorf("a change of the head in restate.cue alone: %q %v; want it in the lines", got, err)
	}
	more, err := severities([]byte(strings.Replace(string(rule), "error: 1", "error: 1, warning: 2", 1)))
	if _, ok := more["warning"]; err != nil || !ok || len(more) != 3 {
		t.Errorf("a severity added in restate.cue alone: %v %v; want it picked", more, err)
	}
}

// T6b: the hub writes its own empty set into each workspace at once. While the others are still to write, that says
// nothing about the project, so the state is not known yet.
func TestOneEmptyWriterKnowsNothing(t *testing.T) {
	h := fakehub.New(t, "agent")
	h.GivenMessages("findings/hub")
	same(t, "the hub alone", restate(t, h, "compact", "AB4.3"), []string{
		"[SE] state after compaction: package AB4.3; not known; remedy: run se once in the project to start SE's elements",
	})
	for _, name := range []string{"findings/checks", "findings/process", "findings/settings"} {
		h.GivenMessages(name)
	}
	same(t, "each writer", restate(t, h, "compact", "AB4.3"), []string{"[SE] state after compaction: package AB4.3"})
}
