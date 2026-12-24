package items

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/watch"
	"se/internal/items/itemkit"
	"se/internal/msg"
)

// since asks files/since as a reader does, for the changes after mark.
func (r *rig) since(mark string) itemkit.Changes {
	r.t.Helper()
	ch, err := itemkit.AskRecord[itemkit.Changes](r.bus, "sentinel", "s-41", itemkit.SinceName, map[string]any{itemkit.FieldMark: mark})
	if err != nil {
		r.t.Fatal(err)
	}
	return ch
}

// told gives the mark in files/changed.
func (r *rig) told() string {
	r.t.Helper()
	v, err := r.reader.Read(itemkit.FilesName)
	if err != nil || len(v.Messages) != 1 {
		r.t.Fatalf("%s: %+v %v; want one mark", itemkit.FilesName, v, err)
	}
	mark, _ := v.Messages[0].(*msg.State).Values[itemkit.FieldMark].(string)
	return mark
}

// newSince gives a rig that answers files/since, and the mark after its start.
func newSince(t *testing.T, seeds map[string]string) (*rig, string) {
	t.Helper()
	w := newWorld(t)
	for p, text := range seeds {
		w.seed(p, text)
	}
	w.commit()
	r := newRig(t, w)
	stop, err := NewServer(r.x, w.tree).Serve(w.port)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	first := r.since("")
	if !first.New || len(first.Paths) != 0 {
		t.Fatalf("an ask with no mark: %+v; want new, with no paths", first)
	}
	return r, first.Mark
}

// IT1.6: each reader gets what changed after its own mark: the files of every kind, the IDs that came or went, and the
// IDs that two items name. files/changed tells the last mark, so a reader knows when to ask.
func TestSinceNamesWhatChanged(t *testing.T) {
	r, mark := newSince(t, map[string]string{"docs/a.md": item("REQ-AAAAA", "A", ""), "docs/b.md": item("REQ-BBBBB", "B", ""),
		"docs/c.md": "C.\n", "src/f.go": "package src\n"})
	start := mark
	for _, c := range []struct{ name, path, text, paths, ids, twice string }{
		{"code", "src/f.go", "package src // now\n", "src/f.go", "", ""},
		{"text with no ID", "docs/c.md", "C, a mention of REQ-CCCCC.\n", "docs/c.md", "", ""},
		{"another title", "docs/a.md", item("REQ-AAAAA", "A2", ""), "docs/a.md", "", ""},
		{"the ID goes, another comes", "docs/a.md", item("REQ-DDDDD", "A2", ""), "docs/a.md", "REQ-AAAAA REQ-DDDDD", ""},
		{"a second item has the ID", "docs/c.md", item("REQ-BBBBB", "C", ""), "docs/c.md", "", "REQ-BBBBB"},
		{"it has it no more", "docs/c.md", "C.\n", "docs/c.md", "", "REQ-BBBBB"},
		{"an item goes", "docs/b.md", "", "docs/b.md", "REQ-BBBBB", ""},
	} {
		if c.text == "" {
			r.tree.Delete(c.path)
			r.src.Write(c.path)
		} else {
			r.edit(c.path, c.text)
		}
		r.burst()
		ch := r.since(mark)
		if got := [3]string{strings.Join(ch.Paths, " "), strings.Join(ch.IDs, " "), strings.Join(ch.Twice, " ")}; got != [3]string{c.paths, c.ids, c.twice} || ch.New || ch.All {
			t.Errorf("%s: %+v; want the files %q, the IDs %q, twice %q", c.name, ch, c.paths, c.ids, c.twice)
		}
		if ch.Mark == mark || r.told() != ch.Mark {
			t.Errorf("%s: the mark is %s, files/changed holds %s, and it was %s", c.name, ch.Mark, r.told(), mark)
		}
		mark = ch.Mark
	}
	if ch := r.since(start); len(ch.Paths) != 4 || len(ch.IDs) != 3 {
		t.Errorf("after the first mark: %+v; want the four files once each", ch)
	}
	if ch := r.since(mark); len(ch.Paths)+len(ch.IDs)+len(ch.Twice) != 0 || ch.Mark != mark {
		t.Errorf("after the last mark: %+v; want no change", ch)
	}
}

// IT1.6: a document with the bytes that the index knows, and a file that SE keeps on this machine only, are no change.
func TestNoChangeIsNotTold(t *testing.T) {
	r, mark := newSince(t, map[string]string{"docs/a.md": item("REQ-AAAAA", "A", "")})
	r.edit("docs/a.md", item("REQ-AAAAA", "A", ""))
	r.edit(".se/op.log", "x\n")
	r.burst()
	if ch := r.since(mark); len(ch.Paths) != 0 || r.told() != mark {
		t.Errorf("%+v, files/changed holds %s; want no change after %s", ch, r.told(), mark)
	}
}

// IT1.6: after lost events the paths are those that can have changed: each file that differs from the commit now, and each
// that did before.
func TestSinceAfterLostEvents(t *testing.T) {
	r, _ := newSince(t, map[string]string{"src/f.go": "package f\n", "src/g.go": "package g\n", "src/h.go": "package h\n",
		"docs/a.md": item("REQ-AAAAA", "A", "")})
	r.edit("src/f.go", "package f2\n")
	r.burst()
	mark := r.since("").Mark
	r.seed("src/f.go", "package f\n") // as the commit has it: Git does not name it
	r.seed("src/g.go", "package g2\n")
	r.seed("docs/a.md", item("REQ-BBBBB", "A", ""))
	r.src.Lose(nil)
	r.burst()
	ch := r.since(mark)
	if want := []string{"docs/a.md", "src/f.go", "src/g.go"}; !slices.Equal(ch.Paths, want) || len(ch.IDs) != 2 || ch.All {
		t.Errorf("%+v; want the files %v and the two IDs", ch, want)
	}
}

// IT1.6: a mark of another start of the index tells the reader that nothing it knew holds; a mark from before more
// changes than the index keeps tells that each file may have changed.
func TestSinceAMarkThatIsGone(t *testing.T) {
	r, mark := newSince(t, map[string]string{"docs/a.md": "A.\n"})
	if ch := r.since("0.1"); !ch.New {
		t.Errorf("a mark of another start: %+v; want new", ch)
	}
	ps := make([]string, most+1)
	for i := range ps {
		ps[i] = fmt.Sprintf("out/%d.o", i)
	}
	r.x.mu.Lock()
	r.x.journal.moved(ps...)
	r.x.mu.Unlock()
	ch := r.since(mark)
	if !ch.All || len(ch.Paths) != 0 {
		t.Errorf("after %d changes: all %v, %d paths; want all, with no path", len(ps), ch.All, len(ch.Paths))
	}
	r.edit("docs/a.md", "A2.\n")
	r.burst()
	if ch := r.since(ch.Mark); ch.All || !slices.Equal(ch.Paths, []string{"docs/a.md"}) {
		t.Errorf("after the next change: %+v; want the one file", ch)
	}
}

// IT1.6: when the watcher door ends, the index tries another one each minute. What changed in between counts at that time,
// also when no door opens, and an ask does not wait for it.
func TestTheWatcherStartsAgain(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", item("REQ-AAAAA", "A", ""))
	w.commit()
	x, _ := w.start()
	full := errors.New("no more watches")
	next := watch.NewFake()
	opens := make(chan error, 2)
	r := watchAgain(t, w, x, nil, func() (sio.Watcher, error) {
		err := <-opens
		if err != nil {
			return nil, err
		}
		return next, nil
	})
	minute := func() Burst {
		t.Helper()
		for range 1000 {
			r.clock.Advance(openWait)
			select {
			case b := <-r.bursts:
				return b
			case <-time.After(5 * time.Millisecond):
			}
		}
		t.Fatal("the index does not look again after a minute")
		return Burst{}
	}
	opens <- full
	_ = r.src.Close()
	w.seed("docs/b.md", item("REQ-BBBBB", "B", ""))
	if b := minute(); !slices.Equal(b.Changed, []string{"docs/b.md"}) {
		t.Errorf("with no door: %+v; want the file that changed since", b)
	}
	w.seed("docs/c.md", item("REQ-CCCCC", "C", ""))
	if err := r.w.Fresh(); err != nil || !has(x, "docs/c.md") {
		t.Errorf("an ask with no door: %v; want docs/c.md in the index", err)
	}
	opens <- nil
	minute()
	w.seed("docs/a.md", item("REQ-DDDDD", "A", ""))
	next.Write("docs/a.md")
	if b := r.burst(); !slices.Equal(b.Changed, []string{"docs/a.md"}) {
		t.Errorf("with the next door: %+v; want its change", b)
	}
}

func has(x *Index, p string) bool {
	_, ok := x.Get(p)
	return ok
}
