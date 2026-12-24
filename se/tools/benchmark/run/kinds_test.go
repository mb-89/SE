package run

import (
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/msg"
)

// broken is a port on which the request name fails.
type broken struct {
	*port
	name string
}

var errDoor = errors.New("the door is shut")

func (b broken) Call(name string, ask msg.Message) ([]msg.Message, error) {
	if name == b.name {
		return nil, errDoor
	}
	return b.port.Call(name, ask)
}

// F55.c, IF7.b: a request that fails is said: no answer reads as "no earlier run", and none as a result that is kept.
// serves: F55.c, IF7.b
func TestAFailedRequestIsNoAnswer(t *testing.T) {
	yes := request(RunName, map[string]any{"no_ask": true})
	for _, name := range []string{"items/query", "items/put"} {
		p := newPort()
		p.waiting()
		b, o, _ := bench(p, "opus-4")
		b.port = broken{p, name}
		asks := map[string]func() error{"run": func() error { _, err := b.Run(yes); return err }}
		if name == "items/query" {
			asks["history"] = func() error { _, err := b.History(request(HistoryName, map[string]any{})); return err }
			asks["advice"] = b.Advise
			asks["question"] = func() error { _, err := b.Ask(); return err }
		}
		for what, ask := range asks {
			if err := ask(); !errors.Is(err, errDoor) {
				t.Errorf("%s fails, and the %s says %v", name, what, err)
			}
		}
		if name == "items/query" && len(o.starts) > 0 {
			t.Errorf("the history does not read, and sessions started: %v", o.starts)
		}
	}
}

// F55.c: the answer of a run compares with the first run of the model, whatever its version, and in whatever order the records come; the
// row of the baseline is compared with nothing, also where its record does not say that it is one.
// serves: F55.c
func TestTheRunIsComparedWithItsBaseline(t *testing.T) {
	for range 8 { // the order of a map
		p := newPort()
		for i, v := range []string{"0.4.1", "0.4.0", "0.4.2"} {
			b, o, _ := bench(p, "opus-4")
			b.o.Version = v
			o.clock.Advance(time.Duration(i) * time.Hour)
			o.script["t1-fix-the-typo/on"] = Outcome{Passed: true, Tokens: 100 * (i + 1)}
			text := answer(t, b.Run, request(RunName, map[string]any{"no_ask": true})).Text
			if at := strings.Index(text, "Baseline 0.4.1: with SE 2/2 passed, 120 s, 1100 tokens"); (at >= 0) != (i > 0) || strings.Contains(text, "new baseline") != (i == 0) {
				t.Fatalf("the run of %s: %q", v, text)
			}
			if v == "0.4.1" {
				only(t, p, "0.4.1").Fields["baseline"] = false
			}
		}
		b, _, _ := bench(p, "opus-4")
		rows := strings.Split(answer(t, b.History, request(HistoryName, map[string]any{})).Text, "\n")
		if len(rows) != 3 || !strings.HasPrefix(rows[0], "0.4.2 ") || !strings.HasPrefix(rows[2], "0.4.1 ") || !strings.HasSuffix(rows[2], "; baseline") ||
			!strings.Contains(rows[0], "against baseline 0.4.1") {
			t.Fatalf("the history:\n%s", strings.Join(rows, "\n"))
		}
	}
	b, _, _ := bench(newPort(), "opus-4")
	for filter, want := range map[string]string{"": "No benchmark run is recorded.", "model: x": "No benchmark run matches model: x."} {
		args := map[string]any{}
		if filter != "" {
			args["filter"] = filter
		}
		if got := answer(t, b.History, request(HistoryName, args)).Text; got != want {
			t.Errorf("an empty history, filter %q: %q", filter, got)
		}
	}
}
