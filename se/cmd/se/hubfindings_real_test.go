package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
	"se/internal/testkit/shipped"
)

// HUB1.9 R1 (card, SE_REAL=1): a program holds the port of the person's hook.json; the daemon starts and runs on
// with no door, and no hook reaches it. se status C in the project counts the critical finding hub.port.taken,
// once se next has written work/state. se status lists no items yet, so the ID and the remedy show only in the
// count's value findings/hub (T1). The test's own runtime, config and home folders keep it apart from the
// person's daemon.
func TestRealPortTakenShows(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real daemon: SE_REAL=1")
	}
	if os.Getenv("SE_HUB_OFF") == "1" {
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
	tmp := t.TempDir()
	bin, xdg, cfg, home, proj := filepath.Join(tmp, "bin"), filepath.Join(tmp, "xdg"), filepath.Join(tmp, "cfg"),
		filepath.Join(tmp, "home"), filepath.Join(tmp, "proj")
	for _, d := range []string{bin, xdg, filepath.Join(cfg, "se"), home, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	se := filepath.Join(bin, "se")
	if out, err := exec.Command("go", "build", "-o", se, "se/cmd/se").CombinedOutput(); err != nil {
		t.Fatalf("go build se: %v\n%s", err, out)
	}
	held, err := net.Listen("tcp", "127.0.0.1:0") // the other program on SE's port
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	port := held.Addr().(*net.TCPAddr).Port
	conf := localdoor.Config{Port: port, Token: strings.Repeat("ab", 32)}.Bytes()
	if err := os.WriteFile(filepath.Join(cfg, "se", "hook.json"), conf, 0o600); err != nil {
		t.Fatal(err)
	}
	var env []string
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); k != hub.DirEnv && k != "XDG_RUNTIME_DIR" && k != "XDG_CONFIG_HOME" &&
			k != "HOME" {
			env = append(env, kv)
		}
	}
	env = append(env, "XDG_RUNTIME_DIR="+xdg, "XDG_CONFIG_HOME="+cfg, "HOME="+home, shipped.Env(t))
	t.Cleanup(func() { // the daemon of this test only
		r := hub.Real{Dir: filepath.Join(xdg, "se"), Doors: hub.Doors{Files: files.Private, Process: programs.Process{},
			Clock: clock.Real{}}}
		if st, err := r.Standing(); err == nil {
			if p, err := os.FindProcess(st.Pid); err == nil {
				_ = p.Kill()
			}
		}
	})
	sh := func(name string, args ...string) string {
		c := exec.Command(name, args...)
		c.Dir, c.Env = proj, env
		out, _ := c.CombinedOutput()
		return string(out)
	}
	sh("git", "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(proj, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out string
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(time.Second) {
		t.Logf("se next: %s", sh(se, "next"))
		out = sh(se, "status", "C")
		if strings.Contains(out, "C01") {
			t.Logf("se status C:\n%s", out)
			return
		}
	}
	t.Fatalf("se status C counts no critical finding:\n%s", out)
}
