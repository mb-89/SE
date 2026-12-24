package log

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

const readAsk = "request/the-overrides-since-the-last-retro.yaml"

// file is a session's file of s-41 with an operation, two overrides and a finding.
const file = "2026-12-14T09:12:03.120Z\ts-41\tguard\toperation\tpush dev refused\tstep=6.3\ttokens=1200\n" +
	"2026-12-14T09:13:40.002Z\ts-41\tperson\toverride\tgit.no-verify git push --no-verify origin work\n" +
	"2026-12-14T09:14:00.000Z\ts-41\tsettings\tfinding\tlinks.missing\n" +
	"2026-12-14T09:15:00.500Z\ts-41\tperson\toverride\tguard=push.main why=\"release\"\n"

// readOn gives the Log element on a test hub with the fake store holding the file of session s-41.
func readOn(t *testing.T, content string) (*hubkit.Hub, *store) {
	t.Helper()
	h, store, _ := served(t)
	store.Tear("s-41", content)
	return h, store
}

func readAskOf(t *testing.T) *msg.Request { return kit.Load(t, readAsk)[0].(*msg.Request) }

func logs(t *testing.T, a []msg.Message) []*msg.Log {
	t.Helper()
	out := make([]*msg.Log, 0, len(a))
	for _, m := range a {
		e, ok := m.(*msg.Log)
		if !ok {
			t.Fatalf("the answer holds a %T", m)
		}
		out = append(out, e)
	}
	return out
}

// R-1, contract test 1: log/read answers example "the overrides since the last retro": the answer meets guarantee
// and the example (only overrides); the element makes no call.
func TestContractReadAnswersTheOverrides(t *testing.T) {
	h, _ := readOn(t, file)
	a, err := h.Ask(ReadName, readAskOf(t))
	if err != nil {
		t.Fatalf("Ask: %v", err)
	}
	es := logs(t, a)
	if len(es) != 2 {
		t.Fatalf("the answer: %d lines; want the 2 overrides", len(es))
	}
	for _, e := range es {
		kit.Sends(t, e, "log/the-overrides-since-the-last-retro.yaml")
		if e.Kind != "override" || e.Session != "s-41" || e.Source != "person" {
			t.Errorf("a line of the answer: %+v", e)
		}
	}
	if es[0].At != "2026-12-14T09:13:40.002Z" || es[1].At != "2026-12-14T09:15:00.500Z" {
		t.Errorf("the times: %q %q; want the times of the lines", es[0].At, es[1].At)
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("the element made calls: %+v", m)
	}
	h.Done()
}

// R-2, contract test 2: the first example's ask with v: 2 is refused with Q5, through the hub and by the element.
func TestContractReadRefusesNewer(t *testing.T) {
	h, _ := readOn(t, file)
	_, err := h.AskRaw(ReadName, kit.Newer(t, readAsk))
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Remedy, "update se") {
		t.Errorf("the remedy: %q", r.Remedy)
	}
	ask := readAskOf(t)
	ask.V = 2
	_, err = New(newStore(t), clock.NewFake(at)).Read(ask)
	kit.Refused(t, err)
}

// R-3, the card: reading a session gives its lines. Lines appended through log/append come back in order, with
// their time, source, kind, text, step and tokens.
func TestReadGivesTheLines(t *testing.T) {
	h, _, c := served(t)
	for i, text := range []string{"first", "second", "third"} {
		e := example(t)
		e.Text = text
		if i > 0 {
			e.Kind, e.Step, e.Tokens = "finding", "", nil
		}
		if _, err := h.Ask(Name, e); err != nil {
			t.Fatal(err)
		}
		c.Advance(1500 * time.Millisecond)
	}
	ask := readAskOf(t)
	ask.Args = map[string]any{}
	a, err := h.Ask(ReadName, ask)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	es := logs(t, a)
	if len(es) != 3 {
		t.Fatalf("%d lines; want 3", len(es))
	}
	times := []string{"2026-12-14T09:00:00.000Z", "2026-12-14T09:00:01.500Z", "2026-12-14T09:00:03.000Z"}
	for i, e := range es {
		if e.At != times[i] || e.Text != []string{"first", "second", "third"}[i] || e.Session != "s-41" ||
			e.Source == "" || e.Source == "log" {
			t.Errorf("line %d: %+v", i, e)
		}
	}
	if es[0].Kind != "operation" || es[0].Step != "6.3" || es[0].Tokens == nil || *es[0].Tokens != 1200 {
		t.Errorf("the first line: %+v", es[0])
	}
	if es[1].Kind != "finding" || es[1].Step != "" || es[1].Tokens != nil {
		t.Errorf("the second line: %+v", es[1])
	}
}

// R-4: a torn line and a line with no time are skipped and counted; the last message names the count.
func TestCutLinesSkippedAndCounted(t *testing.T) {
	content := file + "2026-12-14T09:16\ts-4\n" + "no time\ts-41\tperson\toverride\tx\n" +
		"2026-12-14T09:17:00.000Z\ts-41\tperson\toperation\tafter\n"
	got := Parse(content)
	if got.Cut != 2 || len(got.Entries) != 5 {
		t.Fatalf("Parse: %d entries, %d cut; want 5 and 2", len(got.Entries), got.Cut)
	}
	h, _ := readOn(t, content)
	ask := readAskOf(t)
	ask.Args = map[string]any{}
	es := logs(t, askOK(t, h, ask))
	last := es[len(es)-1]
	if len(es) != 6 || last.Kind != "finding" || last.Source != "log" || last.Text != "2 cut log lines skipped" {
		t.Errorf("%d lines; the last: %+v", len(es), last)
	}
	if es[4].Text != "after" {
		t.Errorf("the line after the cut ones: %+v", es[4])
	}
}

// R-5: a gap line of LOG1.1 comes back as a finding of the Log.
func TestGapLineIsAFinding(t *testing.T) {
	content := "2026-12-14T09:00:03.000Z\ts-41\tlog\tgap\t2 log lines not written since 2026-12-14T09:00:01.000Z\n"
	got := Parse(content)
	if len(got.Entries) != 1 {
		t.Fatalf("Parse: %+v", got)
	}
	e := got.Entries[0]
	if e.Kind != "finding" || e.Source != "log" || e.Text != "gap: 2 log lines not written since 2026-12-14T09:00:01.000Z" ||
		e.At != "2026-12-14T09:00:03.000Z" {
		t.Errorf("the gap line: %+v", e)
	}
	if err := kit.Check(t, e); err != nil {
		t.Errorf("the gap line is no log message: %v", err)
	}
}

// R-6: escapes are undone; "-" is empty.
func TestEscapesAndDashes(t *testing.T) {
	e := &msg.Log{Session: "s-41", Kind: "note", Text: "a\tb\nc\rd\\t"}
	got := Parse(Line("2026-12-14T09:00:00.000Z", e) + "\n")
	if len(got.Entries) != 1 {
		t.Fatalf("Parse: %+v", got)
	}
	if g := got.Entries[0]; g.Text != e.Text || g.Source != "" || g.Kind != "note" {
		t.Errorf("the line: %+v; want text %q and no source", g, e.Text)
	}
}

// R-7: the filter: name: value, wildcards, bare words, since, and; other forms are refused and name IT3.
func TestFilter(t *testing.T) {
	h, _ := readOn(t, file)
	cases := map[string][]string{
		"kind: override":                       {"09:13:40.002", "09:15:00.500"},
		"kind: override and text: *main*":      {"09:15:00.500"},
		"source: guard":                        {"09:12:03.120"},
		"links":                                {"09:14:00.000"},
		"since: 2026-12-14T09:14:00.000Z":      {"09:14:00.000", "09:15:00.500"},
		"step: 6.3 and tokens: 1200":           {"09:12:03.120"},
		"kind: OVERRIDE and source: pers*":     {"09:13:40.002", "09:15:00.500"},
		"":                                     {"09:12:03.120", "09:13:40.002", "09:14:00.000", "09:15:00.500"},
		"time: 2026-12-14T09:13*":              {"09:13:40.002"},
		"kind: override and since: 2026-12-15": {},
	}
	for f, want := range cases {
		ask := readAskOf(t)
		ask.Args = map[string]any{"filter": f}
		a, err := h.Ask(ReadName, ask)
		if err != nil {
			t.Errorf("filter %q: %v", f, err)
			continue
		}
		var got []string
		for _, e := range logs(t, a) {
			got = append(got, strings.TrimSuffix(strings.TrimPrefix(e.At, "2026-12-14T"), "Z"))
		}
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("filter %q: %v; want %v", f, got, want)
		}
	}
	for _, f := range []string{"kind: override or kind: note", "not kind: note", "(kind: note)", "text: /x+/", "colour: red", "kind:"} {
		ask := readAskOf(t)
		ask.Args = map[string]any{"filter": f}
		_, err := h.Ask(ReadName, ask)
		if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Error(), f) {
			t.Errorf("the refusal of %q does not name the filter: %v", f, r)
		}
	}
}

// R-8: args.session wins over the ask's session; with neither, a bad name or no log, the ask is refused.
func TestWhichSession(t *testing.T) {
	h, store := readOn(t, file)
	store.Tear("s-42", "2026-12-14T10:00:00.000Z\ts-42\tagent\tnote\tother session\n")
	ask := readAskOf(t)
	ask.Args = map[string]any{"session": "s-42"}
	es := logs(t, askOK(t, h, ask))
	if len(es) != 1 || es[0].Text != "other session" {
		t.Errorf("args.session s-42: %+v", es)
	}
	for _, c := range []struct {
		ask     string
		args    map[string]any
		mention string
	}{
		{"", map[string]any{}, "session"},
		{"s-41", map[string]any{"session": "../x"}, "../x"},
		{"s-99", map[string]any{}, "s-99"},
	} {
		ask := readAskOf(t)
		ask.Session, ask.Args = c.ask, c.args
		_, err := h.Ask(ReadName, ask)
		if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Error(), c.mention) {
			t.Errorf("the refusal %v does not name %q", r, c.mention)
		}
	}
}

// askOK asks log/read and fails the test on a refusal.
func askOK(t *testing.T, h *hubkit.Hub, ask *msg.Request) []msg.Message {
	t.Helper()
	a, err := h.Ask(ReadName, ask)
	if err != nil {
		t.Fatalf("log/read %+v: %v", ask.Args, err)
	}
	return a
}

// A log that came through a checkout of Windows gives the same lines.
func TestParseWithWindowsLineEnds(t *testing.T) {
	file := "# format: log/1\n2026-01-01T00:00:00.000Z\ttest\tact\tdone\tthe end\n"
	was, now := Parse(file), Parse(strings.ReplaceAll(file, "\n", "\r\n"))
	if !reflect.DeepEqual(now, was) || now.Cut != 0 || len(now.Entries) != 1 {
		t.Errorf("the lines are %+v; want %+v", now, was)
	}
}
