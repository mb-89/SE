package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/testkit/real"
)

// faultRig is a built se with a machine and a project of its own, whose daemon a SessionStart-like call has started.
type faultRig struct {
	t             *testing.T
	se, proj, url string
	token         string
	env           []string
	hub           hub.Real
}

func newFaultRig(t *testing.T) *faultRig {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real daemon: SE_REAL=1")
	}
	if os.Getenv("SE_HUB_OFF") == "1" {
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
	tmp := t.TempDir()
	exe := "" // .exe on Windows, as the test binary's own name ends (only the OS door asks the OS)
	if strings.HasSuffix(os.Args[0], ".exe") {
		exe = ".exe"
	}
	r := &faultRig{t: t, se: filepath.Join(tmp, "home", ".se", "bin", "se"+exe), proj: filepath.Join(tmp, "proj"), token: strings.Repeat("ab", 32)}
	for _, d := range []string{"xdg", "cfg/se", "home/.se/bin", "proj"} {
		if err := os.MkdirAll(filepath.Join(tmp, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	real.BuildSE(t, filepath.Dir(r.se)) // the installed one: another has a hub of its own
	if err := os.WriteFile(filepath.Join(r.proj, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", r.proj).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	r.proj = vcs.Top(r.proj) // the workspace is of the path that Git gives: Windows has a short form (RUNNER~1) too
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	r.url = "http://" + l.Addr().String() + "/hook/claude"
	if err := os.WriteFile(filepath.Join(tmp, "cfg/se/hook.json"), localdoor.Config{Port: port, Token: r.token}.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, kv := range os.Environ() {
		switch k, _, _ := strings.Cut(strings.ToUpper(kv), "="); {
		case strings.HasPrefix(k, "XDG_"): // each folder that SE keeps something in is below tmp
		case slices.Contains([]string{hub.DirEnv, "HOME", "LOCALAPPDATA", "APPDATA", "USERPROFILE", "CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_CHILD_SESSION"}, k): // the last: its Git is the hand of a person
		default:
			r.env = append(r.env, kv)
		}
	}
	run, cfg, home := filepath.Join(tmp, "xdg"), filepath.Join(tmp, "cfg"), filepath.Join(tmp, "home")
	r.env = append(r.env, "XDG_RUNTIME_DIR="+run, "XDG_CONFIG_HOME="+cfg, "HOME="+home,
		"LOCALAPPDATA="+run, "APPDATA="+cfg, "USERPROFILE="+home) // the last three on Windows
	r.hub = hub.Real{Dir: filepath.Join(tmp, "xdg", "se"), Doors: hub.Doors{Files: files.Private, Clock: clock.Real{}}}
	t.Cleanup(func() { real.StopHub(r.pid()) })
	r.run("next")
	r.until("the first hook is checked", 10*time.Second, func() bool { return r.hook() == "deny" })
	return r
}

// run gives the output of se with args in the project.
func (r *faultRig) run(args ...string) string {
	c := exec.Command(r.se, args...)
	c.Dir, c.Env = r.proj, r.env
	out, _ := c.CombinedOutput()
	return string(out)
}

// commit commits the project, so that its tree is quiet.
func (r *faultRig) commit() {
	r.t.Helper()
	for _, a := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "a"}} {
		c := exec.Command("git", a...)
		c.Dir, c.Env = r.proj, r.env // of the rig: the hook of Git would start a hub of another home for an agent that runs the test
		if out, err := c.CombinedOutput(); err != nil {
			r.t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
}

// pid gives the process of the daemon that runs now.
func (r *faultRig) pid() int {
	st, _ := r.hub.Standing()
	return st.Pid
}

// hook posts a force push, as the harness does: "deny" is the sentinel's answer, "" no answer.
func (r *faultRig) hook() string {
	return r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": "git push --force origin main"})
}

// post posts an event of a session in the folder cwd, as the harness does. A start is one after a compaction.
func (r *faultRig) post(cwd, event, tool string, input map[string]any) string {
	ev, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": cwd, "hook_event_name": event, "source": "compact", "tool_name": tool, "tool_input": input})
	q, _ := http.NewRequest(http.MethodPost, r.url, bytes.NewReader(ev))
	q.Header.Set("Authorization", "Bearer "+r.token)
	q.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}).Do(q)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if bytes.Contains(b, []byte(`"deny"`)) {
		return "deny"
	}
	return string(b)
}

func (r *faultRig) until(what string, limit time.Duration, ok func() bool) {
	r.t.Helper()
	for end := time.Now().Add(limit); !ok(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			r.t.Fatalf("%s: not within %s", what, limit)
		}
	}
}

// put writes b in the place of the program p as the setup does: on Windows the program that runs moves aside (HUB1.12), and a virus
// scanner that reads the file has a moment to end.
func (r *faultRig) put(p string, b []byte) {
	r.t.Helper()
	if err := files.Replace(p, b, 0o700); err != nil {
		r.t.Fatal(err)
	}
}

// install puts a new build in the place of the programs of SE.
func (r *faultRig) install() {
	r.t.Helper()
	for _, p := range []string{programs.HubBeside(r.se), r.se} {
		b, err := os.ReadFile(p)
		if err != nil {
			r.t.Fatal(err)
		}
		r.put(p, b)
	}
}

// A command that works while a new build takes over ends as it does on any other day.
func TestRealACommandOutlastsTheHandover(t *testing.T) {
	r := newFaultRig(t)
	for i := range 250 { // enough for the check to be at work when the hub leaves
		text := "# Doc\n\nText with a [link](doc" + strconv.Itoa(i+1) + ".md).\n"
		if err := os.WriteFile(filepath.Join(r.proj, "doc"+strconv.Itoa(i)+".md"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for range 3 {
		old := r.pid()
		r.install()
		// The hub looks at its file once a second, so a time bounds the wait: a fast machine does many checks before that.
		r.until("a new daemon stands", 10*time.Second, func() bool {
			out := r.run("check", "--all")
			if !strings.Contains(out, "checked ") || strings.Contains(out, "the hub") || strings.Contains(out, "connection") {
				t.Fatalf("a check in the handover: %s", out[:min(len(out), 400)])
			}
			p := r.pid()
			return p != old && p != 0
		})
	}
}

// kill ends the process pid as a crash does.
func kill(t *testing.T, pid int) {
	t.Helper()
	p, err := os.FindProcess(pid)
	if err == nil {
		err = p.Kill()
	}
	if err != nil {
		t.Fatal(err)
	}
}

// A hub that crashes starts again by itself, with only hooks to reach it: the next tool calls are checked again.
func TestRealACrashedHubComesBack(t *testing.T) {
	r := newFaultRig(t)
	old := r.pid()
	kill(t, old)
	r.until("a hook after the crash is checked", 5*time.Second, func() bool { return r.hook() == "deny" })
	if r.pid() == old {
		t.Error("the same daemon still stands")
	}
}

// The hub and its module host end at once, as when the system ends all of them: no hook starts a hub, and neither can start
// the other. The MCP server of an open session does, on each system.
func TestRealASessionBringsItsHubBack(t *testing.T) {
	r := newFaultRig(t)
	c := exec.Command(r.se, "mcp")
	c.Dir, c.Env = r.proj, r.env
	in, err := c.StdinPipe()
	if err == nil {
		err = c.Start()
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = in.Close(); _ = c.Wait() }) // before the hub of the test ends, for it would come back
	time.Sleep(3 * time.Second)                        // the server knows the hub
	old := r.pid()
	kill(t, real.ChildWith(old, "se", "sentinel"))
	kill(t, old)
	r.until("a hook is checked again", 30*time.Second, func() bool { return r.hook() == "deny" })
	if r.pid() == old {
		t.Error("the same daemon still stands")
	}
}

// A new build takes over while sessions work: each hook gets the sentinel's answer, also in the gap, and the values stay,
// also over a second handover with nobody at work.
func TestRealANewBuildLosesNothing(t *testing.T) {
	r := newFaultRig(t)
	r.commit()
	r.run("check", "--all") // a hub that starts anew has no findings for a minute
	want := ""
	r.until("the findings are there", 10*time.Second, func() bool {
		want, _, _ = strings.Cut(r.run("status"), "\n")
		return strings.Contains(want, "proj, step") && strings.Contains(want, " E 0")
	})
	old, n := r.pid(), 0
	stands := func() bool { p := r.pid(); return p != old && p != 0 }
	checked := func() {
		t.Helper()
		if got := r.hook(); got != "deny" {
			t.Fatalf("hook %d in the handover: %q; want the sentinel's answer", n, got)
		}
		n++
	}
	r.install()
	r.until("a new daemon stands", 10*time.Second, func() bool { checked(); return stands() })
	// With no limit in time: a hook of a push asks git nine times, which takes 0.1 s on Windows and more on a busy machine.
	for range 50 {
		checked()
	}
	old = r.pid()
	r.install()
	r.until("the second new daemon stands", 10*time.Second, stands)
	if s, _, _ := strings.Cut(r.run("status"), "\n"); s != want {
		t.Errorf("se status after two handovers: %s; want the values of before: %s", s, want)
	}
}

// part puts the first n bytes of se-hub in its place, as a copy that pauses does, and waits until the hub has left for it
// and failed to start it. It gives the way back to the whole file.
func (r *faultRig) part(n int) (whole func()) {
	r.t.Helper()
	core := programs.HubBeside(r.se)
	b, err := os.ReadFile(core)
	if err != nil {
		r.t.Fatal(err)
	}
	r.put(core, b[:min(n, len(b)/2)])
	r.until("the hub leaves for the file", 10*time.Second, func() bool { return r.pid() == 0 })
	time.Sleep(time.Second) // the first start of the file has failed
	if r.pid() != 0 {
		r.t.Error("a hub runs, and the file does not: it is not the file that an install wrote")
	}
	return func() { r.put(core, b) }
}

// A program file that is not whole yet ends no hub for good: the hub starts the file once it is whole, and with only
// hooks open nothing else would. The system refuses a small part; it starts a big one, which ends at once.
func TestRealAFileThatIsNotWholeEndsNoHub(t *testing.T) {
	r := newFaultRig(t)
	for _, n := range []int{20, 1 << 30} {
		r.part(n)()
		r.until("a hook is checked again", 10*time.Second, func() bool { return r.hook() == "deny" })
	}
}

// An install can take much longer than a few seconds, as a virus scanner holds each new file. However long the program
// file is not whole, the hub comes back with it, and with only hooks open nothing else would start it.
func TestRealASlowInstallEndsNoHub(t *testing.T) {
	r := newFaultRig(t)
	whole := r.part(20)
	time.Sleep(8 * time.Second) // past the starts in which the hub holds others off
	whole()
	r.until("a hook is checked again", 10*time.Second, func() bool { return r.hook() == "deny" })
}

// While an install puts the program file there, Windows has none at its path for as long as a scanner holds the new one:
// that is no removal of SE, so the hub stays until the file is there. With no file on its way, SE was removed.
func TestRealAProgramThatIsAwayForItsInstallIsNotRemoved(t *testing.T) {
	r := newFaultRig(t)
	old := r.pid()
	next, away := filepath.Join(filepath.Dir(r.se), "."+filepath.Base(r.se)+".tmp-1"), r.se+".old"
	b, err := os.ReadFile(r.se)
	if err == nil {
		err = os.WriteFile(next, b, 0o700)
	}
	if err == nil {
		err = os.Rename(r.se, away)
	}
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(4 * time.Second) // past the two looks after which a removed program ends its hub
	if r.hook() != "deny" || r.pid() != old {
		t.Error("the hub took the install for a removal")
	}
	if err := os.Rename(next, r.se); err != nil {
		t.Fatal(err)
	}
	r.until("the new build stands", 10*time.Second, func() bool { p := r.pid(); return p != old && p != 0 && r.hook() == "deny" })
	if err := os.Rename(r.se, away+"2"); err != nil {
		t.Fatal(err)
	}
	r.until("the hub of a removed SE ends", 10*time.Second, func() bool { return r.pid() == 0 })
}

// A person who ends a hub that waits for its program file to be whole gets no hub back.
func TestRealAHubThatWaitsForItsFileCanBeStopped(t *testing.T) {
	r := newFaultRig(t)
	if strings.HasSuffix(r.se, ".exe") {
		t.Skip("Windows ends a program with no signal")
	}
	old := r.pid()
	whole := r.part(20)
	p, err := os.FindProcess(old)
	if err == nil {
		err = p.Signal(syscall.SIGTERM)
	}
	if err != nil {
		t.Fatal(err)
	}
	whole()
	time.Sleep(3 * time.Second) // past every try
	if p := r.pid(); p != 0 {
		t.Errorf("the hub %d runs after a person ended the last one", p)
	}
}

// The critical finding of a module host that stays down counts in se status: the writer of the counts is down with it.
func TestRealTheStatusCountsThatTheModuleHostIsDown(t *testing.T) {
	r := newFaultRig(t)
	r.until("the counts are there", 20*time.Second, func() bool { return strings.Contains(r.run("status"), " C 0") })
	for last, n := 0, 0; n < 3; n++ {
		r.until("a module host runs", 5*time.Second, func() bool {
			p := real.ChildWith(r.pid(), "se", "sentinel")
			if p == 0 || p == last {
				return false
			}
			last = p
			return true
		})
		kill(t, last)
	}
	r.until("se status counts it", 5*time.Second, func() bool { return strings.Contains(r.run("status"), " C 1") })
	// The door is down with it (MOD1.12). The hub holds its port, and a call hears that nobody checked it.
	if got := r.forced(r.proj); !strings.Contains(got, "not checked") {
		t.Errorf("a call with no module host: %q; want a word that nobody checked it", got)
	}
}

// The parts of the module host answer again after its process ended.
func TestRealTheModuleHostComesBack(t *testing.T) {
	r := newFaultRig(t)
	answered := func() bool { return strings.Contains(r.run("doc", "get", "nope.md"), "nope.md") }
	r.until("the documents part answers", 10*time.Second, answered)
	host := real.ChildWith(r.pid(), "se", "sentinel")
	if host == 0 {
		t.Fatal("no module host under the daemon")
	}
	kill(t, host)
	r.until("another module host runs", 5*time.Second, func() bool { p := real.ChildWith(r.pid(), "se", "sentinel"); return p != 0 && p != host })
	r.until("the documents part answers after the crash", 5*time.Second, answered)
}

// The call that starts the hub may come from an agent that joined another workspace. The hub serves every workspace, so
// its programs get no token of that one: a background se test would write into it.
func TestRealTheHubDropsTheTokenOfItsClient(t *testing.T) {
	r := newFaultRig(t)
	real.StopHub(r.pid())
	r.env = append(r.env, hub.TokenEnv+"="+r.token, hub.WorkspaceEnv+"=another-1a2b3c4d")
	r.run("status")
	host := 0
	r.until("a module host runs", 10*time.Second, func() bool { host = real.ChildWith(r.pid(), "se", "sentinel"); return host != 0 })
	b, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(host), "environ"))
	if err != nil {
		t.Skip("the system does not show the environment of a process")
	}
	for _, k := range hub.ClientEnv() {
		if bytes.Contains(b, []byte("\x00"+k+"=")) {
			t.Errorf("the module host has %s of the client that started the hub", k)
		}
	}
}

// SE_REAL=1: the hub ended, as it does overnight, and the first se status starts it again. Its answer has each count that SE
// can know, and so has the first se findings. Q is none of them: this project has no queue.
func TestRealTheFirstAnswerAfterTheHubEndedIsWhole(t *testing.T) {
	r := newFaultRig(t)
	for _, c := range []struct{ first, want string }{{"status", " S 0 I 0 W 0 E 0 C 0"}, {"findings", "0 open"}, {"status", " S 0 I 0 W 0 E 0 C 0"}} {
		real.StopHub(r.pid())
		if out := r.run(c.first); !strings.Contains(out, c.want) || strings.Contains(out, "? open") {
			t.Errorf("the first se %s: %q; want %q", c.first, out, c.want)
		}
	}
}

// crashed kills the hub four times, as soon as it stands again: then the starts of this minute are used up.
func (r *faultRig) crashed() {
	r.t.Helper()
	for last, n := 0, 0; n < 4; n++ {
		r.until("a hub stands", 20*time.Second, func() bool { p := r.pid(); return p != 0 && p != last && r.hook() == "deny" })
		last = r.pid()
		kill(r.t, last)
	}
	time.Sleep(2 * time.Second)
}

// A hub that crashes again and again comes back all the same, a minute later at most, with only hooks open. While it is away, each
// call hears that nobody checked it, and none waits long for that.
func TestRealAHubThatCrashesAgainAndAgainComesBack(t *testing.T) {
	r := newFaultRig(t)
	r.crashed()
	for range 3 {
		if got := r.forced(r.proj); !strings.Contains(got, "not checked") {
			t.Errorf("a call with no hub: %q; want a word in time that nobody checked it", got)
		}
	}
	r.until("the hub is back", 75*time.Second, func() bool { return r.hook() == "deny" })
}

// The hub that comes after a crash says how the last one ended, in se status and in a list that stays.
func TestRealACrashOfTheHubLeavesItsReason(t *testing.T) {
	r := newFaultRig(t)
	if strings.HasSuffix(r.se, ".exe") {
		t.Skip("Windows has no signal that makes a program tell where it is")
	}
	for _, x := range []struct {
		by   syscall.Signal
		says string
	}{{syscall.SIGABRT, "SIGABRT: abort"}, {syscall.SIGKILL, "left no word"}} {
		old := r.pid()
		p, err := os.FindProcess(old)
		if err == nil {
			err = p.Signal(x.by)
		}
		if err != nil {
			t.Fatal(err)
		}
		r.until("the next hub says "+x.says, 15*time.Second, func() bool { return r.pid() != old && strings.Contains(r.run("status", "W"), x.says) })
	}
	var list []byte
	_ = filepath.WalkDir(filepath.Dir(r.proj), func(p string, _ os.DirEntry, _ error) error {
		if filepath.Base(p) == "ends.txt" {
			list, _ = os.ReadFile(p)
		}
		return nil
	})
	if ls := strings.Split(strings.TrimSpace(string(list)), "\n"); len(ls) != 2 || !strings.Contains(ls[0], " hub: it crashed (SIGABRT: abort") {
		t.Errorf("the list of the ends:\n%s", list)
	}
}

// A hub that is killed as soon as it stands leaves its reason too: its module host does not know yet what is open, so a command starts the next one.
func TestRealAHubThatIsKilledAtItsStartLeavesItsReason(t *testing.T) {
	r := newFaultRig(t)
	first := r.pid()
	kill(t, first)
	r.until("the next hub stands", 15*time.Second, func() bool { p := r.pid(); return p != first && p != 0 })
	second := r.pid()
	kill(t, second)
	r.until("the third hub says that the second left no word", 15*time.Second, func() bool {
		return strings.Contains(r.run("status", "W"), "left no word") && r.pid() != second
	})
}

// A command that starts a hub in the wait, as the MCP server of a session does, gets the port of the hooks for it: the open session is checked again.
func TestRealAHubThatIsStartedInTheWaitGetsThePort(t *testing.T) {
	r := newFaultRig(t)
	r.crashed()
	r.run("status")
	r.until("the calls at the old port are checked", 5*time.Second, func() bool { return r.hook() == "deny" })
}
