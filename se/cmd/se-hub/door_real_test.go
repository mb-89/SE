package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/localdoor"
	"se/internal/testkit/real"
)

// T1 (MOD1.12, Q17.d; SE_REAL=1): with the core program as the hub, which names no module, a hook call still meets the
// sentinel: the door and the sentinel run in the module host that it starts. The band's feed comes too.
func TestRealAHookPassesTheSentinelWithTheCoreAsHub(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the built programs: SE_REAL=1")
	}
	tmp := t.TempDir()
	bin, run, home, proj := filepath.Join(tmp, "bin"), filepath.Join(tmp, "run"), filepath.Join(tmp, "home"), filepath.Join(tmp, "proj")
	for _, d := range []string{bin, run, home, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	real.Build(t, bin, "se", "se/cmd/se")
	core := real.Build(t, bin, "se-hub", "se/cmd/se-hub")
	if err := os.WriteFile(filepath.Join(proj, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", proj).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	c := exec.Command(core)
	c.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "SE_") || strings.HasPrefix(kv, "XDG_") || strings.HasPrefix(kv, "GIT_")
	}), hub.DirEnv+"="+run, "HOME="+home, "USERPROFILE="+home)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { _ = c.Wait() }()
	t.Cleanup(func() { real.StopHub(c.Process.Pid) })

	post := func(line string) string {
		b, err := os.ReadFile(filepath.Join(run, "hook.json"))
		if err != nil {
			return ""
		}
		door, err := localdoor.Decode(b)
		if err != nil {
			return ""
		}
		in := `{"session_id":"s-1","cwd":` + real.JSON(proj) + `,"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"` + line + `"}}`
		r, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:"+strconv.Itoa(door.Port)+"/hook/claude", bytes.NewReader([]byte(in)))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Authorization", "Bearer "+door.Token)
		r.Header.Set("Content-Type", "application/json")
		res, err := (&http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}).Do(r)
		if err != nil {
			return ""
		}
		defer res.Body.Close()
		out, _ := io.ReadAll(res.Body)
		return string(out)
	}
	got := ""
	for end := time.Now().Add(20 * time.Second); !strings.Contains(got, `"deny"`); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("a force push: %q; want the refusal of the sentinel", got)
		}
		got = post("git push --force origin main")
	}
	if !strings.Contains(got, "git.force-push") {
		t.Errorf("%s; want the rule git.force-push", got)
	}
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(proj, ".se", "status.json")); err == nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the band has no feed")
		}
	}
}
