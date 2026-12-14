// Command client-nats is a door client over NATS (as se-hook is today).
package main

import (
	"encoding/json"
	"os"
	"time"

	"door/client"
	"door/wire"

	"github.com/nats-io/nats.go"
)

var t0 = time.Now()

type door struct{ nc *nats.Conn }

func (d door) Ask(name string, body []byte) ([]byte, error) {
	b, _ := json.Marshal(&wire.Envelope{Kind: "request", Name: name, Body: body})
	m, err := d.nc.Request(name, b, 2*time.Second)
	if err != nil {
		return nil, err
	}
	return m.Data, nil
}

func (d door) Sub(name string, fn func(*wire.Envelope)) error {
	if _, err := d.nc.Subscribe(name, func(m *nats.Msg) {
		var e wire.Envelope
		json.Unmarshal(m.Data, &e)
		fn(&e)
	}); err != nil {
		return err
	}
	return d.nc.Flush()
}

func (d door) Close() { d.nc.Close() }

func main() {
	client.Main(t0, func() (client.Door, error) {
		addr, tok := client.Standing(os.Getenv("DOOR_DIR"))
		nc, err := nats.Connect(addr, nats.Token(tok), nats.NoReconnect(), nats.Timeout(time.Second))
		return door{nc}, err
	})
}
