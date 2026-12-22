package items

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/watch"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/cost"
)

// changedFixture is the fixture of the example "a hand edit of F12".
const changedFixture = "item/a-hand-edit-of-f12.yaml"

// rig is the world of IT1.1 with a started index and a watcher on the watch fake and the clock fake.
type rig struct {
	*world
	x      *Index
	src    *watch.Fake
	clock  *clock.Fake
	w      *Watcher
	armed  chan struct{}
	bursts chan Burst
	reader sio.HubPort // the port of checks, a reader of items/changed
}

func newRig(t *testing.T, w *world) *rig {
	t.Helper()
	x, _ := w.start()
	return watchOn(t, w, x)
}

func watchOn(t *testing.T, w *world, x *Index) *rig { t.Helper(); return watchAgain(t, w, x, nil) }

// watchAgain is watchOn with the open of another watcher door.
func watchAgain(t *testing.T, w *world, x *Index, open func() (sio.Watcher, error)) *rig {
	t.Helper()
	r := &rig{world: w, x: x, src: watch.NewFake(), clock: clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)),
		armed: make(chan struct{}, 64), bursts: make(chan Burst, 64)}
	var err error
	if r.reader, err = w.bus.Port("checks"); err != nil {
		t.Fatal(err)
	}
	r.w, err = Watch(x, WatchOptions{Port: w.port, Tree: w.tree, Session: "s-41", Source: r.src, Open: open, Clock: r.clock,
		OnBurst: func(b Burst) { r.bursts <- b }, armed: r.armed,
		Local: func(p string) bool { return strings.HasPrefix(p, ".se/") }})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	t.Cleanup(r.w.Close)
	return r
}

// edit writes p on disk and reports it.
func (r *rig) edit(p, text string) {
	r.seed(p, text)
	r.src.Write(p)
}

// waitArmed waits until the watcher has armed the timer of a burst. It fails after a second of real time.
func (r *rig) waitArmed() {
	r.t.Helper()
	select {
	case <-r.armed:
	case <-time.After(time.Second):
		r.t.Fatal("the watcher armed no timer for the event")
	}
}

// burst moves the clock over the window and gives the burst.
func (r *rig) burst() Burst {
	r.t.Helper()
	r.waitArmed()
	r.clock.Advance(Window)
	return r.nextBurst()
}

func (r *rig) nextBurst() Burst {
	r.t.Helper()
	select {
	case b := <-r.bursts:
		if b.Err != nil {
			r.t.Errorf("burst: %v", b.Err)
		}
		return b
	case <-time.After(5 * time.Second):
		r.t.Fatal("no burst after the window")
		return Burst{}
	}
}

// changed gives the value of items/changed as the reader sees it.
func (r *rig) changed() sio.Value {
	r.t.Helper()
	v, err := r.reader.Read(ChangedName)
	if err != nil {
		r.t.Fatal(err)
	}
	return v
}

func itemPaths(v sio.Value) []string {
	var out []string
	for _, m := range v.Messages {
		if it, ok := m.(*msg.Item); ok {
			out = append(out, it.Path)
		} else {
			out = append(out, fmt.Sprintf("a %T", m))
		}
	}
	return out
}

// C1: contract items/changed "Writes example 'a hand edit of F12'".
func TestContractItemsChangedHandEdit(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/requirements/F12.md", "---\nid: F12\ntemplate: requirement/1\ntitle: Cold start\n---\nOld.\n")
	w.commit()
	r := newRig(t, w)
	edit := "---\nid: F12\ntemplate: requirement/1\ntitle: Cold start\nlinks: [F99]\n---\n" +
		"The rig starts within 30 s at -20 °C.\n"
	r.edit("docs/requirements/F12.md", edit)
	r.burst()
	v := r.changed()
	if !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("items/changed: provided %v, %v; want the one item F12", v.Provided, itemPaths(v))
	}
	it, ok := v.Messages[0].(*msg.Item)
	if !ok || it.Path != "docs/requirements/F12.md" || it.Template != "requirement/1" || it.Hash != sum(edit) ||
		it.Fields["title"] != "Cold start" || !strings.Contains(it.Body, "-20 °C") {
		t.Errorf("items/changed holds %+v; want F12 with its template, the hash of the edit, its fields and body", v.Messages[0])
	}
	kit.Sends(t, it, changedFixture)
}

// C2: contract items/changed "Writes the default": with no change the value is the empty set.
func TestContractItemsChangedDefault(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", ""))
	w.commit()
	r := newRig(t, w)
	if v := r.changed(); !v.Provided || len(v.Messages) != 0 {
		t.Errorf("items/changed with no change: provided %v, %v; want the empty set of the writer", v.Provided,
			itemPaths(v))
	}
}

// C3: contract items/changed "Writes within the invariant": each message passes the kit, the set is keyed by path.
func TestContractItemsChangedInvariant(t *testing.T) {
	w := newWorld(t)
	for _, id := range []string{"F1", "F2", "F3"} {
		w.seed("docs/"+id+".md", item(id, "One", ""))
	}
	w.commit()
	r := newRig(t, w)
	for _, id := range []string{"F1", "F2", "F3", "F2"} {
		r.edit("docs/"+id+".md", item(id, "Two "+id, ""))
	}
	r.edit("docs/new.md", "No front matter.\n")
	b := r.burst()
	if !slices.Contains(b.Changed, "docs/new.md") {
		t.Errorf("burst %+v; want docs/new.md in the index", b)
	}
	v := r.changed()
	// docs/new.md names no template: it is an item too, in the index and in the value (IT3.2).
	if want := []string{"docs/F1.md", "docs/F2.md", "docs/F3.md", "docs/new.md"}; !slices.Equal(itemPaths(v), want) {
		t.Errorf("items/changed: %v; want %v, once each, sorted", itemPaths(v), want)
	}
	for _, m := range v.Messages {
		it := m.(*msg.Item)
		if err := kit.Check(t, it); err != nil {
			t.Errorf("%s: %v", it.Path, err)
		}
		kit.Sends(t, it, changedFixture)
	}
}

// W1 (Q21.d): an outside edit reaches the answers one window after the event, and not before.
func TestOutsideEditReachesTheAnswers(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "Old", "See [[F13]]."))
	w.seed("docs/F13.md", item("F13", "Target", ""))
	w.seed("docs/F14.md", item("F14", "Other", ""))
	w.commit()
	r := newRig(t, w)
	edit := item("F12", "New", "The word quokka. See [[F14]].")
	r.edit("docs/F12.md", edit)
	r.waitArmed()
	r.clock.Advance(Window - time.Millisecond)
	select {
	case b := <-r.bursts:
		t.Fatalf("a burst before the window: %+v", b)
	default:
	}
	if h, _ := r.x.Hash("docs/F12.md"); h == sum(edit) {
		t.Error("the index changed before the window")
	}
	r.clock.Advance(time.Millisecond)
	b := r.nextBurst()
	if !slices.Equal(b.Changed, []string{"docs/F12.md"}) || b.Read != 1 {
		t.Errorf("burst %+v; want docs/F12.md changed, one read", b)
	}
	if h, _ := r.x.Hash("docs/F12.md"); h != sum(edit) {
		t.Error("Hash gives the old bytes")
	}
	if e, _ := r.x.Get("docs/F12.md"); e.Fields["title"] != "New" {
		t.Errorf("Get gives %v", e.Fields)
	}
	if got := itemPaths(r.changed()); !slices.Equal(got, []string{"docs/F12.md"}) {
		t.Errorf("items/changed: %v", got)
	}
}

// W2: a burst of many events derives once and publishes once; a touch with the same bytes publishes nothing.
func TestBurstDerivesOnce(t *testing.T) {
	w := newWorld(t)
	for i := range 10 {
		w.seed(fmt.Sprintf("docs/R%d.md", i), item(fmt.Sprintf("R%d", i), "One", ""))
	}
	w.commit()
	r := newRig(t, w)
	mark := r.x.Since("").Mark
	for n := range 3 {
		for i := range 10 {
			r.edit(fmt.Sprintf("docs/R%d.md", i), item(fmt.Sprintf("R%d", i), fmt.Sprintf("Edit %d", n), ""))
		}
	}
	b := r.burst()
	if len(b.Changed) != 10 || b.Read != 10 {
		t.Errorf("burst: %d changed, %d read; want 10 and 10 (each path read once)", len(b.Changed), b.Read)
	}
	if got := r.x.Since(mark); len(got.Paths) != 10 {
		t.Errorf("the burst changed %v; want the 10 files", got.Paths)
	}
	select {
	case b := <-r.bursts:
		t.Errorf("a second burst: %+v", b)
	default:
	}
	// A touch: the same bytes.
	mark = r.x.Since("").Mark
	r.src.Write("docs/R3.md")
	b = r.burst()
	if now := r.x.Since("").Mark; len(b.Changed) != 0 || now != mark {
		t.Errorf("a touch: changed %v, the mark %s, was %s; want no change", b.Changed, now, mark)
	}
	if got := itemPaths(r.changed()); len(got) != 10 {
		t.Errorf("after a touch items/changed holds %v; want the last burst's 10 items, not written again", got)
	}
}

// W3: a new file enters, a new ignored file and a non-Markdown file do not, a deleted file leaves the index.
func TestNewIgnoredAndDeleted(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", "See [[F13]]."))
	w.seed("docs/F13.md", item("F13", "Two", ""))
	w.commit()
	r := newRig(t, w)
	w.reset()
	r.edit("docs/F14.md", item("F14", "New", ""))
	r.edit(".se/sessions/s-41.md", item("S", "local", ""))
	r.edit("main.go", "package main\n")
	w.tree.Delete("docs/F13.md")
	r.src.Remove("docs/F13.md")
	b := r.burst()
	if !slices.Equal(b.Changed, []string{"docs/F14.md"}) || !slices.Equal(b.Gone, []string{"docs/F13.md"}) {
		t.Errorf("burst %+v; want docs/F14.md changed and docs/F13.md gone", b)
	}
	if _, ok := r.x.Get("docs/F14.md"); !ok {
		t.Error("the new docs/F14.md is not indexed")
	}
	for _, p := range []string{".se/sessions/s-41.md", "main.go", "docs/F13.md"} {
		if _, ok := r.x.Get(p); ok {
			t.Errorf("%s is indexed", p)
		}
	}
	if got := itemPaths(r.changed()); !slices.Equal(got, []string{"docs/F14.md"}) {
		t.Errorf("items/changed: %v; want the new item only (a deleted item has no #Item)", got)
	}
	if ops := w.ops(); count(ops, "changed") != 1 || count(ops, "show") != 0 {
		t.Errorf("vc/read ops %v; want one changed for the new paths, no show", ops)
	}
	// A deleted committed file that comes back with its committed bytes enters again.
	r.seed("docs/F13.md", item("F13", "Two", ""))
	r.src.Write("docs/F13.md")
	if b := r.burst(); !slices.Equal(b.Changed, []string{"docs/F13.md"}) {
		t.Errorf("a file back as committed: %+v; want it changed", b)
	}
	if _, ok := r.x.Get("docs/F13.md"); !ok {
		t.Error("docs/F13.md is not indexed again")
	}
}

// A step of the process owns files of any kind, and its state changes with them: items/changed names a file that Also
// names when it changes, when it goes, and when a rescan finds it as committed again.
func TestFollowedFiles(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/goals.md", item("F12", "One", ""))
	w.seed("src/x.go", "package x\n")
	w.commit()
	r := newRig(t, w)
	r.w.o.Also = func(p string) bool { return p == "docs/goals.md" || p == "src/x.go" }
	gone := func(p string) { w.tree.Delete(p); r.src.Remove(p) }
	for _, c := range []struct {
		what string
		do   func()
		want string
	}{
		{"an edit", func() { r.edit("src/x.go", "package y\n") }, "src/x.go"},
		{"a file that goes", func() { gone("src/x.go") }, "src/x.go"},
		{"an empty file in its place", func() { r.edit("src/x.go", "") }, "src/x.go"},
		{"a rescan of the file as committed", func() { w.seed("src/x.go", "package x\n"); r.src.Lose(nil) }, "src/x.go"},
		{"an item that goes", func() { gone("docs/goals.md") }, "docs/goals.md"},
	} {
		if err := w.port.Write(ChangedName); err != nil {
			t.Fatal(err)
		}
		c.do()
		r.burst()
		if got := itemPaths(r.changed()); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: items/changed %v; want %s", c.what, got, c.want)
		}
	}
}

// W4: lost events give a rescan: an edit with no event is found.
func TestLostEventsRescan(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", ""))
	w.seed("docs/F13.md", item("F13", "One", ""))
	w.commit()
	r := newRig(t, w)
	edit := item("F13", "Silent", "")
	w.seed("docs/F13.md", edit)
	r.src.Lose(errors.New("overflow"))
	b := r.burst()
	if !b.Rescan || !slices.Equal(b.Changed, []string{"docs/F13.md"}) {
		t.Errorf("burst %+v; want a rescan that finds docs/F13.md", b)
	}
	if h, _ := r.x.Hash("docs/F13.md"); h != sum(edit) {
		t.Error("the rescan did not read docs/F13.md")
	}
}

// W7 (Q21.d): at 50,000 items the work of one burst costs at most half of the time the window leaves, counted in
// instructions (internal/testkit/cost). The wall time is in overhaul_test.go.
func TestBurstAtFiftyThousand(t *testing.T) {
	if testing.Short() {
		t.Skip("50,000 items: not in -short")
	}
	const n = 50000
	budget := (time.Second - Window) / 2
	w := newWorld(t)
	x := fromEntries(fiftyThousand(n))
	r := watchOn(t, w, x)
	edit := item("R4242", "Requirement", "The needle word is quokka.")
	r.edit("docs/R4242.md", edit)
	r.waitArmed()
	// Under Cachegrind the burst runs many times slower than nextBurst's 5 s safety: the count waits for it alone,
	// and the test binary's own time-out stops a hang.
	cost.AtMost(t, "one burst", budget, func() { r.clock.Advance(Window); <-r.bursts })
	r.clock.Advance(Window)
	b := r.nextBurst()
	if !slices.Equal(b.Changed, []string{"docs/R4242.md"}) || x.entries["docs/R4242.md"].Hash != sum(edit) {
		t.Errorf("burst %+v; want the edit in the answers", b)
	}
}

// fiftyThousand gives n entries R0 to R<n-1>, each with one link to the next and some prose.
func fiftyThousand(n int) []Entry {
	es := make([]Entry, 0, n)
	for i := range n {
		es = append(es, parse(fmt.Sprintf("docs/R%d.md", i), []byte(item(fmt.Sprintf("R%d", i), "Requirement",
			fmt.Sprintf("Traces to [[R%d]]. %s", (i+1)%n, strings.Repeat("Prose of a real item. ", 10))))))
	}
	return es
}
