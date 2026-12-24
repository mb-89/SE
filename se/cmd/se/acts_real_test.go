package main

import (
	"encoding/json"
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
// agent's push of the release branch is then stopped where Git does it, from a script that no line shows; a rule at warn lets a
// commit on main through and tells why; the project's setting switches the stop off; the sentinel judges nothing in the person's own terminal; and without the
// daemon the hook finds one again.
func TestRealAnActOfGitIsJudgedWhereItHappens(t *testing.T) {
	r := newFaultRig(t)
	far := filepath.Join(filepath.Dir(r.proj), "far.git")
	sh := func(agent, line string) (string, bool) {
		c := exec.Command("sh", "-c", line)
		c.Dir = r.proj
		c.Env = append(slices.Clone(r.env), "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID="+agent, "CLAUDE_CODE_CHILD_SESSION="+agent, "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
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
	must("git worktree add -q ../tree -b tree && git clone -q '" + filepath.ToSlash(far) + "' ../copy")
	beside := func(name string) string { return filepath.Join(filepath.Dir(r.proj), name) }
	r.post(beside("copy"), "PreToolUse", "Bash", map[string]any{"command": "ls"}) // a new working tree has the hooks at once, a clone at its first call
	for _, name := range []string{"tree", "copy"} {
		if out, ok := sh("1", "cd ../"+name+" && git push -q origin HEAD:refs/heads/release"); ok || !strings.Contains(out, "se: git.push-release: ") {
			t.Errorf("the push from %s: it worked: %v: %s", name, ok, out)
		}
	}
	must("echo 'git push -q origin HEAD:refs/heads/release' > .git/x.sh")
	if out, ok := sh("1", "sh .git/x.sh"); ok || !strings.Contains(out, "se: git.push-release: ") || !strings.Contains(out, "remedy: se release") {
		t.Errorf("the push of the release branch: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("1", "git push -q origin HEAD:main"); ok || !strings.Contains(out, "git.push-dev") {
		t.Errorf("the push of main: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("1", "git checkout -q main && git commit -q --allow-empty -m x && git checkout -q work"); !ok || !strings.Contains(out, "git.dev-branch warns") {
		t.Errorf("a commit on main: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("1", "git commit -q --allow-empty -m x -m 'SE-Fits: R1'"); ok || !strings.Contains(out, "git.record") {
		t.Errorf("a record by hand: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("1", "echo x > handover.md && git add handover.md && git commit -q -m x"); ok || !strings.Contains(out, "git.handover") {
		t.Errorf("a commit of a handover: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("1", "git rm -q --cached handover.md && rm handover.md && echo y > y.txt && git add y.txt && git commit -q -m x"); !ok || strings.Contains(out, "se: ") {
		t.Errorf("a commit of a text: it worked: %v: %s", ok, out)
	}
	if out, ok := sh("", "sh .git/x.sh && git push -q origin :refs/heads/release"); !ok || strings.Contains(out, "se: ") {
		t.Errorf("the person's push: it worked: %v: %s", ok, out)
	}
	kill(t, r.pid())
	if out, ok := sh("1", "sh .git/x.sh"); ok {
		t.Errorf("after the daemon ended: the push worked: %s", out)
	}
	if err := os.WriteFile(filepath.Join(r.proj, "se.yaml"), []byte("project:\n  name: proj\nrule.chk-118.level: {value: \"off\", why: a test}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	must("git commit -q -m 'the rule is off' se.yaml") // the check of a push reads the files of the commit
	if out, ok := sh("1", "sh .git/x.sh"); !ok {
		t.Errorf("the rule is off: %s", out)
	}
}

// SE_REAL=1: the few harsh rules do not depend on the sentinel. While it is dead, a call passes and says that nobody checked it, and the
// hook of Git judges the act by itself: the push to main, the forced one and the ones that delete a branch are stopped.
func TestRealGitStopsWhatADeadSentinelLetsPass(t *testing.T) {
	r := newFaultRig(t)
	far := filepath.Join(filepath.Dir(r.proj), "far.git")
	sh := func(agent, line string) (string, bool) {
		c := exec.Command("sh", "-c", line)
		c.Dir = r.proj
		c.Env = append(slices.Clone(r.env), "CLAUDECODE="+agent, "CLAUDE_CODE_SESSION_ID="+agent, "CLAUDE_CODE_CHILD_SESSION="+agent, "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := c.CombinedOutput()
		return string(out), err == nil
	}
	if out, ok := sh("", "git checkout -q -B main && git add se.yaml && git commit -q -m first && git init -q --bare -b main '"+filepath.ToSlash(far)+"' && git remote add origin '"+filepath.ToSlash(far)+
		"' && git push -q origin main main:refs/heads/release && git checkout -q -b work && git commit -q --allow-empty -m one && git push -q origin work && git commit -q --amend --allow-empty -m two"); !ok {
		t.Fatal(out)
	}
	if out, ok := sh("", "mkdir docs && echo a > docs/handover.md && git add docs"); !ok {
		t.Fatal(out)
	}
	refs := func() string { out, _ := sh("", "git ls-remote '"+filepath.ToSlash(far)+"'"); return out }
	was, end, ended := refs(), make(chan struct{}), make(chan struct{})
	hub := r.pid()
	go func() { // it ends each time that the hub starts it again
		defer close(ended)
		for {
			select {
			case <-end:
				return
			default:
				crash(real.ChildWith(hub, "se", "judge"))
				time.Sleep(time.Millisecond)
			}
		}
	}()
	defer func() { close(end); <-ended }()
	time.Sleep(100 * time.Millisecond)
	for line, rule := range map[string]string{"git push -q origin HEAD:main": "git.push-dev", "git push -q -f origin work": "git.force-push", "git push -q origin :release": "git.push-release",
		"git push -q origin --delete work": "git.delete-branch", "git -c se.why=x push -q origin :work": "git.delete-branch", "git commit -q -m handover": "git.handover"} {
		if got := r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": line}); !strings.Contains(got, "not checked") {
			t.Errorf("%s with a dead sentinel: %.300s; want it to pass with the word that nobody checked it", line, got)
		}
		if out, ok := sh("1", line); ok || !strings.Contains(out, rule) {
			t.Errorf("%s: it went: %v; %s; want a refusal of %s by the hook of Git", line, ok, out, rule)
		}
	}
	if now := refs(); now != was {
		t.Errorf("the remote changed:\n%s\nwas\n%s", now, was)
	}
	if out, ok := sh("1", "git push -q origin HEAD:refs/heads/other"); !ok {
		t.Errorf("a push of a work branch: %s", out)
	}
}

// SE_REAL=1: an agent deletes branches on the remote. What is merged, or on another branch too, goes; other work stops once with what would be
// lost, and goes with a reason, which the person then reads in a note. A push that gives such a branch another history is refused.
func TestRealAnAgentDeletesABranchThatNobodyNeeds(t *testing.T) {
	r := newFaultRig(t)
	far := filepath.ToSlash(filepath.Join(filepath.Dir(r.proj), "far.git"))
	sh := func(agent, line string) (string, bool) {
		c := exec.Command("sh", "-c", line)
		c.Dir = r.proj
		c.Env = append(slices.Clone(r.env), "CLAUDECODE="+agent, "CLAUDE_CODE_SESSION_ID="+agent, "CLAUDE_CODE_CHILD_SESSION="+agent, "GIT_AUTHOR_NAME=Ann", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := c.CombinedOutput()
		return string(out), err == nil
	}
	if out, ok := sh("", "git checkout -q -B main && git add se.yaml && git commit -q -m first && git init -q --bare -b main '"+far+"' && git remote add origin '"+far+"' && git push -q origin main main:merged &&"+
		" git checkout -q -b old && git commit -q --allow-empty -m one && git push -q origin old old:copy old:gone old:gone2 && git commit -q --allow-empty -m two && git push -q origin old:own old:own2 &&"+
		" git checkout -q -b new main && git commit -q --allow-empty -m new"); !ok {
		t.Fatal(out)
	}
	has := func(b string) bool { out, _ := sh("", "git ls-remote --heads '"+far+"' "+b); return out != "" }
	if out, ok := sh("1", "git push -q origin :merged"); !ok || strings.Contains(out, "se: ") || has("merged") {
		t.Errorf("a merged branch: %v %s; want it to go with no word", ok, out)
	}
	if out, ok := sh("1", "git push -q origin --delete gone gone2"); !ok || !strings.Contains(out, "nothing is lost") || has("gone") || has("gone2") {
		t.Errorf("work that is on copy too: %v %s", ok, out)
	}
	out, ok := sh("1", "git push -q origin :own :own2")
	t.Log(out)
	if ok || !strings.Contains(out, "own has 1 commit by Ann, 0 days old; own2 has 1 commit") || !strings.Contains(out, "-c se.why=") || !has("own") || !has("own2") {
		t.Errorf("work that is nowhere else: %v %s; want it stopped", ok, out)
	}
	if out, ok := sh("1", "git push -q origin :own :own2 && git push -q origin new:own"); ok || !has("own") {
		t.Errorf("a forced push in two steps: %v %s", ok, out)
	}
	id, _ := sh("", "git rev-parse old")
	id = strings.TrimSpace(id)
	out, ok = sh("1", `git -c se.why="the idea was dropped" push -q origin --delete own own2`)
	t.Log(out)
	if !ok || !strings.Contains(out, "noted for the person") || has("own") || has("own2") {
		t.Errorf("with a reason: %v %s", ok, out)
	}
	if out := r.run("status"); !strings.Contains(out, "N 1 ") {
		t.Errorf("the count of the bar: %s", out)
	}
	_ = r.run("retro")
	shown := false
	reports, _ := filepath.Glob(filepath.Join(r.proj, ".se", "retros", "retro-1", "*"))
	for _, p := range reports {
		b, _ := os.ReadFile(p)
		shown = shown || strings.Contains(string(b), "own (commit "+id) && strings.Contains(string(b), "the idea was dropped")
	}
	if !shown {
		t.Errorf("no report of the retro shows the note: %q", reports)
	}
	out, ok = sh("1", "git push -q origin new:own")
	t.Log(out)
	if ok || !strings.Contains(out, "git.force-push") || !strings.Contains(out, "another history") || has("own") {
		t.Errorf("the branch comes back with another history: %v %s; want it refused", ok, out)
	}
	if out, ok := sh("1", "git branch -q -D old && git gc -q --prune=now && git push -q origin "+id+":refs/heads/own"); !ok || !has("own") {
		t.Errorf("the branch comes back as it was: %v %s", ok, out)
	}
}

// SE_REAL=1: the pull requests of the remote, as GitHub keeps them, decide too; a remote that does not say them stops the push, and none waits
// for ever. An address with a sign-in leaves it nowhere.
func TestRealADeletionAsksForThePullRequests(t *testing.T) {
	r := newFaultRig(t)
	far := filepath.ToSlash(filepath.Join(filepath.Dir(r.proj), "far.git"))
	sh := func(agent, line string) (string, bool) {
		c := exec.Command("sh", "-c", line)
		c.Dir = r.proj
		c.Env = append(slices.Clone(r.env), "CLAUDECODE="+agent, "CLAUDE_CODE_SESSION_ID="+agent, "CLAUDE_CODE_CHILD_SESSION="+agent, "GIT_AUTHOR_NAME=Ann", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := c.CombinedOutput()
		return string(out), err == nil
	}
	if out, ok := sh("", "git checkout -q -B main && git add se.yaml && git commit -q -m first && git init -q --bare -b main '"+far+"' && git remote add origin '"+far+"' && git push -q origin main &&"+
		" for b in open shut plain slow far; do git checkout -q -b $b main && git commit -q --allow-empty -m $b && git push -q origin $b || exit 1; done &&"+
		" git -C '"+far+"' update-ref refs/pull/12/head open && git -C '"+far+"' update-ref refs/pull/12/merge main && git -C '"+far+"' update-ref refs/pull/7/head shut &&"+
		" git config url.'"+far+"'.insteadOf https://ann:s3cr3tword@example.invalid/far.git"); !ok {
		t.Fatal(out)
	}
	has := func(b string) bool {
		out, _ := sh("", "git ls-remote '"+far+"' refs/heads/"+b)
		return out != ""
	}
	out, ok := sh("1", "git -c se.why=old push -q origin :open")
	t.Log(out)
	if ok || !strings.Contains(out, "open, the branch of the open pull request #12") || !has("open") {
		t.Errorf("an open pull request: %v %s", ok, out)
	}
	out, ok = sh("1", "git push -q origin :shut")
	t.Log(out)
	if ok || !strings.Contains(out, "pull request #7, perhaps open") || !has("shut") {
		t.Errorf("one that is perhaps open: %v %s", ok, out)
	}
	if out, ok := sh("1", "git -c se.why=closed push -q origin :shut"); !ok || has("shut") {
		t.Errorf("with a reason: %v %s", ok, out)
	}
	const address = "https://ann:s3cr3tword@example.invalid/far.git"
	out, ok = sh("1", "git push -q "+address+" :far")
	t.Log(out)
	if ok || strings.Contains(out, "s3cr3tword") || !strings.Contains(out, "push 'https://example.invalid/far.git' --delete far") {
		t.Errorf("an address with a sign-in: %v %s", ok, out)
	}
	if out, ok := sh("1", "git -c se.why=x push -q "+address+" :far"); !ok || strings.Contains(out, "s3cr3tword") || has("far") {
		t.Errorf("an address with a sign-in, with a reason: %v %s", ok, out)
	}
	_ = r.run("retro")
	_ = filepath.WalkDir(filepath.Dir(r.proj), func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && filepath.Base(p) != "config" { // the setting of the test itself
			if b, _ := os.ReadFile(p); strings.Contains(string(b), "s3cr3tword") {
				t.Errorf("%s holds the sign-in", p)
			}
		}
		return nil
	})
	if out, ok := sh("", "git config remote.origin.uploadpack 'sleep 60; git-upload-pack'"); !ok {
		t.Fatal(out)
	}
	out, ok = sh("1", "git -c se.why=x push -q origin :slow")
	t.Log(out)
	if ok || !strings.Contains(out, "did not say it") || !strings.Contains(out, "did not end in time") || !has("slow") {
		t.Errorf("a remote that takes its time: %v %s", ok, out)
	}
	if out, ok := sh("", "git config --unset remote.origin.uploadpack && rm .git/hooks/pre-push && echo '#!/bin/sh' > .git/hooks/pre-push && chmod +x .git/hooks/pre-push"); !ok {
		t.Fatal(out)
	}
	if got := r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": "git push origin --delete plain"}); got != "deny" {
		t.Errorf("past the repository's own hook: %s", got)
	}
}

// SE_REAL=1: a script takes se.yaml away, or changes its components, and ends seconds later: SE follows the file, and all that knew of the
// call starts again meanwhile. The file comes back with the end of the call, also when the call left the session in the folder above, and before
// the next call when nobody told an end. A forced push is refused then as before. A script that no line names may be the person's own edit: SE
// tells it, and keeps the old text.
//
// serves: F51.e
func TestRealTheSettingsComeBackAfterARestart(t *testing.T) {
	r := newFaultRig(t)
	p, above := filepath.Join(r.proj, "se.yaml"), filepath.Dir(r.proj)
	was, _ := os.ReadFile(p)
	for name, body := range map[string]string{"gone.sh": "rm -f se.yaml", "mine.sh": "printf 'components:\\n  mine: {version: \"^1.0\"}\\n' >> se.yaml", "link.sh": "cp se.yaml ../out.yaml; ln -sf ../out.yaml se.yaml"} {
		if err := os.WriteFile(filepath.Join(r.proj, name), []byte(body+"\nsleep 2\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		line, end string // where the session stands at the end; "": nobody tells an end
		told      bool
	}{
		{"sh gone.sh se.yaml", r.proj, false},
		{"sh mine.sh se.yaml", r.proj, false},
		{"sh link.sh se.yaml", r.proj, false}, // the text is the same, and stands outside
		{"sh gone.sh", r.proj, false},
		{"cd .; sh gone.sh; cd ..", above, false},
		{"sh gone.sh # again", "", false},
		{"sh mine.sh", r.proj, true},
	} {
		in := map[string]any{"command": c.line}
		if got := r.post(r.proj, "PreToolUse", "Bash", in); strings.Contains(got, "deny") {
			t.Fatalf("%s: before the call: %s", c.line, got)
		}
		run := exec.Command("sh", "-c", c.line)
		run.Dir = r.proj
		if out, err := run.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", c.line, err, out)
		}
		got := ""
		if c.end != "" {
			got = r.post(c.end, "PostToolUse", "Bash", in)
		}
		if c.end == "" {
			got = r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": "ls"})
		}
		push := r.hook()
		b, _ := os.ReadFile(p)
		if back := string(b) == string(was); back == c.told || !strings.Contains(got, "systemMessage") || !strings.Contains(got, map[bool]string{true: "Was it you?", false: "SE put se.yaml back"}[c.told]) {
			t.Errorf("%s: %s; se.yaml: %s", c.line, got, b)
		}
		if push != "deny" {
			t.Errorf("%s: a forced push after it: %s", c.line, push)
		}
		if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() {
			t.Errorf("%s: se.yaml is no file: %v", c.line, err)
		}
		if err := os.WriteFile(p, was, 0o600); err != nil {
			t.Fatal(err)
		}
		r.until("the sentinel judges again", 10*time.Second, func() bool { return r.hook() == "deny" })
	}
}

// SE_REAL=1: a program that no reader of a line knows changes the settings. The hook after the call puts them back and tells the person where
// the other text is; after a call that failed too.
//
// serves: F51.e
func TestRealTheLookAfterACall(t *testing.T) {
	r := newFaultRig(t)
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
		if b, _ := os.ReadFile(p); string(b) != string(was) || !strings.Contains(got, "settings.files") || !strings.Contains(got, event) || !strings.Contains(got, "tell the person") {
			t.Errorf("%s: %s; se.yaml: %s", event, got, b)
		}
		var a struct {
			Person string `json:"systemMessage"`
		}
		_ = json.Unmarshal([]byte(got), &a)
		_, kept, _ := strings.Cut(a.Person, "the other text is in ")
		kept, _, _ = strings.Cut(kept, ". Was it")
		if b, err := os.ReadFile(filepath.Join(r.proj, filepath.FromSlash(kept))); err != nil || string(b) != "project:\n  name: other\n" {
			t.Errorf("%s: the person reads %q; the text there: %q, %v", event, a.Person, b, err)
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
