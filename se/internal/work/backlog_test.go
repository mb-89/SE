package work

import (
	"errors"
	"strings"
	"testing"

	"se/internal/items"
	"se/internal/msg"
	"se/internal/testkit/itemindex"
)

const (
	f12   = "---\nid: F12\nkind: requirement\n---\n\nThe lamp dims.\n"
	child = "---\nid: D4\nkind: element\nserves: [F12]\nstate: backlogged\nreason: later\n---\n\nThe dimmer.\n"
	table = "# Requirements\n\n| ID | Text |\n|---|---|\n| R1 | The lamp shines. |\n"
)

// person runs the module over a project with an item, one in the backlog below it, and a table; act asks as the actor.
func person(t *testing.T) (r *rig, act func(name, item, reason, actor, proof string) (msg.Message, error)) {
	t.Helper()
	r = newRig(t)
	for p, s := range map[string]string{"docs/F12.md": f12, "docs/D4.md": child, "docs/requirements.md": table} {
		if err := r.tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	r.all()
	x := newBus(t, r)
	itemindex.Serve(t, partHub{x.b}, r.tree, r.g)
	t.Cleanup(Start("/work/proj", r.tree, partHub{x.b}))
	pages := x.port("pages")
	return r, func(name, item, reason, actor, proof string) (msg.Message, error) {
		args := map[string]any{"item": item}
		if name == BacklogName {
			args["reason"] = reason
		}
		ms, err := pages.Call(name, &msg.Request{Kind: name, Args: args, Actor: actor, Proof: proof})
		if err != nil || len(ms) != 1 {
			return nil, err
		}
		return ms[0], nil
	}
}

func (r *rig) text(p string) string {
	r.t.Helper()
	b, err := r.tree.Read(p)
	if err != nil {
		r.t.Fatal(err)
	}
	return string(b)
}

// F53.a: the button of the page writes the mark and the reason, and takes both off; nothing else in the file changes.
//
// Contract: CT.work.work/backlog.1
// Contract: CT.work.work/unbacklog.1
func TestThePersonSetsTheMark(t *testing.T) {
	r, act := person(t)
	const why = "not needed for the first customer"
	m, err := act(BacklogName, "F12", why, "person", "page button")
	if v, ok := m.(*msg.Verdict); err != nil || !ok || !v.Allow {
		t.Fatalf("%+v %v", m, err)
	}
	want := strings.Replace(f12, "requirement\n", "requirement\nstate: backlogged\nreason: "+why+"\n", 1)
	if got := r.text("docs/F12.md"); got != want {
		t.Errorf("%q; want %q", got, want)
	}
	if _, err := act(UnbacklogName, "F12", "", "person", "page button"); err != nil {
		t.Fatal(err)
	}
	if got := r.text("docs/F12.md"); got != f12 {
		t.Errorf("%q; want it as before", got)
	}
}

// F53.e: the child has a mark of its own, and the parent's way back does not touch it.
func TestTheChildKeepsItsMark(t *testing.T) {
	r, act := person(t)
	for _, name := range []string{BacklogName, UnbacklogName} {
		if _, err := act(name, "F12", "later", "person", "page button"); err != nil {
			t.Fatal(err)
		}
	}
	if got := r.text("docs/D4.md"); got != child {
		t.Errorf("%q", got)
	}
}

// An act that cannot be done says why, and writes nothing.
func TestTheMarkIsRefused(t *testing.T) {
	r, act := person(t)
	for _, c := range []struct{ name, item, reason, actor, proof, cause, remedy string }{
		{BacklogName, "F12", "later", "agent", "page button", "work/backlog is a reserved act", "the person does it"},
		{UnbacklogName, "D4", "", "agent", "page button", "work/unbacklog is a reserved act", "the person does it"},
		{BacklogName, "F12", " ", "person", "page button", "no reason is given", "say why F12 waits"},
		{BacklogName, "F13", "later", "person", "page button", "nothing has the ID F13", "use F12"},
		{BacklogName, "R1", "later", "person", "page button", "R1 stands in docs/requirements.md with other items", "give it a file of its own"},
	} {
		_, err := act(c.name, c.item, c.reason, c.actor, c.proof)
		var no *msg.Refusal
		if !errors.As(err, &no) || !strings.HasPrefix(no.Cause, c.cause) || !strings.HasPrefix(no.Remedy, c.remedy) {
			t.Errorf("%s %s as the %s: %v; want %q, %q", c.name, c.item, c.actor, err, c.cause, c.remedy)
		}
	}
	if _, in := items.Backlog([]byte(r.text("docs/F12.md"))); in || r.text("docs/D4.md") != child || r.text("docs/requirements.md") != table {
		t.Error("a refused act wrote something")
	}
}
