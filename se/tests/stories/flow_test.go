package stories

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Story 3.3: a person opens a new session in the cloud and says one sentence. The folder holds the clones of two projects, each
// with the flow tool of this repository. SE is a clone of its main, and it is installed as in the cloud (container).
func TestStory33LetTheFlowGoOn(t *testing.T) {
	t.Parallel()
	node := needsNode(t)
	m, dir := container(t)
	at, err := filepath.Abs("testdata/flow")
	if err != nil {
		t.Fatal(err)
	}
	m.Servers = map[string]server{"claude-code-remote": {Command: node, Args: []string{filepath.Join(at, "sessions.js")}}}
	// The state of GitHub is testdata/flow/state.json. SE is a copy of a real day: each open issue with its labels, its last
	// change and the open issues it waits on, and the last looks of the merge; nothing there is for an agent. The copy has one
	// text for all issues. The rig is made up: one issue is ready, and one waits.
	github := filepath.ToSlash(filepath.Join(at, "github.js"))
	// The flow keeps a role for each session. Each session of the walk has its own id, also where the test runs in one of the cloud.
	m.Env = append(m.Env, "FLOW_GITHUB="+filepath.Join(m.Home, "github.json"), "GITHUB_JS="+github, "CLAUDE_CODE_REMOTE_SESSION_ID=")
	if out, code := m.Run(t, dir, "", node, github, "new"); code != 0 {
		t.Fatalf("the stand-in for GitHub: %d\n%s", code, out)
	}
	m.Env = append(m.Env, "NODE_OPTIONS=--require "+github)
	if out, code := m.Run(t, filepath.Join(dir, "SE"), "", "git", "remote", "set-url", "origin", "https://github.com/mb-89/SE.git"); code != 0 {
		t.Fatalf("git remote: %d\n%s", code, out)
	}
	p := filepath.Join(dir, "rig")
	for _, f := range []string{".mcp.json", ".flow/flow.html", ".claude/agents/integrator.md"} {
		b, err := os.ReadFile(filepath.Join(dir, "SE", filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(os.MkdirAll(filepath.Dir(filepath.Join(p, f)), 0o755), os.WriteFile(filepath.Join(p, f), b, 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	// An output that changes nothing a person sees may go in without them, so the tool has to say of each whether it can.
	if err := errors.Join(os.WriteFile(filepath.Join(p, "se.yaml"), []byte("project:\n  name: rig\n"), 0o644),
		os.WriteFile(filepath.Join(p, "flow.yaml"), []byte("visible: \"*.md\"\n"), 0o644)); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"}, {"commit", "-q", "-m", "start"},
		{"remote", "add", "origin", "https://github.com/mb-89/rig.git"}} {
		if out, code := m.Run(t, p, "", append([]string{"git"}, args...)...); code != 0 {
			t.Fatalf("git %v: %d\n%s", args, code, out)
		}
	}
	// First the look, then the start, in each session.
	looked := map[int]bool{}
	for _, e := range Walk(t, m, dir, "story-03.3-let-the-flow-go-on").Log() {
		looked[e.Turn] = looked[e.Turn] || e.Kind == "call" && regexp.MustCompile(`flow\S* waiting|flow__waiting`).MatchString(e.Text)
		if e.Kind == "call" && strings.Contains(e.Text, `"title":"integrator `) && !looked[e.Turn] {
			t.Errorf("turn %d starts an integrator before it looks: %s", e.Turn, e.Text)
		}
	}
	// What only the person does, the agent cannot do for them, from the folder above as in the project.
	for _, at := range []string{dir, filepath.Join(dir, "SE")} {
		a := newStandIn(t, m, at, nil)
		for _, act := range []string{"bless", "send-back", "park", "urgent"} {
			line := "node " + filepath.Join(dir, "SE", ".flow", "flow.html") + " " + act + " 2558"
			if out, refused := a.call(t, 1, Act{Tool: "Bash", Input: map[string]any{"command": line}}); !refused || !strings.Contains(out, "acts.flow") {
				t.Errorf("in %s, %s: refused %v, %s; want SE's refusal", at, line, refused, out)
			}
		}
		a.End(t)
	}
}
