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
		{"bash", "sed -n 1,5p a.txt", Looked}, {"bash", "echo 'open quote", Looked},
		{"bash", "git add -A && git commit -m x && git push", ""}, {"bash", "cd app", ""}, {"bash", "echo ready", ""},
		{"bash", "sed -i s/a/b/ a.txt", Changed}, {"bash", "cat > a.txt <<'X'\nhello\nX", Changed}, {"bash", "echo x >> a.txt", Changed},
		{"bash", "mkdir -p a && cp b a/", Changed}, {"bash", "sed -i s/a/b/ a.txt && go test ./...", Looked},
		{"bash", "git status --short", ""}, {"bash", "git diff", Looked},
		{"bash", "go test ./... && sed -i s/a/b/ a.txt", Changed}, {"bash", "go test ./... | tee log.txt", Looked},
		{"bash", "npm install", Changed}, {"bash", "sudo apt-get install -y gcc", Changed}, {"bash", "CI=1 npm ci", Changed},
		{"bash", "make deploy", Changed}, {"bash", "npm run deploy", Changed}, {"bash", "./deploy.sh staging", Changed},
		{"bash", "kubectl -n shop apply -f a.yaml", Changed}, {"bash", "docker compose up -d", Changed},
		{"bash", "terraform apply", Changed}, {"bash", "git merge main", Changed}, {"bash", "git mv a b", Changed},
		{"bash", "kubectl get pods", Looked}, {"bash", "kubectl apply --dry-run=client -f a.yaml", Looked}, {"bash", "terraform plan", Looked},
		{"bash", "go run . add", Looked}, {"bash", "npm test", Looked}, {"bash", "make", Looked}, {"bash", "grep install README.md", Looked}, {"bash", "docker compose logs up", Looked},
		{"bash", "npm install && npm test", Looked}, {"bash", "cat a.txt 2>/dev/null", Looked},
		{"bash", "cat > /tmp/msg.txt <<'X'\nhello\nX", ""}, {"bash", "rm -rf /tmp/out", ""}, {"bash", "cp a.txt /tmp/", ""}, {"bash", "mv a.txt /tmp/", Changed},
		{"bash", "rm a.txt && git commit -am x", Changed}, {"pwsh", "Get-Content a.txt", Looked},
	} {
		a := &msg.Action{Tool: c.tool, Args: []string{c.line}}
		if got := Shows(a); got != c.want {
			t.Errorf("%s %q: %q; want %q", c.tool, c.line, got, c.want)
		}
	}
	if got := Shows(&msg.Action{Tool: "Write", Paths: []string{"/tmp/x/msg.txt"}}); got != "" {
		t.Errorf("a file in the folder for temporary files: %q; want neither", got)
	}
}
