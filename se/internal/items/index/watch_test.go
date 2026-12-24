package index

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/watch"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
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

func watchOn(t *testing.T, w *world, x *Index) *rig { t.Helper(); return watchWith(t, w, x, nil) }

// watchWith gives a rig whose watcher reports the index findings through rep (IT1.5); nil for none.
func watchWith(t *testing.T, w *world, x *Index, rep *Reporter) *rig {
	t.Helper()
	return watchAgain(t, w, x, rep, nil)
}

// watchAgain is watchWith with the open of another watcher door.
func watchAgain(t *testing.T, w *world, x *Index, rep *Reporter, open func() (sio.Watcher, error)) *rig {
	t.Helper()
	r := &rig{world: w, x: x, src: watch.NewFake(), clock: clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)),
		armed: make(chan struct{}, 64), bursts: make(chan Burst, 64)}
	var err error
	if r.reader, err = w.bus.Port("sentinel"); err != nil {
		t.Fatal(err)
	}
	r.w, err = Watch(x, WatchOptions{KeepOptions: KeepOptions{Options: Options{Port: w.port, Tree: w.tree, Session: "s-41"}, Open: open, Clock: r.clock,
		Local: func(p string) bool { return strings.HasPrefix(p, ".se/") }},
		Source: r.src, Reporter: rep, OnBurst: func(b Burst) { r.bursts <- b }, armed: r.armed})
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
func (r *rig) burst() Burst { r.t.Helper(); return r.burstAfter(items.Window) }

// burstAfter is burst for a timer that takes d.
func (r *rig) burstAfter(d time.Duration) Burst {
	r.t.Helper()
	r.waitArmed()
	r.clock.Advance(d)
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
	v, err := r.reader.Read(items.ChangedName)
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

// Git fails while a new file comes: the index cannot know whether Git ignores it. No later event tells of the file, so the
// index looks once more, and does not stay behind until somebody asks. It does not go on with a Git that keeps failing.
func TestAFileThatCameWhileGitFailedIsNotMissed(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", named("A", ""))
	w.commit()
	r := newRig(t, w)
	git := func(err error) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.fail = err
	}
	git(errors.New("no space left on device"))
	r.edit("docs/b.md", named("B", ""))
	fails := func(after time.Duration) {
		t.Helper()
		r.waitArmed()
		r.clock.Advance(after)
		if b := <-r.bursts; b.Err == nil {
			t.Fatal("the burst has no error")
		}
	}
	fails(items.Window)
	git(nil)
	r.burstAfter(openWait)
	if _, ok := r.x.Get("docs/b.md"); !ok {
		t.Error("the index has no docs/b.md")
	}

	git(errors.New("no space left on device"))
	r.edit("docs/c.md", named("C", ""))
	fails(items.Window)
	fails(openWait)
	git(nil)
	r.edit("docs/a.md", named("A", "Edited."))
	r.burst() // the first timer since: the index did not look again by itself
	if _, ok := r.x.Get("docs/c.md"); !ok {
		t.Error("the index has no docs/c.md after the next edit")
	}
}

// The index started in a repository with no commit. A file that comes with the first commit in one burst is an item, and a
// file that is not committed yet is one too.
func TestTheFirstCommitBringsItsFiles(t *testing.T) {
	r := newRig(t, newWorld(t))
	r.seed("docs/a.md", named("A", ""))
	r.commit()
	r.src.Write("docs/a.md")
	r.burst()
	r.edit("docs/b.md", named("B", ""))
	r.burst()
	for _, p := range []string{"docs/a.md", "docs/b.md"} {
		if _, ok := r.x.Get(p); !ok {
			t.Errorf("the index has no %s", p)
		}
	}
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
// serves: Q21.d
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
	r.clock.Advance(items.Window - time.Millisecond)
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
	if got := r.x.Search("quokka"); !slices.Equal(got, []string{"docs/F12.md"}) {
		t.Errorf("Search gives %v", got)
	}
	if got := r.x.Backlinks("docs/F14.md"); !slices.Equal(got, linksOf("docs/F12.md")) {
		t.Errorf("links to docs/F14.md: %v; want the one of docs/F12.md", got)
	}
	if got := r.x.Backlinks("docs/F13.md"); len(got) != 0 {
		t.Errorf("links to docs/F13.md: %v; want none", got)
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
	gen := r.x.generation()
	for n := range 3 {
		for i := range 10 {
			r.edit(fmt.Sprintf("docs/R%d.md", i), item(fmt.Sprintf("R%d", i), fmt.Sprintf("Edit %d", n), ""))
		}
	}
	b := r.burst()
	if len(b.Changed) != 10 || b.Read != 10 {
		t.Errorf("burst: %d changed, %d read; want 10 and 10 (each path read once)", len(b.Changed), b.Read)
	}
	if d := r.x.generation() - gen; d != 1 {
		t.Errorf("the burst derived %d times; want once", d)
	}
	select {
	case b := <-r.bursts:
		t.Errorf("a second burst: %+v", b)
	default:
	}
	// A touch: the same bytes.
	gen = r.x.generation()
	r.src.Write("docs/R3.md")
	b = r.burst()
	if len(b.Changed) != 0 || r.x.generation() != gen {
		t.Errorf("a touch: changed %v, %d derives; want none", b.Changed, r.x.generation()-gen)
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
	if bl := r.x.Broken(); len(bl) != 1 || bl[0].Target != "F13" {
		t.Errorf("Broken: %v; want the link to the deleted F13", bl)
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
		if err := w.port.Write(items.ChangedName); err != nil {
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

// W5: a put of IT1.3 is published by the watcher, as an edit on disk.
func TestPutIsPublished(t *testing.T) {
	w := newWorldWith(t, files.Owners(resolve.BuiltinTable().Items))
	w.seed("docs/findings/F1.md", item("F1", "One", ""))
	w.commit()
	r := newRig(t, w)
	s := NewServer(r.x, w.tree)
	put := &msg.Request{Kind: items.PutName, Args: map[string]any{"path": "docs/findings/F1.md", "template": "finding",
		"fields": map[string]any{"title": "Two"}}, Actor: "agent", Session: "s-41"}
	put.Source = "learn"
	if _, err := s.Ask(put); err != nil {
		t.Fatalf("put: %v", err)
	}
	r.src.Write("docs/findings/F1.md")
	b := r.burst()
	if !slices.Equal(b.Changed, []string{"docs/findings/F1.md"}) {
		t.Errorf("burst %+v; want the put item published", b)
	}
	if got := itemPaths(r.changed()); !slices.Equal(got, []string{"docs/findings/F1.md"}) {
		t.Errorf("items/changed: %v", got)
	}
}

// W6 (Q21.e): two state queries with no change between them compute once.
// serves: Q21.e
func TestStateComputesOnce(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", "See [[gone]]."))
	w.commit()
	r := newRig(t, w)
	state := func() []msg.Finding { return r.x.Findings() }
	a, b := state(), state()
	if len(a) != 1 || &a[0] != &b[0] {
		t.Errorf("two queries with no change: %v and %v; want one compute", a, b)
	}
	r.src.Write("docs/F12.md")
	r.burst()
	if b := state(); &a[0] != &b[0] {
		t.Error("after a touch: another compute; want none")
	}
	r.edit("docs/F12.md", item("F12", "Two", "See [[lost]]."))
	r.burst()
	if c := state(); len(c) != 1 || !strings.Contains(c[0].Cause, "lost") {
		t.Errorf("after an edit: %v; want the new link", c)
	}
	// Each part that is kept has its own value, and is kept too.
	es, err := Query(r.x, "", "se.downstreamOf: F12")
	now := r.x.now
	if ps := now.paths(); err != nil || len(es) != 0 || !slices.Equal(ps, []string{"docs/F12.md"}) || &ps[0] != &r.x.now.paths()[0] || r.x.now != now {
		t.Errorf("another state gives %v %v", ps, err)
	}
}

// W7 (Q21.d): at 50,000 items the work of one burst costs at most half of the time the window leaves, counted in
// instructions (internal/testkit/cost). The wall time is in overhaul_test.go.
func TestBurstAtFiftyThousand(t *testing.T) {
	if testing.Short() {
		t.Skip("50,000 items: not in -short")
	}
	const n = 50000
	budget := (time.Second - items.Window) / 2
	t.Parallel()
	w := newWorld(t)
	x := newIndex(fiftyThousand(n)...)
	r := watchOn(t, w, x)
	edit := item("R4242", "Requirement", "The needle word is quokka.")
	r.edit("docs/R4242.md", edit)
	r.waitArmed()
	// Under Callgrind the burst runs many times slower than nextBurst's 5 s safety: the count waits for it alone,
	// and the test binary's own time-out stops a hang.
	cost.AtMost(t, "one burst", budget, func() { r.clock.Advance(items.Window); <-r.bursts })
	r.clock.Advance(items.Window)
	b := r.nextBurst()
	if !slices.Equal(b.Changed, []string{"docs/R4242.md"}) || !slices.Equal(x.Search("quokka"), []string{"docs/R4242.md"}) {
		t.Errorf("burst %+v; want the edit in the answers", b)
	}
}

// fiftyThousand gives n entries R0 to R<n-1>, each with one link to the next and some prose.
func fiftyThousand(n int) []Entry {
	es := make([]Entry, 0, n)
	for i := range n {
		es = append(es, items.Parse(fmt.Sprintf("docs/R%d.md", i), []byte(item(fmt.Sprintf("R%d", i), "Requirement",
			fmt.Sprintf("Traces to [[R%d]]. %s", (i+1)%n, strings.Repeat("Prose of a real item. ", 10))))))
	}
	return es
}

// A link can name a file that is no Markdown, as a picture. The finding goes when the file comes, and is there again when it goes; also with an
// index that was read from before. A file that Git ignores does not go out, so a link to it reaches nothing.
//
// serves: F44.d
func TestALinkToAPicture(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", "![[pic.png]]\n")
	w.seed("docs/b.md", "[[docs/plan.pdf]] and [[nowhere]]\n")
	w.seed("docs/plan.pdf", "P")
	w.commit()
	r := newRig(t, w)
	says := func(when string, want ...string) {
		t.Helper()
		var got []string
		for _, f := range r.x.Findings() {
			got = append(got, f.Cause)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q; want %q", when, got, want)
		}
	}
	const pic, none = "link [[pic.png]] names no item", "link [[nowhere]] names no item"
	says("no picture", pic, none)
	r.edit("docs/pic.png", "P")
	r.burst()
	says("the picture came", none)
	if to := r.x.Links("docs/a.md"); len(to) != 1 || to[0].To != "" {
		t.Errorf("the picture is no item: %+v", to)
	}
	w.tree.Delete("docs/pic.png")
	r.src.Write("docs/pic.png")
	r.burst()
	says("the picture went", pic, none)
}
