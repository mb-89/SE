package hub

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	"se/internal/io/clock"
	"se/internal/msg"
)

// A command can ask the hub for each file that it reads. What does not answer costs it one wait and not one for each file:
// a hub that does not come, a part that no program serves, a part that is stuck, and a hub that is stuck.
func TestWhatDoesNotAnswerCostsOneWait(t *testing.T) {
	const files = 400
	value := func(b *Bus, c *clock.Fake) error {
		return portOf(t, b, "clock").Write(clock.Name, clock.Message(c.Now()))
	}
	ask := func(b *Bus, _ *clock.Fake) error {
		_, err := portOf(t, b, "agent").Call("ids/take", takeID())
		return err
	}
	for _, one := range []struct {
		name string
		lose func(f *Fake, c *clock.Fake, b *Bus)
		do   func(*Bus, *clock.Fake) error
		most time.Duration
	}{
		{"no hub comes", func(f *Fake, _ *clock.Fake, _ *Bus) { f.Silent = true; f.Kill() }, value, startWait + 2*leaveWait},
		{"no part serves", func(*Fake, *clock.Fake, *Bus) {}, ask, 2 * startsWait},
		{"a part is stuck", func(_ *Fake, c *clock.Fake, b *Bus) { stuckConn(b, c) }, ask, 3 * wait},
		{"the hub is stuck", func(_ *Fake, c *clock.Fake, b *Bus) { stuckConn(b, c) }, value, 2 * wait},
	} {
		t.Run(one.name, func(t *testing.T) {
			f, c := fakeMachine()
			b, err := Open(f, c, "ws-one", embedded(t), Options{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(b.Close)
			one.lose(f, c, b)
			began, answered := c.Now(), 0
			for range files {
				if one.do(b, c) == nil {
					answered++
				}
			}
			if took := c.Now().Sub(began); took > one.most || answered > 0 {
				t.Errorf("%d asks took %v, and %d of them went well; want %v at most", files, took, answered, one.most)
			}
		})
	}
}

// After the rest a client waits again: a part that serves then is found.
func TestAfterTheRestAPartIsAskedAgain(t *testing.T) {
	f, c := fakeMachine()
	b, err := Open(f, c, "ws-one", embedded(t), Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	l := b.conn.(*lasting)
	real := l.conn
	stuckConn(b, c)
	ask := func() error { _, err := portOf(t, b, "agent").Call("ids/take", takeID()); return err }
	_ = ask()
	l.conn = real
	began := c.Now()
	if _ = ask(); c.Now().Sub(began) > restAsk {
		t.Errorf("an ask in the rest waited %v", c.Now().Sub(began))
	}
	c.Advance(lostRest)
	if _ = ask(); c.Now().Sub(began) < startsWait {
		t.Error("an ask after the rest did not wait for a part that starts")
	}
}

// stuckConn makes each ask and each value of b wait for its whole time, as at a program that is stopped.
func stuckConn(b *Bus, c *clock.Fake) {
	l := b.conn.(*lasting)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.open = nil
	l.conn = noAnswer{Conn: l.conn, c: c}
}

type noAnswer struct {
	Conn
	c *clock.Fake
}

func (n noAnswer) Request(_ string, _ []byte, limit time.Duration) ([]byte, error) {
	n.c.Advance(limit)
	return nil, nats.ErrTimeout
}

func (n noAnswer) Bucket(string, Storage) (Bucket, error) {
	n.c.Advance(wait)
	return nil, errors.Join(errors.New("the bucket"), context.DeadlineExceeded)
}

// In the rest an ask is sent all the same: a part that is back answers it, and one that is only slow gets a notice that nobody
// sends again. One part that does not serve says nothing of another.
func TestInTheRestAnAskIsSent(t *testing.T) {
	f, c := fakeMachine()
	b, err := Open(f, c, "ws-one", embedded(t), Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	other, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(other.Close)
	if _, err := portOf(t, other, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return line("REQ-7K3MQ") }); err != nil {
		t.Fatal(err)
	}
	l := b.conn.(*lasting)
	real := l.conn
	stuckConn(b, c)
	ask := func() error { _, err := portOf(t, b, "agent").Call("ids/take", takeID()); return err }
	if ask() == nil {
		t.Fatal("a stuck part answered")
	}
	l.conn = real
	if err := ask(); err != nil {
		t.Errorf("the part is back, in the rest: %v", err)
	}
	_, _ = b.conn.Request("se.ws-one.nobody.one", nil, wait)
	began := c.Now()
	_, _ = b.conn.Request("se.ws-one.nobody.else", nil, wait)
	if took := c.Now().Sub(began); took < startsWait {
		t.Errorf("another part waited %v; want %v, for it can still start", took, startsWait)
	}
}

// A command whose hub cannot be opened waits for it once, and not at each ask.
func TestAHubThatDoesNotOpenCostsOneWait(t *testing.T) {
	c, opens := clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)), 0
	l := NewLazy(func() (*Bus, error) { opens++; c.Advance(startWait); return nil, errors.New("no hub") })
	l.Clock = c
	for range 400 {
		if _, err := l.Port("agent"); err == nil {
			t.Fatal("no hub, and a port")
		}
	}
	if opens != 1 {
		t.Errorf("400 asks open the hub %d times; want once", opens)
	}
	c.Advance(lostRest)
	if _, _ = l.Port("agent"); opens != 2 {
		t.Errorf("after the rest: %d opens; want 2", opens)
	}
}
