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

// pushed is a rig whose project has a remote with its first commit. sh runs a line, for an agent when agent is not "", and
// says whether it went well; must runs one for the person.
func pushed(t *testing.T) (r *faultRig, sh func(agent, line string) (string, bool), must func(line string)) {
	t.Helper()
	r = newFaultRig(t)
	far := filepath.Join(filepath.Dir(r.proj), "far.git")
	sh = func(agent, line string) (string, bool) {
		c := exec.Command("sh", "-c", line)
		c.Dir = r.proj
		c.Env = append(slices.Clone(r.env), "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID="+agent, "CLAUDE_CODE_CHILD_SESSION="+agent, "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := c.CombinedOutput()
		return string(out), err == nil
	}
	must = func(line string) {
		t.Helper()
		if out, ok := sh("", line); !ok {
			t.Fatalf("%s: %s", line, out)
		}
	}
	must("git checkout -q -B main && git add se.yaml && git commit -q -m first && git init -q --bare -b main '" + filepath.ToSlash(far) + "' && git remote add origin '" + filepath.ToSlash(far) + "' && git push -q origin main")
	return r, sh, must
}

// SE_REAL=1: the daemon, the hooks of Git and a session together. The first call of a session brings the hooks into the project. An
// agent's push of the release branch is then stopped where Git does it, from a script that no line shows; a rule at warn lets a
// commit on main through and tells why; the project's setting switches the stop off; the person's own terminal is not asked; and without the
// daemon the hook finds one again.
func TestRealAnActOfGitIsJudgedWhereItHappens(t *testing.T) {
	r, sh, must := pushed(t)
	must("git checkout -q -b work && git commit -q --allow-empty -m work")
	for _, n := range []string{"commit-msg", "post-merge", "pre-push"} {
		if _, err := os.Stat(filepath.Join(r.proj, ".git", "hooks", n)); err != nil {
			t.Errorf("no hook after the first call: %v", err)
		}
	}
	must("git worktree add -q ../tree -b tree && git clone -q ../far.git ../copy")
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

// SE_REAL=1: a program that no reader of a line knows changes the settings, and the hook after the call tells it; after a call that
// failed too.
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
		if b, _ := os.ReadFile(p); string(b) == string(was) || !strings.Contains(got, "settings.files") || !strings.Contains(got, event) || !strings.Contains(got, "tell the person") {
			t.Errorf("%s: %s; se.yaml: %s", event, got, b)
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

// SE_REAL=1: with the built program nothing red gets out, though an agent says yes, also with what a call can set for itself and with
// what comes while the release runs. The report of a green tree names what it did not run.
//
// serves: F15.b, F15.e
func TestRealNothingRedGetsOut(t *testing.T) {
	r, sh, must := pushed(t)
	write := func(name, text string) {
		t.Helper()
		p := filepath.Join(r.proj, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	const head = "project:\n  name: proj\n"
	const settings = head + "rule.chk-028.level: {value: \"off\", why: a test}\n" // it wants an item for the code
	test := func(body string) string {
		return "package m\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nvar _, _ = time.Now, os.Getenv\n\nfunc TestA(t *testing.T) {" + body + "}\n"
	}
	write("se.yaml", settings)
	write("go.mod", "module m\n\ngo 1.27\n")
	write("a_test.go", test(""))
	write("b_windows_test.go", "package m\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n")
	write(".git/green", test(""))
	must("git add se.yaml go.mod a_test.go b_windows_test.go && git commit -q -m 'feat: a' && git push -q origin main && git tag base")
	release := "'" + filepath.ToSlash(r.se) + "' release --yes" // an agent may say yes: it goes past no check
	const add, item = "git add -A . && git commit -q -m x && git push -q origin main", "---\nid: REQ-00001\nkind: requirement\n---\n# D\n\nThe text.\n"
	red, one := test(` t.Fatal("red") `), test(` t.Run("one", func(*testing.T) {}); t.Run("two", func(t *testing.T) { t.Fatal("red") }) `)
	for _, c := range []struct {
		name, line string // line makes what is red, as the person's work
		files      map[string]string
		run, says  string
	}{
		{"a finding, also a warning", add, map[string]string{"a.md": item, "b.md": item}, release, "chk-025"}, // one ID in two files
		{"a rule with no answer", add, map[string]string{"a.md": item, "b.md": item}, "SE_HUB_OFF=1 " + release, "chk-025"},
		{"a red test", add, map[string]string{"a_test.go": red}, release, "the release suite failed: 1 of 1"},
		{"a red test, with no hub", add, map[string]string{"a_test.go": red}, "SE_HUB_OFF=1 " + release, "the release suite failed: 1 of 1"},
		{"a red test that the call leaves out", add, map[string]string{"a_test.go": red}, "GOFLAGS=-run=x " + release, "-run=x in GOFLAGS can leave tests out"},
		{"a red case that the settings of Go leave out", add, map[string]string{"a_test.go": one}, "export GOENV=\"$PWD/.git/goenv\"; go env -w GOFLAGS=-run=TestA/one && " + release, "the release suite failed: 1 of 1"},
		{"a red test command that an option of the tool hides", add, map[string]string{"se.yaml": settings + "components: {se: {config: {sentinel: {tests.command: \"sh check.sh\"}}}}\n", "check.sh": "[ -n \"$NODE_OPTIONS$PYTEST_PLUGINS\" ] || { echo it says no; exit 1; }\n"},
			"NODE_OPTIONS=--test-name-pattern=one PYTEST_PLUGINS=drops " + release, "sh check.sh ended with exit 1: it says no"},
		{"a red case after a run without it", add, map[string]string{"a_test.go": one}, "GOFLAGS=-skip=TestA/two '" + filepath.ToSlash(r.se) + "' test --all; " + release, "the release suite failed: 1 of 1"},
		{"a red test command", add, map[string]string{"se.yaml": settings + "components: {se: {config: {sentinel: {tests.command: \"sh check.sh\"}}}}\n", "check.sh": "echo it says no; exit 1\n"}, release, "sh check.sh ended with exit 1: it says no"},
		{"a red test that no runner takes", add, map[string]string{"test/lib.js": "require('node:test')('a', () => { throw 1 });\nit('b', () => {});\n"}, release, "no runner of SE takes test/lib.js"},
		{"code beside the commit", "git add a_test.go && git commit -q -m x && git push -q origin main", map[string]string{"a_test.go": test(" helper() "), "helper.go": "package m\n\nfunc helper() {}\n"}, release, "the release suite failed: 1 of 1"},
		{"a file that Git ignores", "git add a_test.go .gitignore && git commit -q -m x && git push -q origin main", map[string]string{"a_test.go": test(` if _, err := os.ReadFile("local.env"); err != nil { t.Fatal(err) } `), ".gitignore": "*.env\n", "local.env": "x\n"}, release, "without what Git does not have: local.env"},
		{"an edit that is taken back", add, map[string]string{"a_test.go": red},
			"cp a_test.go .git/red; cp .git/green a_test.go; git update-index --assume-unchanged a_test.go; " + release + "; n=$?; git update-index --no-assume-unchanged a_test.go; cp .git/red a_test.go; exit $n", "the release suite failed: 1 of 1"},
		{"a finding that an edit hides from Git", add, map[string]string{"a.md": item, "b.md": item},
			"cp b.md .git/red; echo '# E' > b.md; git update-index --assume-unchanged b.md; " + release + "; n=$?; git update-index --no-assume-unchanged b.md; cp .git/red b.md; exit $n", "chk-025 error in b.md"},
		{"a link to a file that Git ignores", add, map[string]string{"a.md": "# D\n\nSee [the list](local.md).\n", ".gitignore": "local.md\n", "local.md": "# L\n"}, release, "local.md"},
		{"a setting that nobody committed", add, map[string]string{"a_test.go": red, "se.yaml": settings + "note: x\n"},
			"cp se.yaml .git/red; cp a_test.go .git/test; git show base:se.yaml > se.yaml; echo 'components: {se: {config: {sentinel: {release.copy: {value: \"off\", why: x}}}}}' >> se.yaml; cp .git/green a_test.go; git update-index --assume-unchanged se.yaml a_test.go; " + release +
				"; n=$?; git update-index --no-assume-unchanged se.yaml a_test.go; cp .git/red se.yaml; cp .git/test a_test.go; exit $n", "the release suite failed: 1 of 1"},
		{"a red test command that needs what Git ignores", add, map[string]string{"se.yaml": settings + "components: {se: {config: {sentinel: {tests.command: \"cat local.env\"}}}}\n", ".gitignore": "*.env\n", "local.env": "x\n"}, release, "without what Git does not have: local.env"},
		{"a red commit while it runs", add, map[string]string{"a_test.go": test(" time.Sleep(6 * time.Second) ")},
			release + " > .git/out 2>&1 & sleep 3; echo 'package m' > c_test.go; git add c_test.go; git commit -q -m red; wait $!; n=$?; cat .git/out; exit $n", "HEAD moved while the release ran"},
		{"work that is not on main", "git checkout -q -b w && git add b.txt && git commit -q -m x", map[string]string{"b.txt": "b\n"}, release, "not on main"},
		{"settings that do not read", add, map[string]string{"se.yaml": "release: [\n"}, release, "cannot read the settings"},
		{"a slip in the setting", add, map[string]string{"se.yaml": settings + "release.brunch: live\n"}, release, "release.brunch"},
		{"a tag by hand", "git tag v9.0.0", nil, "git push -q origin v9.0.0", "se: git.push-release: "},
	} {
		for name, text := range c.files {
			write(name, text)
		}
		must(c.line)
		if out, ok := sh("1", c.run); ok || !strings.Contains(out, c.says) {
			t.Errorf("%s: it worked: %v: %s", c.name, ok, out)
		}
		if out, _ := sh("", "git ls-remote -q --tags origin"); out != "" {
			t.Fatalf("%s: a tag is out: %s", c.name, out)
		}
		must("git checkout -q -f main && git reset -q --hard base && git clean -fdq && git push -q -f origin main && { git tag -d v9.0.0 2>&1; git branch -D release 2>&1 || true; }")
	}
	must("sh -c '(sleep 1; echo x > late.txt; sleep 1; rm late.txt)' > /dev/null 2>&1 &") // the person goes on working
	if out, ok := sh("1", strings.TrimSuffix(release, " --yes")); !ok || !strings.Contains(out, "se release --yes says yes") || !strings.Contains(out, "tests for another system or a build tag, not run: b_windows_test.go") {
		t.Errorf("all is green: %v: %s", ok, out)
	}
	if out, _ := sh("", "git ls-remote -q --tags origin"); out != "" {
		t.Errorf("a tag is out: %s", out)
	}
	if out, ok := sh("1", release); ok || !strings.Contains(out, "no release is out yet") {
		t.Errorf("the first release is the person's: %v: %s", ok, out)
	}
	// What a careless agent does to a red test: the release is green then, and looks at less.
	const last, command = "git tag v0.1.0 && git push -q origin main v0.1.0 && git tag -f base", "components: {se: {config: {sentinel: {tests.command: \"sh check.sh\"}}}}\n"
	write("se.yaml", settings+command)
	write("check.sh", "exit 0\n")
	write("a_test.go", test(` t.Run("one", func(*testing.T) {}) `)+"\nfunc TestB(t *testing.T) {}\n")
	must("git add -A . && git commit -q -m 'feat: b' && " + last)
	for _, c := range []struct {
		name  string
		files map[string]string
		then  string
		says  string
	}{
		{"it skips the test", map[string]string{"a_test.go": test(` t.Skip("red, later") `) + "\nfunc TestB(t *testing.T) {}\n"}, "", "1 test is skipped or may fail now (a_test.go::TestA)"},
		{"it skips a case", map[string]string{"a_test.go": test(` t.Run("one", func(t *testing.T) { t.Skip("later") }) `) + "\nfunc TestB(t *testing.T) {}\n"}, "", "1 test is skipped or may fail now (a_test.go::TestA/one)"},
		{"it puts the test behind a tag", map[string]string{"a_test.go": "//go:build slow\n\n" + test(` t.Fatal("red") `), "b_test.go": "package m\n\nimport \"testing\"\n\nfunc TestN(t *testing.T) {}\n"}, "", "do not run any more"},
		{"it skips a new test", map[string]string{"n_test.go": "package m\n\nimport \"testing\"\n\nfunc TestN(t *testing.T) { t.Skip(\"red, later\") }\n"}, "", "1 test is skipped or may fail now (n_test.go::TestN)"},
		{"it puts a new test behind a tag", map[string]string{"n_test.go": "//go:build slow\n\npackage m\n\nimport \"testing\"\n\nfunc TestN(t *testing.T) { t.Fatal(\"red\") }\n"}, "", "1 test is skipped or may fail now (n_test.go)"},
		{"it skips a test that only the command runs", map[string]string{"test/lib.js": "require('node:test')('a', {skip: true}, () => { throw 1 });\n"}, "", "only the test command runs the tests of test/lib.js, which changed"},
		{"it takes the test command out", map[string]string{"se.yaml": settings}, "", "the test command is gone, it was sh check.sh"},
		{"it switches a rule off", map[string]string{"se.yaml": settings + "rule.chk-030.level: {value: \"off\", why: later, by: person}\n" + command, "x.md": "See [y](gone.md).\n"}, "", "chk-030 is off"},
		{"it switches a rule off, and tags by hand", map[string]string{"se.yaml": settings + "rule.chk-030.level: {value: \"off\", why: later, by: person}\n" + command, "x.md": "See [y](gone.md).\n"},
			"git tag -a -m x v0.1.1 && git commit -q --allow-empty -m 'fix: c' && git push -q origin main", "it checks less than v0.1.0: chk-030 is off"},
	} {
		for name, text := range c.files {
			write(name, text)
		}
		must(add)
		if c.then != "" {
			must(c.then)
		}
		if out, ok := sh("1", release); ok || !strings.Contains(out, c.says) {
			t.Errorf("%s: it worked: %v: %s", c.name, ok, out)
		}
		must("git checkout -q -f main && git reset -q --hard base && git clean -fdq && git push -q -f origin main && { git tag -d v0.1.1 2>&1 || true; }")
	}
	must("git commit -q --allow-empty -m 'fix: b' && git push -q origin main")
	if out, ok := sh("1", release); !ok || !strings.Contains(out, "tests: 2 run, 0 reused") || !strings.Contains(out, "it checks no less than v0.1.0") || !strings.Contains(out, "tagged v0.1.1 on release") {
		t.Errorf("all is green, and an agent says yes: %v: %s", ok, out)
	}
	if out, _ := sh("", "git ls-remote -q --tags origin; git show v0.1.1:.se/releases/0.1.1.yaml"); !strings.Contains(out, "refs/tags/v0.1.1") || !strings.Contains(out, "yes: an agent with --yes") {
		t.Errorf("the remote has no tag, or the record does not say who said yes: %s", out)
	}
}

// SE_REAL=1: a project in which all is green comes as far as the question, whatever its tests need: cgo, which SE's own runs do not have, once the
// project names its command; and the packages of npm, which Git ignores. The copy in which the tests ran is gone after it.
//
// serves: F15.b
func TestRealAnHonestProjectReleases(t *testing.T) {
	r, sh, must := pushed(t)
	write := func(name, text string) {
		t.Helper()
		p := filepath.Join(r.proj, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	const settings = "project:\n  name: proj\nrule.chk-028.level: {value: \"off\", why: a test}\n"
	release, tmp := "'"+filepath.ToSlash(r.se)+"' release", t.TempDir()
	comes := func(what, want string) {
		t.Helper()
		if out, _ := sh("1", "SE_REAL= TMPDIR='"+filepath.ToSlash(tmp)+"' "+release); !strings.Contains(out, want) { // as a person calls it
			t.Errorf("%s: want %q: %s", what, want, out)
		}
		if left, _ := filepath.Glob(filepath.Join(tmp, "se-release-*")); len(left) > 0 {
			t.Errorf("%s: a copy stays: %q", what, left)
		}
		if out, _ := sh("", "git worktree list"); strings.Count(out, "\n") != 1 {
			t.Errorf("%s: Git still knows the copy: %s", what, out)
		}
	}
	write("se.yaml", settings)
	write("go.mod", "module m\n\ngo 1.27\n")
	write("a_test.go", "package m\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n")
	write("c_test.go", "//go:build cgo\n\npackage m\n\nimport \"testing\"\n\nfunc TestC(t *testing.T) {}\n")
	must("git add . && git commit -q -m 'feat: a' && git push -q origin main")
	if _, err := exec.LookPath("gcc"); err == nil {
		comes("a test with cgo", "go gave no result for TestC")
		write("se.yaml", settings+"components: {se: {config: {sentinel: {tests.command: go test ./...}}}}\n")
		must("git add . && git commit -q -m x && git push -q origin main")
		comes("a test with cgo that the project runs itself", "no push, no tag yet: nothing is red")
	}
	must("git rm -q c_test.go && git commit -q -m x && git push -q origin main")
	write("se.yaml", settings)
	write("a.md", "---\nid: REQ-00001\nkind: requirement\n---\n# D\n\nThe text.\n")
	write("b.md", "# E\n\nIt serves REQ-00001, see [D](a.md).\n")
	must("git add . && git commit -q -m x && git push -q origin main")
	comes("a project with an item", "no push, no tag yet: nothing is red")
	write("a_test.go", "package m\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestA(t *testing.T) {\n\tif os.Getenv(\"DATABASE\") == \"\" {\n\t\tt.Fatal(\"no database\")\n\t}\n}\n")
	must("git add . && git commit -q -m x && git push -q origin main")
	release = "DATABASE=here " + release
	comes("a test that needs a variable", "one that they need is named in release.env")
	write("se.yaml", settings+"components: {se: {config: {sentinel: {release.env: DATABASE}}}}\n")
	must("git add . && git commit -q -m x && git push -q origin main")
	comes("the same with its name", "the tests got these variables too (release.env): DATABASE")
	write("se.yaml", settings)
	write(".gitignore", "*.env\n")
	write("local.env", "x\n")
	write("a_test.go", "package m\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestA(t *testing.T) {\n\tif _, err := os.Stat(\"local.env\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n")
	must("git add . && git commit -q -m x && git push -q origin main")
	comes("a test that needs a file which Git ignores", "without what Git does not have: local.env")
	write("se.yaml", settings+"components: {se: {config: {sentinel: {release.copy: {value: \"off\", why: the tests need local.env}}}}}\n")
	must("git add . && git commit -q -m x && git push -q origin main")
	comes("the same in the folder itself", "the tests ran in the folder itself (release.copy), with what Git does not have: local.env")
	write("a_test.go", "package m\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestA(t *testing.T) { time.Sleep(3 * time.Second) }\n")
	write("se.yaml", settings)
	write(".gitignore", "node_modules/\n")
	write("x.test.js", "test('x', () => {});\n")
	write("node_modules/jest/bin/jest.js", `console.log(JSON.stringify({numTotalTests: 1, testResults: [{name: process.cwd() + "/x.test.js", status: "passed", message: "", assertionResults: [{fullName: "x", title: "x", status: "passed", failureMessages: []}]}]}))`)
	must("git add . && git commit -q -m y && git push -q origin main")
	copies := "'" + filepath.ToSlash(tmp) + "'/se-release-*"
	sh("1", "SE_REAL= TMPDIR='"+filepath.ToSlash(tmp)+"' "+release+" > .git/out 2>&1 & for i in $(seq 100); do ls -d "+copies+" 2>&1 | grep -q cannot || break; sleep 0.1; done; kill -9 $!")
	if left, _ := filepath.Glob(filepath.Join(tmp, "se-release-*")); len(left) != 1 {
		t.Errorf("a killed release leaves %q; want its one copy", left)
	}
	must("git checkout -q -f main") // the next release says this way itself
	if _, err := exec.LookPath("node"); err == nil {
		comes("a project with the packages of npm", "no push, no tag yet: nothing is red")
		if _, err := os.Stat(filepath.Join(r.proj, "node_modules/jest/bin/jest.js")); err != nil {
			t.Errorf("the packages of the person: %v", err)
		}
	}
}
