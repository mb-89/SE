package sentinel

import (
	"testing"
	"time"

	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/msg"
)

// hungLog is a port whose log does not answer until free closes.
type hungLog struct {
	sio.HubPort
	free chan struct{}
	got  chan string
}

func (h hungLog) Call(_ string, ask msg.Message) ([]msg.Message, error) {
	<-h.free
	h.got <- ask.(*msg.Log).Text
	return nil, nil
}

// A log that hangs holds no verdict, however many lines wait for it, and it gets the lines in their order once it answers.
func TestAHungLogHoldsNoVerdict(t *testing.T) {
	h := hungLog{free: make(chan struct{}), got: make(chan string, logRoom+2)}
	u, stop := holdNothing(h)
	defer stop()
	said := make(chan bool)
	go func() {
		for _, text := range []string{"a", "b"} {
			_, _ = u.Call(guard.LogName, &msg.Log{Text: text})
		}
		for range 2 * logRoom {
			_, _ = u.Call(guard.LogName, &msg.Log{Text: "more"})
		}
		close(said)
	}()
	select {
	case <-said:
	case <-time.After(5 * time.Second): // a hang guard only
		t.Fatal("a line waits for the log")
	}
	close(h.free)
	if a, b := <-h.got, <-h.got; a != "a" || b != "b" {
		t.Errorf("the log got %q and %q; want a and b", a, b)
	}
}
