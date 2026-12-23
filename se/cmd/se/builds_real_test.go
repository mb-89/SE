package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/testkit/real"
)

// anotherBuild builds se and se-hook from changed sources in a folder of their own, and gives the path of se. Its help,
// which the hub answers, begins with (B).
func (r *faultRig) anotherBuild() string {
	r.t.Helper()
	dir := r.t.TempDir()
	const said = "se help <words> searches"
	src, err := filepath.Abs(filepath.Join("..", "..", "internal", "help", "help.go"))
	if err != nil {
		r.t.Fatal(err)
	}
	b, err := os.ReadFile(src)
	if err != nil || strings.Count(string(b), said) != 1 {
		r.t.Fatalf("%s: %v, or it does not say %q once", src, err, said)
	}
	changed, overlay := filepath.Join(dir, "help.go"), filepath.Join(dir, "overlay.json")
	o, _ := json.Marshal(map[string]any{"Replace": map[string]string{src: changed}})
	if err := os.WriteFile(changed, []byte(strings.Replace(string(b), said, "(B) "+said, 1)), 0o600); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(overlay, o, 0o600); err != nil {
		r.t.Fatal(err)
	}
	se := filepath.Join(dir, filepath.Base(r.se))
	for _, name := range []string{"se", "se-hook"} {
		p := filepath.Join(dir, name+filepath.Ext(r.se))
		if out, err := exec.Command("go", "build", "-overlay", overlay, "-o", p, "se/cmd/"+name).CombinedOutput(); err != nil {
			r.t.Fatalf("go build %s: %v\n%s", name, err, out)
		}
	}
	return se
}

// by runs the program se with args as run does.
func (r *faultRig) by(se string, args ...string) string {
	own := r.se
	defer func() { r.se = own }()
	r.se = se
	return r.run(args...)
}

// HUB1.10: a hub answers its own build only. A newer build at another path gets a hub of its own at its first command, and
// no hook of the change passes unchecked. The older build then runs its commands with the newer program and never ends its
// hub. When the newer one is removed, the older one is served by itself again.
func TestRealAHubAnswersItsOwnBuildOnly(t *testing.T) {
	r := newFaultRig(t)
	newer := r.anotherBuild()
	old := r.pid()
	if got := r.run("help"); strings.Contains(got, "(B)") {
		t.Fatalf("the older build: %s", got[:min(len(got), 200)])
	}
	said := make(chan string, 1)
	go func() { said <- r.by(newer, "help") }()
	longest := time.Duration(0)
	for got := ""; got == ""; {
		begin := time.Now()
		if h := r.hook(); h != "deny" {
			t.Errorf("a hook of the change: %q; want the guard's answer", h)
		}
		longest = max(longest, time.Since(begin))
		select {
		case got = <-said:
			if !strings.Contains(got, "(B)") {
				t.Fatalf("the first command of the newer build: %s", got[:min(len(got), 200)])
			}
		default:
		}
	}
	t.Logf("the longest hook of the change took %v", longest)
	stands := r.pid()
	if stands == old {
		t.Fatal("the hub of the older build still stands")
	}
	for i := range 3 {
		if got := r.run("help"); !strings.Contains(got, "(B)") || !strings.Contains(got, newer) {
			t.Errorf("turn %d of the older build: %s; want the help of the newer one, and its name", i, got[:min(len(got), 300)])
		}
		if got := r.by(newer, "help"); !strings.HasPrefix(got, "(B)") {
			t.Errorf("turn %d of the newer build: %s", i, got[:min(len(got), 300)])
		}
	}
	if r.pid() != stands {
		t.Error("the two builds ended each other's hub")
	}
	if err := os.Rename(newer, newer+".gone"); err != nil {
		t.Fatal(err)
	}
	r.until("the older build serves itself", 20*time.Second, func() bool {
		got := r.run("help")
		return strings.HasPrefix(got, "se help") && r.pid() != stands
	})
}

// HUB1.10: after an install in the place of se, its first command gets the answer of the new build: it does not wait until
// the hub sees the new file.
func TestRealTheFirstCommandAfterAnInstall(t *testing.T) {
	r := newFaultRig(t)
	b, err := os.ReadFile(r.anotherBuild())
	if err != nil {
		t.Fatal(err)
	}
	r.put(b)
	if got := r.run("help"); !strings.HasPrefix(got, "(B)") {
		t.Errorf("%s; want the answer of the new build", got[:min(len(got), 300)])
	}
	if h := r.hook(); h != "deny" {
		t.Errorf("the next hook: %q; want the guard's answer", h)
	}
}

// HUB1.10: the start of a session of a newer build brings the hub of that build, with no command. An MCP server of the older
// build that is open goes over to it: its next call of a tool gets the answer of the newer build.
func TestRealASessionMeetsTheHubOfItsBuild(t *testing.T) {
	r := newFaultRig(t)
	newer := r.anotherBuild()
	c := exec.Command(r.se, "mcp")
	c.Dir, c.Env = r.proj, r.env
	in, err := c.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = in.Close(); _ = c.Wait() })
	lines := bufio.NewReader(out)
	ask := func(id int, method, params string) string {
		t.Helper()
		if _, err := fmt.Fprintf(in, `{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`+"\n", id, method, params); err != nil {
			t.Fatal(err)
		}
		for {
			line, err := lines.ReadString('\n')
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(line, fmt.Sprintf(`"id":%d`, id)) {
				return line
			}
		}
	}
	ask(1, "initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}`)
	const help = `{"name":"se_help","arguments":{}}`
	if got := ask(2, "tools/call", help); strings.Contains(got, "(B)") || !strings.Contains(got, "se help") {
		t.Fatalf("the older build: %s", got[:min(len(got), 300)])
	}
	old := r.pid()
	h := exec.Command(filepath.Join(filepath.Dir(newer), "se-hook"+filepath.Ext(newer)))
	h.Dir, h.Env = r.proj, r.env
	h.Stdin = strings.NewReader(`{"session_id":"s-2","cwd":` + real.JSON(r.proj) + `,"hook_event_name":"SessionStart","source":"startup"}`)
	said, err := h.CombinedOutput()
	if err != nil || strings.Contains(string(said), "does not answer") {
		t.Errorf("the start of the session: %v %s", err, said)
	}
	if st, _ := r.hub.Standing(); st.Pid == old || st.Build.Program != newer {
		t.Errorf("the hub is of %q; want the build of the session", st.Build.Program)
	}
	if got := ask(3, "tools/call", help); !strings.Contains(got, "(B)") {
		t.Errorf("the open MCP server: %s; want the answer of the newer build", got[:min(len(got), 300)])
	}
}
