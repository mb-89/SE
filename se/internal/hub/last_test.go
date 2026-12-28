package hub

import (
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
)

// handover ends the hub of the fake machine as a daemon that hands over does, and starts the next one with its values.
func handover(t *testing.T, f *Fake, ws string) {
	t.Helper()
	c, _, err := Start(f, f.clock, ws)
	if err != nil {
		t.Fatal(err)
	}
	bk, err := c.Bucket(BucketName(ws), Memory)
	if err != nil {
		t.Fatal(err)
	}
	es, err := bk.All()
	if err != nil {
		t.Fatal(err)
	}
	f.Kill()
	if c, _, err = Start(f, f.clock, ws); err != nil {
		t.Fatal(err)
	}
	if bk, err = c.Bucket(BucketName(ws), Memory); err != nil {
		t.Fatal(err)
	}
	if err := putAll(bk, es); err != nil {
		t.Fatal(err)
	}
}

// A command that works while a new daemon takes over goes on with it: its reads, its writes, its changes of a set
// that began in the old hub, its watches, its own responders, its asks and its claims (C10).
func TestACommandOutlastsItsHub(t *testing.T) {
	f, c := fakeMachine()
	b, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	checks := portOf(t, b, "checks")
	if err := checks.Write(findingsSet, found("a.md", 1, "error")); err != nil {
		t.Fatal(err)
	}
	seen := 0
	if _, err := portOf(t, b, "pages").Watch(findingsSet, func(sio.Value) { seen++ }); err != nil {
		t.Fatal(err)
	}
	if _, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return line("REQ-7K3MQ") }); err != nil {
		t.Fatal(err)
	}
	claims := b.Claims("log")
	mustClaim(t, claims, "module:log:1.2.0", 1)
	err = checks.Change(findingsSet, []string{"b.md"}, func([]msg.Message) ([]msg.Message, error) {
		if f.Spawns() == 1 {
			handover(t, f, "ws-one") // between the read of the set and its write
		}
		return []msg.Message{found("b.md", 1, "warning")}, nil
	})
	if err != nil {
		t.Fatalf("a change over the handover: %v", err)
	}
	if v, err := checks.Count(findingsSet); err != nil || v.Counts["error"] != 1 || v.Counts["warning"] != 1 {
		t.Errorf("the counts after the handover: %v %v; want 1 error, 1 warning", v.Counts, err)
	}
	if seen == 0 {
		t.Error("the watch does not hear the new hub")
	}
	if ms, err := portOf(t, b, "agent").Call("ids/take", takeID()); err != nil || len(ms) != 1 {
		t.Errorf("an ask after the handover: %v %v", ms, err)
	}
	if err := portOf(t, b, "clock").Write(clock.Name, clock.Message(c.Now())); err != nil {
		t.Errorf("a write after the handover: %v", err)
	}
	if err := waitFor(func() bool { n, _ := claims.Count("module:log:1.2.0"); return n == 1 }); err != nil {
		t.Error("the next hub does not know what the command claimed")
	}
}

// A hub that leaves answers the asks it took, and takes no new one from outside: those say so, and the command asks
// the next hub. Its own parts still get their answers.
func TestAHubThatLeavesAnswersWhatItTook(t *testing.T) {
	b, _, _ := faultBus(t)
	took, goOn := make(chan struct{}, 2), make(chan struct{})
	if _, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
		took <- struct{}{}
		<-goOn
		return line("REQ-7K3MQ")
	}); err != nil {
		t.Fatal(err)
	}
	subject, _ := Subject("test", "ids/take")
	ask, _ := msg.Encode(takeID())
	first := make(chan string, 1)
	go func() { r, err := b.conn.Request(subject, ask, 5*time.Second); first <- string(r) + errText(err) }()
	<-took
	left := make(chan struct{})
	go func() { b.leave(clock.Real{}); close(left) }()
	for end := time.Now().Add(5 * time.Second); ; {
		r, err := b.conn.Request(subject, ask, 100*time.Millisecond)
		if leaves(r) {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("a new ask of a hub that leaves: %s %v; want the word that it leaves", r, err)
		}
	}
	select {
	case <-left:
		t.Error("the hub left before it answered")
	default:
	}
	close(goOn)
	if got := <-first; !strings.Contains(got, "REQ-7K3MQ") {
		t.Errorf("the ask the hub had taken: %s; want its answer", got)
	}
	<-left
	if _, err := portOf(t, b, "agent").Call("ids/take", takeID()); err != nil {
		t.Errorf("a part of the hub that leaves gets no answer: %v", err)
	}
}

// An ask that the hub had when it ended is not asked again: the responder may have done it.
func TestAnAskThatWasCutIsNotAskedTwice(t *testing.T) {
	f, c := fakeMachine()
	b, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	other, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	if _, err := portOf(t, other, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
		n++
		f.Kill()
		return nil, errCut
	}); err != nil {
		t.Fatal(err)
	}
	last := b.conn.(*lasting)
	last.mu.Lock()
	last.conn = cutConn{last.conn}
	last.mu.Unlock()
	_, err = portOf(t, b, "agent").Call("ids/take", takeID())
	if err == nil || !strings.Contains(err.Error(), "it may still do the request") || n != 1 {
		t.Errorf("a cut ask: %v, done %d times; want one refusal that says it may be done", err, n)
	}
}

// cutConn gives the error of a real connection that ends while an ask waits.
type cutConn struct{ Conn }

func (c cutConn) Request(s string, d []byte, w time.Duration) ([]byte, error) {
	_, _ = c.Conn.Request(s, d, w)
	return nil, errCut
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// A client whose next hub does not come refuses each operation, and goes on once a hub answers again.
func TestAClientOutlastsAHubThatDoesNotCome(t *testing.T) {
	f, c := fakeMachine()
	b, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	write := func() error { return portOf(t, b, "clock").Write(clock.Name, clock.Message(c.Now())) }
	f.Silent = true
	f.Kill()
	for range 2 {
		if err := write(); err == nil {
			t.Error("a write with no hub gave no error")
		}
	}
	f.Silent = false
	f.Kill()
	other, _, err := Start(f, c, "ws-one") // another command starts the hub, in the rest of this one (lostRest)
	if err != nil {
		t.Fatal(err)
	}
	other.Close()
	if err := write(); err != nil {
		t.Errorf("a write after the hub came back: %v", err)
	}
	f.Silent = true
	f.Kill()
	_ = write()
	f.Silent = false
	f.Kill()
	c.Advance(lostRest)
	if err := write(); err != nil {
		t.Errorf("a write after the rest, which starts a hub: %v", err)
	}
	f.Silent = true
	f.Kill()
	_ = write()
	b.Close()
}

// A start that fails on the next hub is tried again, and holds no other: each watch hears that hub in the end.
func TestAWatchThatDoesNotStartIsTriedAgain(t *testing.T) {
	f, c := fakeMachine()
	b, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	last := b.conn.(*lasting)
	starts, seen := 0, 0
	if _, err := last.keep(func() (func(), error) {
		if starts++; starts == 2 {
			return nil, errCut
		}
		return func() {}, nil
	}); err != nil {
		t.Fatal(err)
	}
	stop, err := portOf(t, b, "checks").Watch(clock.Name, func(sio.Value) { seen++ })
	if err != nil {
		t.Fatal(err)
	}
	f.Kill()
	for i := range 2 {
		_ = portOf(t, b, "clock").Write(clock.Name, clock.Message(c.Now().Add(time.Duration(i)*time.Minute)))
	}
	if starts != 3 || seen == 0 {
		t.Errorf("the start that failed ran %d times, the other watch heard %d writes; want 3 and 1 or more", starts, seen)
	}
	stop()
}

// A command that answers its own ask needs no hub for it: the end of the hub does not cut the ask.
func TestAnOwnAnswerOutlastsTheHub(t *testing.T) {
	f, c := fakeMachine()
	b, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	last := b.conn.(*lasting)
	last.conn = cutConn{last.conn}
	if _, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
		f.Kill()
		return line("REQ-7K3MQ")
	}); err != nil {
		t.Fatal(err)
	}
	if ms, err := portOf(t, b, "agent").Call("ids/take", takeID()); err != nil || len(ms) != 1 {
		t.Errorf("an own answer while the hub ends: %v %v", ms, err)
	}
}

// A hub is there before the parts of its module host are, also when that host starts again. A command that asks in this
// moment waits for the responder: nobody had the ask. With no responder at all it gets its refusal soon.
func TestAnAskWaitsForAResponderThatStarts(t *testing.T) {
	f, c := fakeMachine()
	b, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	other, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(other.Close)
	began := c.Now()
	if _, err := portOf(t, b, "agent").Call("ids/take", takeID()); !strings.Contains(errText(err), "no responder answers ids/take") {
		t.Errorf("an ask that nobody answers: %v", err)
	}
	if took := c.Now().Sub(began); took < startsWait || took > 2*startsWait {
		t.Errorf("the refusal came after %v; want about %v", took, startsWait)
	}
	c.Advance(lostRest)
	tries := 0
	l := b.conn.(*lasting)
	l.conn = lateConn{Conn: l.conn, tried: func() {
		if tries++; tries == 3 {
			if _, err := portOf(t, other, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return line("REQ-7K3MQ") }); err != nil {
				t.Error(err)
			}
		}
	}}
	if ms, err := portOf(t, b, "agent").Call("ids/take", takeID()); err != nil || len(ms) != 1 {
		t.Errorf("an ask whose responder starts: %v %v", ms, err)
	}
}

// lateConn calls tried before each request.
type lateConn struct {
	Conn
	tried func()
}

func (c lateConn) Request(s string, d []byte, w time.Duration) ([]byte, error) {
	c.tried()
	return c.Conn.Request(s, d, w)
}

// The stored buckets and streams go on with the next hub too, beside the values, and the values keep their defaults.
func TestStoredRecordsOutlastTheHub(t *testing.T) {
	f, c := fakeMachine()
	b, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	checks := portOf(t, b, "checks")
	if err := checks.Write(findingsSet, found("a.md", 1, "error")); err != nil {
		t.Fatal(err)
	}
	kept, err := b.conn.Bucket("notes_ws-one", File)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := kept.Put("n-1", []byte("a note")); err != nil {
		t.Fatal(err)
	}
	log, err := b.conn.Stream("log_ws-one", []string{"log.>"}, StreamLimits{MaxBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	for i, end := range []func(){func() {}, func() { handover(t, f, "ws-one") }} {
		end()
		if _, err := log.Append("log.a", "line"); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	if got, _, err := kept.Get("n-1"); err != nil || string(got) != "a note" {
		t.Errorf("the note after the handover: %q %v", got, err)
	}
	n := 0
	if err := log.Read("log.a", func(string) error { n++; return nil }); err != nil || n != 2 {
		t.Errorf("the log after the handover: %d entries, %v; want 2", n, err)
	}
	if v, err := checks.Read(findingsSet); err != nil || len(v.Messages) != 1 {
		t.Errorf("the values after the handover: %v %v", v.Messages, err)
	}
}
