package part

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/localdoor"
	"se/internal/msg"
)

// The addresses of the forms on the local door (DEC-U91, IF4.h). The module pages asks for one (door/page) and holds what is
// behind it. The door asks back for each request of the browser (pages/served), and forgets the address once the page is closed.

const (
	doorPageName = "door/page"
	servedName   = "pages/served"
)

// formOpen is among the choices of an answer of pages/served while the form takes another Save.
const formOpen = "open"

// formDoor is the addresses of all workspaces of this door.
type formDoor struct {
	Address func(key string) string // "" while no door listens
	mu      sync.Mutex
	of      map[string]sio.HubPort // by key
}

// Serve answers door/page on the port p of a workspace until stop.
func (d *formDoor) Serve(p sio.HubPort) (func(), error) {
	stop, err := p.Answer(doorPageName, func(msg.Message) ([]msg.Message, error) {
		key, err := localdoor.NewToken(rand.Reader)
		if err != nil {
			return nil, err
		}
		link := d.Address(key)
		if link == "" {
			return nil, msg.Refuse(errid.AgentDoorNone, "no local port of SE is open", "SE listens on this computer for the hooks and for the forms", "run RUNME setup install, which opens it")
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.of == nil {
			d.of = map[string]sio.HubPort{}
		}
		d.of[key] = p
		return []msg.Message{&msg.Answer{Text: key, Link: link}}, nil
	})
	if err != nil {
		return nil, err
	}
	return func() {
		stop()
		d.mu.Lock()
		defer d.mu.Unlock()
		for key, of := range d.of {
			if of == p {
				delete(d.of, key)
			}
		}
	}, nil
}

// Page answers a browser (localdoor.Page).
func (d *formDoor) Page(key string, page []byte) ([]byte, bool) {
	d.mu.Lock()
	p := d.of[key]
	d.mu.Unlock()
	if p == nil {
		return nil, false
	}
	args := map[string]any{"key": key}
	if page != nil {
		args["page"] = string(page)
	}
	ms, err := p.Call(servedName, &msg.Request{Kind: servedName, Args: args, Actor: "person"})
	var no *msg.Refusal
	switch {
	case errors.As(err, &no) && no.ID == errid.PagesFormClosed:
		d.mu.Lock()
		delete(d.of, key)
		d.mu.Unlock()
		return nil, false
	case err != nil:
		text := "SE did not take the answers: " + err.Error()
		if no != nil {
			text = "SE did not take the answers: " + no.Cause + ". What to do: " + no.Remedy
		}
		if page == nil {
			return []byte(text), true
		}
		return reply(text, nil, true), true
	case len(ms) != 1:
		return nil, false
	}
	a, ok := ms[0].(*msg.Answer)
	if !ok {
		return nil, false
	}
	if page == nil {
		return []byte(a.Text), true
	}
	return reply(a.Text, a.Lines, slices.Contains(a.Choices, formOpen)), true
}

// reply is what the script of the page reads after Save.
func reply(text string, lines []string, open bool) []byte {
	b, _ := json.Marshal(map[string]any{"text": text, "lines": lines, "open": open})
	return b
}
