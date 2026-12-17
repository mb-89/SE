//go:build unix_door

package main

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"sync"

	"door/wire"
)

func init() { serves["unix"] = serveUnix }

// conn is one client connection: frames in on a reader goroutine, frames out under a lock.
type conn struct {
	mu sync.Mutex
	w  *bufio.Writer
}

func (c *conn) send(e *wire.Envelope) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := wire.Write(c.w, e); err != nil {
		return err
	}
	return c.w.Flush()
}

func serveUnix(dir, token string) (string, error) {
	path := filepath.Join(dir, "door.sock")
	os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return "", err
	}
	var smu sync.Mutex
	subs := map[*conn]bool{}
	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer nc.Close()
				c := &conn{w: bufio.NewWriter(nc)}
				r := bufio.NewReader(nc)
				defer func() { smu.Lock(); delete(subs, c); smu.Unlock() }()
				for {
					var e wire.Envelope
					if err := wire.Read(r, &e); err != nil {
						return
					}
					if e.Token != token {
						c.send(&wire.Envelope{ID: e.ID, Kind: "refused", Body: json.RawMessage(`"unknown token"`)})
						return
					}
					switch {
					case e.Kind == "sub":
						smu.Lock()
						subs[c] = true
						smu.Unlock()
						c.send(&wire.Envelope{ID: e.ID, Kind: "answer"})
					case e.Name == "fire":
						var n int
						json.Unmarshal(e.Body, &n)
						c.send(&wire.Envelope{ID: e.ID, Kind: "answer"})
						go fire(n, func(ev *wire.Envelope) {
							smu.Lock()
							for s := range subs {
								s.send(ev)
							}
							smu.Unlock()
						})
					default:
						c.send(wire.Handle(&e))
					}
				}
			}()
		}
	}()
	return path, nil
}
