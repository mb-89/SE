// Command client-http is a door client over localhost HTTP: POST per ask on a kept-alive connection, and a
// server-sent event stream for subscriptions (what a browser page uses too).
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"door/client"
	"door/wire"
)

var t0 = time.Now()

type door struct {
	addr, tok string
	c         *http.Client
}

func (d door) Ask(name string, body []byte) ([]byte, error) {
	req, _ := http.NewRequest("POST", d.addr+"/call/"+name, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+d.tok)
	resp, err := d.c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, errors.New("refused: " + string(b))
	}
	return b, err
}

func (d door) Sub(name string, fn func(*wire.Envelope)) error {
	req, _ := http.NewRequest("GET", d.addr+"/sub/"+name, nil)
	req.Header.Set("Authorization", "Bearer "+d.tok)
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return err
	}
	r := bufio.NewReader(resp.Body)
	if _, err := r.ReadString('\n'); err != nil { // ": ok": the stream is active
		return err
	}
	go func() {
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if s, ok := strings.CutPrefix(line, "data: "); ok {
				var e wire.Envelope
				json.Unmarshal([]byte(s), &e)
				fn(&e)
			}
		}
	}()
	return nil
}

func (d door) Close() { d.c.CloseIdleConnections() }

func main() {
	client.Main(t0, func() (client.Door, error) {
		addr, tok := client.Standing(os.Getenv("DOOR_DIR"))
		return door{addr: addr, tok: tok, c: &http.Client{Timeout: 2 * time.Second}}, nil
	})
}
