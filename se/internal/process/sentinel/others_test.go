package sentinel

import (
	"errors"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// away is the port to a program that is away: an ask fails at once, or hangs when hung is there. The settings are written from the
// read number from on.
type away struct {
	sio.HubPort
	hung  chan struct{}
	asks  int
	reads int
	from  int
}

func (a *away) Call(string, msg.Message) ([]msg.Message, error) {
	a.asks++
	if a.hung != nil {
		<-a.hung
	}
	return nil, errors.New("planted: the program ended")
}

func (a *away) Read(string, ...string) (sio.Value, error) {
	a.reads++
	return sio.Value{Provided: a.reads >= a.from}, nil
}

// A rule that the person made stricter stays so while the owner of the settings is away: the verdict takes the settings as they were
// written last, and after a start of the hub it waits until they are written.
func TestTheSettingsStayWhileTheirOwnerIsAway(t *testing.T) {
	for _, from := range []int{1, 4} {
		a := &away{from: from}
		if err := (&others{HubPort: a}).look(); err != nil {
			t.Errorf("written at read %d: %v; want the settings as they are", from, err)
		}
		if a.reads != from {
			t.Errorf("%d reads; want %d: the verdict goes on once the settings are there", a.reads, from)
		}
	}
}

// Once a program did not answer in time, no verdict waits for it for a moment: many waits in one call would let the call pass.
func TestOneProgramThatHangsIsWaitedForOnce(t *testing.T) {
	a := &away{hung: make(chan struct{}), from: 1}
	defer close(a.hung)
	o := &others{HubPort: a}
	for range 3 {
		if _, err := waited(o, time.Millisecond, func() (int, error) { _, err := a.Call("", nil); return 0, err }); !errors.Is(err, errLate) {
			t.Fatalf("%v; want no answer in time", err)
		}
	}
	if a.asks != 1 {
		t.Errorf("%d asks; want one", a.asks)
	}
}
