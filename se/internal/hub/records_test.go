package hub

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	sio "se/internal/io/port"
)

// A module keeps its records on the disk of the hub (LOG1.4), and a part of another program does each operation as one in
// the daemon does: an entry by its key, and lines in order, also more of them than one message takes. The values of the
// workspace are no records.
func TestTheRecordsOfAPart(t *testing.T) {
	h := newHostRig(t)
	far, end, err := newLocal(t, h.c).Forwarded(h.top, keptBus{h.bus}, "sentinel", "agent")
	if err != nil {
		t.Fatal(err)
	}
	defer end()
	for name, hb := range map[string]sio.Hub{"daemon": keptBus{h.bus}, "forwarded": far} {
		t.Run(name, func(t *testing.T) {
			r := hb.(sio.Recorder)
			n := sio.RecordNames{Bucket: "kept-" + name, Stream: "LINES_" + name, Subjects: []string{name + ".>"}}
			b, err := r.Bucket("sentinel", n)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := b.Get("a"); !errors.Is(err, sio.ErrNoKey) {
				t.Errorf("a key that is not there: %v; want %v", err, sio.ErrNoKey)
			}
			for _, k := range []string{"a", "b"} {
				if _, err := b.Put(k, []byte("entry "+k)); err != nil {
					t.Fatal(err)
				}
			}
			if d, rev, err := b.Get("a"); err != nil || string(d) != "entry a" || rev == 0 {
				t.Errorf("the entry a: %q %d %v", d, rev, err)
			}
			if err := b.Delete("a"); err != nil {
				t.Fatal(err)
			}
			if ks, err := b.Keys(); err != nil || !slices.Equal(ks, []string{"b"}) {
				t.Errorf("the keys %v %v; want b", ks, err)
			}
			if _, err := r.Bucket("sentinel", sio.RecordNames{Bucket: BucketName("x")}); err == nil {
				t.Error("a module opens the values of a workspace as its records")
			}

			s, err := r.Stream("sentinel", n)
			if err != nil {
				t.Fatal(err)
			}
			long := strings.Repeat("x", linesSize/3)
			for i := range 10 {
				if seq, err := s.Append(name+".a", strconv.Itoa(i)+long); err != nil || seq != uint64(i*2+1) {
					t.Fatalf("line %d: %d %v", i, seq, err)
				}
				if _, err := s.Append(name+".b", "other"); err != nil {
					t.Fatal(err)
				}
			}
			next := 0
			if err := s.Read(name+".a", func(line string) error {
				if line != strconv.Itoa(next)+long {
					t.Errorf("line %d is %q", next, line[:min(len(line), 20)])
				}
				next++
				return nil
			}); err != nil || next != 10 {
				t.Errorf("read %d lines, %v; want 10", next, err)
			}
			enough := errors.New("enough")
			if err := s.Read(name+".a", func(string) error { return enough }); !errors.Is(err, enough) {
				t.Errorf("a reader that stops: %v", err)
			}
		})
	}
}
