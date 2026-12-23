package localdoor

import (
	"io"
	"net"
	"testing"
	"time"
)

type side struct{ net.Conn }

func (s side) InProcessConn() (net.Conn, error) { return s.Conn, nil }

// A write comes back before the other side reads it, and a close sends it first.
func TestAWriteWaitsForNoReader(t *testing.T) {
	near, far := net.Pipe()
	c, err := InProcess{Of: side{near}}.InProcessConn()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"one ", "two"} {
		if _, err := c.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(far); err != nil || string(got) != "one two" {
		t.Errorf("the other side read %q, %v; want what was written before the end", got, err)
	}
	if _, err := c.Write([]byte("late")); err == nil {
		t.Error("a write after the end gave no error")
	}
}

// Once the other side is gone, a write says so.
func TestAWriteToAnEndedSide(t *testing.T) {
	near, far := net.Pipe()
	c, _ := InProcess{Of: side{near}}.InProcessConn()
	_ = far.Close()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); { // a hang guard only
		if _, err := c.Write([]byte("x")); err != nil {
			return
		}
	}
	t.Error("no write told that the other side is gone")
}
