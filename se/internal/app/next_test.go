package app

import (
	"strings"
	"testing"
)

// WQ1.2, contract case "se next": the shell runs the Work module for its ask. In a new SE project the first step
// of the installed process has no checkpoint, so it is next. Two asks give the same text, and change nothing.
func TestSeNext(t *testing.T) {
	x, tree := world(t, true)
	snap := tree.Snapshot()
	code, out, errs := run(x, "", "next")
	if code != 0 || !strings.HasPrefix(out, "next: ") || !strings.Contains(out, "no checkpoint yet") {
		t.Fatalf("se next: %d %q %q", code, out, errs)
	}
	_, again, _ := run(x, "", "next")
	if again != out {
		t.Fatalf("the second ask gave %q, the first %q", again, out)
	}
	if got := tree.Snapshot(); len(got) != len(snap) {
		t.Fatalf("se next changed the files: %d, before %d", len(got), len(snap))
	}
}

// WQ1.2, contract case "/se:next in story 3": the agent's tool se_next reaches the Work module through se mcp.
func TestNextTool(t *testing.T) {
	x, _ := publishWorld(t, "")
	text, isErr := callTool(t, x, nil, "se_next", "{}")
	if isErr || !strings.HasPrefix(text, "next: ") {
		t.Fatalf("se_next: %q, error %v", text, isErr)
	}
}
