package main

import (
	"bytes"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
)

// SE_REAL=1: a new build replaces the program of a resident while a session's hooks go on. The new resident has the
// port and the values, every hook gets its verdict, and only the user reads the runtime files.
func TestRealHandover(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real resident: SE_REAL=1")
	}
	tmp := t.TempDir()
	run, proj, se := filepath.Join(tmp, "run"), filepath.Join(tmp, "proj"), filepath.Join(tmp, "bin", "se")
	for _, d := range []string{filepath.Dir(se), proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{se, se + ".new"} {
		if out, err := exec.Command("go", "build", "-o", p, "se/cmd/se").CombinedOutput(); err != nil {
			t.Fatalf("go build: %v\n%s", err, out)
		}
	}
	env := append(os.Environ(), hub.DirEnv+"="+run)
	sh := func(name string, args ...string) string {
		c := exec.Command(name, args...)
		c.Dir, c.Env = proj, env
		out, _ := c.CombinedOutput()
		return string(out)
	}
	m := hub.Real{Dir: run, Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
	t.Cleanup(func() {
		if st, err := m.Standing(); err == nil {
			if p, err := os.FindProcess(st.Pid); err == nil {
				_ = p.Kill()
			}
		}
	})
	first := exec.Command(se, "hub") // as a hook starts it: the machine has no runtime folder yet
	first.Dir, first.Env = proj, env
	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { _ = first.Wait() }()
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := m.Standing(); err == nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal("se hub did not start with no runtime folder")
		}
	}
	sh("git", "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(proj, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sh(se, "next") // the Work module writes work/state
	if s := sh(se, "status"); !strings.Contains(s, "proj: ") {
		t.Fatalf("se status before: %s", s)
	}
	old, err := m.Standing()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]os.FileMode{".": 0o700, "hub.json": 0o600, "hook.json": 0o600} {
		if st, err := os.Stat(filepath.Join(run, name)); files.ModesHold && (err != nil || st.Mode().Perm() != want) {
			t.Errorf("%s: %v %v; want mode %o", name, st, err, want)
		}
	}
	if err := os.Rename(se+".new", se); err != nil {
		t.Fatal(err)
	}
	in := []byte(`{"session_id":"s-1","cwd":"` + proj + `","hook_event_name":"PreToolUse","tool_name":"Bash",` +
		`"tool_input":{"command":"git push --force origin main"}}`)
	hook := func() string {
		b, err := localdoor.Post(old.Port, old.Token, "hook/claude", in, 2*time.Second)
		if err != nil {
			return err.Error()
		}
		return string(b)
	}
	asks := 0
	for end := time.Now().Add(20 * time.Second); ; asks++ {
		if got := hook(); !strings.Contains(got, `"deny"`) {
			t.Fatalf("the hook %d during the handover: %s; want a deny", asks, got)
		}
		if st, err := m.Standing(); err == nil && st.Pid != old.Pid {
			if st.Port != old.Port || st.Token != old.Token {
				t.Errorf("the door moved: %+v, was %+v", st, old)
			}
			break
		}
		if time.Now().After(end) {
			t.Fatal("no new resident after 20 s")
		}
	}
	if got := hook(); !strings.Contains(got, `"deny"`) {
		t.Errorf("the first hook of the new resident: %s", got)
	}
	if s := sh(se, "status"); !strings.Contains(s, "proj: ") {
		t.Errorf("se status after the handover lost the values: %s", s)
	}
	t.Logf("%d hooks during the handover", asks)
	res, err := http.Post("http://127.0.0.1:"+strconv.Itoa(old.Port)+"/bus/read", "application/json", bytes.NewReader(nil))
	if err != nil || res.StatusCode != http.StatusUnauthorized {
		t.Errorf("a client with no token: %v %v; want 401", res, err)
	}
}
