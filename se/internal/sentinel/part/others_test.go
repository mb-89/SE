package part

import (
	"errors"
	"testing"
	"testing/synctest"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/sentinel"
)

// away is the port to parts that are away: an ask fails at once, or hangs when hung is there. The settings are written from the read
// number from on.
type away struct {
	sio.HubPort
	hung              chan struct{}
	asks, reads, from int
}

func (a *away) Call(string, msg.Message) ([]msg.Message, error) {
	a.asks++
	if a.hung != nil {
		<-a.hung
	}
	return nil, errors.New("planted: the part ended")
}

func (a *away) Read(string, ...string) (sio.Value, error) {
	a.reads++
	return sio.Value{Provided: a.reads >= a.from}, nil
}

// serves: Q17.f
// A rule that the person made stricter stays so while the owner of the settings is away: the verdict takes the settings that were written
// last, and after a start of SE it waits until they are written.
func TestTheSettingsStayWhileTheirOwnerIsAway(t *testing.T) {
	for _, from := range []int{1, 4} {
		synctest.Test(t, func(t *testing.T) {
			a := &away{from: from}
			if err := (&others{HubPort: a}).look(); err != nil || a.reads != from {
				t.Errorf("written at read %d: %d reads and %v; want that the verdict goes on once they are there", from, a.reads, err)
			}
		})
	}
}

// serves: Q17.f
// Once the owner of the settings did not answer in time, no verdict asks it for a moment: many waits in one call would let the call pass.
// The log holds no verdict at all.
func TestAPartThatHangsHoldsNoVerdict(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := &away{hung: make(chan struct{}), from: 1}
		o, stop := besideOthers(a)
		c := clock.Real{}
		from := c.Now()
		for range logRoom + 10 {
			_, _ = o.Call(sentinel.LogName, &msg.Log{})
		}
		if took := c.Now().Sub(from); took != 0 {
			t.Errorf("the log held the verdict for %s", took)
		}
		synctest.Wait()
		before := a.asks
		for range 3 {
			_ = o.look()
		}
		synctest.Wait() // the ask goes on beside the verdict
		if took := c.Now().Sub(from); took != lookWait || a.asks != before+1 {
			t.Errorf("three verdicts waited %s with %d asks; want %s and one", took, a.asks-before, lookWait)
		}
		stop()
		close(a.hung)
	})
}
