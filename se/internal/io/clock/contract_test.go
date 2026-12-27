package clock

import (
	"os"
	"testing"
	"time"

	sio "se/internal/io"
)

// The contract suite of C40, run against the fake always and against the real clock when SE_REAL=1.
// grain is how far two reads of the clock may lie apart from the time between them: Windows moves its clock in steps.
// A clock with no grain, the fake, moves exactly as far as it is told. Of a real clock the suite asks only that it moved
// on when a wait is over, and not how far at most.
func suite(t *testing.T, c sio.Clock, grain time.Duration) {
	const long = 20 * time.Millisecond
	t.Run("now is in UTC", func(t *testing.T) {
		if c.Now().Location() != time.UTC {
			t.Fatalf("zone %v", c.Now().Location())
		}
	})
	t.Run("sleep waits, the reference task takes time", func(t *testing.T) {
		a := c.Now()
		c.Sleep(long)
		if moved := c.Now().Sub(a); moved < long-grain || grain == 0 && moved != long {
			t.Fatalf("slept %v, clock moved %v", long, moved)
		}
		if testing.Short() {
			return
		}
		a = c.Now()
		d := c.Reference()
		if moved := c.Now().Sub(a); d <= 0 || moved < d-grain || grain == 0 && moved != d {
			t.Fatalf("reference %v, clock moved %v", d, moved)
		}
	})
	t.Run("after fires once the time has passed", func(t *testing.T) {
		a := c.Now()
		ch := c.After(long)
		if grain > 0 { // it goes on by itself: nobody knows what the channel holds meanwhile
			c.Sleep(long)
			if got := <-ch; got.Sub(a) < long-grain {
				t.Fatalf("fired at %v, %v after the call", got, got.Sub(a))
			}
			return
		}
		for _, d := range []time.Duration{0, long - 1} {
			c.Sleep(d)
			select {
			case got := <-ch:
				t.Fatalf("fired with %v, %v after the call", got, c.Now().Sub(a))
			default:
			}
		}
		c.Sleep(1)
		select {
		case got := <-ch:
			if got.Sub(a) != long || got.Location() != time.UTC {
				t.Fatalf("fired with %v, %v after the call", got, got.Sub(a))
			}
		default:
			t.Fatalf("has not fired %v after the call", c.Now().Sub(a))
		}
	})
	t.Run("time does not go back", func(t *testing.T) {
		a := c.Now()
		if b := c.Now(); b.Before(a) {
			t.Fatalf("%v then %v", a, b)
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, NewFake(time.Date(2026, 12, 8, 19, 27, 20, 0, time.UTC)), 0)
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, Real{}, time.Millisecond)
}

func TestFakeMovesOnlyWhenTold(t *testing.T) {
	start := time.Date(2026, 12, 8, 19, 27, 20, 0, time.FixedZone("CET", 3600))
	f := NewFake(start)
	if !f.Now().Equal(start) || !f.Now().Equal(f.Now()) {
		t.Fatal("the fake moved by itself")
	}
	f.Advance(time.Minute)
	if got := f.Now().Sub(start); got != time.Minute {
		t.Fatalf("moved %v", got)
	}
	if z := f.Now().Location(); z != time.UTC {
		t.Fatalf("starts in the zone %v", z)
	}
	if f.Set(start); !f.Now().Equal(start) || f.Now().Location() != time.UTC {
		t.Fatalf("set to %v, it says %v", start, f.Now())
	}
	first, second := f.After(time.Second), f.After(time.Minute)
	f.Set(start.Add(time.Minute))
	fired := func(what string, ch <-chan time.Time) {
		select {
		case <-ch:
		default:
			t.Fatalf("%s has not fired", what)
		}
	}
	fired("the first of two waits", first) // Set fires too, and before the next call of After
	fired("the second of two waits", second)
	fired("a wait of no time", f.After(0))
}
