package hub

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/io/clock"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/msg/contract"
)

// The value suite of HUB1.5: values live in one bucket per workspace in the hub's memory. It runs on the fake
// machine and the static router always, and on the real machine with SE_REAL=1.

// openOn gives a bus of workspace ws with the contracts c on the machine x, and closes it at the end.
func openOn(t *testing.T, x machine, ws string, c Contracts) *Bus {
	t.Helper()
	var b *Bus
	var err error
	if x.static != nil {
		b, err = OpenStatic(x.static, x.c, ws, c, Options{})
	} else {
		b, err = Open(x.m, x.c, ws, c, Options{})
	}
	if err != nil {
		t.Fatalf("Open %s: %v", ws, err)
	}
	t.Cleanup(b.Close)
	return b
}

// findingsSet is the set in groups that the suite uses.
const findingsSet = "findings/sentinel"

// found gives a finding of severity on a line of path.
func found(path string, line int, severity string) *msg.Finding {
	return &msg.Finding{ID: fmt.Sprintf("chk-030@%s:%d", path, line), Rule: "chk-030", Severity: severity, Path: path,
		Line: line, Cause: "c", Expectation: "e", Remedy: "r", Link: "se help chk-030"}
}

// endsAfter is the bucket of a writer that ends after its next puts.
type endsAfter struct {
	Bucket
	puts int
}

func (b *endsAfter) Put(key string, data []byte) (uint64, error) {
	return b.ends(func() (uint64, error) { return b.Bucket.Put(key, data) })
}

func (b *endsAfter) Swap(key string, data []byte, rev uint64) (uint64, error) {
	return b.ends(func() (uint64, error) { return b.Bucket.Swap(key, data, rev) })
}

func (b *endsAfter) ends(put func() (uint64, error)) (uint64, error) {
	if b.puts--; b.puts < 0 {
		return 0, errors.New("the writer ended")
	}
	return put()
}

// between is the bucket of a writer that another writer overtakes: other runs once, before the put number at.
type between struct {
	Bucket
	at    int
	other func()
}

func (b *between) step() {
	if b.at--; b.at == 0 {
		b.other()
	}
}

func (b *between) Put(key string, data []byte) (uint64, error) {
	b.step()
	return b.Bucket.Put(key, data)
}

func (b *between) Swap(key string, data []byte, rev uint64) (uint64, error) {
	b.step()
	return b.Bucket.Swap(key, data, rev)
}

// refusing is a bucket that refuses each swap, though nobody else writes.
type refusing struct{ Bucket }

func (refusing) Swap(string, []byte, uint64) (uint64, error) { return 0, ErrMoved }

// soon runs do and fails the test when it does not come back.
func soon(t *testing.T, do func() error) error {
	t.Helper()
	end := make(chan error, 1)
	go func() { end <- do() }()
	select {
	case err := <-end:
		return err
	case <-time.After(20 * time.Second): // a hang guard only
		t.Fatal("the write goes on for ever")
		return nil
	}
}

// bucketOf gives the value bucket of the bus b.
func bucketOf(t *testing.T, b *Bus) Bucket {
	t.Helper()
	bk, err := b.conn.Bucket(BucketName(b.workspace), Memory)
	if err != nil {
		t.Fatalf("the bucket of %s: %v", b.workspace, err)
	}
	return bk
}

// otherDefaults gives the embedded contracts with another default of work/state.
func otherDefaults(t *testing.T) Contracts {
	t.Helper()
	c := embedded(t)
	old := `values: {Q: "?", N: "?"`
	src := contract.Source(msg.ContractsCUE, contract.Own())
	if !strings.Contains(src, old) {
		t.Fatalf("the contracts have no %s in the default of work/state", old)
	}
	ck, err := contract.Compile(strings.Replace(src, old, `values: {Q: 0, N: "?"`, 1))
	if err != nil {
		t.Fatal(err)
	}
	c.Checker = ck
	return c
}

func valueSuite(t *testing.T, newMachine func(t *testing.T) machine) {
	t.Run("a value outlives its writer", func(t *testing.T) {
		x := newMachine(t)
		writer := openOn(t, x, "ws-one", embedded(t))
		if err := portOf(t, writer, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
			t.Fatal(err)
		}
		writer.Close()
		if err := portOf(t, writer, "work").Write("work/state", one(t, "state/se-status.yaml")); err == nil {
			t.Error("a closed bus writes")
		}
		reader := openOn(t, x, "ws-one", embedded(t))
		v, err := portOf(t, reader, "agent").Read("work/state")
		if err != nil || !v.Provided || len(v.Messages) != 1 {
			t.Fatalf("after the writer closed: %+v %v; want the written value, provided", v, err)
		}
		if s := msg.StampOf(v.Messages[0]); s.Source != "work" || s.At == "" {
			t.Errorf("the value keeps its writer's stamp: %+v", s)
		}
	})
	t.Run("a read without a writer gives the default from the bucket", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		raw, _, err := bucketOf(t, b).Get("work/state")
		if err != nil || !bytes.HasPrefix(raw, []byte(`{"default":`)) {
			t.Fatalf("the seed entry of work/state: %s %v", raw, err)
		}
	})
	t.Run("a watch sees the writes after it in order, the last one always", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		work := portOf(t, b, "work")
		before := one(t, "state/se-status.yaml").(*msg.State)
		before.Values["W"] = 0
		if err := work.Write("work/state", before); err != nil {
			t.Fatal(err)
		}
		var mu sync.Mutex
		var got []float64
		stop, err := portOf(t, b, "pages").Watch("work/state", func(v sio.Value) {
			mu.Lock()
			defer mu.Unlock()
			if !v.Provided {
				t.Errorf("a watch gave a value not provided: %+v", v)
			}
			w, _ := v.Messages[0].(*msg.State).Values["W"].(float64)
			got = append(got, w)
		})
		if err != nil {
			t.Fatalf("Watch: %v", err)
		}
		defer stop()
		for i := 1; i <= 2; i++ {
			s := one(t, "state/se-status.yaml").(*msg.State)
			s.Values["W"] = i
			if err := work.Write("work/state", s); err != nil {
				t.Fatal(err)
			}
		}
		if err := waitFor(func() bool { mu.Lock(); defer mu.Unlock(); return len(got) > 0 && got[len(got)-1] == 2 }); err != nil {
			t.Fatalf("the watcher got %v, want the last write 2", got)
		}
		openOn(t, x, "ws-one", embedded(t)) // a second open seeds nothing
		time.Sleep(20 * time.Millisecond)   // a third delivery would come now on the real hub
		mu.Lock()
		defer mu.Unlock()
		// Two quick writes may reach a real watcher as one (HUB1.13): [1 2] or [2], never 0, never out of order.
		if !slices.Equal(got, []float64{1, 2}) && !slices.Equal(got, []float64{2}) {
			t.Errorf("the watcher got %v, want [1 2] or [2]: in order, the last one, none before the watch", got)
		}
	})
	t.Run("the bus seeds the bucket once", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		bk := bucketOf(t, b)
		keys, err := bk.Keys()
		if err != nil {
			t.Fatal(err)
		}
		want := append(slices.Sorted(func(yield func(string) bool) {
			for n := range b.defaults {
				if !yield(n) {
					return
				}
			}
		}), seedKey)
		slices.Sort(want)
		slices.Sort(keys)
		if !slices.Equal(keys, want) {
			t.Fatalf("the bucket's keys: %v; want one per value and %s: %v", keys, seedKey, want)
		}
		_, rev, _ := bk.Get("work/state")
		_, seedRev, _ := bk.Get(seedKey)
		openOn(t, x, "ws-one", embedded(t))
		_, rev2, _ := bk.Get("work/state")
		_, seedRev2, _ := bk.Get(seedKey)
		if rev2 != rev || seedRev2 != seedRev {
			t.Errorf("a second open wrote again: work/state %d -> %d, %s %d -> %d", rev, rev2, seedKey, seedRev, seedRev2)
		}
	})
	t.Run("a changed contract resets the values", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		if err := portOf(t, b, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
			t.Fatal(err)
		}
		if _, err := bucketOf(t, b).Put("old-name", []byte(`[]`)); err != nil {
			t.Fatal(err)
		}
		newer := openOn(t, x, "ws-one", otherDefaults(t))
		v, err := portOf(t, newer, "agent").Read("work/state")
		if err != nil || v.Provided || len(v.Messages) != 1 || v.Messages[0].(*msg.State).Values["Q"] != 0.0 {
			t.Fatalf("work/state after a contract change: %+v %v; want the new default, not provided", v, err)
		}
		if _, _, err := bucketOf(t, newer).Get("old-name"); !errors.Is(err, sio.ErrNoKey) {
			t.Errorf("a key that is no standard name stays after the reset: %v", err)
		}
	})
	t.Run("another build with the same defaults resets nothing", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		if err := portOf(t, b, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
			t.Fatal(err)
		}
		other := embedded(t)
		ck, err := contract.Compile(contract.Source(msg.ContractsCUE, contract.Own()) + "\n// another build\n")
		if err != nil {
			t.Fatal(err)
		}
		other.Checker = ck
		for _, c := range []Contracts{other, embedded(t)} { // the other build, then the first one again
			if v, err := portOf(t, openOn(t, x, "ws-one", c), "agent").Read("work/state"); err != nil || !v.Provided {
				t.Fatalf("work/state after another build opened the workspace: %+v %v; want the written value", v, err)
			}
		}
		// The other build may keep a shape that this one refuses, so this one checks what it reads now.
		if _, err := bucketOf(t, b).Put("work/state", []byte(`[{"type":"state","v":1,"kind":"","values":{}}]`)); err != nil {
			t.Fatal(err)
		}
		_, err = portOf(t, b, "agent").Read("work/state")
		refusal(t, err, "the value work/state")
	})
	t.Run("an equal write is not published, an event is", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		for _, c := range []struct {
			instance, name, fixture string
			again                   bool // the equal write is published
		}{{"work", "work/state", "state/se-status.yaml", false}, {"sentinel", "findings/sentinel", "finding/i2-w1.yaml", false},
			{"agent", "session/events", "session/a-compaction.yaml", true}, {"items", "items/changed", "item/a-hand-edit-of-f12.yaml", true}} {
			w := portOf(t, b, c.instance)
			var revs [2]uint64
			for i := range revs {
				if err := w.Write(c.name, one(t, c.fixture)); err != nil {
					t.Fatal(err)
				}
				_, revs[i], _ = bucketOf(t, b).Get(c.name)
			}
			if again := revs[1] != revs[0]; again != c.again {
				t.Errorf("%s: an equal write is published: %v; want %v", c.name, again, c.again)
			}
		}
	})
	t.Run("a change of a group leaves the other groups alone", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		w, r, bk := portOf(t, b, "sentinel"), portOf(t, b, "pages"), bucketOf(t, b)
		if v, err := r.Count(findingsSet); err != nil || v.Provided || !v.Unknown {
			t.Fatalf("the counts before a write: %+v %v; want unknown", v, err)
		}
		if err := w.Change(findingsSet, []string{"a.md"}, func(now []msg.Message) ([]msg.Message, error) { return now, nil }); err != nil {
			t.Fatal(err)
		}
		if v, _ := r.Count(findingsSet); v.Provided {
			t.Error("a change that changes nothing wrote the set")
		}
		if err := w.Write(findingsSet, found("a.md", 1, "error"), found("a.md", 2, "warning"), found("b.md", 1, "warning")); err != nil {
			t.Fatal(err)
		}
		_, before, _ := bk.Get(groupKey(findingsSet, "b.md"))
		err := w.Change(findingsSet, []string{"a.md"}, func(now []msg.Message) ([]msg.Message, error) {
			if len(now) != 2 {
				t.Errorf("the change got %d members; want the 2 of a.md", len(now))
			}
			return []msg.Message{found("a.md", 1, "critical")}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, after, _ := bk.Get(groupKey(findingsSet, "b.md")); after != before {
			t.Error("the change wrote the entry of b.md too")
		}
		v, err := r.Count(findingsSet)
		if err != nil || !v.Provided || len(v.Messages) != 0 || !maps.Equal(v.Counts, map[string]int{"critical": 1, "warning": 1}) {
			t.Errorf("the counts: %+v %v; want 1 critical, 1 warning, no member", v, err)
		}
		if v, err := r.Read(findingsSet); err != nil || len(v.Messages) != 2 {
			t.Errorf("the whole set: %d members %v; want 2", len(v.Messages), err)
		}
		if v, err := r.Read("findings/*", "b.md"); err != nil || len(v.Messages) != 1 {
			t.Errorf("the group b.md of the family: %d members %v; want 1", len(v.Messages), err)
		}
	})
	t.Run("a set is known when its writer gave all of it", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		w := portOf(t, b, "sentinel")
		look := func(when string, part bool, n int) {
			t.Helper()
			v, err := w.Read(findingsSet)
			c, cerr := w.Count(findingsSet)
			if err != nil || cerr != nil || v.Provided == part || v.Unknown != part || len(v.Messages) != n || c.Provided == part || c.Unknown != part {
				t.Errorf("%s: %+v %v, counts %+v %v; want %d members, the rest unknown: %v", when, v, err, c, cerr, n, part)
			}
			f, err := portOf(t, b, "pages").Count("findings/*")
			if err != nil || slices.Contains(f.Missing, findingsSet) != part {
				t.Errorf("%s: the family misses %v %v; want %s in it: %v", when, f.Missing, err, findingsSet, part)
			}
		}
		one := func(ms ...msg.Message) {
			t.Helper()
			err := w.Change(findingsSet, []string{"a.md"}, func([]msg.Message) ([]msg.Message, error) { return ms, nil })
			if err != nil {
				t.Fatal(err)
			}
		}
		one(found("a.md", 1, "error"))
		look("after the first group", true, 1)
		one()
		look("after the group is empty again", true, 0)
		one(found("a.md", 1, "error"))
		if err := w.Write(findingsSet, found("a.md", 1, "error")); err != nil { // the same members, and now it is all
			t.Fatal(err)
		}
		look("after a write of the whole set", false, 1)
		one()
		look("after a change of the known set", false, 0)
	})
	t.Run("a refused change writes nothing", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		w := portOf(t, b, "sentinel")
		bad := found("a.md", 2, "warning")
		bad.Expectation = ""
		for what, ms := range map[string][]msg.Message{"a member out of the shape": {found("a.md", 1, "error"), bad},
			"a member of a group it does not name": {found("b.md", 1, "error")}} {
			err := w.Change(findingsSet, []string{"a.md"}, func([]msg.Message) ([]msg.Message, error) { return ms, nil })
			refusal(t, err)
			if v, _ := w.Read(findingsSet); v.Provided {
				t.Errorf("%s: the set is written: %+v", what, v)
			}
		}
		_, err := portOf(t, b, "work").Count("work/packages")
		refusal(t, err, "no set in groups")
	})
	t.Run("a write of the whole set counts anew", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		w := portOf(t, b, "sentinel")
		ms := []msg.Message{found("a.md", 1, "error"), found("b.md", 1, "error")}
		if err := w.Write(findingsSet, ms...); err != nil {
			t.Fatal(err)
		}
		if err := w.Write(findingsSet, ms[1], found("c.md", 1, "warning")); err != nil {
			t.Fatal(err)
		}
		if v, _ := w.Count(findingsSet); !maps.Equal(v.Counts, map[string]int{"error": 1, "warning": 1}) {
			t.Errorf("the counts after a second whole write: %v; want 1 error, 1 warning", v.Counts)
		}
		if v, _ := w.Read(findingsSet); len(v.Messages) != 2 {
			t.Errorf("the set after a second whole write: %d members; want 2", len(v.Messages))
		}
	})
	t.Run("a writer that ends in its change leaves no wrong count", func(t *testing.T) {
		for _, c := range []struct {
			what   string
			puts   int // the entries that the writer writes before it ends
			first  bool
			counts map[string]int // what a reader counts then; nil: not known
		}{{"before the entry", 1, false, map[string]int{"error": 1}}, {"before the counts", 2, false, map[string]int{"error": 2}},
			{"in the first write", 1, true, nil}} {
			x := newMachine(t)
			b := openOn(t, x, "ws-one", embedded(t))
			w := portOf(t, b, "sentinel")
			change := func(path string) error {
				return w.Change(findingsSet, []string{path}, func([]msg.Message) ([]msg.Message, error) {
					return []msg.Message{found(path, 1, "error")}, nil
				})
			}
			if !c.first {
				if err := w.Write(findingsSet, found("a.md", 1, "error")); err != nil {
					t.Fatal(err)
				}
			}
			whole := b.values
			b.values = &endsAfter{whole, c.puts}
			refusal(t, change("b.md"), "the writer ended")
			b.values = whole
			if v, err := w.Count(findingsSet); err != nil || v.Provided == c.first || !maps.Equal(v.Counts, c.counts) {
				t.Errorf("a writer that ended %s: the counts are %v %v; want %v", c.what, v.Counts, err, c.counts)
			}
			if err := change("b.md"); err != nil { // the next check of the file
				t.Fatal(err)
			}
			want := map[string]int{"error": 2}
			if c.first {
				want["error"] = 1
			}
			if v, err := w.Count(findingsSet); err != nil || !maps.Equal(v.Counts, want) {
				t.Errorf("a writer that ended %s: the counts after the next change are %v %v; want %v", c.what, v.Counts, err, want)
			}
		}
	})
	t.Run("two processes that change a set at once leave true counts", func(t *testing.T) {
		for at := 1; at <= 4; at++ { // each put of the first writer: its open, its two entries, its counts
			x := newMachine(t)
			one, two := openOn(t, x, "ws-one", embedded(t)), openOn(t, x, "ws-one", embedded(t))
			finds := func(b *Bus, paths ...string) {
				var ms []msg.Message
				for _, p := range paths {
					ms = append(ms, found(p, 1, "error"))
				}
				if err := portOf(t, b, "sentinel").Change(findingsSet, paths, func([]msg.Message) ([]msg.Message, error) { return ms, nil }); err != nil {
					t.Fatal(err)
				}
			}
			finds(one, "a.md")
			one.values = &between{one.values, at, func() { finds(two, "b.md") }}
			finds(one, "c.md", "d.md")
			if v, err := portOf(t, two, "sentinel").Count(findingsSet); err != nil || v.Counts["error"] != 4 {
				t.Errorf("overtaken before put %d: the counts are %v %v; want 4 errors", at, v.Counts, err)
			}
		}
	})
	t.Run("a set is written again after another build took its entry away", func(t *testing.T) {
		for _, ms := range [][]msg.Message{nil, {found("a.md", 1, "error")}} {
			x := newMachine(t)
			b := openOn(t, x, "ws-one", embedded(t))
			port := portOf(t, b, "sentinel")
			if err := port.Write(findingsSet, found("b.md", 1, "error")); err != nil {
				t.Fatal(err)
			}
			bk := bucketOf(t, b)
			for _, k := range []string{findingsSet, groupKey(findingsSet, "b.md")} {
				if err := bk.Delete(k); err != nil {
					t.Fatal(err)
				}
			}
			if err := soon(t, func() error { return port.Write(findingsSet, ms...) }); err != nil {
				t.Errorf("the write of %d findings: %v", len(ms), err)
			}
			if v, err := port.Count(findingsSet); err != nil || !v.Provided || v.Counts["error"] != len(ms) {
				t.Errorf("after the write of %d findings: %+v %v", len(ms), v, err)
			}
		}
	})
	t.Run("a write that the hub refuses for ever ends", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		b.values = refusing{b.values}
		refusal(t, soon(t, func() error { return portOf(t, b, "sentinel").Write(findingsSet, found("a.md", 1, "error")) }),
			"which nobody else writes")
	})
	t.Run("the next check of a file closes the change of a writer that ended", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		change := func(path string) error {
			return portOf(t, b, "sentinel").Change(findingsSet, []string{path}, func([]msg.Message) ([]msg.Message, error) {
				return []msg.Message{found(path, 1, "error")}, nil
			})
		}
		if err := change("a.md"); err != nil {
			t.Fatal(err)
		}
		woke := make(chan map[string]int, 9)
		stop, err := portOf(t, b, "work").Watch("findings/*", func(v sio.Value) { woke <- v.Counts })
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		whole := b.values
		b.values = &endsAfter{whole, 2} // the open and the entry; the counts do not follow
		refusal(t, change("b.md"), "the writer ended")
		b.values = whole
		if err := change("b.md"); err != nil { // the check finds the same: no entry changes
			t.Fatal(err)
		}
		select {
		case got := <-woke:
			if got["error"] != 2 {
				t.Errorf("the watcher got %v; want 2 errors", got)
			}
		case <-time.After(2 * time.Second):
			t.Error("the watcher never got the counts: the change is still open")
		}
	})
	t.Run("a change of some groups does not make the whole set known", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		w, r := portOf(t, b, "sentinel"), portOf(t, b, "pages")
		add := func(now []msg.Message) ([]msg.Message, error) { return []msg.Message{found("a.md", 1, "error")}, nil }
		if err := w.Change(findingsSet, []string{"a.md"}, add); err != nil {
			t.Fatal(err)
		}
		for _, read := range []func(string) (sio.Value, error){r.Count, func(n string) (sio.Value, error) { return r.Read(n) }} {
			if v, err := read(findingsSet); err != nil || v.Provided || !v.Unknown || v.Counts["error"]+len(v.Messages) != 1 {
				t.Errorf("one group was written: %+v %v; want its member, and the set not known", v, err)
			}
		}
		keep := func(now []msg.Message) ([]msg.Message, error) { return now, nil }
		if err := w.Change(findingsSet, nil, keep); err != nil {
			t.Fatal(err)
		}
		if v, err := r.Count(findingsSet); err != nil || !v.Provided || v.Unknown || v.Counts["error"] != 1 {
			t.Errorf("after a change of the whole set: %+v %v; want it known, with 1 error", v, err)
		}
	})
	t.Run("a watcher of a set wakes when a member changes and the counts do not", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		w := portOf(t, b, "sentinel")
		woke := make(chan map[string]int, 9)
		stop, err := portOf(t, b, "work").Watch("findings/*", func(v sio.Value) { woke <- v.Counts })
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		for line := 1; line < 3; line++ {
			if err := w.Write(findingsSet, found("a.md", line, "error")); err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-woke:
				if got["error"] != 1 {
					t.Errorf("the watch gave %v; want 1 error", got)
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("the watch got no write of line %d", line)
			}
		}
	})
	t.Run("workspaces keep their own values", func(t *testing.T) {
		x := newMachine(t)
		one_ := openOn(t, x, "ws-one", embedded(t))
		two := openOn(t, x, "ws-two", embedded(t))
		if err := portOf(t, one_, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
			t.Fatal(err)
		}
		if v, err := portOf(t, two, "agent").Read("work/state"); err != nil || v.Provided {
			t.Errorf("ws-two reads the value of ws-one: %+v %v", v, err)
		}
	})
}

// A stopped hub starts at the defaults (DEC-U73): on the fake and the real machine, which have a hub to stop.
func restartSuite(t *testing.T, newMachine func(t *testing.T) machine, dir func(x machine) string) {
	t.Run("a stopped hub starts at the defaults", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", embedded(t))
		s := one(t, "state/se-status.yaml").(*msg.State)
		s.Values["mark"] = "kept-only-in-memory-41"
		if err := portOf(t, b, "work").Write("work/state", s); err != nil {
			t.Fatal(err)
		}
		x.kill()
		b.Close()
		if err := waitFor(func() bool {
			_, err := x.m.Dial(standingURL(x.m), "x")
			return err != nil && !errors.Is(err, ErrUnknownToken)
		}); err != nil {
			t.Fatal("the killed hub still answers")
		}
		again := openOn(t, x, "ws-one", embedded(t))
		if v, err := portOf(t, again, "agent").Read("work/state"); err != nil || v.Provided {
			t.Errorf("after a hub restart: %+v %v; want the default, not provided", v, err)
		}
		if d := dir(x); d != "" {
			_ = filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
				if err == nil && !e.IsDir() {
					if b, _ := os.ReadFile(p); bytes.Contains(b, []byte("kept-only-in-memory-41")) {
						t.Errorf("a value is on disk: %s", p)
					}
				}
				return nil
			})
		}
	})
}

// standingURL gives the URL of the standing file of m, or "".
func standingURL(m Machine) string {
	st, err := m.Standing()
	if err != nil {
		return ""
	}
	return st.URL
}

func TestValuesLocal(t *testing.T) {
	newMachine := func(t *testing.T) machine {
		f := newLocal(t, clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
		return machine{m: f, c: f.Clock, kill: f.Kill}
	}
	valueSuite(t, newMachine)
	restartSuite(t, newMachine, func(machine) string { return "" })
}

func TestValuesStatic(t *testing.T) {
	valueSuite(t, func(t *testing.T) machine {
		return machine{c: clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)), static: NewStatic(clock.Real{})}
	})
}

func TestValuesReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	valueSuite(t, func(t *testing.T) machine { return realMachine(t) })
	restartSuite(t, func(t *testing.T) machine { return realMachine(t) },
		func(x machine) string { return x.m.(Real).Dir })
}

// The bucket name keeps the workspace in it.
func TestBucketName(t *testing.T) {
	if got := BucketName("ws-one"); got != "values_ws-one" || strings.ContainsAny(got, ". /") {
		t.Errorf("BucketName: %q", got)
	}
}
