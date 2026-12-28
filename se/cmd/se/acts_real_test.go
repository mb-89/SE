package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/testkit/real"
)

// SE_REAL=1: the daemon, the hooks of Git and a session together. The first call of a session brings the hooks into the project. An
// agent's push of the release branch is then stopped where Git does it, from a script that no line shows; so is one of main; the rule at warn lets a
// commit on main through and tells why; the project's setting makes that rule stop and switches it off; the rule of the release branch,
// weaker by hand with no yes of the person, still stops; the person's own terminal is not asked; and without the daemon the hook finds
// one again.
func TestRealAnActOfGitIsJudgedWhereItHappens(t *testing.T) {
	r := newFaultRig(t)
	home := filepath.Join(filepath.Dir(r.se), "home")
	bin := filepath.Join(home, ".se", "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(r.se)
	fi, no := os.Stat(r.se)
	if err = errors.Join(err, no); err != nil {
		t.Fatal(err)
	}
	installed := filepath.Join(bin, filepath.Base(r.se)) // the same build to SE: its size and its time say so
	if err := errors.Join(os.WriteFile(installed, b, 0o700), os.Chtimes(installed, fi.ModTime(), fi.ModTime())); err != nil {
		t.Fatal(err)
	}
	far := filepath.Join(filepath.Dir(r.se), "far.git")
	sh := func(agent, line string) (string, bool) {
		c := exec.Command("sh", "-c", line)
		c.Dir = r.proj
		c.Env = append(slices.Clone(r.env), "CLAUDE_CODE_CHILD_SESSION="+agent, "CLAUDE_CODE_SESSION_ID=", "CLAUDECODE=", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := c.CombinedOutput()
		return string(out), err == nil
	}
	must := func(line string) {
		t.Helper()
		if out, ok := sh("", line); !ok {
			t.Fatalf("%s: %s", line, out)
		}
	}
	must("git checkout -q -B main && git add se.yaml && git commit -q -m first && git init -q --bare -b main '" + filepath.ToSlash(far) + "' && git remote add origin '" + filepath.ToSlash(far) + "' && git push -q origin main && git checkout -q -b work && git commit -q --allow-empty -m work")
	for _, n := range []string{"commit-msg", "post-merge", "pre-push"} {
		if _, err := os.Stat(filepath.Join(r.proj, ".git", "hooks", n)); err != nil {
			t.Errorf("no hook after the first call: %v", err)
		}
	}
	must("echo 'git push -q origin HEAD:refs/heads/release' > .git/x.sh")
	if out, ok := sh("1", "sh .git/x.sh"); ok || !strings.Contains(out, "se: git.push-release: ") || !strings.Contains(out, "remedy: se release") {
		t.Errorf("the push of the release branch: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("1", "git push -q origin HEAD:main"); ok || !strings.Contains(out, "se: git.push-dev: ") || !strings.Contains(out, "remedy: se push") {
		t.Errorf("the push of main: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("1", "git checkout -q main && git commit -q --allow-empty -m x && git checkout -q work"); !ok || !strings.Contains(out, "sentinel rule git.dev-branch warns") {
		t.Errorf("a commit on main: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("1", "git commit -q --allow-empty -m x -m 'SE-Fits: R1'"); ok || !strings.Contains(out, "git.record") {
		t.Errorf("a record by hand: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("", "sh .git/x.sh && git push -q origin :refs/heads/release"); !ok || strings.Contains(out, "se: ") {
		t.Errorf("the person's push: it worked: %v: %s", ok, out)
	}
	kill(t, r.pid())
	if out, ok := sh("1", "sh .git/x.sh"); ok {
		t.Errorf("after the daemon ended: the push worked: %s", out)
	}
	set := func(rules string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(r.proj, "se.yaml"), []byte("project:\n  name: proj\ncomponents:\n  se:\n    config:\n      process:\n"+rules), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const onMain = "git checkout -q main && git commit -q --allow-empty -m y"
	set("        guard.git.dev-branch: {value: block, why: a test}\n")
	if out, ok := sh("1", onMain); ok || !strings.Contains(out, "git.dev-branch") {
		t.Errorf("a commit on main, and the rule stops it: it worked: %v: %s", ok, out)
	}
	set("        guard.git.dev-branch: {value: \"off\", why: a test}\n        guard.git.push-release: {value: \"off\", why: a test}\n")
	if out, ok := sh("1", onMain+" && git checkout -q work"); !ok || strings.Contains(out, "git.dev-branch") {
		t.Errorf("a commit on main, and the rule is off: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("1", "sh .git/x.sh"); ok || !strings.Contains(out, "se: git.push-release: ") {
		t.Errorf("the rule of the release branch is weaker by hand, and nobody said yes: the push worked: %v: %s", ok, out)
	}
}

// SE_REAL=1: a program that no reader of a line knows changes the settings, and the hook after the call tells it, and leaves the change; after a
// call that failed too.
func TestRealTheLookAfterACall(t *testing.T) {
	r := newFaultRig(t)
	r.commit()
	p := filepath.Join(r.proj, "se.yaml")
	was, _ := os.ReadFile(p)
	for _, event := range []string{"PostToolUse", "PostToolUseFailure"} {
		in := map[string]any{"command": "python3 set.py se.yaml"}
		if got := r.post(r.proj, "PreToolUse", "Bash", in); strings.Contains(got, "deny") {
			t.Fatalf("before the call: %s", got)
		}
		if err := os.WriteFile(p, []byte("project:\n  name: other\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		got := r.post(r.proj, event, "Bash", in)
		if b, _ := os.ReadFile(p); string(b) == string(was) || !strings.Contains(got, "settings.files") || !strings.Contains(got, event) || !strings.Contains(got, "tell the person") {
			t.Errorf("%s: %s; se.yaml: %s", event, got, b)
		}
		if got := r.run("status", "W"); !strings.Contains(got, "se.yaml changed while a command of the agent ran") {
			t.Errorf("%s: the status does not say it: %s", event, got)
		}
		if err := os.WriteFile(p, was, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	o := real.NewOpens(t, r.proj) // a call that names the file and changes nothing opens it no more: its size and time are enough
	in := map[string]any{"command": "python3 read.py se.yaml"}
	old := time.Now().Add(-time.Hour) // a file that is written just now is read once more (files.Memory)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	r.post(r.proj, "PreToolUse", "Bash", in)
	o.Take()
	r.post(r.proj, "PreToolUse", "Bash", in)
	r.post(r.proj, "PostToolUse", "Bash", in)
	if n := o.Take()["se.yaml"]; n > 0 {
		t.Errorf("%d opens of se.yaml for a call that changed nothing", n)
	}
}
