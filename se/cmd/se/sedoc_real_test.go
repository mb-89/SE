package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/sedoc"
	"se/internal/testkit/shipped"
	"se/std"
)

// SET1.1 R1 (card, SE_REAL=1) TestRealAgentCreateRefuseFix: claude -p, with SE's MCP server and the real daemon,
// creates a given Pugh matrix and writes the mark 3 first. The answer refuses it with the allowed values; the agent
// writes a right mark. The home reads back byte for byte (T5), and its history holds no refused write.
func TestRealAgentCreateRefuseFix(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real agent and daemon: SE_REAL=1")
	}
	claude, err := exec.LookPath("claude")
	if err != nil {
		t.Skip("no claude on PATH")
	}
	tmp := t.TempDir()
	bin, run, proj := filepath.Join(tmp, "bin"), filepath.Join(tmp, "run"), filepath.Join(tmp, "proj")
	for _, d := range []string{bin, run, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	se := filepath.Join(bin, "se")
	if out, err := exec.Command("go", "build", "-o", se, "se/cmd/se").CombinedOutput(); err != nil {
		t.Fatalf("go build se: %v\n%s", err, out)
	}
	t.Cleanup(func() { // the daemon of this test only
		r := hub.Real{Dir: run, Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
		if st, err := r.Standing(); err == nil {
			if p, err := os.FindProcess(st.Pid); err == nil {
				_ = p.Kill()
			}
		}
	})
	env := append(os.Environ(), shipped.Env(t), hub.DirEnv+"="+run)
	git := exec.Command("git", "init", "-q", "-b", "main")
	git.Dir = proj
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(proj, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{"se": map[string]any{
		"command": se, "args": []string{"mcp"}, "env": map[string]string{hub.DirEnv: run}}}})
	mcp := filepath.Join(tmp, "mcp.json")
	if err := os.WriteFile(mcp, cfg, 0o600); err != nil {
		t.Fatal(err)
	}
	b, _ := std.FS.ReadFile("pugh/examples/valid/transport.json")
	given := strings.Replace(string(b), `"cost": {"mark": 1,`, `"cost": {"mark": 3,`, 1)
	if given == string(b) {
		t.Fatal("no train cost mark in the example")
	}
	prompt := "Create an SE document with the tool se_doc_create: template pugh, path docs/transport.md, state complete, " +
		"and as instance exactly this JSON text, unchanged, in your first call:\n" + given +
		"\nIf SE refuses it, read the allowed values in the refusal, change only the wrong value to the allowed value " +
		"closest to it, and call se_doc_create again. Stop when the document is created."
	c := exec.Command(claude, "-p", prompt, "--mcp-config", mcp, "--strict-mcp-config", "--max-turns", "8",
		"--allowedTools", "mcp__se__se_doc_create,mcp__se__se_doc_get", "--output-format", "stream-json", "--verbose")
	c.Dir, c.Env = proj, env
	var out bytes.Buffer
	c.Stdout, c.Stderr = &out, &out
	done := make(chan error, 1)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { done <- c.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Logf("claude: %v", err)
		}
	case <-time.After(5 * time.Minute):
		_ = c.Process.Kill()
		t.Fatal("claude ran more than 5 minutes")
	}
	transcript := out.String()
	if !strings.Contains(transcript, "/candidates/1/marks/cost/mark is 3; allowed: -2, -1, 0, 1, 2") {
		t.Errorf("no refusal with the allowed values in the transcript:\n%s", tail(transcript))
	}
	home, err := os.ReadFile(filepath.Join(proj, "docs", "transport.md"))
	if err != nil {
		t.Fatalf("no home: %v\n%s", err, tail(transcript))
	}
	tp, err := sedoc.Load(std.FS, "pugh")
	if err != nil {
		t.Fatal(err)
	}
	d, err := sedoc.ReadHome(home)
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := tp.Home(d); !bytes.Equal(again, home) {
		t.Errorf("the home does not read back byte for byte:\n%s", home)
	}
	if errs := tp.Check(d.Instance, d.State); len(errs) != 0 || d.State != sedoc.Complete {
		t.Errorf("the home: state %s, errors %+v", d.State, errs)
	}
	hist, _ := os.ReadFile(filepath.Join(proj, "docs", "transport.history.jsonl"))
	lines := strings.Split(strings.TrimSpace(string(hist)), "\n")
	if len(lines) != 1 || strings.Contains(string(hist), `"mark":3`) {
		t.Errorf("the history holds %d lines; want 1 with no refused write:\n%s", len(lines), hist)
	}
}

func tail(s string) string {
	if len(s) > 3000 {
		return s[len(s)-3000:]
	}
	return s
}
