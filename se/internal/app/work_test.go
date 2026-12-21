package app

import (
	"encoding/json"
	"os"
	"se/internal/testkit/fakehub"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/issues"
)

// IS1.1 rework (W1 to W3): `se mcp` runs the Work queue's answer to plan/publish on the machine's hub, so the agent
// tool se_plan_publish reaches it. Every test uses the fake forge: no write and no read goes to GitHub.

// publishWorld gives an SE project with the test cut of IS1.1, the remote origin on GitHub, an in-memory hub and
// a fake forge in place of the real door. It gives the fake forge.
func publishWorld(t *testing.T, seYAML string) (sio.IO, *issues.Fake) {
	t.Helper()
	x, tree := world(t, true)
	if seYAML != "" {
		if err := tree.Seed("se.yaml", []byte(seYAML)); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"ch6/i9/packages.yaml", "ch7/i9/packages/AA1.1.md", "ch7/i9/packages/CC1.2.md"} {
		b, err := os.ReadFile("../issues/testdata/" + p)
		if err != nil {
			t.Fatal(err)
		}
		if err := tree.Seed(p, b); err != nil {
			t.Fatal(err)
		}
	}
	type remoter interface{ AddRemote(name, url string) error }
	if err := x.VCS.(remoter).AddRemote("origin", "git@github.com:acme/app.git"); err != nil {
		t.Fatal(err)
	}
	b, err := hub.OpenStatic(hub.NewStatic(clock.Real{}), x.Clock, "test", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	x.Hub = b
	return x, issues.NewFake(x.Clock.Now)
}

// callTool runs one tools/call of se mcp and gives its text and whether it is a tool error.
func callTool(t *testing.T, x sio.IO, host planHost, name, args string) (string, bool) {
	t.Helper()
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`,
	}, "\n")
	var buf strings.Builder
	if a := mcpWith(x, nil, cli.Term{In: strings.NewReader(in), Out: &buf}, host); a.Kind != cli.Done {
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

// W1: an agent's se_plan_publish with no arguments is a dry run through the hub: the counts, no write.
func TestPlanPublishToolDryRun(t *testing.T) {
	x, fake := publishWorld(t, "")
	text, isErr := callTool(t, x, fakeHost(fake), "se_plan_publish", `{}`)
	if isErr || !strings.HasPrefix(text, "Dry run, nothing written") || !strings.Contains(text, "8 to create") {
		t.Errorf("se_plan_publish: %v %q; want a dry run that counts 8 to create", isErr, text)
	}
	if n := len(fake.Writes()); n != 0 {
		t.Errorf("a dry run wrote %d times", n)
	}
}

// W2: the setting plan.repos of se.yaml reaches the run: a package with an issue in the second repository is
// matched there, not counted to create.
func TestPlanPublishToolReadsPlanRepos(t *testing.T) {
	x, fake := publishWorld(t, "plan:\n  repos: [acme/app, acme/sandbox]\n")
	fake.Add(issues.Issue{Repo: "acme/sandbox", Title: "AA1.1 Read the cut", State: "open",
		Labels: []string{"se:package", "se:iter-9"}})
	text, isErr := callTool(t, x, fakeHost(fake), "se_plan_publish", `{}`)
	if isErr || !strings.Contains(text, "7 to create") {
		t.Errorf("se_plan_publish: %v %q; want 7 to create, AA1.1 matched in acme/sandbox", isErr, text)
	}
}

// W3: without a GitHub token the tool gives the door's refusal, not "not built yet".
func TestPlanPublishToolWithoutToken(t *testing.T) {
	x, _ := publishWorld(t, "")
	text, isErr := callTool(t, x, realPlanHost, "se_plan_publish", `{}`)
	if !isErr || !strings.Contains(text, "no GitHub token") {
		t.Errorf("se_plan_publish: %v %q; want the refusal for no token", isErr, text)
	}
}

// fakeHost gives the fake forge as the door of plan/publish.
func fakeHost(f *issues.Fake) planHost {
	return func(map[string]string, func() time.Time) (issues.Host, error) { return f, nil }
}
