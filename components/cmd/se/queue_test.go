package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"kern/v4/host"
	"kern/v4/index"
)

// The ticket queue's status, ported from work_tickets.py (components/queue), end to end: the
// built `se` answers it on its command line, `se queue status`, and its MCP door serves it as the
// tool queue, run by the real core it starts, with the same report.
func TestTheQueueStatusIsServedOverTheCommandLineAndMCP(t *testing.T) {
	dir := t.TempDir()
	se := filepath.Join(dir, "se")
	if runtime.GOOS == "windows" {
		se += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", se, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build of cmd/se: %v\n%s", err, out)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{".git", ".se/work/todo", ".se/work/held", ".se/work/done", ".se/work/notes"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(d)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, ".se", "work", "todo", "q1.md"), "# q1: Open\n")
	write(filepath.Join(root, index.WiringFile), "[instances.queue]\ncomponent = \"queue\"\n")
	state := filepath.Join(dir, "git-state.json")
	write(state, fmt.Sprintf(`{"format": %q, "repositories": [{"path": %q}], "trees": {}, "commits": {}}`,
		"se-git-door-state/1", filepath.ToSlash(root)))
	env := append(os.Environ(), "SE_GIT_DOOR=fake:"+state)

	line := exec.Command(se, "queue", "status", "--worktree", root, "--json")
	line.Env = env
	out, err := line.Output()
	if code := line.ProcessState.ExitCode(); code != 0 {
		t.Fatalf("se queue status exits %d (%v): %s", code, err, out)
	}
	var cli map[string]any
	if err := json.Unmarshal(out, &cli); err != nil {
		t.Fatalf("se queue status --json prints no JSON: %v\n%s", err, out)
	}
	if todo := fmt.Sprint(cli["tickets"].(map[string]any)["todo"]); todo != "[q1]" {
		t.Fatalf("se queue status names the todo tickets %s, and wants [q1]", todo)
	}

	t.Cleanup(func() { _, _ = host.AskStop(host.Wall{}, root) })
	door := exec.Command(se, "mcp", "--root", root, "--grace", "1s")
	door.Env = env
	door.Stderr = os.Stderr
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	session, err := sdk.NewClient(&sdk.Implementation{Name: "queue", Version: "0"}, nil).Connect(ctx, &sdk.CommandTransport{Command: door}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	listed, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var offered []string
	for _, tool := range listed.Tools {
		offered = append(offered, tool.Name)
	}
	if !strings.Contains(" "+strings.Join(offered, " ")+" ", " queue ") {
		t.Fatalf("the door offers %v, and wants the tool queue", offered)
	}
	args := map[string]any{"command": "queue status", "args": []string{"--worktree", root, "--json"}}
	for end := time.Now().Add(time.Minute); ; time.Sleep(100 * time.Millisecond) {
		r, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "queue", Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		var text strings.Builder
		for _, c := range r.Content {
			if tc, ok := c.(*sdk.TextContent); ok {
				text.WriteString(tc.Text)
			}
		}
		if !r.IsError {
			var served map[string]any
			if err := json.Unmarshal([]byte(text.String()), &served); err != nil {
				t.Fatalf("the tool queue answers no report: %v\n%s", err, text.String())
			}
			if fmt.Sprint(served) != fmt.Sprint(cli) {
				t.Fatalf("the door serves\n%v\nand the command line prints\n%v", served, cli)
			}
			return
		}
		if time.Now().After(end) {
			t.Fatalf("the tool queue answers an error a minute after the door's start: %s", text.String())
		}
	}
}
