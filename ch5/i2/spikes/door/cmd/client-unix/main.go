// Command client-unix is a door client over a unix socket (AF_UNIX; Windows 10 1803 and newer has it too) with
// length-prefixed JSON frames. One reader goroutine matches answers to asks by id and passes events to subscribers.
package main

import (
	"bufio"
	"errors"
	"net"
	"os"
	"sync"
	"time"

	"door/client"
	"door/wire"
)

var t0 = time.Now()

type door struct {
	nc      net.Conn
	w       *bufio.Writer
	tok     string
	mu      sync.Mutex
	id      uint64
	waiting map[uint64]chan *wire.Envelope
	events  func(*wire.Envelope)
}

func (d *door) send(e *wire.Envelope) (chan *wire.Envelope, error) {
	ch := make(chan *wire.Envelope, 1)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.id++
	e.ID, e.Token = d.id, d.tok
	d.waiting[e.ID] = ch
	if err := wire.Write(d.w, e); err != nil {
		return nil, err
	}
	return ch, d.w.Flush()
}

func (d *door) wait(ch chan *wire.Envelope) (*wire.Envelope, error) {
	select {
	case a, ok := <-ch:
		if !ok {
			return nil, errors.New("door closed")
		}
		if a.Kind == "refused" {
			return nil, errors.New("refused: " + string(a.Body))
		}
		return a, nil
	case <-time.After(2 * time.Second):
		return nil, errors.New("timeout")
	}
}

func (d *door) Ask(name string, body []byte) ([]byte, error) {
	ch, err := d.send(&wire.Envelope{Kind: "request", Name: name, Body: body})
	if err != nil {
		return nil, err
	}
	a, err := d.wait(ch)
	if err != nil {
		return nil, err
	}
	return a.Body, nil
}

func (d *door) Sub(name string, fn func(*wire.Envelope)) error {
	d.mu.Lock()
	d.events = fn
	d.mu.Unlock()
	ch, err := d.send(&wire.Envelope{Kind: "sub", Name: name})
	if err != nil {
		return err
	}
	_, err = d.wait(ch)
	return err
}

func (d *door) read() {
	r := bufio.NewReader(d.nc)
	for {
		var e wire.Envelope
		if err := wire.Read(r, &e); err != nil {
			d.mu.Lock()
			for _, ch := range d.waiting {
				close(ch)
			}
			d.waiting = map[uint64]chan *wire.Envelope{}
			d.mu.Unlock()
			return
		}
		d.mu.Lock()
		if e.Kind == "event" {
			fn := d.events
			d.mu.Unlock()
			if fn != nil {
				fn(&e)
			}
			continue
		}
		ch := d.waiting[e.ID]
		delete(d.waiting, e.ID)
		d.mu.Unlock()
		if ch != nil {
			ch <- &e
		}
	}
}

func (d *door) Close() { d.nc.Close() }

func main() {
	client.Main(t0, func() (client.Door, error) {
		addr, tok := client.Standing(os.Getenv("DOOR_DIR"))
		nc, err := net.DialTimeout("unix", addr, time.Second)
		if err != nil {
			return nil, err
		}
		d := &door{nc: nc, w: bufio.NewWriter(nc), tok: tok, waiting: map[uint64]chan *wire.Envelope{}}
		go d.read()
		return d, nil
	})
}
