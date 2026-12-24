// Package inprocess connects a client to a server in the same program.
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
	q := &queued{Conn: c, more: make(chan struct{}, 1)}
	go q.send()
	return q, nil
}

// queued is a connection whose writes wait in a queue until the other side reads them.
type queued struct {
	net.Conn
	mu   sync.Mutex
	out  []byte
	err  error         // the end of the connection
	more chan struct{} // holds a word when there is something to send, or the end
}

func (c *queued) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return 0, c.err
	}
	c.out = append(c.out, b...)
	c.tell()
	return len(b), nil
}

func (c *queued) tell() {
	select {
	case c.more <- struct{}{}:
	default:
	}
}

// send writes to the other side until the connection ends.
func (c *queued) send() {
	for range c.more {
		c.mu.Lock()
		out, err := c.out, c.err
		c.out = nil
		c.mu.Unlock()
		if len(out) > 0 {
			if _, werr := c.Conn.Write(out); werr != nil {
				err = werr
				c.end(err)
			}
		}
		if err != nil {
			_ = c.Conn.Close()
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
	c.tell()
}

// Close ends the connection once what was written is sent.
func (c *queued) Close() error {
	c.end(net.ErrClosed)
	return nil
}
