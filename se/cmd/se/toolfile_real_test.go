package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness/chatwords"
	"se/internal/io/programs"
	"se/internal/testkit/real"
)

// TF2 (F66, SE_REAL=1): the built se takes a tool file into a project: a person runs it in the shell, and an agent gets its
// commands from se mcp, in a process of its own session that the module host keeps, with the real Node.
func TestRealToolFile(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the built se and its daemon: SE_REAL=1")
	}
	tmp := t.TempDir()
	bin, run, proj := filepath.Join(tmp, "bin"), filepath.Join(tmp, "run"), filepath.Join(tmp, "proj")
	for _, d := range []string{bin, run, filepath.Join(proj, "sub")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	se := real.Build(t, bin, "se", "se/cmd/se")
	t.Cleanup(func() { // the daemon of this test only
		r := hub.Real{Dir: run, Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
		if st, err := r.Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	})
	git := exec.Command("git", "init", "-q", "-b", "main")
	git.Dir = proj
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	b, err := os.ReadFile("../../internal/toolfile/testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	for p, text := range map[string]string{"greeter.html": string(b),
		"se.yaml": "project:\n  name: p\ncomponents:\n  greeter:\n    source: greeter.html\n    version: 1.2.0\n    sha256: " + hex.EncodeToString(sum[:]) + "\n"} {
		if err := os.WriteFile(filepath.Join(proj, p), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "CLAUDE") || strings.HasPrefix(kv, "SE_") })
	env = append(env, hub.DirEnv+"="+run, "HOME="+filepath.Join(tmp, "home"), "USERPROFILE="+filepath.Join(tmp, "home"))
	call := func(stdin string, session string, args ...string) (string, error) {
		c := exec.Command(se, args...)
		c.Dir, c.Env, c.Stdin = filepath.Join(proj, "sub"), env, strings.NewReader(stdin)
		if session != "" {
			c.Env = append(slices.Clone(env), chatwords.SessionVar+"="+session)
		}
		out, err := c.CombinedOutput()
		return string(out), err
	}
	if out, err := call("", "", "tool", "greeter", "greet", "bob"); err != nil || out != "hello bob\n" {
		t.Errorf("a person: %v %q", err, out)
	}
	if out, err := call("", "", "tool", "greeter", "sign"); err != nil || out != "signed\n" {
		t.Errorf("a person signs: %v %q", err, out)
	}
	if out, err := call("", "s-9", "tool", "greeter", "sign"); err == nil || !strings.Contains(out, "only the person runs") {
		t.Errorf("a session signs in its shell: %v %q", err, out)
	}
	ask := func(session, name string) string {
		out, err := call(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"`+name+`","arguments":{"args":["eve"],"stdin":"a text"}}}`+"\n", session, "mcp")
		var m struct {
			Result struct{ Content []struct{ Text string } }
			Error  struct{ Message string }
		}
		if err != nil || json.Unmarshal([]byte(out), &m) != nil {
			t.Fatalf("se mcp: %v %q", err, out)
		}
		if len(m.Result.Content) == 0 {
			return m.Error.Message
		}
		return m.Result.Content[0].Text
	}
	for _, s := range []string{"s-1", "s-2"} {
		if got := ask(s, "se_tool_greeter_greet"); got != `{"hello":"eve","session":"`+s+`","said":"a text"}` {
			t.Errorf("the agent of %s: %q", s, got)
		}
	}
	if got := ask("s-1", "se_tool_greeter_fail"); !strings.Contains(got, "sample: fail refuses") || !strings.Contains(got, "greet") {
		t.Errorf("a refusal of the tool: %q", got)
	}
	if got := ask("s-1", "se_tool_greeter_sign"); !strings.Contains(got, "Unknown tool") {
		t.Errorf("the agent has the person's command: %q", got)
	}
	if out, err := call("", "", "help", "tool greeter greet"); err != nil || !strings.Contains(out, "Greets the name") {
		t.Errorf("se help: %v %q", err, out)
	}
}
