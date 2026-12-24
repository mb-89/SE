package sentinel

import (
	"testing"

	"se/internal/msg"
)

// serves: F32.i
func TestWhatACallShows(t *testing.T) {
	for _, c := range []struct{ tool, line, want string }{
		{"Read", "", Looked}, {"Grep", "", Looked}, {"WebFetch", "", Looked}, {"Agent", "", Looked}, {"mcp__x__status", "", Looked},
		{"Write", "", Changed}, {"Edit", "", Changed}, {"NotebookEdit", "", Changed},
		{"TodoWrite", "", ""}, {"AskUserQuestion", "", ""},
		{"bash", "go test ./...", Looked}, {"bash", "se check --changed", Looked}, {"bash", "curl -s https://example.org", Looked},
		{"bash", "cd app && npm test 2>&1 | tail -5", Looked}, {"bash", "python3 build.py", Looked}, {"bash", "cat a.txt", Looked},
		{"bash", "git status", Looked}, {"bash", "sed -n 1,5p a.txt", Looked}, {"bash", "echo 'open quote", Looked},
		{"bash", "git add -A && git commit -m x && git push", ""}, {"bash", "cd app", ""}, {"bash", "echo ready", ""},
		{"bash", "sed -i s/a/b/ a.txt", Changed}, {"bash", "cat > a.txt <<'X'\nhello\nX", Changed}, {"bash", "echo x >> a.txt", Changed},
		{"bash", "mkdir -p a && cp b a/", Changed}, {"bash", "sed -i s/a/b/ a.txt && go test ./...", Looked},
		{"bash", "rm a.txt && git commit -am x", Changed}, {"pwsh", "Get-Content a.txt", Looked},
	} {
		a := &msg.Action{Tool: c.tool, Args: []string{c.line}}
		if got := Shows(a); got != c.want {
			t.Errorf("%s %q: %q; want %q", c.tool, c.line, got, c.want)
		}
	}
}
