// Command echo is the test module of MOD1.15: a program of its own that the hub starts from its installed folder. Its
// module.yaml and its contract.cue, beside this file, say all that SE knows of it.
package main

import (
	"os"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/module"
	"se/internal/module/host"
	"se/internal/msg"
)

// name is the module's name, and the names of its contract.
const (
	name    = "echo"
	sayName = "echo/say"
	last    = "echo/last"
	prefix  = "echo.prefix"
)

func main() {
	os.Exit(module.MainPart(name, func(h host.Host) (func(), error) {
		h.Each(func(_ string, hb sio.Hub) func() {
			p, err := hb.Port(name)
			if err != nil {
				return nil
			}
			stop, err := p.Answer(sayName, func(ask msg.Message) ([]msg.Message, error) { return say(p, ask) })
			if err != nil {
				return nil
			}
			return stop
		})
		return func() {}, nil
	}))
}

// say answers one ask.
func say(p sio.HubPort, ask msg.Message) ([]msg.Message, error) {
	args := map[string]any{}
	if r, ok := ask.(*msg.Request); ok {
		args = r.Args
	}
	if loud, _ := args["loud"].(bool); loud {
		return nil, msg.Refuse(errid.Read("ech-001"), "echo is never loud", "echo says a text once, and quietly", "run se echo without --loud")
	}
	before := ">"
	if v, err := p.Read("settings/effective"); err == nil {
		for _, m := range v.Messages {
			if s, ok := m.(*msg.Settings); ok && s.Key == prefix && s.Source != "session" {
				before, _ = s.Value.(string)
			}
		}
	}
	said, _ := args["text"].(string)
	said = before + " " + said
	_, _ = p.Call("log/append", &msg.Log{Session: name, Kind: "note", Text: said}) // a line that the log refuses is lost
	if err := p.Write(last, &msg.State{Kind: "status", Values: map[string]any{"text": said}}); err != nil {
		return nil, err
	}
	return []msg.Message{&msg.Answer{Text: said}}, nil
}
