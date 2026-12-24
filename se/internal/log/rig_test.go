package log

import (
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/testkit/hubkit"
)

// rig is a local machine with a hub that a test stops and starts again (LOG1.4 G2, G4). The log stream and the notes
// bucket of the workspace "ws-log" are opened on a connection to the hub that runs.
type rig struct {
	t    *testing.T
	m    *hub.Local
	conn hub.Conn
}

// newRig gives a rig with a hub that runs.
func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{t: t, m: hubkit.Machine(t, clock.NewFake(at))}
	r.start()
	return r
}

// start connects to the hub, which the local machine starts when none runs.
func (r *rig) start() {
	r.t.Helper()
	conn, _, err := hub.Start(r.m, clock.NewFake(at), "ws-log")
	if err != nil {
		r.t.Fatalf("hub.Start: %v", err)
	}
	r.conn = conn
	r.t.Cleanup(conn.Close)
}

// restart stops the hub as a reboot does, and starts it again.
func (r *rig) restart() {
	r.t.Helper()
	r.conn.Close()
	r.m.Kill()
	r.start()
}

func (r *rig) stream() *store {
	r.t.Helper()
	s, err := OpenStream(r.conn, "ws-log")
	if err != nil {
		r.t.Fatalf("OpenStream: %v", err)
	}
	return &store{Stream: s}
}

func (r *rig) notes() hub.Bucket {
	r.t.Helper()
	b, err := r.conn.Bucket(NotesBucket("ws-log"), hub.File)
	if err != nil {
		r.t.Fatalf("OpenNotes: %v", err)
	}
	return b
}

// store is the log stream with the helpers that the tests of the file had: File gives a session's lines, Tear adds
// text as it is, Fail makes each Append fail.
type store struct {
	hub.Stream
	mu   sync.Mutex
	fail error
}

func newStore(t *testing.T) *store {
	t.Helper()
	r := &rig{t: t}
	conn := hub.NewStatic(clock.NewFake(at)).Conn()
	t.Cleanup(conn.Close)
	r.conn = conn
	return r.stream()
}

func (s *store) Append(subject, data string) (uint64, error) {
	s.mu.Lock()
	err := s.fail
	s.mu.Unlock()
	if err != nil {
		return 0, err
	}
	return s.Stream.Append(subject, data)
}

// Fail makes each later Append fail with err; nil heals the store.
func (s *store) Fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = err
}

// File gives the lines of session, each with its line break; "" when there is none.
func (s *store) File(session string) string {
	var b strings.Builder
	_ = s.Stream.Read(Subject(session), func(line string) error {
		b.WriteString(line + "\n")
		return nil
	})
	return b.String()
}

// Tear adds each line of text as an entry of session, the last one as it is (a cut line has no line break).
func (s *store) Tear(session, text string) {
	for _, line := range strings.Split(text, "\n") {
		if line != "" {
			_, _ = s.Stream.Append(Subject(session), line)
		}
	}
}

var _ = time.Second

// OpenStream opens the log stream of workspace on the connection conn, or makes it (LOG1.4 L1).
func OpenStream(conn hub.Conn, workspace string) (hub.Stream, error) {
	return conn.Stream(StreamName(workspace), []string{"log.>"}, hub.StreamLimits{MaxBytes: StreamLimit})
}
