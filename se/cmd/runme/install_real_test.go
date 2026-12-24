package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/port"
	"se/internal/io/programs"
	"se/internal/testkit/real"
)

// The agent that SE starts gets SE's environment. What RUNME.cmd sets for the way from Git's bash to SE is not in it.
func TestTheAgentGetsNoSwitchOfRunme(t *testing.T) {
	own := []string{"MSYS_NO_PATHCONV", "MSYS2_ARG_CONV_EXCL"}
	for _, k := range own {
		t.Setenv(k, "*")
	}
	t.Setenv("SE_TEST_MINE", "x=y")
	env := environment()
	if env["SE_TEST_MINE"] != "x=y" {
		t.Errorf("a variable of the person: %q", env["SE_TEST_MINE"])
	}
	for _, k := range own {
		if _, there := os.LookupEnv(k); there || env[k] != "" {
			t.Errorf("%s is still there", k)
		}
	}
}

// CI1.1 (SE_REAL=1), the install on the live path, as the Windows runner runs it for HUB1.10 and HUB1.12: install a
// build, start the hub from it, install another build of the same release while the hub runs. The install
// succeeds; on Windows the running se.exe moved aside to se.exe.old; the daemon hands over to the new build, and
// the next hook reaches it.
func TestRealInstallOverRunningHub(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real install and daemon: SE_REAL=1")
	}
	tmp := t.TempDir()
	exe := "" // .exe on Windows, as the test binary's own name ends (only the OS door asks the OS)
	if strings.HasSuffix(os.Args[0], ".exe") {
		exe = ".exe"
	}
	a, b, home, run, proj := filepath.Join(tmp, "a"), filepath.Join(tmp, "b"), filepath.Join(tmp, "home"),
		filepath.Join(tmp, "run"), filepath.Join(tmp, "proj")
	for _, d := range []string{a, b, home, run, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for dir, flags := range map[string]string{a: "", b: "-X=main.ciBuild=b"} { // two builds of one release
		for _, p := range []string{"runme", "se", "se-hub", "se-hook"} {
			args := []string{"build", "-o", filepath.Join(dir, p+exe)}
			if flags != "" {
				args = append(args, "-ldflags="+flags)
			}
			if out, err := exec.Command("go", append(args, "se/cmd/"+p)...).CombinedOutput(); err != nil {
				t.Fatalf("go build %s: %v\n%s", p, err, out)
			}
		}
	}
	var env []string
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !strings.EqualFold(k, "HOME") && !strings.EqualFold(k, "USERPROFILE") &&
			k != hub.DirEnv {
			env = append(env, kv)
		}
	}
	env = append(append(env, real.NoNetwork()...), "HOME="+home, "USERPROFILE="+home, hub.DirEnv+"="+run)
	r := hub.Real{Dir: run, Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
	t.Cleanup(func() {
		if st, err := r.Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	})
	sh := func(stdin, name string, args ...string) (string, error) {
		c := exec.Command(name, args...)
		c.Dir, c.Env, c.Stdin = proj, env, strings.NewReader(stdin)
		out, err := c.CombinedOutput()
		return string(out), err
	}
	if out, err := sh("", "git", "init", "-q", "-b", "main"); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(proj, "se.yaml"), []byte("project:\n  name: ci\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := sh("", filepath.Join(a, "runme"+exe), "setup", "install"); err != nil {
		t.Fatalf("the first install: %v\n%s", err, out)
	}
	bin := filepath.Join(home, ".se", "bin")
	se := filepath.Join(bin, "se"+exe)
	standing := func() int {
		for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
			if st, err := r.Standing(); err == nil {
				return st.Pid
			}
		}
		return 0
	}
	_, _ = sh("", se, "status") // starts the hub from the installed program
	first := standing()
	if first == 0 {
		t.Fatal("no hub after se status")
	}
	out, err := sh("", filepath.Join(b, "runme"+exe), "setup", "install")
	if err != nil || !strings.Contains(out, "another build") {
		t.Fatalf("the install over the running hub: %v\n%s", err, out)
	}
	if exe == ".exe" { // HUB1.12 on Windows: the running se.exe cannot be replaced; it moves aside
		if _, err := os.Stat(se + ".old"); err != nil {
			t.Errorf("no %s.old after the install over the running hub: %v", se, err)
		}
	}
	var next int
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(time.Second) {
		_, _ = sh("", se, "status")
		if next = standing(); next != 0 && next != first {
			break
		}
	}
	if next == 0 || next == first {
		t.Fatalf("the hub is still the daemon %d of the old build (now %d): it did not hand over", first, next)
	}
	hook := filepath.Join(bin, "se-hook"+exe)
	ev := `{"session_id":"ci-1","cwd":"` + filepath.ToSlash(proj) + `","hook_event_name":"SessionStart","source":"startup"}`
	if out, err := sh(ev, hook, "--harness", "claude"); err != nil {
		t.Errorf("the next hook: %v\n%s", err, out)
	}
	if st, err := r.Standing(); err != nil || st.Pid != next {
		t.Errorf("after the hook the hub is %+v (%v); want the new daemon %d", st, err, next)
	}
}

// R-3 (SE_REAL=1, DEC-U92): the real setup brings obs into the folder of SE at its versions, both programs start and the style is
// there; the next setup brings nothing, and a removal leaves nothing. It needs the network.
func TestRealSetupBringsObs(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	if err := exec.Command("git", "ls-remote", "-q", "https://github.com/mb-89/obs-html", "HEAD").Run(); err != nil {
		t.Skip("no network: this machine does not reach the repository of obs-html")
	}
	home := t.TempDir()
	runme := filepath.Join(t.TempDir(), programs.Real{}.File("runme"))
	if out, err := exec.Command("go", "build", "-o", runme, "se/cmd/runme").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	setup := func(words ...string) string {
		t.Helper()
		c := exec.Command(runme, append([]string{"setup"}, words...)...)
		c.Dir, c.Env = t.TempDir(), append(os.Environ(), "HOME="+home, "USERPROFILE="+home, hub.DirEnv+"=", port.ObsStyleEnv+"=")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("RUNME setup %v: %v\n%s", words, err, out)
		}
		var said []string
		for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if !strings.HasPrefix(l, "se: progress: ") { // one for each minute: how many there are is a matter of the network
				said = append(said, l)
			}
		}
		return strings.Join(said, "\n")
	}
	if got := setup("install", "obs"); !strings.HasSuffix(got, "260 MB, once\ninstalled obs, which draws SE's pages") {
		t.Errorf("%q", got)
	}
	env := map[string]string{"HOME": home, "USERPROFILE": home}
	for _, p := range []string{"obs-document", "obs-html"} {
		if out, err := exec.Command(filepath.Join(port.ObsBin(env), p), "--help").CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", p, err, out)
		}
	}
	if _, err := os.Stat(filepath.Join(sio.ObsStyle(env), "style.css")); err != nil {
		t.Error(err)
	}
	left := []string{}
	names, err := os.ReadDir(home)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		left = append(left, n.Name())
	}
	if strings.Join(left, " ") != ".se" {
		t.Errorf("the setup of obs writes into %q of the home folder; want .se alone", left)
	}
	if got := setup("install", "obs"); got != "" {
		t.Errorf("the second setup: %q", got)
	}
	setup("remove", "obs")
	if _, err := os.Stat(port.ObsIn(home + "/.se")); !os.IsNotExist(err) {
		t.Errorf("a removal leaves the folder of obs: %v", err)
	}
}
