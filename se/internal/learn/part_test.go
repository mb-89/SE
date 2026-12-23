package learn

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/learn/retro"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// partHub is a workspace's hub on the bus b.
type partHub struct{ b *hub.Bus }

func (h partHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h partHub) Close()                             {}

// T4 TestLearnPartStarts (LN1.6): the learn part starts Learn in an SE workspace, with notes/open written from
// the start, and starts nothing in a foreign one.
func TestLearnPartStarts(t *testing.T) {
	for _, w := range []struct {
		what    string
		project bool
	}{{"an SE workspace", true}, {"a foreign workspace", false}} {
		c := clock.NewFake(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
		b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		// Stand-ins for the Log element's store and for the agent's binding, which answer on their own names.
		log, _ := b.Port("log")
		if _, err := log.Answer("notes/local", func(msg.Message) ([]msg.Message, error) {
			return []msg.Message{&msg.Note{ID: "n-000000000001", Session: "s-41"}}, nil
		}); err != nil {
			t.Fatal(err)
		}
		agent, _ := b.Port("agent")
		if _, err := agent.Answer("notes/artifact", func(msg.Message) ([]msg.Message, error) { return nil, nil }); err != nil {
			t.Fatal(err)
		}
		stop := Starter(func(string) bool { return w.project })("/work/proj", partHub{b})
		pages, _ := b.Port("pages") // a reader of notes/open and a caller of notes/add
		v, _ := pages.Read("notes/open")
		for guard := time.Now().Add(2 * time.Second); w.project && len(v.Messages) == 0 && time.Now().Before(guard); {
			time.Sleep(5 * time.Millisecond) // hang guard only: the restore runs in its own goroutine
			v, _ = pages.Read("notes/open")
		}
		_, askErr := pages.Call("notes/add", &msg.Request{Kind: "notes/add", Args: map[string]any{"text": "x"}, Actor: "agent"})
		stop()
		b.Close()
		if v.Provided != w.project {
			t.Errorf("%s: notes/open written %v; want %v", w.what, v.Provided, w.project)
		}
		if w.project && len(v.Messages) != 1 {
			t.Errorf("%s: notes/open holds %v; want the one local note", w.what, v.Messages)
		}
		var no *msg.Refusal // ER1.4: the refusal has the ID that says why, and se note shows it first
		if !w.project && (!errors.As(askErr, &no) || no.ID != errid.NotesNoProject) {
			t.Errorf("%s: notes/add gave %v; want the refusal notes.no-project", w.what, askErr)
		}
	}
}

// serves: F22.e
// The harness gives the agent of a retro the tools of its line tools: and no other. So the line is the wall: three tools that
// read, and two of SE by the names that the plugin gives them.
func TestRetroAgentHasNoToolThatWrites(t *testing.T) {
	b, err := os.ReadFile("agents/se-retro.md")
	if err != nil {
		t.Fatal(err)
	}
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Read", "Glob", "Grep"}
	for _, name := range []string{"retro", "help"} {
		i := slices.IndexFunc(reg.Tools(), func(x resolve.Tool) bool { return x.Name == name })
		if i < 0 {
			t.Fatalf("SE has no tool %s", name)
		}
		want = append(want, "mcp__plugin_se_se__"+reg.Tools()[i].AgentName())
	}
	if line := "\ntools: " + strings.Join(want, ", ") + "\n"; !strings.Contains(string(b), line) {
		t.Errorf("the agent's tools are not %q", line)
	}
	// The example of its text is one that SE takes.
	_, example, _ := strings.Cut(string(b), "```yaml\n")
	example, _, _ = strings.Cut(example, "```")
	if _, ds, n, err := retro.Judge(nil, nil, example, strings.ToLower); err != nil || n != 2 || len(ds) != 1 || ds[0].Suggest != "A" {
		t.Errorf("the example: %d %v", n, err)
	}
}
