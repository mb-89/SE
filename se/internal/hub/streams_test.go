package hub

import (
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"se/internal/io/clock"
	sio "se/internal/io/port"
)

// The record suite of LOG1.4: a stream and a bucket of file storage keep their entries across a stopped hub; a
// bucket of memory does not. It runs on the local machine always, and on the real machine with SE_REAL=1.

// readAll gives the entries of subject in the stream.
func readAll(t *testing.T, s Stream, subject string) []string {
	t.Helper()
	var got []string
	if err := s.Read(subject, func(d string) error { got = append(got, d); return nil }); err != nil {
		t.Fatalf("Read %s: %v", subject, err)
	}
	return got
}

// restart stops the hub of x as a crash does, waits until it is gone, and starts it again for ws.
func restart(t *testing.T, x machine, conn Conn, ws string) Conn {
	t.Helper()
	conn.Close()
	x.kill()
	if err := waitFor(func() bool {
		_, err := x.m.Dial(standingURL(x.m), "x")
		return err != nil && !errors.Is(err, ErrUnknownToken)
	}); err != nil {
		t.Fatal("the killed hub still answers")
	}
	again, _, err := Start(x.m, x.c, ws)
	if err != nil {
		t.Fatalf("Start after the stop: %v", err)
	}
	t.Cleanup(again.Close)
	return again
}

func recordSuite(t *testing.T, newMachine func(t *testing.T) machine) {
	t.Run("a stream keeps its subjects apart, in order (G1)", func(t *testing.T) {
		x := newMachine(t)
		conn, _, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(conn.Close)
		s, err := conn.Stream("LOG_ws-one", []string{"log.>"}, StreamLimits{})
		if err != nil {
			t.Fatalf("Stream: %v", err)
		}
		for _, e := range [][2]string{{"log.a", "a1"}, {"log.b", "b1"}, {"log.a", "a2"}, {"log.b", "b2"}, {"log.a", "a3"}} {
			if _, err := s.Append(e[0], e[1]); err != nil {
				t.Fatalf("Append %v: %v", e, err)
			}
		}
		if got := readAll(t, s, "log.a"); !slices.Equal(got, []string{"a1", "a2", "a3"}) {
			t.Errorf("log.a: %v", got)
		}
		if got := readAll(t, s, "log.b"); !slices.Equal(got, []string{"b1", "b2"}) {
			t.Errorf("log.b: %v", got)
		}
		if got := readAll(t, s, "log.none"); len(got) != 0 {
			t.Errorf("log.none: %v", got)
		}
	})
	t.Run("a stream and a bucket of file storage outlive a stopped hub (G2, G4)", func(t *testing.T) {
		x := newMachine(t)
		conn, _, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatal(err)
		}
		s, err := conn.Stream("LOG_ws-one", []string{"log.>"}, StreamLimits{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Append("log.a", "before"); err != nil {
			t.Fatal(err)
		}
		notes, err := conn.Bucket("notes_ws-one", File)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := notes.Put("n-1", []byte("kept")); err != nil {
			t.Fatal(err)
		}
		values, err := conn.Bucket("values_ws-one", Memory)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := values.Put("v", []byte("gone")); err != nil {
			t.Fatal(err)
		}
		again := restart(t, x, conn, "ws-one")
		s, err = again.Stream("LOG_ws-one", []string{"log.>"}, StreamLimits{})
		if err != nil {
			t.Fatal(err)
		}
		if got := readAll(t, s, "log.a"); !slices.Equal(got, []string{"before"}) {
			t.Errorf("the log after the restart: %v; want its line", got)
		}
		if _, err := s.Append("log.a", "after"); err != nil {
			t.Fatal(err)
		}
		if got := readAll(t, s, "log.a"); !slices.Equal(got, []string{"before", "after"}) {
			t.Errorf("the log after an append: %v", got)
		}
		notes, err = again.Bucket("notes_ws-one", File)
		if err != nil {
			t.Fatal(err)
		}
		if d, _, err := notes.Get("n-1"); err != nil || string(d) != "kept" {
			t.Errorf("the note after the restart: %q %v", d, err)
		}
		values, err = again.Bucket("values_ws-one", Memory)
		if err != nil {
			t.Fatal(err)
		}
		if d, _, err := values.Get("v"); !errors.Is(err, sio.ErrNoKey) {
			t.Errorf("a value of memory after the restart: %q %v; want none", d, err)
		}
	})
	t.Run("the oldest lines go past the limit (G6)", func(t *testing.T) {
		x := newMachine(t)
		conn, _, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(conn.Close)
		// The real server counts a header with each entry: 4096 bytes hold a few dozen of these lines.
		s, err := conn.Stream("LOG_ws-one", []string{"log.>"}, StreamLimits{MaxBytes: 4096})
		if err != nil {
			t.Fatal(err)
		}
		line := string(make([]byte, 100))
		for i := range 200 {
			if _, err := s.Append("log.a", line+string(rune('A'+i%26))); err != nil {
				t.Fatal(err)
			}
		}
		got := readAll(t, s, "log.a")
		if len(got) == 0 || len(got) >= 200 {
			t.Fatalf("%d lines kept; want some, and fewer than 200", len(got))
		}
		if last := got[len(got)-1]; last != line+string(rune('A'+199%26)) {
			t.Errorf("the last line is gone: %q", last[len(last)-1:])
		}
	})
}

func TestRecordsLocal(t *testing.T) {
	recordSuite(t, func(t *testing.T) machine {
		f := newLocal(t, clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
		return machine{m: f, c: f.Clock, kill: f.Kill}
	})
}

func TestRecordsReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	recordSuite(t, func(t *testing.T) machine { return realMachine(t) })
}
