package app

import (
	"errors"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// pending is testdata/pending.yaml: what se does in the process of the caller.
type pending struct {
	Most    int
	Pending []struct {
		Card     string
		Commands []string
		Packages []string // below se/internal/
	}
}

func readPending(t *testing.T) pending {
	t.Helper()
	b, err := os.ReadFile("testdata/pending.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var p pending
	if err := yaml.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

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
				if c.Request == "notes/list" { // it carries notes
					return []msg.Message{&msg.Note{ID: "n-1", Session: "s-1", Text: "answered by " + m.Element}}, nil
				}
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
// prints what the module gives it. Only a pending command answers with no request.
func TestEveryStoryCommandAnswers(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	var waits []string
	for _, p := range readPending(t).Pending {
		waits = append(waits, p.Commands...)
	}
	sent := 0
	for _, tool := range reg.In(resolve.PlaceShell) {
		if tool.Request == "" {
			continue // se status reads values; a side tool is a program of its own
		}
		if slices.Contains(waits, tool.Name) {
			continue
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
			if tool.Name == "cfg set" || tool.Name == "cfg reset" { // the shell has no chat
				words = append(words, "--project", "--why", "a big project")
			}
			code, out, errs := run(x, "y\n", words...) // a reserved act asks the person
			if !slices.Equal(h.names, []string{tool.Request}) {
				t.Errorf("se %s sent %v; want its request %s, once", strings.Join(words, " "), h.names, tool.Request)
			}
			if code != 0 || strings.TrimSpace(out) == "" {
				t.Errorf("se %s: %d %q %q; want the module's answer", strings.Join(words, " "), code, out, errs)
			}
			// F22.g: the op log names the command, and not its words, as a note is private
			if b, _ := x.Files.Read(".se/op.log"); !strings.Contains(string(b), "\tcli\tse "+tool.Name+"\tasked\n") {
				t.Errorf("the op log does not name se %s: %q", tool.Name, b)
			}
			sent++
		})
	}
	if sent == 0 {
		t.Error("no command sends a request")
	}
}

// T4 (MOD1.9.3, Q17.d): the list of the commands that send no request names each of them, with its card, and only gets
// shorter.
func TestPendingOnlyShrinks(t *testing.T) {
	l := readPending(t)
	var got []string
	for _, p := range l.Pending {
		if p.Card == "" {
			t.Errorf("%v wait for no card", p.Commands)
		}
		got = append(got, p.Commands...)
	}
	want := slices.Concat([]string{"hook", "step <id>", "the table of the settings"}, slices.Collect(maps.Keys(commands())))
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	x, _ := world(t, true)
	for request := range here(x, "cli") {
		for _, tool := range reg.In(resolve.PlaceShell) {
			if tool.Request == request {
				want = append(want, tool.Name)
			}
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("testdata/pending.yaml names\n%v\nand se answers these with no request\n%v", got, want)
	}
	if len(got) != l.Most {
		t.Errorf("%d commands send no request, and most: says %d; send a request, and set most: once it is lower", len(got), l.Most)
	}
}

// T5 (MOD1.9.3, Q17.d): the command line imports a package of another module only for a pending command. The core
// (internal/hub and its module's packages) and the command line's own packages are free.
func TestOnlyPendingCommandsImportModules(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	of := func(p string) string {
		for _, m := range ms {
			for _, d := range m.Code {
				if p == d || strings.HasPrefix(p, d+"/") {
					return m.Element
				}
			}
		}
		return ""
	}
	got := map[string]bool{}
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), n, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range f.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			if p, ok := strings.CutPrefix(p, "se/"); ok && of(p) != cli.ModuleName && of(p) != "hub" {
				got[strings.TrimPrefix(p, "internal/")] = true
			}
		}
	}
	want := map[string]bool{}
	for _, p := range readPending(t).Pending {
		for _, d := range p.Packages {
			want[d] = true
		}
	}
	for p := range got {
		if !want[p] {
			t.Errorf("internal/app imports %s for no pending command: send the request of its module %s", p, of("internal/"+p))
		}
	}
	for p := range want {
		if !got[p] {
			t.Errorf("internal/app imports %s no more: take it off testdata/pending.yaml", p)
		}
	}
}
