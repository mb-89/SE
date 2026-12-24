package part

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"se/internal/atwork"
	"se/internal/errid"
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
	answer            func(msg.Message) ([]msg.Message, error) // of the name that somebody answers
	asks, reads, from int
}

func (a *away) Call(string, msg.Message) ([]msg.Message, error) {
	a.asks++
	if a.hung != nil {
		<-a.hung
	}
	return nil, errors.New("planted: the part ended")
}

func (a *away) Answer(_ string, fn func(msg.Message) ([]msg.Message, error)) (func(), error) {
	a.answer = fn
	return func() {}, nil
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
		o, stop := besideOthers(a, "")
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

// serves: Q17.g
// A verdict that waits for git says within the time of a tool call that nobody checked it, and the look goes on: to end the sentinel would
// make the next call wait as long. Without a program of git the text itself takes the time, and then no answer goes out.
func TestAVerdictThatWaitsForGitSaysSo(t *testing.T) {
	for what, git := range map[string]bool{"git works": true, "the text takes the time": false} {
		t.Run(what, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, top := &away{}, t.TempDir()
				o, stop := besideOthers(a, top)
				defer stop()
				looked := false
				if _, err := o.Answer(sentinel.Name, func(msg.Message) ([]msg.Message, error) {
					if git {
						defer atwork.Program(top)()
					}
					clock.Real{}.Sleep(time.Minute)
					looked = true
					return []msg.Message{&msg.Verdict{Allow: true}}, nil
				}); err != nil {
					t.Fatal(err)
				}
				c := clock.Real{}
				from := c.Now()
				out, err := a.answer(&msg.Action{})
				took := c.Now().Sub(from)
				if !git {
					if err != nil || len(out) != 1 || took != time.Minute {
						t.Errorf("%v %v after %s; want the verdict when it is there", out, err, took)
					}
					return
				}
				var r *msg.Refusal
				if !errors.As(err, &r) || r.ID != errid.SentinelUnanswered || took != judgeTime || looked {
					t.Errorf("%v %v after %s; want that nobody checked the call, after %s", out, err, took, judgeTime)
				}
				c.Sleep(time.Minute)
				if !looked {
					t.Error("the look ended with the answer; want that it goes on")
				}
			})
		})
	}
}

// A verdict that breaks ends the one ask, not the program of the sentinel.
func TestAVerdictThatBreaksReachesTheHub(t *testing.T) {
	a := &away{}
	o, stop := besideOthers(a, "")
	defer stop()
	if _, err := o.Answer(sentinel.Name, func(msg.Message) ([]msg.Message, error) { panic("planted") }); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if recover() == nil {
			t.Error("nobody hears that the verdict broke")
		}
	}()
	_, _ = a.answer(&msg.Action{})
}
