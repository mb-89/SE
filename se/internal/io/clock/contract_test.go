package clock

import (
	"os"
	"testing"
	"time"

	sio "se/internal/io"
)

// The contract suite of C40, run against the fake always and against the real clock when SE_REAL=1.
// grain is how far two reads of the clock may lie apart from the time between them: Windows moves its clock in steps.
// A clock with no grain, the fake, moves exactly as far as it is told. How fast the real one runs has no test: a normal
// test measures no time, and a busy machine takes longer.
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
		c.Sleep(long)
		if got := <-ch; got.Sub(a) < long-grain {
			t.Fatalf("fired at %v, %v after the call", got, got.Sub(a))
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
}
