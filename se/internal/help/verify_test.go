package help

import (
	"reflect"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// kinds holds one question for each kind of question F8.g names, asked as the shell asks: a name, not a sentence.
var kinds = []struct{ kind, question, holds string }{
	{"command", "new", "Makes a Git repository"},
	{"guard", "guard.git.force-push", "no worker loses another's work"},
	{"parameter", "plan.deadline", "the date the plan must meet"},
	{"term", "step", "one part of the process"},
	{"topic", "how a step works", "SE proposes a step"},
	{"a setting's value", "plan.deadline", ", source: "},
	{"a template field's value", "requirement.title", ", source: template"},
	{"a template", "item template", "Fields:"},
}

// servedWithSettings gives help on a fake hub with the manifests of the examples and two effective settings.
func servedWithSettings(t *testing.T) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, instance)
	h.Given(ManifestsName, given)
	h.GivenMessages(SettingsName, toMessages([]*msg.Settings{
		setting("guard.git.force-push", "off", "session", "agent", "the rebase of WP-12"),
		setting("plan.deadline", "", "default", "se", ""),
	})...)
	stop, err := Serve(h.Port(), nil)
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h
}

// asked asks help one question through the hub, as the shell does.
func asked(t *testing.T, h *fakehub.Hub, q string) *msg.Answer {
	t.Helper()
	ms, err := h.Ask(Name, &msg.Request{Kind: Name, Args: map[string]any{"question": q}, Actor: "person",
		Proof: "typed command"})
	if err != nil || len(ms) != 1 {
		t.Fatalf("se help %s: %v %v", q, ms, err)
	}
	a, ok := ms[0].(*msg.Answer)
	if !ok {
		t.Fatalf("se help %s: a %T", q, ms[0])
	}
	return a
}

// all gives the text and the lines of an answer as one text.
func all(a *msg.Answer) string { return a.Text + "\n" + strings.Join(a.Lines, "\n") }

// E-6 (F8.g verification): each kind of question gets help with a link, and the link leads to a help entry.
func TestEachKindHasWorkingLink(t *testing.T) {
	h := servedWithSettings(t)
	for _, k := range kinds {
		a := asked(t, h, k.question)
		if !strings.Contains(all(a), k.holds) {
			t.Errorf("%s, se help %s: %q; want %q", k.kind, k.question, all(a), k.holds)
		}
		if !strings.HasPrefix(a.Link, "se help ") {
			t.Errorf("%s, se help %s: no link: %+v", k.kind, k.question, a)
			continue
		}
		b := asked(t, h, strings.TrimPrefix(a.Link, "se help "))
		if b.Link == "" || strings.HasPrefix(b.Text, "no ") || strings.Contains(b.Text, "names no ") {
			t.Errorf("%s: the link %q leads to %+v; want a help entry", k.kind, a.Link, b)
		}
	}
	h.Done()
}

// E-7 (F8.g verification): help runs no command. Across every kind of question, help makes no call and writes
// nothing; the values it reads stay as they were.
func TestHelpRunsNoCommand(t *testing.T) {
	h := servedWithSettings(t)
	before := []any{h.Read(ManifestsName).Messages, h.Read(SettingsName).Messages}
	for _, k := range kinds {
		asked(t, h, k.question)
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("help made calls: %+v", m)
	}
	if after := []any{h.Read(ManifestsName).Messages, h.Read(SettingsName).Messages}; !reflect.DeepEqual(before,
		after) {
		t.Errorf("a value changed")
	}
	h.Done()
}

// R-6 for fields (DEC-U46): the same field questions, with help restarted between them, give equal answers.
func TestSameFieldAnswersAfterRestart(t *testing.T) {
	ask := func() []*msg.Answer {
		h := servedWithSettings(t)
		defer h.Done()
		return []*msg.Answer{asked(t, h, "requirement.status"), asked(t, h, "item template")}
	}
	if first, again := ask(), ask(); !reflect.DeepEqual(first, again) {
		t.Errorf("after a restart: %+v; before: %+v", again, first)
	}
}
