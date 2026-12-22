package runme

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/programs"
)

// The RUNME script on a bare host (F1, IF2, C21 use 1; CR-13 #841): the host has only apt. RUNME installs Git when
// it is missing, and Go when the copy has no build and no Go, then runs runme. The test runs the script with a PATH
// of stand-ins only: a fake apt-get records its calls and "installs" by putting a stand-in git or go on that PATH.
// No real apt runs.

// standIns are the stand-in programs, by name. They read LOG (the call log), BIN (the PATH folder) and STANDINS.
var standIns = map[string]string{
	"apt-get": `echo "apt-get $*" >> "$LOG"
if [ -n "${BROKEN:-}" ]; then echo "Reading package lists..."; echo "E: Unable to locate package $4"; exit 100; fi
if [ -n "${FRESH:-}" ] && [ "$1" = install ] && ! grep -q "apt-get update" "$LOG"; then exit 100; fi
for a in "$@"; do
  case $a in
    git) cp "$STANDINS/git" "$BIN/git" ;;
    golang-go) cp "$STANDINS/go" "$BIN/go" ;;
  esac
done`,
	"sudo": `echo "sudo $1" >> "$LOG"
exec "$@"`,
	"git": `echo "git $*"`,
	"go": `echo "go $* GOTOOLCHAIN=$GOTOOLCHAIN" >> "$LOG"
while [ $# -gt 0 ]; do
  if [ "$1" = -o ]; then out=$2; fi
  shift
done
mkdir -p "$out"
cp "$STANDINS/runme" "$out/runme"`,
	"runme": `echo "runme $*"`,
}

// host is one bare host: the copy of SE (with or without a build), the PATH folder and the call log.
type host struct {
	root, bin, standins, log string
}

// newHost makes a copy of SE with the RUNME script, and a PATH that holds the basic shell tools and the stand-ins
// named in have. build: the copy carries bin/runme. uid: what id -u answers.
func newHost(t *testing.T, build bool, uid string, have ...string) host {
	t.Helper()
	if (programs.Real{}).File("") != "" {
		t.Skip("the sh part of RUNME installs with apt, which Windows has not; its batch part uses winget")
	}
	d := t.TempDir()
	h := host{root: filepath.Join(d, "SE"), bin: filepath.Join(d, "path"), standins: filepath.Join(d, "standins"),
		log: filepath.Join(d, "calls.log")}
	for _, dir := range []string{filepath.Join(h.root, "se"), h.bin, h.standins} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script, err := os.ReadFile(filepath.Join(root, scriptName))
	if err != nil {
		t.Fatal(err)
	}
	write := func(p, body string) {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(h.root, scriptName), script, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range standIns {
		write(filepath.Join(h.standins, name), body)
	}
	if build {
		if err := os.MkdirAll(filepath.Join(h.root, "bin"), 0o755); err != nil {
			t.Fatal(err)
		}
		write(filepath.Join(h.root, "bin", "runme"), standIns["runme"])
	}
	write(filepath.Join(h.bin, "id"), "echo "+uid)
	for _, tool := range []string{"sh", "dirname", "cp", "mkdir", "env", "cat", "grep", "head"} {
		p, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("no %s on this machine", tool)
		}
		if err := os.Symlink(p, filepath.Join(h.bin, tool)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range have {
		write(filepath.Join(h.bin, name), standIns[name])
	}
	return h
}

// run runs RUNME with the arguments on the host; it answers the exit code, stdout, stderr and the call log.
func (h host) run(t *testing.T, args ...string) (exit int, stdout, stderr, calls string) {
	return h.runEnv(t, nil, args...)
}

// runEnv is run with more variables.
func (h host) runEnv(t *testing.T, env []string, args ...string) (exit int, stdout, stderr, calls string) {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh on this machine")
	}
	c := exec.Command(sh, append([]string{filepath.Join(h.root, scriptName)}, args...)...)
	c.Env = []string{"PATH=" + h.bin, "LOG=" + h.log, "BIN=" + h.bin, "STANDINS=" + h.standins, "HOME=" + h.root}
	c.Env = append(c.Env, env...)
	var o, e strings.Builder
	c.Stdout, c.Stderr = &o, &e
	err = c.Run()
	if x, ok := err.(*exec.ExitError); ok {
		exit = x.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(h.log)
	return exit, o.String(), e.String(), string(b)
}

func TestScriptNothingMissing(t *testing.T) {
	h := newHost(t, true, "0", "git", "apt-get")
	exit, out, errs, calls := h.run(t, "setup", "list")
	if exit != 0 || out != "runme setup list\n" || calls != "" || errs != "" {
		t.Errorf("exit %d, stdout %q, stderr %q, calls %q", exit, out, errs, calls)
	}
}

func TestScriptInstallsGit(t *testing.T) {
	h := newHost(t, true, "0", "apt-get")
	exit, out, errs, calls := h.run(t, "setup", "list")
	if exit != 0 || out != "runme setup list\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", exit, out, errs)
	}
	if !strings.Contains(calls, "apt-get install -y -qq git") || strings.Contains(calls, "sudo") ||
		strings.Contains(calls, "golang-go") {
		t.Errorf("calls %q", calls)
	}
	if !strings.Contains(errs, "RUNME: installing Git (apt)") {
		t.Errorf("no progress line: %q", errs)
	}
}

func TestScriptInstallsGo(t *testing.T) {
	h := newHost(t, false, "0", "git", "apt-get")
	exit, out, errs, calls := h.run(t, "setup", "list")
	if exit != 0 || out != "runme setup list\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", exit, out, errs)
	}
	if !strings.Contains(calls, "apt-get install -y -qq golang-go") || strings.Contains(calls, " git\n") {
		t.Errorf("calls %q", calls)
	}
	if !strings.Contains(calls, "go build -buildvcs=false -o ") || !strings.Contains(calls, "GOTOOLCHAIN=auto") {
		t.Errorf("the build: %q", calls)
	}
	if !strings.Contains(errs, "RUNME: installing Go (apt)") {
		t.Errorf("no progress line: %q", errs)
	}
}

func TestScriptBareHost(t *testing.T) { // no Git, no Go, no build: both installs, as a person who is not root
	h := newHost(t, false, "1000", "apt-get", "sudo")
	exit, out, errs, calls := h.run(t, "setup", "install")
	if exit != 0 || out != "runme setup install\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", exit, out, errs)
	}
	git, golang := strings.Index(calls, "-qq git"), strings.Index(calls, "-qq golang-go")
	if git < 0 || golang < git || strings.Count(calls, "sudo env") != 2 {
		t.Errorf("calls %q", calls)
	}
}

func TestScriptNoApt(t *testing.T) {
	for _, c := range []struct {
		name  string
		build bool
		have  []string
		what  string
	}{{"git", true, nil, "Git"}, {"go", false, []string{"git"}, "Go"}} {
		h := newHost(t, c.build, "0", c.have...)
		exit, out, errs, _ := h.run(t, "setup", "list")
		want := "RUNME: refused: " + c.what + " is missing and there is no apt to install it; remedy: install " + c.what +
			", then run RUNME again\n"
		if exit != 2 || out != "" || errs != want {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", c.name, exit, out, errs)
		}
	}
}

func TestScriptFreshPackageList(t *testing.T) { // apt finds no package until its list is updated
	h := newHost(t, true, "0", "apt-get")
	exit, out, errs, calls := h.runEnv(t, []string{"FRESH=1"}, "setup", "list")
	want := "apt-get install -y -qq git\napt-get update -qq\napt-get install -y -qq git\n"
	if exit != 0 || out != "runme setup list\n" || calls != want {
		t.Errorf("exit %d, stdout %q, stderr %q, calls %q", exit, out, errs, calls)
	}
}

func TestScriptAptFails(t *testing.T) { // C21 error 2: the package manager's first error line, and the remedy
	h := newHost(t, true, "0", "apt-get")
	exit, out, errs, _ := h.runEnv(t, []string{"BROKEN=1"}, "setup", "list")
	want := "RUNME: installing Git (apt)\nRUNME: could not install Git with apt (E: Unable to locate package git); " +
		"remedy: install Git, then run RUNME again\n"
	if exit != 1 || out != "" || errs != want {
		t.Errorf("exit %d, stdout %q, stderr %q", exit, out, errs)
	}
}
