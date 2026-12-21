package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/testkit/shipped"
)

// CK3.3 R-1 (card, SE_REAL=1): a real daemon of its own folder; a project with se.yaml (tests.quiet 1, tests.background
// on), a changed Markdown file with a long sentence and a changed Go file with a test. Within a few minutes se status
// shows numbers for I, W, E and C (W at least 1), and the open test's result is in .se/results/.
func TestRealBackgroundLive(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real daemon: SE_REAL=1")
	}
	if os.Getenv("SE_HUB_OFF") == "1" {
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
	tmp := t.TempDir()
	bin, run, proj := filepath.Join(tmp, "bin"), filepath.Join(tmp, "run"), filepath.Join(tmp, "proj")
	for _, d := range []string{bin, run, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	se, hook := filepath.Join(bin, "se"), filepath.Join(bin, "se-hook")
	for _, p := range []string{"se", "se-hook"} {
		if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, p), "se/cmd/"+p).CombinedOutput(); err != nil {
			t.Fatalf("go build %s: %v\n%s", p, err, out)
		}
	}
	env := append(os.Environ(), shipped.Env(t), hub.DirEnv+"="+run)
	t.Cleanup(func() { // the daemon of this test only
		r := hub.Real{Dir: run, Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
		if st, err := r.Standing(); err == nil {
			if p, err := os.FindProcess(st.Pid); err == nil {
				_ = p.Kill()
			}
		}
	})
	write := func(p, s string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(proj, p)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(proj, p), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sh := func(name string, args ...string) string {
		c := exec.Command(name, args...)
		c.Dir, c.Env = proj, env
		out, _ := c.CombinedOutput()
		return string(out)
	}
	sh("git", "init", "-q", "-b", "main")
	sh("git", "config", "user.email", "t@example.com")
	sh("git", "config", "user.name", "t")
	write("se.yaml", "components:\n  se:\n    config:\n      checks:\n        tests:\n          background: \"on\"\n          quiet: 1\n")
	write("go.mod", "module p\n\ngo 1.24\n")
	write("a/a.go", "// traces: a\npackage a\n\nfunc A() int { return 1 }\n")
	write("a/a_test.go", "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A() != 1 {\n\t\tt.Fatal(\"A\")\n\t}\n}\n")
	write("notes.md", "# Notes\n\nShort.\n")
	sh("git", "add", "-A")
	sh("git", "commit", "-q", "-m", "start")
	write("a/a.go", "// traces: a\npackage a\n\n// A gives one.\nfunc A() int { return 1 }\n")
	write("notes.md", "# Notes\n\n"+strings.Repeat("This sentence goes on and on ", 8)+"until it ends.\n")

	// A session opens the workspace in the daemon, as Claude Code's SessionStart does; a first se call starts the
	// daemon of this test's own folder, which writes the hook.json the forwarder reads.
	sh(se, "status")
	c := exec.Command(hook, "--harness", "claude")
	c.Dir, c.Env = proj, append(env, "CLAUDE_CODE_ENTRYPOINT=remote")
	c.Stdin = strings.NewReader(`{"session_id":"r-1","cwd":"` + proj + `","hook_event_name":"SessionStart","source":"startup"}`)
	_ = c.Run()

	counts := regexp.MustCompile(`I (\d+) W (\d+) E (\d+) C (\d+)`)
	deadline := time.Now().Add(4 * time.Minute)
	var status string
	for time.Now().Before(deadline) {
		sh(se, "next") // the Work module writes work/state from the findings (WQ1.2)
		status = sh(se, "status")
		if m := counts.FindStringSubmatch(status); m != nil {
			if w, _ := strconv.Atoi(m[2]); w >= 1 {
				break
			}
		}
		time.Sleep(10 * time.Second)
	}
	m := counts.FindStringSubmatch(status)
	if m == nil {
		t.Fatalf("se status after 4 minutes: %q; want numbers for I, W, E and C", status)
	}
	if w, _ := strconv.Atoi(m[2]); w < 1 {
		t.Errorf("se status %q; want W at least 1 (the long sentence)", status)
	}
	for time.Now().Before(deadline) {
		if es, _ := os.ReadDir(filepath.Join(proj, ".se", "results")); len(es) > 0 {
			t.Logf("se status: %s", strings.TrimSpace(status))
			return
		}
		time.Sleep(10 * time.Second)
	}
	t.Errorf("no test result in .se/results after 4 minutes; se status %q", status)
}
