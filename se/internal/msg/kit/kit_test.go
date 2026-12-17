package kit

import (
	"errors"
	"fmt"
	"path"
	"runtime"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/msg"
)

// fake is a T that records failures. Fatalf ends the goroutine, as testing.T does.
type fake struct {
	errs  []string
	fatal bool
}

func (f *fake) Helper() {}
func (f *fake) Errorf(format string, args ...any) {
	f.errs = append(f.errs, fmt.Sprintf(format, args...))
}
func (f *fake) Fatalf(format string, args ...any) {
	f.errs = append(f.errs, fmt.Sprintf(format, args...))
	f.fatal = true
	runtime.Goexit()
}

// run runs body with a fake T in its own goroutine and gives what it recorded.
func run(body func(t T)) *fake {
	f := &fake{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		body(f)
	}()
	<-done
	return f
}

// passes fails t when the kit failed the fake.
func passes(t *testing.T, f *fake) {
	t.Helper()
	if len(f.errs) > 0 {
		t.Fatalf("the kit failed a good element: %v", f.errs)
	}
}

// fails fails t unless the kit failed the fake with a message that has each of want.
func fails(t *testing.T, f *fake, want ...string) {
	t.Helper()
	if len(f.errs) == 0 {
		t.Fatalf("the kit passed a wrong element")
	}
	all := strings.Join(f.errs, "\n")
	for _, w := range want {
		if !strings.Contains(all, w) {
			t.Errorf("the failure does not name %q:\n%s", w, all)
		}
	}
}

// one gives the path of the first fixture of the type name.
func one(t *testing.T, name string) string {
	t.Helper()
	for _, p := range Fixtures() {
		if path.Dir(p) == name {
			return p
		}
	}
	t.Fatalf("no fixture of type %s", name)
	return ""
}

func TestEveryFixtureLoads(t *testing.T) {
	if len(Fixtures()) == 0 {
		t.Fatal("Fixtures gives no fixture")
	}
	for _, p := range Fixtures() {
		f := run(func(k T) {
			for _, m := range Load(k, p) {
				if got := msg.NameOf(m); got != path.Dir(p) {
					k.Errorf("%s holds a %s message, not a %s", p, got, path.Dir(p))
				}
			}
		})
		if len(f.errs) > 0 {
			t.Errorf("%s: %v", p, f.errs)
		}
	}
}

func TestEveryTypeHasAFixture(t *testing.T) {
	have := map[string]bool{}
	for _, p := range Fixtures() {
		have[path.Dir(p)] = true
	}
	var missing []string
	for _, n := range msg.Types() {
		if !have[n] {
			missing = append(missing, n)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("no fixture for the types %v", missing)
	}
}

func TestSendsPassesARecordedMessage(t *testing.T) {
	for _, p := range Fixtures() {
		var ms []msg.Message
		passes(t, run(func(k T) { ms = Load(k, p) }))
		for _, m := range ms {
			passes(t, run(func(k T) { Sends(k, m, p) }))
			data, err := msg.Encode(m)
			if err != nil {
				t.Fatalf("%s: %v", p, err)
			}
			passes(t, run(func(k T) { Sends(k, data, p) }))
		}
	}
}

func TestSendsFailsAFieldTheTypeLacks(t *testing.T) {
	p := one(t, "finding")
	var m msg.Message
	passes(t, run(func(k T) { m = Load(k, p)[0] }))
	data, err := msg.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	extra := strings.Replace(string(data), "{", `{"blame":"checks",`, 1)
	fails(t, run(func(k T) { Sends(k, []byte(extra), p) }), "blame", "lacks")
}

func TestSendsFailsAMissingField(t *testing.T) {
	p := one(t, "finding")
	var m msg.Message
	passes(t, run(func(k T) { m = Load(k, p)[0] }))
	f := *m.(*msg.Finding)
	if f.Path == "" {
		t.Fatalf("the fixture %s must carry the optional field path", p)
	}
	f.Path, f.Line = "", 0
	fails(t, run(func(k T) { Sends(k, &f, p) }), "path", p)
}

func TestSendsFailsAnotherType(t *testing.T) {
	ans, p := &msg.Answer{Text: "done"}, one(t, "finding")
	fails(t, run(func(k T) { Sends(k, ans, p) }), "answer", "finding")
	fails(t, run(func(k T) { Sends(k, "not a message", p) }), "string")
}

func TestSendsFailsABrokenRule(t *testing.T) {
	p := one(t, "finding")
	var m msg.Message
	passes(t, run(func(k T) { m = Load(k, p)[0] }))
	f := *m.(*msg.Finding)
	f.Remedy = ""
	fails(t, run(func(k T) { Sends(k, &f, p) }), "remedy")
}

func TestExpectsPassesAReader(t *testing.T) {
	for _, p := range Fixtures() {
		var ms []msg.Message
		passes(t, run(func(k T) { ms = Load(k, p) }))
		got := 0
		passes(t, run(func(k T) {
			Expects(k, func(m msg.Message) error {
				if msg.NameOf(m) != path.Dir(p) {
					return fmt.Errorf("got a %s", msg.NameOf(m))
				}
				got++
				return nil
			}, p)
		}))
		if got != len(ms) {
			t.Errorf("%s: the reader got %d messages, the fixture has %d", p, got, len(ms))
		}
	}
	// A reader of findings that relies on the fields of the agent's port in its module.yaml.
	p := one(t, "finding")
	passes(t, run(func(k T) {
		Expects(k, func(msg.Message) error { return nil }, p,
			"rule", "severity", "cause", "expectation", "remedy", "link")
	}))
}

func TestExpectsFailsAReaderError(t *testing.T) {
	p := one(t, "finding")
	fails(t, run(func(k T) {
		Expects(k, func(msg.Message) error { return errors.New("cannot read a finding") }, p)
	}), "cannot read a finding")
}

func TestExpectsFailsAnUncarriedField(t *testing.T) {
	read, finding, note := func(msg.Message) error { return nil }, one(t, "finding"), one(t, "note")
	fails(t, run(func(k T) { Expects(k, read, finding, "blame") }), "blame", "finding v1 lacks")
	// note has the optional field disposition; no note fixture carries it.
	fails(t, run(func(k T) { Expects(k, read, note, "disposition") }), "disposition", "no fixture")
}

func TestNewerIsRefused(t *testing.T) {
	for _, n := range msg.Types() {
		var data []byte
		p := one(t, n)
		passes(t, run(func(k T) { data = Newer(k, p) }))
		_, err := msg.Decode(data)
		passes(t, run(func(k T) { Refused(k, err) }))
		if err == nil || !strings.Contains(err.Error(), "newer") {
			t.Errorf("%s: Newer gives %s; Decode says %v", n, data, err)
		}
	}
}

func TestRefusedFailsAPlainError(t *testing.T) {
	fails(t, run(func(k T) { Refused(k, nil) }), "no refusal")
	fails(t, run(func(k T) { Refused(k, errors.New("boom")) }), "boom")
	fails(t, run(func(k T) {
		Refused(k, &msg.Refusal{Cause: "c", Expectation: "e"})
	}), "remedy")
	got := (*msg.Refusal)(nil)
	passes(t, run(func(k T) {
		got = Refused(k, fmt.Errorf("read: %w", &msg.Refusal{Cause: "c", Expectation: "e", Remedy: "r"}))
	}))
	if got == nil || got.Remedy != "r" {
		t.Errorf("Refused gives %v", got)
	}
}

func TestLoadFailsABadFixture(t *testing.T) {
	store := fstest.MapFS{
		"fixtures/finding/extra.yaml": {Data: []byte("type: finding\nv: 1\nid: f-1\nrule: r\nseverity: error\n" +
			"cause: c\nexpectation: e\nremedy: r\nlink: l\nblame: checks\n")},
		"fixtures/finding/bad.yaml": {Data: []byte("type: [finding\n")},
	}
	fails(t, run(func(k T) { loadFrom(k, store, "finding/extra.yaml") }), "finding/extra.yaml", "blame")
	fails(t, run(func(k T) { loadFrom(k, store, "finding/bad.yaml") }), "finding/bad.yaml")
	fails(t, run(func(k T) { loadFrom(k, store, "finding/none.yaml") }), "finding/none.yaml")
	fails(t, run(func(k T) { Load(k, "finding/none.yaml") }), "finding/none.yaml")
}
