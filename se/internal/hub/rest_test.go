package hub

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	"se/internal/io/clock"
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
		lose func(f *Local, c *clock.Fake, b *Bus)
		do   func(*Bus, *clock.Fake) error
		most time.Duration
	}{
		{"no hub comes", func(f *Local, _ *clock.Fake, _ *Bus) { f.Silent = true; f.Kill() }, value, startWait + 2*leaveWait},
		{"no part serves", func(*Local, *clock.Fake, *Bus) {}, ask, 2 * startsWait},
		{"a part is stuck", func(_ *Local, c *clock.Fake, b *Bus) { stuckConn(b, c) }, ask, 2 * wait},
		{"the hub is stuck", func(_ *Local, c *clock.Fake, b *Bus) { stuckConn(b, c) }, value, 2 * wait},
	} {
		t.Run(one.name, func(t *testing.T) {
			f, c := localMachine(t)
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
	f, c := localMachine(t)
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
	if _ = ask(); c.Now() != began {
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
