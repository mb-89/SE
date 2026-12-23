package app

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// sentHub is a hub that keeps the requests which the command line sends.
type sentHub struct {
	sio.Hub
	names []string
}

type sentPort struct {
	sio.HubPort
	h *sentHub
}

func (h *sentHub) Port(instance string) (sio.HubPort, error) {
	p, err := h.Hub.Port(instance)
	if err != nil || instance != cli.ModuleName {
		return p, err
	}
	return sentPort{p, h}, nil
}

func (p sentPort) Call(name string, ask msg.Message) ([]msg.Message, error) {
	p.h.names = append(p.h.names, name)
	return p.HubPort.Call(name, ask)
}

// hostedAnswers answers the requests of the commands that a module of the module host answers, but those that the
// test's daemon answers: the parts have tests of their own, and TestRealOffersAnswer asks them in the module host.
func hostedAnswers(t *testing.T, x sio.IO, ms []*resolve.Manifest) {
	t.Helper()
	b := busOf(t, x)
	here := here(x, "cli")
	for _, m := range ms {
		if !m.Part && m.Element != hub.ModuleName { // the hub answers its own
			continue
		}
		p, err := b.Port(m.Element)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range m.Commands {
			if c.Request == "" || here[c.Request] != nil {
				continue
			}
			stop, err := p.Answer(c.Request, func(msg.Message) ([]msg.Message, error) {
				return []msg.Message{&msg.Answer{Text: "answered by " + m.Element}}, nil
			})
			if r := (*msg.Refusal)(nil); errors.As(err, &r) && r.ID == errid.HubResponderTwice {
				continue // the test's daemon answers it
			}
			if err != nil {
				t.Fatalf("%s answers %s: %v", m.Element, c.Request, err)
			}
			t.Cleanup(stop)
		}
	}
}

// T3 (MOD1.9.3, Q17.d): every command of the manifests answers through the command line: it sends its request, once, and
// prints what the module gives it.
func TestEveryStoryCommandAnswers(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	w, _ := world(t, true)
	own := here(w, "cli")
	sent := 0
	for _, tool := range reg.In(resolve.PlaceShell) {
		if tool.Request == "" {
			continue // se status reads values; a side tool is a program of its own
		}
		if own[tool.Request] != nil {
			continue // the command line does it itself, with the terminal of the caller
		}
		t.Run(tool.Name, func(t *testing.T) {
			x := hubWorld(t)
			daemon(t, x)
			hostedAnswers(t, x, ms)
			h := &sentHub{Hub: x.Hub}
			x.Hub = h
			words := strings.Fields(tool.Name)
			for _, in := range tool.Inputs {
				if !in.Required {
					continue
				}
				if !in.Positional {
					words = append(words, "--"+in.Name)
				}
				words = append(words, map[string]string{"prefix": "RSK", "key": "process.size", "value": "full", "query": "process.size"}[in.Name])
				if last := len(words) - 1; words[last] == "" {
					words[last] = "demo"
				}
			}
			if tool.Name == "cfg set" { // the shell has no chat
				words = append(words, "--project", "--why", "a big project")
			}
			code, out, errs := run(x, "y\n", words...) // a reserved act asks the person
			if !slices.Equal(h.names, []string{tool.Request}) {
				t.Errorf("se %s sent %v; want its request %s, once", strings.Join(words, " "), h.names, tool.Request)
			}
			if code != 0 || strings.TrimSpace(out) == "" {
				t.Errorf("se %s: %d %q %q; want the module's answer", strings.Join(words, " "), code, out, errs)
			}
			sent++
		})
	}
	if sent == 0 {
		t.Error("no command sends a request")
	}
}
