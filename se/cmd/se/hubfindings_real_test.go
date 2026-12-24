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
	"se/internal/io/localdoor/terms"
	"se/internal/io/programs"
	"se/internal/testkit/real"
)

// daemonWorld is a project with se built, and folders of its own for the hub, the configuration and the home, so that
// its daemon is apart from the person's.
type daemonWorld struct {
	se, bin, proj, cfg, home string
	env                      []string
}

// startWorld builds se and makes the folders; it skips the test without SE_REAL=1. The first se call starts the
// daemon, and the end of the test stops it.
func startWorld(t *testing.T) daemonWorld {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real daemon: SE_REAL=1")
	}
	if os.Getenv("SE_HUB_OFF") == "1" {
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
	tmp := t.TempDir()
	xdg := filepath.Join(tmp, "xdg")
	d := daemonWorld{bin: filepath.Join(tmp, "home", ".se", "bin"), cfg: filepath.Join(tmp, "cfg"), home: filepath.Join(tmp, "home"),
		proj: filepath.Join(tmp, "proj")}
	for _, p := range []string{d.bin, xdg, filepath.Join(d.cfg, "se"), d.home, d.proj} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	d.se = real.BuildSE(t, d.bin)
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); k != hub.DirEnv && !strings.HasPrefix(k, "XDG_") && k != "HOME" && k != "APPDATA" && k != "USERPROFILE" && k != "LOCALAPPDATA" {
			d.env = append(d.env, kv)
		}
	}
	d.env = append(d.env, "XDG_RUNTIME_DIR="+xdg, "XDG_CONFIG_HOME="+d.cfg, "HOME="+d.home,
		"APPDATA="+d.cfg, "USERPROFILE="+d.home, "LOCALAPPDATA="+filepath.Join(d.home, ".local", "state")) // as on Linux
	t.Cleanup(func() { // the daemon of this test only
		r := hub.Real{Dir: filepath.Join(xdg, "se"), Doors: hub.Doors{Files: files.Private, Process: programs.Process{},
			Clock: clock.Real{}}}
		if st, err := r.Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	})
	d.run("", "git", "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(d.proj, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return d
}

// build builds the program of se/cmd/<name> and gives its path.
func (d daemonWorld) build(t *testing.T, name string) string {
	t.Helper()
	return real.Build(t, d.bin, name, "se/cmd/"+name)
}

// listen opens a free port of the machine.
func listen(t *testing.T) (net.Listener, int) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return l, l.Addr().(*net.TCPAddr).Port
}

// door writes the hook.json that an install writes: the daemon opens its door on the port.
func (d daemonWorld) door(t *testing.T, port int) {
	t.Helper()
	conf := terms.Config{Port: port, Token: strings.Repeat("ab", 32)}.Bytes()
	if err := os.WriteFile(filepath.Join(d.cfg, "se", "hook.json"), conf, 0o600); err != nil {
		t.Fatal(err)
	}
}

// commit commits the project as it is.
func (d daemonWorld) commit(t *testing.T) {
	t.Helper()
	for _, a := range [][]string{{"config", "core.autocrlf", "false"}, {"config", "user.name", "a"}, {"config", "user.email", "a@example.com"}, {"add", "-A"}, {"commit", "-q", "-m", "init"}} {
		if out := d.run("", "git", a...); out != "" {
			t.Fatalf("git %v: %s", a, out)
		}
	}
}

// run runs the program in the project and gives what it writes.
func (d daemonWorld) run(stdin, name string, args ...string) string {
	c := exec.Command(name, args...)
	c.Dir, c.Env, c.Stdin = d.proj, d.env, strings.NewReader(stdin)
	out, _ := c.CombinedOutput()
	return string(out)
}

// HUB1.9 R1 (card, SE_REAL=1): a program holds the port of the person's hook.json; the daemon opens its door on
// another one, which hook.json names then. se status C in the project counts the critical finding hub.port.taken,
// once se next has written work/state. se status lists no items yet, so the ID and the remedy show only in the
// count's value findings/hub (T1). The test's own runtime, config and home folders keep it apart from the
// person's daemon.
func TestRealPortTakenShows(t *testing.T) {
	d := startWorld(t)
	held, port := listen(t) // the other program on SE's port
	defer held.Close()
	d.door(t, port)
	var out string
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(time.Second) {
		t.Logf("se next: %s", d.run("", d.se, "next"))
		out = d.run("", d.se, "status", "C")
		if strings.Contains(out, "C01") {
			b, _ := os.ReadFile(filepath.Join(d.cfg, "se", "hook.json"))
			if c, err := terms.Decode(b); err != nil || c.Port == port || !localdoor.Answers(c.Port) {
				t.Errorf("hook.json names the port %d (%v); want another one than %d, where the door answers", c.Port, err, port)
			}
			return
		}
	}
	t.Fatalf("se status C counts no critical finding:\n%s", out)
}
