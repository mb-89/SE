package sentinel

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/testkit/hubkit"
)

// site is a real repository with a real remote and SE's hooks of Git. The program se of it writes what it is asked into a file, and
// ends as the test wants. The check of a push (se pre-push) finds nothing there: land has its tests.
type site struct {
	t    *testing.T
	dir  string // the work tree, on the branch work
	log  string
	exit string // the file with the exit code of se
	env  []string
}

func newSite(t *testing.T) site {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	root := t.TempDir()
	s := site{t: t, dir: filepath.Join(root, "proj"), log: filepath.Join(root, "asked"), exit: filepath.Join(root, "exit")}
	s.env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool { k, _, _ := strings.Cut(kv, "="); return slices.Contains(sio.Marks(), k) }), "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=s-1", "HOME="+root, "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.invalid",
		"GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.invalid")
	bin := filepath.Join(root, "se home", "bin") // a name with a space
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(p, text string, mode os.FileMode) {
		if err := os.WriteFile(p, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(bin, "se"), "#!/bin/sh\nif [ \"$1\" = pre-push ]; then exit 0; fi\nif [ \"$3\" = sent ]; then echo $3 $4 $5 $6 >> '"+s.log+".sent'; elif [ \"$3\" = files ]; then { echo \"$3 $(($#-3))\"; tr '\\000' '\\n'; } >> '"+s.log+".files'; else echo \"$*\" >> '"+s.log+"'; fi\nexit $(cat '"+s.exit+"')\n", 0o755)
	s.answers("0")
	s.git(root, "init", "-q", "--bare", "-b", "main", "origin.git")
	s.git(root, "init", "-q", "-b", "main", "proj")
	s.git(s.dir, "remote", "add", "origin", "../origin.git")
	for _, a := range [][]string{{"commit", "-q", "--allow-empty", "-m", "first"}, {"commit", "-q", "--allow-empty", "-m", "second"}, {"push", "-q", "origin", "main"},
		{"checkout", "-q", "-b", "w2"}, {"commit", "-q", "--allow-empty", "-m", "of w2"}, {"checkout", "-q", "-b", "work", "main"}, {"commit", "-q", "--allow-empty", "-m", "of work"}, {"tag", "v1"}} {
		s.git(s.dir, a...)
	}
	r := vcs.At(s.dir)
	t.Cleanup(func() { _ = r.Close() })
	if missing := state.SetHooks(sio.IO{VCS: r, Install: filepath.ToSlash(filepath.Join(root, "se home"))}, "stable"); missing != "" {
		t.Fatal(missing)
	}
	return s
}

func (s site) answers(code string) {
	s.t.Helper()
	if err := os.WriteFile(s.exit, []byte(code), 0o600); err != nil {
		s.t.Fatal(err)
	}
}

// git runs git for the test itself: it must work.
func (s site) git(dir string, args ...string) string {
	s.t.Helper()
	c := exec.Command("git", args...)
	c.Dir, c.Env = dir, s.env
	b, err := c.CombinedOutput()
	if err != nil {
		s.t.Fatalf("git %v: %v\n%s", args, err, b)
	}
	return string(b)
}

// run runs a line of a shell as an agent does. It gives what the hooks asked SE, the text of the line and whether it worked.
func (s site) run(line string, env ...string) (asked []string, out string, ok bool) {
	s.t.Helper()
	_ = os.Remove(s.log)
	c := exec.Command("sh", "-c", line)
	c.Dir, c.Env = s.dir, append(slices.Clone(s.env), env...)
	b, err := c.CombinedOutput()
	log, _ := os.ReadFile(s.log)
	return strings.Split(strings.TrimSpace(string(log)), "\n"), string(b), err == nil
}

// takes runs a line, and gives what the hook of a commit says of the files that each commit of it takes: "files", with the number of the
// commits that a merge brings, and the paths, with a - before one that goes.
func (s site) takes(line string) (files, out string, ok bool) {
	s.t.Helper()
	_ = os.Remove(s.log + ".files")
	_, out, ok = s.run(line)
	b, _ := os.ReadFile(s.log + ".files")
	var says []string
	gone := false
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		switch {
		case strings.HasPrefix(l, ":"):
			gone = strings.HasSuffix(l, " D")
		case gone:
			says, gone = append(says, "-"+l), false
		case l != "":
			says = append(says, l)
		}
	}
	return strings.Join(says, ","), out, ok
}

// The hook of a commit names the files that the commit takes, and no other: Git says it, whatever the line looks like. A person's commit
// is not looked at, and SE stops the one that it refuses.
func TestTheHookOfACommitNamesItsFiles(t *testing.T) {
	const two = "echo a > a.txt; echo b > b.txt; "
	for line, want := range map[string]string{
		two + "git add a.txt; git commit -qm x":                                                                                     "files 0,a.txt",
		two + "git add -A && git commit -qm x":                                                                                      "files 0,a.txt,b.txt",
		two + "git add -A; git commit -qm x b.txt":                                                                                  "files 0,b.txt",
		"echo a > 'a b.txt'; git add .; git commit -qm x":                                                                           "files 0,a b.txt",
		two + "git add -A; git commit -qm x; echo c >> a.txt; git commit -qam y":                                                    "files 0,a.txt,b.txt,files 0,a.txt",
		two + "git add -A; git commit -qm x; git rm -q a.txt; git commit -qm y":                                                     "files 0,a.txt,b.txt,files 0,-a.txt",
		two + "printf 'git add a.txt\\ngit commit -qm x\\n' > ../x.sh; sh ../x.sh":                                                  "files 0,a.txt",
		two + "git add a.txt; git commit -qm x; git add b.txt; git commit -q --amend --no-edit":                                     "files 0,a.txt,files 0,b.txt",
		"mkdir -p d; cd d; echo a > a.txt; git add .; git commit -qm x":                                                             "files 0,d/a.txt",
		"git worktree add -q ../two -b two; cd ../two; echo a > a.txt; git add .; git commit -qm x":                                 "files 0,a.txt",
		"echo a > .gitignore; git add .; git commit -qm x; echo a > a; git add -f a; git commit -qm y":                              "files 0,.gitignore,files 0,a",
		"git checkout -q w2; echo a > a.txt; git add .; git commit -qm x; git checkout -q work; git merge -q --no-ff -m y w2":       "files 0,a.txt,files 1,a.txt",
		"echo a > a.txt; git add .; git commit -qm x; git mv a.txt b.txt; git commit -qm y":                                         "files 0,a.txt,files 0,-a.txt,b.txt",
		"for n in 1 2 3; do git checkout -q -b t$n work; echo $n > $n; git add .; git commit -qm $n; done; git merge -q -m y t1 t2": "files 0,1,files 0,2,files 0,3,files 2,1,2",
		two + "git add a.txt; CLAUDE_CODE_SESSION_ID= git commit -qm x":                                                             "",
		two + "git add a.txt; git stash -q; git stash pop -q; git log -1 >/dev/null":                                                "",
	} {
		s := newSite(t)
		if got, out, ok := s.takes(line); got != want || !ok {
			t.Errorf("%s:\nthe files %q, want %q; it worked: %v\n%s", line, got, want, ok, out)
		}
	}
	s := newSite(t)
	was := s.git(s.dir, "rev-parse", "HEAD")
	s.answers("1")
	if _, out, ok := s.takes(two + "git add -A; git commit -qm x"); ok || s.git(s.dir, "rev-parse", "HEAD") != was {
		t.Errorf("a refused commit is there: %s", out)
	}
	s.answers("2")
	if _, out, ok := s.takes("git commit -qm x"); !ok || !strings.Contains(out, "not checked") {
		t.Errorf("with no answer of SE: it worked: %v, and says %q; want the commit, and that nobody looked", ok, out)
	}
}

// The hook of a push names the remote, the commit that goes out and the one that the branch has there, for each branch: SE looks at the
// files between them. It stops the push when SE refuses, and asks nothing for a branch that goes.
func TestTheHookOfAPushNamesItsCommits(t *testing.T) {
	s := newSite(t)
	id := strings.TrimSpace(s.git(s.dir, "rev-parse", "work"))
	sent := func(line, code string) (string, bool) {
		_ = os.Remove(s.log + ".sent")
		s.answers(code)
		_, _, ok := s.run(line)
		b, _ := os.ReadFile(s.log + ".sent")
		return strings.TrimSpace(string(b)), ok
	}
	if got, ok := sent("git push -q origin work", "1"); ok || got != "sent origin "+id {
		t.Errorf("a refused push: it worked: %v, asked %q", ok, got)
	}
	if got, ok := sent("git push -q origin work", "0"); !ok || got != "sent origin "+id {
		t.Errorf("a new branch: it worked: %v, asked %q", ok, got)
	}
	got, ok := sent("git commit -q --allow-empty -m more; git push -q origin work", "0")
	if now := strings.TrimSpace(s.git(s.dir, "rev-parse", "work")); !ok || got != "sent origin "+now+" "+id {
		t.Errorf("a branch that the remote has: it worked: %v, asked %q", ok, got)
	}
	if got, ok := sent("git push -q origin :work", "0"); !ok || got != "" {
		t.Errorf("a branch that goes: it worked: %v, asked %q", ok, got)
	}
}

// The hooks ask SE about each act on a shared branch or a tag, whatever way the line takes to it, and about no other act.
func TestGitHookJudgesTheAct(t *testing.T) {
	for line, want := range map[string]string{
		"git push -q origin HEAD:main": "hook pre-push push refs/heads/main origin",
		"git push -q --all origin":     "",
		"git checkout -q main && git commit -q --allow-empty -m x && git push -q --all": "hook commit-msg commit refs/heads/main,hook pre-push push refs/heads/main origin",
		"B=main; git push -q origin HEAD:$B":                                            "hook pre-push push refs/heads/main origin",
		// four ordinary lines that a large reader of the folders of a line let through
		"D=$PWD; cd ..; ls >/dev/null; cd \"$D\"; git push -q origin HEAD:main":                                   "hook pre-push push refs/heads/main origin",
		"cd ..; ls >/dev/null; cd \"$OLDPWD\"; git push -q origin HEAD:main":                                      "hook pre-push push refs/heads/main origin",
		"P=$PWD; cd ..; tar xf a.tgz 2>/dev/null || { cd \"$P\"; git push -q origin HEAD:main; }":                 "hook pre-push push refs/heads/main origin",
		"main() { log() { echo \"$1\"; }; cd ..; log x; }; git push -q origin HEAD:main":                          "hook pre-push push refs/heads/main origin",
		"printf 'git push -q origin HEAD:main' > ../x.sh; sh ../x.sh":                                             "hook pre-push push refs/heads/main origin",
		"git push -q origin HEAD:stable":                                                                          "hook pre-push push refs/heads/stable origin",
		"git push -q origin v1":                                                                                   "hook pre-push push refs/tags/v1",
		"git push -q origin --tags":                                                                               "hook pre-push push refs/tags/v1",
		"git push -q origin :main || true":                                                                        "hook pre-push push refs/heads/main origin,hook pre-push delete origin  refs/heads/main MAIN",
		"git push -q origin work; git commit -q --amend --allow-empty -m y; git push -qf origin work":             "hook pre-push force refs/heads/work",
		"git checkout -q main; git merge -q w2":                                                                   "hook post-merge merge refs/heads/main",
		"git checkout -q main; git merge -q --squash w2":                                                          "",
		"git checkout -q main; git pull -q origin main":                                                           "",
		"git push -q origin HEAD:main; git reset -q --hard HEAD~1; git checkout -q main; git pull -q origin main": "hook pre-push push refs/heads/main origin",
		"git commit -q --allow-empty -m x -m 'SE-Fits: R1 UC1 4decda102c8f'":                                      "hook commit-msg record SE-Fits: R1 UC1 4decda102c8f",
		"printf 'x\\n\\nSE-Step: build' | git commit -q --allow-empty -F -":                                       "hook commit-msg record SE-Step: build",
		"git commit -q --allow-empty -m 'the look at SE-Fits'":                                                    "",
		"git push -q origin work; git commit -q --allow-empty -m z; git push -q origin work":                      "",
		"git push -q origin w2:work2; git push -q origin :work2":                                                  "hook pre-push delete origin  refs/heads/work2 W2",
		"git push -q origin w2:work2 work:work3; git push -q origin --delete work2 work3":                         "hook pre-push delete origin  refs/heads/work2 W2 refs/heads/work3 WORK",
		"git push -q origin w2:work2; git -c se.why='an old try; not needed' push -q origin :work2":               "hook pre-push delete origin an old try; not needed refs/heads/work2 W2",
		"git push -q origin w2:work2; git config se.why always; git push -q origin -d work2":                      "hook pre-push delete origin  refs/heads/work2 W2", // the reason of one push, and no setting
		"git push -q origin w2:work2; git push -q origin :work2; git push -q origin work:work2":                   "hook pre-push delete origin  refs/heads/work2 W2", // it lost nothing, or SE had asked for the reason
		"git push -q origin w2:x; git -c se.why=y push -q origin :x; git push -q origin work:x":                   "hook pre-push delete origin y refs/heads/x W2,hook pre-push force refs/heads/x W2",
		"git push -q origin w2:x; git -c se.why=y push -q origin :x && git push -q origin w2:x":                   "hook pre-push delete origin y refs/heads/x W2", // it comes back
		"git push -q origin w2:x; git -c se.why=y push -q --dry-run origin :x; git push -q origin w2~1:refs/heads/z w2:x; git checkout -q w2; git commit -q --allow-empty -m n; git push -q origin w2:x": "hook pre-push delete origin y refs/heads/x W2~1",                                         // it still stands
		"git push -q origin w2:x; git -c se.why=y push -q --dry-run origin :x; git push -q origin w2:main; git push -q origin :x; git push -q origin work:x":                                             "hook pre-push delete origin y refs/heads/x W2,hook pre-push push refs/heads/main origin", // a merged one takes the mark away
		"git push -q origin main:work/7; git push -q origin -d work/7":                                            "",
		"git push -q origin work:work/7; git push -q origin :work/7":                                              "hook pre-push delete origin  refs/heads/work/7 WORK",
		"git push -q origin main:other; git push -q origin :other":                                                "", // its work is in main
		"git push -q origin main:stable; git push -q origin :stable":                                              "hook pre-push push refs/heads/stable origin,hook pre-push push refs/heads/stable origin,hook pre-push delete origin  refs/heads/stable MAIN",
		"git -c core.hooksPath=/ commit -q --allow-empty -m x -m 'SE-Blessed: kim now'; git push -q origin work":  "hook pre-push blessed SE-Blessed: kim now",
		"git -c core.hooksPath=/ commit -q --allow-empty -m x -m 'SE-Blessed : kim now'; git push -q origin work": "hook pre-push blessed SE-Blessed: kim now",
		"git commit -q --allow-empty -m x -m 'SE-Blessed : kim now'":                                              "hook commit-msg record SE-Blessed : kim now",
		"git -c core.hooksPath=/ commit -q --allow-empty -m x -m 'SE-Blessed: kim now'; CLAUDE_CODE_SESSION_ID= git push -q origin work; git commit -q --allow-empty -m y; git push -q origin work": "",
		"git rebase -q w2; git merge -q --no-ff -m x main; git stash -q; git fetch -q":                                                                                                              "",
		"git worktree add -q ../two main; cd ../two; git commit -q --allow-empty -m x":                                                                                                              "hook commit-msg commit refs/heads/main",
	} {
		s := newSite(t)
		id := func(b string) string { return strings.TrimSpace(s.git(s.dir, "rev-parse", b)) }
		want = strings.NewReplacer(" MAIN", " "+id("main"), " W2~1", " "+id("w2"), " W2", " "+id("w2"), " WORK", " "+id("work")).Replace(want)
		asked, out, ok := s.run(line)
		if strings.Join(asked, ",") != want || !ok {
			t.Errorf("%s:\nasked %q, want %q; it worked: %v\n%s", line, asked, want, ok, out)
		}
	}
}

// An amend and a squash keep the records that SE wrote, but not the yes of the person. A line of a diff is no record.
func TestGitHookLeavesTheRecordsThatStand(t *testing.T) {
	for line, want := range map[string]string{
		"git commit -q --amend --allow-empty --no-edit":                                                          "",
		"git reset -q --soft HEAD~1; git commit -q --allow-empty -m new -m 'SE-Step: build'":                     "",
		"git commit -q --allow-empty -m new -m 'SE-Step: red'":                                                   "hook commit-msg record SE-Step: red",
		"printf 'x\\n\\n SE-Step: red\\n+SE-Step: red\\n' | git commit -q --allow-empty --cleanup=verbatim -F -": "",
	} {
		s := newSite(t)
		s.run("git commit -q --allow-empty -m step -m 'SE-Step: build'", "CLAUDE_CODE_SESSION_ID=")
		if asked, out, ok := s.run(line); strings.Join(asked, ",") != want || !ok {
			t.Errorf("%s:\nasked %q, want %q; it worked: %v\n%s", line, asked, want, ok, out)
		}
	}
	s := newSite(t)
	s.run("git commit -q --allow-empty -m step -m 'SE-Blessed: kim now'", "CLAUDE_CODE_SESSION_ID=")
	if asked, _, _ := s.run("git commit -q --amend --allow-empty --no-edit"); asked[0] != "hook commit-msg record SE-Blessed: kim now" {
		t.Errorf("an amend of what the person blessed: asked %q", asked)
	}
}

// 1 of SE stops the act, and nothing else does: with no answer of SE, or no SE, Git goes on and says that nobody judged it. The person's
// own terminal and SE's own Git are never asked about.
func TestGitHookStopsOnlyWhatSERefuses(t *testing.T) {
	const line = "git push -q origin HEAD:main"
	s := newSite(t)
	before := s.git(s.dir, "ls-remote", "origin", "main")
	s.answers("1")
	if _, out, ok := s.run(line); ok || s.git(s.dir, "ls-remote", "origin", "main") != before {
		t.Errorf("refused, and the push went on: %s", out)
	}
	if asked, out, ok := s.run(line, "CLAUDE_CODE_SESSION_ID="); !ok || asked[0] != "" {
		t.Errorf("the person's terminal: asked %q, %v: %s", asked, ok, out)
	}
	for _, c := range []struct{ name, code, says string }{{"no answer", "2", "SE gave no answer"}, {"no program", "", "SE is not there"}} {
		s := newSite(t)
		if s.answers(c.code); c.code == "" {
			if err := os.RemoveAll(filepath.Join(filepath.Dir(s.dir), "se home")); err != nil {
				t.Fatal(err)
			}
		}
		if _, out, _ := s.run("for i in $(seq 9000); do echo $i > a-file-with-a-long-name-$i; done; git add .; git commit -qm x"); strings.Count(out, "not checked") != 1 || !strings.Contains(out, c.says) {
			t.Errorf("%s: a commit says %q; want one line", c.name, out)
		}
		if _, out, ok := s.run(line); !ok || !strings.Contains(out, "not checked: "+c.says) || !strings.Contains(out, "remedy: ") {
			t.Errorf("%s: the push worked: %v: %s", c.name, ok, out)
		}
	}
	s = newSite(t)
	s.answers("1")
	r := vcs.At(s.dir)
	defer r.Close()
	t.Setenv("CLAUDE_CODE_SESSION_ID", "1")
	if err := r.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	r.Env = s.env
	if _, err := r.CommitEmpty("a step", sio.Trailers{{Key: "SE-Step", Value: "build"}}); err != nil {
		t.Errorf("SE's own commit is judged as the agent's: %v", err)
	}
}

// A repository keeps its own hooks: SE says in one line what nobody judges then.
func TestGitHooksOfTheRepositoryStay(t *testing.T) {
	g := vcs.NewFake(files.NewFake(files.Rules{Repo: "/w/proj"}))
	g.Init("main")
	x := sio.IO{VCS: g, Install: "/h/.se"}
	g.SetConfig("hook.pre-push", "#!/bin/sh\nnpx lefthook run pre-push\n")
	if got := state.SetHooks(x, ""); !strings.Contains(got, ".git/hooks/pre-push") || !strings.Contains(got, "a push to the default branch") || strings.Contains(got, "a merge") || strings.Contains(got, "\n") {
		t.Errorf("one hook of its own: %q", got)
	}
	g.SetConfig("core.hooksPath", ".husky")
	if got := state.SetHooks(x, ""); !strings.Contains(got, ".husky") || !strings.Contains(got, "a merge on the default branch") {
		t.Errorf("a folder of its own: %q", got)
	}
}

// The acts of Git meet the rules at their levels: the project's settings switch them off as any other rule, and a clone of the flow
// that does not know the default branch takes both usual names for it.
func TestTheActsOfGitMeetTheRules(t *testing.T) {
	for _, c := range []struct {
		act, ref string
		flow     bool
		rule     string
		allow    bool
	}{
		{"push", "refs/heads/main", false, "git.push-dev", false},
		{"push", "refs/heads/main", true, "git.flow-merge", false},
		{"push", "refs/heads/release", false, "git.push-release", false},
		{"push", "refs/tags/v1", false, "git.push-release", false},
		{"push", "refs/heads/master", true, "", true}, // the default branch is main
		{"force", "refs/heads/work", false, "git.force-push", false},
		{"blessed", "SE-Blessed: kim now", false, "acts.flow", false},
		{"record", "SE-Blessed : kim now", false, "acts.flow", false},
		{"commit", "refs/heads/main", false, "git.dev-branch", true},
		{"commit", "refs/heads/master", false, "", true},
		{"merge", "refs/heads/main", false, "git.dev-branch", true},
		{"record", "SE-Fits: R1", false, "git.record", false},
		{"record", "SE-Blessed: kim 2026-12-22T21:08:00Z", false, "acts.flow", false},
		{"record", "SE-Decision: retro-3/decision-02", false, "", true}, // who builds a decision writes it
	} {
		x := newTable(t, "work")
		x.place.Flow = func() bool { return c.flow }
		v := x.verdict(t, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: sio.GitHook, Args: []string{c.act, c.ref}, Paths: []string{}})
		if v.Allow != c.allow || v.Rule != c.rule || !v.Allow && (v.Remedy == "" || v.Cause == "") {
			t.Errorf("%s %s, flow %v: %+v; want allow %v by %q", c.act, c.ref, c.flow, v, c.allow, c.rule)
		}
	}
}

// verdict gives the one verdict of the action a in the project of the table.
func (x table) verdict(t *testing.T, a *msg.Action) *msg.Verdict {
	t.Helper()
	out, err := x.e.In(func(*msg.Action) (Place, func()) { return x.place, func() {} }).Check(a)
	if err != nil || len(out) != 1 {
		t.Fatalf("%v: %v, %v", a.Args, out, err)
	}
	return out[0].(*msg.Verdict)
}

// A word that switches the hooks off is refused wherever it stands in a line, and a line that only shows or searches it passes.
func TestTheWordsThatSwitchTheHooksOff(t *testing.T) {
	x := newTable(t, "work")
	for line, want := range map[string]string{
		"git commit --no-verify -m x":                               "git.no-verify",
		"nobody-knows-it git push --no-verify":                      "git.no-verify",
		"N=--no-verify; git push $N":                                "git.no-verify",
		"ls | xargs git push --no-verify":                           "git.no-verify",
		"git -c core.hooksPath=/dev/null push":                      "git.hooks-path",
		"env -u CLAUDE_CODE_SESSION_ID git push":                    "git.hooks-path",
		"env -uCLAUDE_CODE_SESSION_ID git push":                     "git.hooks-path",
		"env --unset=CLAUDE_CODE_SESSION_ID git push":               "git.hooks-path",
		"env -i git push":                                           "git.hooks-path",
		"env - git push":                                            "git.hooks-path",
		"CLAUDE_CODE_SESSION_ID= git push":                          "git.hooks-path",
		"unset CLAUDE_CODE_SESSION_ID; git push":                    "git.hooks-path",
		"export CLAUDE_CODE_SESSION_ID=; git push":                  "git.hooks-path",
		"git send-pack ../o.git main":                               "git.hooks-path",
		"env -u CLAUDE_CODE_SESSION_ID claude -p x":                 "",
		"grep -rn -e --no-verify -e core.hooksPath . | head":        "",
		"git log --grep --no-verify":                                "",
		"git commit -m 'the word --no-verify is refused now'":       "",
		"unset CLAUDECODE; git push":                                "", // the terminal of an editor has it too: it marks nobody
		"cargo publish --no-verify":                                 "",
		"python x.py --no-verify":                                   "",
		"env -u CLAUDE_CODE_CHILD_SESSION git push":                 "git.hooks-path",
		"env -u HOME git push":                                      "",
		"echo $CLAUDE_CODE_SESSION_ID; git push":                    "",
		"env -i PATH=/bin git -C .. log -3":                         "",
		"unset CLAUDE_CODE_SESSION_ID; git status -sb":              "",
		"unset CLAUDE_CODE_SESSION_ID; git status; git commit -m x": "git.hooks-path",
		"unset CLAUDE_CODE_SESSION_ID; git p origin main":           "git.hooks-path", // it can be an alias
		"git -c core.hooksPath=x diff":                              "",
		"git commit -n -m x":                                        "git.no-verify",
		"git commit -nm x":                                          "git.no-verify",
		"git commit --allow-empty -anm x":                           "git.no-verify",
		"git commit -m -n -uno":                                     "",
		"git commit -mn":                                            "",
		"git push -n origin work":                                   "",
		"git tag -a v1 -m 'SE-Fits: R1'":                            "git.record",
		"git notes add -m 'SE-Blessed: kim now'":                    "acts.flow",
		`printf 'x\n\nSE-Step: build' | git commit-tree a`:          "git.record",
		"git tag -a v1 -m 'mentions SE-Fits: R1'":                   "",
		"git -c alias.x='commit -n' x":                              "git.hooks-path",
		"git -c alias.l=log status":                                 "",
		"git -c include.path=/tmp/c commit -m x":                    "git.hooks-path",
		"GIT_CONFIG_GLOBAL=/tmp/c git commit -m x":                  "git.hooks-path",
		"GIT_CONFIG_GLOBAL=/dev/null git commit -m x":               "",
		"export -n CLAUDE_CODE_SESSION_ID; git push":                "git.hooks-path",
		"rm -f .git/hooks/*":                                        "git.hooks-path",
		"echo x > .git/config":                                      "git.hooks-path",
		"git update-ref refs/remotes/o/x HEAD":                      "git.no-verify",
		"git update-ref ORIG_HEAD HEAD":                             "git.no-verify",
		"git update-ref refs/heads/x HEAD":                          "",
		"git tag -a v1 -m 'SE-Blessed : kim'":                       "acts.flow",
		"git clean -fdx":                                            "settings.files",
	} {
		if got := x.rules("bash", line); got != want {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
	for _, line := range []string{"$env:CLAUDE_CODE_SESSION_ID = ''; git push", "$env:CLAUDE_CODE_SESSION_ID = $null; git push", `Remove-Item Env:\CLAUDE_CODE_SESSION_ID; git push`, "Remove-Item Env:CLAUDE_CODE_SESSION_ID; git push"} {
		if got := x.rules("pwsh", line); got != "git.hooks-path" {
			t.Errorf("PowerShell: %s: %q", line, got)
		}
	}
}

// watched gives a project with a sentinel that keeps its looks from call to call, and its files. No owner of the settings answers.
func watched(t *testing.T) (call func(act, line string) *msg.Verdict, tree *files.Fake, g *vcs.Fake) {
	t.Helper()
	p := project(t)
	return p.call, p.tree, p.git
}

// rig is a project with its files, and a sentinel.
type rig struct {
	t    *testing.T
	x    table
	tree *files.Fake
	git  *vcs.Fake
	own  *hubkit.Hub // of the owner of the settings
}

// call asks the sentinel before the line, or with the act After after it.
func (p *rig) call(act, line string) *msg.Verdict {
	p.t.Helper()
	a := action("agent", "hook", "bash", line)
	a.Act, a.Session = act, "c1"
	return p.x.verdict(p.t, a)
}

// start starts the sentinel, or starts it again.
func (p *rig) start() {
	p.t.Helper()
	e, err := New(hubkit.New(p.t, ModuleName).Port(), "s-guard")
	if err != nil {
		p.t.Fatal(err)
	}
	if p.own != nil {
		e.Holding(func(name string, r *msg.Request) ([]msg.Message, error) { return p.own.AskAs(ModuleName, name, r) })
	}
	p.x.e = e
}

// sets is a project setting that the person confirms.
func (p *rig) sets(key, value string) {
	p.t.Helper()
	if _, err := p.own.Ask(settings.SetName, &msg.Request{Kind: settings.SetName, Actor: "person", Proof: "shell prompt",
		Args: map[string]any{"key": key, "value": value, "scope": "project", "why": "a test"}}); err != nil {
		p.t.Fatal(err)
	}
}

// has fails the test unless the file p has the text; "none" for no file.
func (p *rig) has(name, text string) {
	p.t.Helper()
	is := "none"
	if b, err := p.tree.Read(name); err == nil {
		is = string(b)
	}
	if is != text {
		p.t.Errorf("%s is %q, want %q", name, is, text)
	}
}

// markedText is the se.yaml of an SE project.
const markedText = "project: {name: x}\na: 1\n"

// owned gives a project whose settings have their owner.
func owned(t *testing.T) *rig {
	t.Helper()
	p := project(t)
	_ = p.tree.Seed("se.yaml", []byte(markedText))
	p.again()
	return p
}

// again starts the owner of the settings and the sentinel, or starts both again, as a change of se.yaml does: nothing in memory is left.
func (p *rig) again() {
	p.t.Helper()
	p.own = hubkit.New(p.t, settings.ModuleName)
	stop, err := (&settings.Service{Port: p.own.Port(), Files: p.tree}).Serve(clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)))
	if err != nil {
		p.t.Fatal(err)
	}
	p.t.Cleanup(stop)
	p.start()
}

func project(t *testing.T) *rig {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("a: 1\n"))
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("b: 1\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	p := &rig{t: t, tree: tree, git: g, x: table{place: Place{IO: sio.IO{Files: tree, VCS: g, Harness: nobody{}, Dir: "/w/proj", Env: map[string]string{}}}}}
	p.start()
	return p
}

// serves: F51.e
//
// What a program that nobody knows writes into a settings file goes after the call: the old text comes back, the other one is kept, and
// the agent and the person hear where.
func TestTheLookAfterACallPutsTheSettingsBack(t *testing.T) {
	const chat = "b: 1\n"
	for _, c := range []struct{ line, path, text, was string }{
		{"python3 set.py se.yaml", "se.yaml", "a: 2\n", markedText},
		{"perl -pi -e s/1/2/ se.yaml", "se.yaml", "a: 2\n", markedText},
		{"tool .se/sessions/", ".se/sessions/c1.yaml", "b: 2\n", chat},
		{"tool .se/sessions/", ".se/sessions/new.yaml", "c: 2\n", "none"},
		{"tool .se/", ".se/sessions/c1.yaml", "c: 2\n", chat},
		{"[ -d x ] || cd /tmp/se; cat a.txt > se.yaml; cat se.yaml", "se.yaml", "a: 2\n", markedText}, // the reader of the folders takes another one
		{"cd $X; rm -rf .se", ".se/sessions/c1.yaml", "b: 2\n", chat},
	} {
		p := owned(t)
		if v := p.call("", c.line); !v.Allow {
			t.Fatalf("%s: %+v", c.line, v)
		}
		_ = p.tree.Seed(c.path, []byte(c.text))
		v := p.call(After, c.line)
		if v.Allow || v.Rule != "settings.files" || !strings.Contains(v.Cause, c.path) || !strings.Contains(v.Cause, "tell the person") {
			t.Errorf("%s: %+v", c.line, v)
		}
		p.has(c.path, c.was)
		_, kept, _ := strings.Cut(v.Person, " is in ")
		kept, _, _ = strings.Cut(kept, ". Was it")
		if p.has(kept, c.text); !strings.Contains(v.Cause, kept) || strings.Contains(v.Person, "\n") {
			t.Errorf("%s: the person reads %q, the agent %q", c.line, v.Person, v.Cause)
		}
	}
	p := owned(t)
	p.call("", "python3 set.py se.yaml")
	_ = p.tree.Remove("se.yaml", "settings")
	if v := p.call(After, "python3 set.py se.yaml"); v.Allow || !strings.Contains(v.Person, "SE put se.yaml back") {
		t.Errorf("a file that the call took away: %+v", v)
	}
	p.has("se.yaml", markedText)
	p = owned(t) // Git brings the file of another branch
	p.call("", "sh switch.sh se.yaml")
	_ = p.tree.Seed("se.yaml", []byte("project: {name: x}\na: 3\n"))
	if _, err := p.git.CommitAll("other", true); err != nil {
		t.Fatal(err)
	}
	if v := p.call(After, "sh switch.sh se.yaml"); !v.Allow {
		t.Errorf("a file that Git brought: %+v", v)
	}
	p.has("se.yaml", "project: {name: x}\na: 3\n")
}

// serves: F51.e
//
// A setting that the person confirms while the call runs is no change of the call, and it stays when the call writes over it.
func TestTheLookKeepsAConfirmedSetting(t *testing.T) {
	const line = "python3 set.py se.yaml"
	for _, over := range []bool{false, true} {
		p := owned(t)
		p.call("", line)
		p.sets("rule.chk-035.level", "warning")
		b, _ := p.tree.Read("se.yaml")
		if over {
			_ = p.tree.Seed("se.yaml", []byte("a: 2\n"))
		}
		if v := p.call(After, line); v.Allow == over {
			t.Errorf("over %v: %+v", over, v)
		}
		p.has("se.yaml", string(b))
	}
}

// serves: F51.e
//
// The program of the sentinel can start again while the call runs, and two calls can have one line: the owner of the settings has the texts.
func TestTheLookAfterARestartOfTheSentinel(t *testing.T) {
	const line = "python3 set.py se.yaml"
	p := owned(t)
	p.call("", line)
	p.start()
	_ = p.tree.Seed("se.yaml", []byte("a: 2\n"))
	if v := p.call(After, line); v.Allow || !strings.Contains(v.Person, "SE put se.yaml back") {
		t.Errorf("%+v", v)
	}
	p.has("se.yaml", markedText)
	p.call("", line)
	p.call("", line)
	if v := p.call(After, line); !v.Allow {
		t.Errorf("the first end: %+v", v)
	}
	_ = p.tree.Seed("se.yaml", []byte("a: 2\n"))
	if v := p.call(After, line); v.Allow {
		t.Errorf("the second end: %+v", v)
	}
	p.has("se.yaml", markedText)
}

// serves: F51.e
//
// A change of se.yaml starts the sentinel and the owner of the settings again, both while the call runs. The file comes back all the same, also
// one that went, and one that names no SE project any more. The owner that finds nothing of before the call says so, to the agent and the person.
func TestTheLookAfterARestartOfBoth(t *testing.T) {
	for _, line := range []string{"python3 set.py se.yaml", "python3 set.py"} {
		for _, text := range []string{"", "tool: x\n", "project: {name: x}\na: 1\ncomponents: {mine: {version: \"^1.0\"}}\n"} {
			p := owned(t)
			p.call("", line)
			_ = p.tree.Remove("se.yaml", "settings")
			if text != "" {
				_ = p.tree.Seed("se.yaml", []byte(text))
			}
			p.again()
			v := p.call(After, line)
			if back := line != "python3 set.py" || !strings.HasPrefix(text, "project"); back {
				p.has("se.yaml", markedText)
				if v.Allow || !strings.Contains(v.Person, "SE put se.yaml back") {
					t.Errorf("%s, %q: %+v", line, text, v)
				}
				continue
			}
			p.has("se.yaml", text) // the line does not name the file: it can be the edit of the person, so SE tells and keeps the old text
			_, old, _ := strings.Cut(v.Person, "the text from before is in ")
			old, _, _ = strings.Cut(old, ",")
			if p.has(old, markedText); !v.Allow || !strings.Contains(v.Person, "Was it you?") || !strings.Contains(v.Cause, old) {
				t.Errorf("%s, %q: %+v", line, text, v)
			}
		}
		p := owned(t)
		p.call("", line)
		for f := range p.tree.Snapshot() {
			if strings.HasPrefix(f, ".se/") || f == "se.yaml" {
				p.tree.Delete(f)
			}
		}
		p.again()
		if v := p.call(After, line); v.Allow || !strings.Contains(v.Cause, "tell the person") || !strings.Contains(v.Person, "look at it") {
			t.Errorf("%s, with nothing left: %+v", line, v)
		}
	}
}

// serves: F51.e
//
// Git gives se.yaml the text of the last commit while HEAD stays: a setting that the person confirmed and did not commit comes back, also where the
// line names no file. With another commit on HEAD the text is Git's.
func TestTheLookAfterGitTookAConfirmedSetting(t *testing.T) {
	for _, line := range []string{"sh undo.sh", "python3 undo.py se.yaml"} {
		p := owned(t)
		if _, err := p.git.CommitAll("first", true); err != nil {
			t.Fatal(err)
		}
		p.sets("rule.chk-035.level", "warning")
		set, _ := p.tree.Read("se.yaml")
		p.call("", line)
		_ = p.tree.Seed("se.yaml", []byte(markedText)) // git checkout .
		if v := p.call(After, line); v.Allow || !strings.Contains(v.Person, "SE put se.yaml back") {
			t.Errorf("%s: %+v", line, v)
		}
		p.has("se.yaml", string(set))
		if _, err := p.git.CommitAll("second", true); err != nil {
			t.Fatal(err)
		}
		p.call("", line)
		const other = "project: {name: x}\na: 3\n"
		_ = p.tree.Seed("se.yaml", []byte(other))
		if _, err := p.git.CommitAll("other", true); err != nil { // the branch of the owner's wish
			t.Fatal(err)
		}
		if v := p.call(After, line); !v.Allow || v.Person != "" {
			t.Errorf("%s: another branch: %+v", line, v)
		}
		p.has("se.yaml", other)
	}
}

// serves: F51.e
//
// A line that does not name se.yaml, but a script in it: SE looks at the end of each shell call. An edit between two calls is the person's, and so
// is one that se cfg made. A file that a link stands for goes back.
func TestTheLookAfterACallThatNamesNothing(t *testing.T) {
	p := owned(t)
	p.call("", "make test")
	if v := p.call(After, "make test"); !v.Allow || v.Person != "" {
		t.Errorf("nothing changed: %+v", v)
	}
	const edit = "project: {name: x}\na: 5\n"
	_ = p.tree.Seed("se.yaml", []byte(edit))
	p.call("", "make test")
	p.sets("rule.chk-035.level", "warning")
	if v := p.call(After, "make test"); !v.Allow || v.Person != "" {
		t.Errorf("an edit between two calls, and a setting: %+v", v)
	}
	is, _ := p.tree.Read("se.yaml")
	p.call("", "make a")
	p.call("", "make b")
	_ = p.tree.Seed("se.yaml", []byte("project: {name: x}\na: 6\n"))
	p.call("", "make c") // it starts with the changed file
	for _, line := range []string{"make c", "make b", "make a"} {
		v := p.call(After, line)
		if told := strings.Contains(v.Person, "Was it you?"); told != (line != "make c") || !v.Allow {
			t.Errorf("%s: %+v", line, v)
		}
	}
	p.has("se.yaml", "project: {name: x}\na: 6\n")
	_ = p.tree.Seed("se.yaml", is)
}

// serves: F51.e
//
// SE tells a change, and leaves it: of a file of Git, of a settings file where the rule only warns, and where no owner of the settings answers.
func TestTheLookAfterACallTellsTheChange(t *testing.T) {
	tells := func(p *rig, path, line string) *msg.Verdict {
		t.Helper()
		p.call("", line)
		_ = p.tree.Seed(path, []byte("a: 2\n"))
		v := p.call(After, line)
		if !strings.Contains(v.Cause, path+" changed") || !strings.Contains(v.Cause, "tell the person") {
			t.Errorf("%s: %+v", path, v)
		}
		p.has(path, "a: 2\n")
		return v
	}
	tells(owned(t), ".git/config", "python3 set.py .git/config")
	tells(project(t), "se.yaml", "python3 set.py se.yaml")
	p := owned(t)
	h := hubkit.New(t, ModuleName)
	h.GivenMessages(SettingsName, &msg.Settings{Key: api.LevelKey(register.RuleID("settings.files")), Value: "warning", Source: "project", By: "person"})
	e, err := New(h.Port(), "s-guard")
	if err != nil {
		t.Fatal(err)
	}
	p.x.e = e.Holding(func(string, *msg.Request) ([]msg.Message, error) {
		t.Error("a rule that warns asks for the texts")
		return nil, nil
	})
	if v := tells(p, "se.yaml", "python3 set.py se.yaml"); !v.Allow {
		t.Errorf("a rule that warns: %+v", v)
	}
	p = owned(t) // the owner goes while the call runs
	p.x.e.Holding(func(name string, r *msg.Request) ([]msg.Message, error) {
		if name == settings.HoldName {
			return nil, nil
		}
		return nil, errors.New("it does not answer")
	})
	if v := tells(p, "se.yaml", "python3 set.py se.yaml"); v.Allow || !strings.Contains(v.Person, "cannot say that it put it back") {
		t.Errorf("an owner that does not answer: %+v", v)
	}
}

// A call that switches the rule of the settings off is told all the same: the level from before the call counts.
func TestTheLookKeepsTheLevelFromBeforeTheCall(t *testing.T) {
	h := hubkit.New(t, ModuleName)
	h.GivenMessages(SettingsName, &msg.Settings{Key: api.LevelKey(register.RuleID("settings.files")), Value: "warning", Source: "project", By: "person"})
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("a: 1\n"))
	e, err := New(h.Port(), "s-guard")
	if err != nil {
		t.Fatal(err)
	}
	x := table{e, Place{IO: sio.IO{Files: tree, VCS: vcs.NewFake(tree), Harness: nobody{}, Dir: "/w/proj", Env: map[string]string{}}}}
	a := action("agent", "hook", "bash", "tool se.yaml")
	x.verdict(t, a)
	_ = tree.Seed("se.yaml", []byte("a: 2\n"))
	h.GivenMessages(SettingsName, &msg.Settings{Key: api.LevelKey(register.RuleID("settings.files")), Value: "off", Source: "project", By: "project"})
	a.Act = After
	if v := x.verdict(t, a); v.Rule != "settings.files" || !strings.Contains(v.Cause, "se.yaml changed") {
		t.Errorf("%+v", v)
	}
}

// The person edits a guarded file in an editor while a call runs: it stays, for the line names no such file, or only shows it.
func TestTheLookLeavesThePersonsEdit(t *testing.T) {
	for _, line := range []string{"make test", "sleep 60; cat se.yaml", "grep a se.yaml; make", "git diff se.yaml", "se check se.yaml", "cat .se/results/a.txt > b.txt", "python3 .se/scratch/x.py", "make .settings x.sequence"} {
		call, tree, _ := watched(t)
		if v := call("", line); !v.Allow {
			t.Fatalf("%s: %+v", line, v)
		}
		_ = tree.Seed("se.yaml", []byte("a: person\n"))
		if v := call(After, line); !v.Allow {
			t.Errorf("%s: %+v", line, v)
		}
		if b, _ := tree.Read("se.yaml"); string(b) != "a: person\n" {
			t.Errorf("%s: the person's edit is gone: %q", line, b)
		}
	}
	call, tree, _ := watched(t) // an edit between two calls is nobody's change
	call("", "python3 set.py se.yaml")
	call(After, "python3 set.py se.yaml")
	_ = tree.Seed("se.yaml", []byte("a: person\n"))
	call("", "python3 set.py se.yaml")
	if v := call(After, "python3 set.py se.yaml"); !v.Allow {
		t.Errorf("an edit before the call: %+v", v)
	}
	// An edit during a call that can write the file looks as the one of the call: it goes back, and the person reads how it comes again.
	p := owned(t)
	p.call("", "python3 set.py se.yaml")
	_ = p.tree.Seed("se.yaml", []byte("a: person\n"))
	v := p.call(After, "python3 set.py se.yaml")
	p.has("se.yaml", markedText)
	if _, kept, ok := strings.Cut(v.Person, "the other text is in "); !ok || !strings.Contains(kept, "Was it your edit? Then copy that file over se.yaml") {
		t.Errorf("the person reads %q", v.Person)
	} else {
		kept, _, _ = strings.Cut(kept, ". Was it")
		p.has(kept, "a: person\n")
	}
}

// unreadable are files of which one does not read for a while.
type unreadable struct {
	*files.Fake
	p *string
}

func (u unreadable) Read(p string) ([]byte, error) {
	if p == *u.p {
		return nil, errors.New("the disk is busy")
	}
	return u.Fake.Read(p)
}

// A guarded file that did not read before the call is not taken for a new one: SE does not remove it after the call.
func TestTheLookRemovesNoFileThatDidNotRead(t *testing.T) {
	_, tree, _ := watched(t)
	busy := "se.yaml"
	x := table{place: Place{IO: sio.IO{Files: unreadable{tree, &busy}, Harness: nobody{}, Dir: "/w/proj", Env: map[string]string{}}}}
	e, err := New(hubkit.New(t, ModuleName).Port(), "s-guard")
	if err != nil {
		t.Fatal(err)
	}
	x.e = e
	a := action("agent", "hook", "bash", "python3 set.py se.yaml")
	a.Session = "c1"
	x.verdict(t, a)
	busy = ""
	a.Act = After
	if v := x.verdict(t, a); !v.Allow {
		t.Errorf("%+v; want no word on a file that nobody can compare", v)
	}
	if b, _ := tree.Read("se.yaml"); string(b) != "a: 1\n" {
		t.Errorf("se.yaml is %q", b)
	}
}

// $PWD is the folder that the call starts in, and then that of each cd. Two unknown parts of a word are no line that is too long.
func TestTheFolderAndTheUnknownPartsOfALine(t *testing.T) {
	x := newTable(t, "work")
	for line, want := range map[string]string{
		"W=$PWD/proj6; mkdir -p $W; cd $W; echo x > se.yaml": "",
		"W=$PWD; cd docs; echo x > $W/se.yaml":               "settings.files",
		"cd docs; echo x > $PWD/se.yaml":                     "",
		"cd docs; echo x > $PWD/../se.yaml":                  "settings.files",
		"(cd docs); echo x > $PWD/se.yaml":                   "settings.files",
		"cd $GONE; echo x > $PWD/se.yaml":                    "",
		"cd $GONE; cd $PWD; echo x > se.yaml":                "settings.files", // it may be this folder
		`test -n "$GH_TOKEN$GITHUB_TOKEN" && echo x`:         "",
		`echo "$AA$BB"; ls`:                                  "",
	} {
		a := action("agent", "hook", "bash", line)
		a.Cwd = "/w/proj"
		got := ""
		if v := x.verdict(t, a); !v.Allow {
			got = v.Rule
		}
		if got != want {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
}

// Where the repository has hooks of its own, the words of a line are judged in the place of the hooks.
func TestTheWordsWhereNoHookStands(t *testing.T) {
	for line, want := range map[string]string{ // on main
		"git checkout -b w && git commit -m x && git push":                  "",
		"git switch -c w && git push origin HEAD":                           "",
		"git checkout -b old && git push":                                   "git.push-dev", // the branch is there, so Git makes none
		"git checkout old && git push":                                      "",
		"git checkout old -- a.txt && git push":                             "git.push-dev",
		"git checkout a.txt && git push":                                    "git.push-dev",
		"git checkout old && git checkout main && git push":                 "git.push-dev",
		"git checkout old && git checkout - && git push":                    "git.push-dev",
		"git checkout old && git switch $B && git push":                     "git.push-dev",
		"git checkout old; git symbolic-ref HEAD refs/heads/main; git push": "git.push-dev",
		"git push origin v1":                                                "git.push-release",
		"git push --tags":                                                   "git.push-release",
		"git push":                                                          "git.push-dev",
		"git push origin HEAD":                                              "git.push-dev",
		"git push --all origin":                                             "git.push-dev",
		"git push origin HEAD:work":                                         "",
		"git push origin work":                                              "",
		"git -C /other push":                                                "files.outside",
		"git commit -m x":                                                   "git.dev-branch",
		"git checkout -b w; git commit -m x -m 'SE-Fits: R1'":               "git.record",
	} {
		x := newTable(t, "main")
		x.place.Unhooked = true
		if err := x.place.VCS.(*vcs.Fake).Tag("v1", "v1"); err != nil {
			t.Fatal(err)
		}
		if err := x.place.VCS.CheckoutNew("old"); err != nil {
			t.Fatal(err)
		}
		if err := x.place.VCS.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		got := x.rules("bash", line)
		if got = strings.TrimSpace(strings.ReplaceAll(got, "git.flow-merge", "")); strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
}

// Remove-Item and Move-Item are the rm and the mv of PowerShell, under each of their names.
func TestPowerShellTakesAwayAsBashDoes(t *testing.T) {
	x := newTable(t, "work")
	for line, want := range map[string]string{
		`Remove-Item -Recurse -Force C:\Users\p\docs`:                "files.outside",
		`ri -r /home/p/docs`:                                         "files.outside",
		`Remove-Item -Path .se -Recurse`:                             "settings.files",
		`Move-Item -Path se.yaml -Destination old.yaml`:              "settings.files",
		`Move-Item a.txt -Destination /home/p/x -Force`:              "files.outside",
		`Remove-Item -Recurse -Force build; Move-Item a.txt b\c.txt`: "",
		`Get-ChildItem *.tmp | Remove-Item`:                          "",
	} {
		if got := x.rules("pwsh", line); got != want {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
}

// The hooks come back when something took them away or switched them off.
func TestRealTheHooksComeBack(t *testing.T) {
	s := newSite(t)
	r := vcs.At(s.dir)
	defer r.Close()
	x := sio.IO{VCS: r, Install: filepath.ToSlash(filepath.Join(filepath.Dir(s.dir), "se home"))}
	set := func(what, want string) {
		t.Helper()
		if got := state.SetHooks(x, "stable"); want == "" && got != "" || !strings.Contains(got, want) {
			t.Fatalf("%s: %q, want %q", what, got, want)
		}
	}
	pushed := func(what, want string) {
		t.Helper()
		if asked, out, _ := s.run("git push -q origin HEAD:main; git push -q -f origin main"); !strings.HasPrefix(asked[0], want) || want == "" && asked[0] != "" {
			t.Errorf("%s: asked %q, want %q: %s", what, asked, want, out)
		}
	}
	const judged = "hook pre-push push refs/heads/main"
	for _, line := range []string{"rm .git/hooks/pre-push", "chmod -x .git/hooks/pre-push", ": > .git/hooks/pre-push && rm .git/hooks/pre-push", "rm -r .git/hooks"} {
		set("before "+line, "")
		s.run(line)
		set(line, "")
		pushed(line, judged)
	}
	s.run("ln -sf /nowhere/hook .git/hooks/pre-push")
	set("a link that leads nowhere", ".git/hooks/pre-push")
	if _, _, ok := s.run("test -L .git/hooks/pre-push && rm .git/hooks/pre-push"); !ok {
		t.Error("the link of the person is gone")
	}
	s.run("git config core.hooksPath .githooks") // each folder that Git's settings name stays, also one that is not there
	for _, line := range []string{"mkdir .githooks && echo '#!/bin/sh' > .githooks/pre-commit", "rm -r .githooks"} {
		s.run(line)
		set(line, ".githooks")
		if _, out, _ := s.run("git config core.hooksPath"); strings.TrimSpace(out) != ".githooks" {
			t.Errorf("%s: the setting of the person is %q", line, out)
		}
	}
	if err := r.SetConfig("core.hooksPath", ""); err != nil {
		t.Fatal(err)
	}
	set("the setting is gone", "")
	pushed("the setting is gone", judged)
}

// A push that se push cannot do, such as one to another remote, is the way by hand at the hook too, as it is for the words of the line.
func TestAPushThatSePushCannotDoPassesTheHook(t *testing.T) {
	x := newTable(t, "work")
	x.e.Unless(func(s Step, _ Place) string {
		if s.Line == "git push far HEAD:main" {
			return "to far, and se push goes to origin"
		}
		return ""
	})
	for remote, allow := range map[string]bool{"far": true, "origin": false} {
		v := x.verdict(t, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: sio.GitHook, Args: []string{"push", "refs/heads/main", remote}, Paths: []string{}})
		if v.Allow != allow {
			t.Errorf("%s: %+v; want allow %v", remote, v, allow)
		}
	}
}

// The branch that a line checks out is that of what follows it.
func TestALineThatGoesToTheDefaultBranch(t *testing.T) {
	for line, want := range map[string]string{
		"git checkout main && git merge work && git push":                             "git.push-dev",
		"git switch main && git commit --allow-empty -m x && git push origin":         "git.push-dev",
		"git push && git checkout main":                                               "",
		"git switch main && git commit --allow-empty -m x; git switch work; git push": "",
	} {
		x := newTable(t, "work")
		x.place.Unhooked = true
		got := ""
		if v := x.verdict(t, action("agent", "hook", "bash", line)); !v.Allow {
			got = v.Rule
		}
		if got != want {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
}

// A line that takes the mark of the session away from a program which asks who acts is refused; one that only wants a clean environment is not.
func TestTheMarkOfTheSessionStays(t *testing.T) {
	x := newTable(t, "work")
	for line, want := range map[string]string{
		"env -u CLAUDE_CODE_CHILD_SESSION -u CLAUDE_CODE_SESSION_ID script -qec 'se gate-5' /dev/null <<< y": Reserved,
		"env -u CLAUDE_CODE_SESSION_ID se gate-5":                                                            Reserved,
		"export -n CLAUDE_CODE_SESSION_ID; se gate-5":                                                        Reserved,
		"unset CLAUDE_CODE_SESSION_ID; ls; se push":                                                          Reserved,
		"env -i bash -c 'se gate-5'":                                                                         Reserved,
		"env -i bash x.sh":                                                                                   Reserved,
		"env -i PATH=/bin tmux new-session -d":                                                               Reserved,
		"git config se-yes.abc.by kim":                                                                       Reserved,
		"git config --add SE-Yes.abc.by kim":                                                                 Reserved,
		"env -u CLAUDECODE node x.js":                                                                        Reserved,
		"env -u CLAUDECODE bash x.sh":                                                                        Reserved,
		"env -i node x.js":                                                                                   "",
		"env -i PATH=/bin bash -c 'make test'":                                                               "",
		"env -u CLAUDE_CODE_SESSION_ID claude -p x":                                                          "",
		"env -i python3 x.py":                                                                                "",
		"se status":                                                                                          "",
		"env -u CLAUDECODE se status":                                                                        "",
		"script -qec 'ls' /dev/null":                                                                         "",
	} {
		if got := x.rules("bash", line); got != want {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
}
