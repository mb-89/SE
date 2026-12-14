package help

import (
	"reflect"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// setting is one effective setting as ST1.1 writes it.
func setting(key string, value any, source, by, why string) *msg.Settings {
	return &msg.Settings{Stamp: msg.Stamp{Type: "settings", V: msg.Version("settings")}, Key: key, Value: value,
		Origin: source, By: by, Why: why}
}

// effective is a small value of settings/effective: one key from each source.
func effective() []*msg.Settings {
	return []*msg.Settings{
		setting("guard.git.force-push", "off", "session", "agent", "the rebase of WP-12"),
		setting("workers.cap", 2, "project", "person", "a small machine"),
		setting("workers.idle", 300, "default", "se", ""),
	}
}

// R-2: each source is one short label; the answer is one line and links the help entry of the key.
func TestSettingSources(t *testing.T) {
	for _, c := range []struct{ key, want string }{
		{"guard.git.force-push", "guard.git.force-push: off, source: chat"},
		{"workers.cap", "workers.cap: 2, source: se.yaml"},
		{"workers.idle", "workers.idle: 300, source: default"},
	} {
		a, ok := Resolve(effective(), sample(t), "where does "+c.key+" come from?")
		if !ok || a == nil {
			t.Errorf("%s: no resolve answer", c.key)
			continue
		}
		if a.Text != c.want || strings.Contains(a.Text, "\n") {
			t.Errorf("%s: %q; want %q", c.key, a.Text, c.want)
		}
		if a.Link != "se help "+c.key {
			t.Errorf("%s: the link %q", c.key, a.Link)
		}
		if strings.Contains(a.Text, "agent") || strings.Contains(a.Text, "rebase") {
			t.Errorf("%s: who and why are in the answer line: %q", c.key, a.Text)
		}
	}
}

// R-1 (bless): the other ways to ask for the value or the source also resolve; a bare key keeps the entry answer.
func TestWhichQuestionsResolve(t *testing.T) {
	for _, q := range []string{"source of workers.cap", "what is the value of workers.cap?", "who set `workers.cap`?",
		"workers.cap: where from"} {
		if a, ok := Resolve(effective(), sample(t), q); !ok || a.Text != "workers.cap: 2, source: se.yaml" {
			t.Errorf("%q: %+v %v", q, a, ok)
		}
	}
	for _, q := range []string{"workers.cap", "how do workers start", "what is a worker?", ""} {
		if a, ok := Resolve(effective(), sample(t), q); ok {
			t.Errorf("%q resolves: %+v; want EX1.1's search", q, a)
		}
	}
}

// R-3: the answer names se cfg get <key> for who and why; help runs nothing.
func TestNamesCommandRunsNone(t *testing.T) {
	a, ok := Resolve(effective(), sample(t), "where does guard.git.force-push come from?")
	if !ok || len(a.Lines) == 0 || !strings.Contains(a.Lines[0], "se cfg get guard.git.force-push") {
		t.Fatalf("the answer: %+v; want a line with se cfg get guard.git.force-push", a)
	}
	h := fakehub.New(t, instance)
	h.GivenMessages(SettingsName, toMessages(effective())...)
	stop, err := Serve(h.Port())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if a := whereFrom(t, h, "guard.git.force-push"); a.Text != "guard.git.force-push: off, source: chat" {
		t.Errorf("through the hub: %q", a.Text)
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("help made calls: %+v", m)
	}
	h.Done()
}

// R-4: an unknown key gives the closest keys.
func TestUnknownKeyGivesClosest(t *testing.T) {
	a, ok := Resolve(effective(), sample(t), "where does workers.caps come from?")
	if !ok || !strings.Contains(a.Text, "no setting workers.caps") || !reflect.DeepEqual(a.Lines, []string{"workers.cap"}) {
		t.Errorf("the answer: %+v %v; want no setting workers.caps and the closest workers.cap", a, ok)
	}
	a, ok = Resolve(effective(), sample(t), "where does guard.force-push come from?")
	if !ok || !reflect.DeepEqual(a.Lines, []string{"guard.git.force-push"}) {
		t.Errorf("the answer: %+v %v; want the closest guard.git.force-push", a, ok)
	}
}

// R-5: until PS2.1, a field question says the template model is not built, with the remedy.
func TestTemplateModelMissing(t *testing.T) {
	a, ok := Resolve(effective(), sample(t), "where does requirement.status come from?")
	if !ok || !strings.Contains(a.Text, "requirement.status") || !strings.Contains(a.Text, "template model") ||
		len(a.Lines) == 0 || !strings.Contains(a.Lines[0], "setting") {
		t.Errorf("the answer: %+v %v; want the template model not built and the remedy", a, ok)
	}
}

// R-6 (DEC-U46): Help keeps nothing between asks. The same question with Help restarted gives an equal answer; an
// ask for another workspace sees only that workspace's settings.
func TestSameAnswersAfterRestart(t *testing.T) {
	ask := func(ss []*msg.Settings) *msg.Answer {
		h := fakehub.New(t, instance)
		if ss != nil {
			h.GivenMessages(SettingsName, toMessages(ss)...)
		}
		stop, err := Serve(h.Port())
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		defer h.Done()
		return whereFrom(t, h, "guard.git.force-push")
	}
	first := ask(effective())
	other := ask(nil)
	again := ask(effective())
	if !reflect.DeepEqual(first, again) {
		t.Errorf("after a restart: %+v; before: %+v", again, first)
	}
	if other.Text != "guard.git.force-push: on, source: default" {
		t.Errorf("the other workspace: %q; want its own default", other.Text)
	}
}

func toMessages(ss []*msg.Settings) []msg.Message {
	var out []msg.Message
	for _, s := range ss {
		out = append(out, s)
	}
	return out
}
