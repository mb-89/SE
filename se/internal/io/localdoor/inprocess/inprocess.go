// Package inprocess connects a program to a server that runs in it.
package inprocess

import (
	"net"
	"sync"
)

// Server gives connections to the server Of that take at once what the client writes, as those of the system do. The
// NATS server's own ones hold each side until the other reads: a server that refuses a token, and a client that still
// writes, then wait for each other.
type Server struct {
	Of interface{ InProcessConn() (net.Conn, error) }
}

// InProcessConn connects to the server.
func (s Server) InProcessConn() (net.Conn, error) {
	c, err := s.Of.InProcessConn()
	if err != nil {
		return nil, err
	}
	q := &queued{Conn: c}
	q.more.L = &q.mu
	go q.send()
	return q, nil
}

// queued is a connection whose writes wait in a queue until the other side reads them.
type queued struct {
	net.Conn
	mu   sync.Mutex
	more sync.Cond // there is something to send, or the end
	out  []byte
	err  error // the end of the connection
}

func (c *queued) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return 0, c.err
	}
	c.out = append(c.out, b...)
	c.more.Signal()
	return len(b), nil
}

// send writes to the other side until the connection ends: what was written before the end goes first.
func (c *queued) send() {
	defer c.Conn.Close()
	for {
		c.mu.Lock()
		for len(c.out) == 0 && c.err == nil {
			c.more.Wait()
		}
		out := c.out
		c.out = nil
		c.mu.Unlock()
		if len(out) == 0 {
			return
		}
		if _, err := c.Conn.Write(out); err != nil {
			c.end(err)
			return
		}
	}
}

func (c *queued) end(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err == nil {
		c.err = err
	}
	c.more.Signal()
}

// Close ends the connection once what was written is sent.
func (c *queued) Close() error {
	c.end(net.ErrClosed)
	return nil
}
