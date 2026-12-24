package app

import (
	"encoding/json"
	sentinelpart "se/internal/sentinel/part"
	"se/internal/testkit/hubkit"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	"se/internal/hub"
	sio "se/internal/io"
)

// hubWorld gives an SE project with the remote origin on GitHub and a hub in this process.
func hubWorld(t *testing.T) sio.IO {
	t.Helper()
	x, _ := world(t, true)
	type remoter interface{ AddRemote(name, url string) error }
	if err := x.VCS.(remoter).AddRemote("origin", "git@github.com:acme/app.git"); err != nil {
		t.Fatal(err)
	}
	b, err := hubkit.Machine(t, x.Clock).Own(x.Clock, "test", hubkit.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	x.Hub = b
	return x
}

// callTool runs one tools/call of se mcp and gives its text and whether it is a tool error.
func callTool(t *testing.T, x sio.IO, name, args string) (string, bool) {
	t.Helper()
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`,
	}, "\n")
	var buf strings.Builder
	defer answering(t, x)()
	if a := serveMCP(x, theTests, nil, cli.Term{In: strings.NewReader(in), Out: &buf}); a.Kind != cli.Done {
		t.Fatalf("se mcp: %+v", a)
	}
	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	var m struct {
		Result struct {
			Content []struct{ Text string }
			IsError bool
		}
	}
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &m); err != nil || len(m.Result.Content) == 0 {
		t.Fatalf("the answer %q: %v", out, err)
	}
	return m.Result.Content[0].Text, m.Result.IsError
}

// The sentinel takes these requests as answered without asking the hub: the process that asks answers them itself.
func TestTheCallerAnswersWhatTheBlockListsSay(t *testing.T) {
	x, _ := world(t, true)
	own := here(x, theTests, "cli")
	for _, r := range sentinelpart.Callers() {
		if own[r] == nil {
			t.Errorf("no caller answers %s", r)
		}
	}
}
