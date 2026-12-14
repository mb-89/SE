//go:build nats

package main

import (
	"encoding/json"
	"errors"
	"time"

	"door/wire"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

func init() { serves["nats"] = serveNATS }

func serveNATS(dir, token string) (string, error) {
	s, err := server.NewServer(&server.Options{Host: "127.0.0.1", Port: server.RANDOM_PORT, NoLog: true, NoSigs: true,
		MaxPayload: wire.MaxFrame, Authorization: token})
	if err != nil {
		return "", err
	}
	go s.Start()
	end := time.Now().Add(2 * time.Second)
	for !s.ReadyForConnections(time.Millisecond) {
		if time.Now().After(end) {
			return "", errors.New("not ready")
		}
		time.Sleep(200 * time.Microsecond)
	}
	nc, err := nats.Connect(s.ClientURL(), nats.Token(token), nats.InProcessServer(s))
	if err != nil {
		return "", err
	}
	nc.Subscribe("echo", func(m *nats.Msg) {
		var e wire.Envelope
		json.Unmarshal(m.Data, &e)
		b, _ := json.Marshal(wire.Handle(&e))
		m.Respond(b)
	})
	nc.Subscribe("fire", func(m *nats.Msg) {
		var e wire.Envelope
		json.Unmarshal(m.Data, &e)
		var n int
		json.Unmarshal(e.Body, &n)
		m.Respond([]byte(`{"kind":"answer"}`))
		go fire(n, func(ev *wire.Envelope) { b, _ := json.Marshal(ev); nc.Publish("ev", b) })
	})
	nc.Flush()
	return s.ClientURL(), nil
}
