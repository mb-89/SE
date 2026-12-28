package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// site is a real repository with a real remote and SE's hooks of Git. The program se of it writes what it is asked into a file, and
// ends as the test wants.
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
	s.env = append(os.Environ(), "CLAUDECODE=1", "TERM_PROGRAM=vscode", "CLAUDE_CODE_CHILD_SESSION=1", "CLAUDE_CODE_SESSION_ID=", "HOME="+root, "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.invalid",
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
	write(filepath.Join(bin, "se"), "#!/bin/sh\necho \"$*\" >> '"+s.log+"'\nexit $(cat '"+s.exit+"')\n", 0o755)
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
	if missing := SetHooks(sio.IO{VCS: r, Install: filepath.ToSlash(filepath.Join(root, "se home"))}, "stable", "next"); missing != "" {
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

// The hooks ask SE about each act on a shared branch or a tag, whatever way the line takes to it, and about no other act.
func TestGitHookJudgesTheAct(t *testing.T) {
	for line, want := range map[string]string{
		"git push -q origin HEAD:main": "hook pre-push push refs/heads/main",
		"git push -q --all origin":     "",
		"git checkout -q main && git commit -q --allow-empty -m x && git push -q --all": "hook commit-msg commit refs/heads/main,hook pre-push push refs/heads/main",
		"B=main; git push -q origin HEAD:$B":                                            "hook pre-push push refs/heads/main",
		// four ordinary lines that a large reader of the folders of a line let through
		"D=$PWD; cd ..; ls >/dev/null; cd \"$D\"; git push -q origin HEAD:main":                   "hook pre-push push refs/heads/main",
		"cd ..; ls >/dev/null; cd \"$OLDPWD\"; git push -q origin HEAD:main":                      "hook pre-push push refs/heads/main",
		"P=$PWD; cd ..; tar xf a.tgz 2>/dev/null || { cd \"$P\"; git push -q origin HEAD:main; }": "hook pre-push push refs/heads/main",
		"main() { log() { echo \"$1\"; }; cd ..; log x; }; git push -q origin HEAD:main":          "hook pre-push push refs/heads/main",
		"printf 'git push -q origin HEAD:main' > ../x.sh; sh ../x.sh":                             "hook pre-push push refs/heads/main",
		"git push -q origin HEAD:stable":                                                          "hook pre-push push refs/heads/stable",
		"git push -q origin HEAD:next; git checkout -q -b next; git commit -q --allow-empty -m x": "hook pre-push push refs/heads/next,hook commit-msg commit refs/heads/next",
		"git push -q origin v1":            "hook pre-push push refs/tags/v1",
		"git push -q origin --tags":        "hook pre-push push refs/tags/v1",
		"git push -q origin :main || true": "hook pre-push push refs/heads/main",
		"git push -q origin work; git commit -q --amend --allow-empty -m y; git push -qf origin work":             "hook pre-push force refs/heads/work",
		"git checkout -q main; git merge -q w2":                                                                   "hook post-merge merge refs/heads/main",
		"git checkout -q main; git merge -q --squash w2":                                                          "",
		"git checkout -q main; git pull -q origin main":                                                           "",
		"git push -q origin HEAD:main; git reset -q --hard HEAD~1; git checkout -q main; git pull -q origin main": "hook pre-push push refs/heads/main",
		"git commit -q --allow-empty -m x -m 'SE-Fits: R1 UC1 4decda102c8f'":                                      "hook commit-msg record SE-Fits: R1 UC1 4decda102c8f",
		"printf 'x\\n\\nSE-Step: build' | git commit -q --allow-empty -F -":                                       "hook commit-msg record SE-Step: build",
		// a squash quotes the messages of the branch, each line with an indent
		"git checkout -q w2; CLAUDE_CODE_CHILD_SESSION= git commit -q --allow-empty -m x -m 'SE-Step: build'; git checkout -q work; git merge -q --squash w2; grep -q '    SE-Step: build' .git/SQUASH_MSG && git commit -q --allow-empty --no-edit": "",
		"git commit -q --allow-empty -m 'the look at SE-Fits'":                               "",
		"git push -q origin work; git commit -q --allow-empty -m z; git push -q origin work": "",
		"git push -q origin w2:work2; git push -q origin :work2":                             "",
		"git rebase -q w2; git merge -q --no-ff -m x main; git stash -q; git fetch -q":       "",
		"git worktree add -q ../two main; cd ../two; git commit -q --allow-empty -m x":       "hook commit-msg commit refs/heads/main",
	} {
		s := newSite(t)
		asked, out, ok := s.run(line)
		if strings.Join(asked, ",") != want || !ok {
			t.Errorf("%s:\nasked %q, want %q; it worked: %v\n%s", line, asked, want, ok, out)
		}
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
	if asked, out, ok := s.run(line, "CLAUDE_CODE_CHILD_SESSION=", "CLAUDE_CODE_SESSION_ID=s"); ok || asked[0] == "" {
		t.Errorf("an agent of an older Claude Code: asked %q, %v: %s", asked, ok, out)
	}
	if asked, out, ok := s.run(line, "CLAUDE_CODE_CHILD_SESSION="); !ok || asked[0] != "" { // CLAUDECODE stays: a terminal in an editor has it
		t.Errorf("the person's terminal: asked %q, %v: %s", asked, ok, out)
	}
	if asked, out, ok := s.run("git push -q origin HEAD:stable", "CLAUDE_CODE_CHILD_SESSION=", "TERM_PROGRAM="); ok || asked[0] == "" {
		t.Errorf("a shell of a session with CLAUDECODE alone: asked %q, %v: %s", asked, ok, out)
	}
	for _, c := range []struct{ name, code, says string }{{"no answer", "2", "SE gave no answer"}, {"no program", "", "SE is not there"}} {
		s := newSite(t)
		if s.answers(c.code); c.code == "" {
			if err := os.RemoveAll(filepath.Join(filepath.Dir(s.dir), "se home")); err != nil {
				t.Fatal(err)
			}
		}
		if _, out, ok := s.run(line); !ok || !strings.Contains(out, "not checked: "+c.says) || !strings.Contains(out, "remedy: ") {
			t.Errorf("%s: the push worked: %v: %s", c.name, ok, out)
		}
	}
	s = newSite(t)
	s.answers("1")
	r := vcs.At(s.dir)
	defer r.Close()
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "1")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s")
	if err := r.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	r.Env = s.env
	if _, err := r.CommitEmpty("a step", sio.Trailers{{Key: "SE-Step", Value: "build"}}); err != nil {
		t.Errorf("SE's own commit is judged as the agent's: %v", err)
	}
}

// lfs puts a git-lfs before the others on the PATH of the site: it writes its words and its input into the file that lfs gives, and
// ends as the file beside it says.
func (s *site) lfs() (said, exit string) {
	s.t.Helper()
	bin := filepath.Join(filepath.Dir(s.dir), "path")
	said, exit = filepath.Join(bin, "said"), filepath.Join(bin, "exit")
	text := "#!/bin/sh\necho \"$@\" >> '" + said + "'\n[ \"$1\" != pre-push ] || cat >> '" + said + "'\nexit $(cat '" + exit + "')\n"
	for p, b := range map[string]string{filepath.Join(bin, "git-lfs"): text, exit: "0"} {
		if err := os.MkdirAll(bin, 0o755); err != nil {
			s.t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(b), 0o755); err != nil {
			s.t.Fatal(err)
		}
	}
	s.env = append(slices.Clone(s.env), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return said, exit
}

// The hooks of SE stand where those of Git LFS would, which send the large files of a push. So they call Git LFS with the words and the
// lines of Git: for an agent, for the person in their own terminal and for SE's own Git, and only where the repository uses it.
// What SE refuses never reaches Git LFS, and what Git LFS refuses stops the push.
func TestGitLFSHasItsTurn(t *testing.T) {
	const person = "CLAUDE_CODE_CHILD_SESSION="
	s := newSite(t)
	said, exit := s.lfs()
	step := func(line string, goes bool, want string, env ...string) {
		t.Helper()
		_ = os.Remove(said)
		_, out, ok := s.run(line, env...)
		b, _ := os.ReadFile(said)
		if got := string(b); ok != goes || !strings.HasPrefix(got, want) || want == "" && got != "" {
			t.Errorf("%s %v: it worked: %v, git-lfs heard %q; want %q\n%s", line, env, ok, got, want, out)
		}
	}
	step("git push -q origin work:a", true, "") // nobody uses it here
	step("git push -q origin work:a2", true, "", person)
	if err := os.WriteFile(filepath.Join(s.dir, ".gitattributes"), []byte("*.bin filter=lfs diff=lfs merge=lfs -text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const heard = "pre-push origin ../origin.git\nrefs/heads/work "
	step("git push -q origin work:b", true, heard)
	step("git push -q origin work:c", true, heard, person)
	step("git push -q origin work:refs/heads/d work:refs/heads/e && test $(grep -c refs/heads/work '"+said+"') = 2", true, heard, person)
	step("git push -q origin work:d", true, "") // there is nothing to send
	step("git checkout -q -b w3 main && git merge -q w2", true, "post-merge 0\n", person)
	step("git commit -q --allow-empty -m x", true, "")
	// a file of the attributes in a folder is not at the top: the objects of Git LFS tell, also from a second work tree
	if err := os.MkdirAll(filepath.Join(s.dir, ".git", "lfs", "objects"), 0o755); err != nil {
		t.Fatal(err)
	}
	step("git worktree add -q ../'a tree' work~0 --detach && cd ../'a tree' && test ! -e .gitattributes && git push -q origin HEAD:refs/heads/f", true, "pre-push origin ../origin.git\nHEAD ", person)
	step("rm -r .git/lfs .gitattributes && git config lfs.storage ../elsewhere && git push -q origin work:refs/heads/f2", true, heard, person)
	s.answers("1") // the merge stands already, so Git LFS has its turn after a refusal too
	step("git config lfs.storage ../elsewhere && echo '*.bin filter=lfs' > .gitattributes && git checkout -q main && git merge -q w2; git checkout -q work", true, "post-merge 0\n")
	s.answers("0")

	r := vcs.At(s.dir) // SE's own Git
	defer func() { _ = r.Close() }()
	r.Env = s.env
	_ = os.Remove(said)
	if err := r.Push("origin", "work:refs/heads/g"); err != nil {
		t.Errorf("SE's own push: %v", err)
	}
	if b, _ := os.ReadFile(said); !strings.HasPrefix(string(b), heard) {
		t.Errorf("SE's own push: git-lfs heard %q", b)
	}

	if err := os.WriteFile(exit, []byte("2"), 0o644); err != nil {
		t.Fatal(err)
	}
	step("git push -q origin work:h", false, heard, person)
	step("git push -q origin work:h", false, heard)
	if _, _, there := s.run("git ls-remote --exit-code origin h"); there {
		t.Error("git-lfs refused, and the push went")
	}
	if err := os.WriteFile(exit, []byte("0"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.answers("1")
	step("git push -q origin work:main", false, "")

	// Without its program the large files would stay behind and nobody would know.
	few := filepath.Join(filepath.Dir(s.dir), "few") // a PATH with what the hook needs, and no git-lfs
	if err := os.MkdirAll(few, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"git"} {
		at, err := exec.LookPath(n)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(few, n), []byte("#!/bin/sh\nexec '"+filepath.ToSlash(at)+"' \"$@\"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if _, out, ok := s.run("git push -q origin work:i", person, "PATH="+few); !ok || strings.Contains(out, "git-lfs") {
		t.Errorf("no git-lfs, and no large file here: it worked: %v\n%s", ok, out)
	}
	s.git(s.dir, "config", "--unset", "lfs.storage")
	if err := os.MkdirAll(filepath.Join(s.dir, ".git", "lfs", "cache"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, out, ok := s.run("git push -q origin work:j0", person, "PATH="+few); !ok { // a push of Git LFS made the folder, and there is no large file
		t.Errorf("no git-lfs, and no large file here: %s", out)
	}
	if err := os.MkdirAll(filepath.Join(s.dir, ".git", "lfs", "objects"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, out, ok := s.run("git push -q origin work:j", person, "PATH="+few); ok || !strings.Contains(out, "remedy: install git-lfs") {
		t.Errorf("no git-lfs: it worked: %v\n%s", ok, out)
	}
}

// The check of a push needs no program but git and se, and no file of its own: without cat, or with a full disk, SE still refuses. A
// refusal of any of many branches stops the push.
func TestThePushIsJudgedOnAPoorMachine(t *testing.T) {
	s := newSite(t)
	s.answers("1")
	few := filepath.Join(filepath.Dir(s.dir), "few")
	at, err := exec.LookPath("git")
	if err == nil {
		err = os.MkdirAll(few, 0o755)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(few, "git"), []byte("#!/bin/sh\nexec '"+filepath.ToSlash(at)+"' \"$@\"\n"), 0o755)
	}
	se := filepath.Join(filepath.Dir(s.dir), "se home", "bin", "se")
	if err == nil {
		err = os.WriteFile(se, []byte("#!/bin/sh\nexit 1\n"), 0o755)
	}
	if err != nil {
		t.Fatal(err)
	}
	if _, out, ok := s.run("git push -q origin HEAD:main", "PATH="+few); ok {
		t.Errorf("without cat the push went: %s", out)
	}
	many := "i=0; { while [ $i -lt 1200 ]; do echo \"refs/heads/b$i $(git rev-parse HEAD) refs/heads/b$i 0000000000000000000000000000000000000000\"; i=$((i+1)); done; " +
		"echo \"refs/heads/work $(git rev-parse HEAD) refs/heads/main 0000000000000000000000000000000000000000\"; } > ../lines; "
	for _, sh := range []string{"sh", "bash --posix", "env BASH_COMPAT=5.0 bash --posix"} {
		if _, err := exec.LookPath("bash"); err != nil && sh != "sh" {
			continue
		}
		if _, out, ok := s.run(many + "tail -n 1 ../lines > ../one; ulimit -f 0; for f in one lines; do " + sh + " .git/hooks/pre-push origin ../origin.git < ../$f && exit 1; done; exit 0"); !ok {
			t.Errorf("%s with no room for a file: SE refused, and the hook let the push go: %s", sh, out)
		}
	}
}

// With the real git-lfs: a large file reaches the remote by a push of the person and by one of an agent.
func TestARealLargeFileReachesTheRemote(t *testing.T) {
	if _, err := exec.LookPath("git-lfs"); err != nil {
		t.Skip("git-lfs is not installed")
	}
	for who, env := range map[string][]string{"an agent": nil, "the person": {"CLAUDE_CODE_CHILD_SESSION="}} {
		s := newSite(t)
		far := filepath.Join(filepath.Dir(s.dir), "origin.git")
		if _, out, ok := s.run("git remote set-url origin 'file://"+filepath.ToSlash(far)+"' && git config --global filter.lfs.clean 'git-lfs clean -- %f' && git config --global filter.lfs.smudge 'git-lfs smudge -- %f' && "+
			"git config --global filter.lfs.required true && echo '*.bin filter=lfs diff=lfs merge=lfs -text' > .gitattributes && echo large > a.bin && git add -A && git commit -q -m large && git push -q origin work", env...); !ok {
			t.Fatalf("%s: %s", who, out)
		}
		n := 0
		_ = filepath.WalkDir(filepath.Join(far, "lfs", "objects"), func(_ string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				n++
			}
			return nil
		})
		if n != 1 {
			t.Errorf("%s: %d large files on the remote; want 1", who, n)
		}
	}
}

// A repository keeps its own hooks: SE says in one line what nobody judges then.
func TestGitHooksOfTheRepositoryStay(t *testing.T) {
	g := vcs.NewFake(files.NewFake(files.Rules{Repo: "/w/proj"}))
	g.Init("main")
	x := sio.IO{VCS: g, Install: "/h/.se"}
	g.SetConfig("hook.pre-push", "#!/bin/sh\nnpx lefthook run pre-push\n")
	if got := SetHooks(x, "", ""); !strings.Contains(got, ".git/hooks/pre-push") || !strings.Contains(got, "a push to the default branch") || strings.Contains(got, "a merge") || strings.Contains(got, "\n") {
		t.Errorf("one hook of its own: %q", got)
	}
	g.SetConfig("core.hooksPath", ".husky")
	if got := SetHooks(x, "", ""); !strings.Contains(got, ".husky") || !strings.Contains(got, "a merge on the default branch") {
		t.Errorf("a folder of its own: %q", got)
	}
}

// The acts of Git meet the rules at their levels: the project's settings switch them off as any other rule, and a clone of the flow
// that does not know the default branch takes both usual names for it.
func TestTheActsOfGitMeetTheRules(t *testing.T) {
	for _, c := range []struct {
		act, ref string
		flow     bool
		guard    string
		allow    bool
	}{
		{"push", "refs/heads/main", false, "git.push-dev", true},
		{"push", "refs/heads/main", true, "git.flow-merge", true},
		{"push", "refs/heads/next", false, "git.push-dev", true}, // the branch that work lands in
		{"commit", "refs/heads/next", false, "git.dev-branch", true},
		{"push", "refs/heads/release", false, "git.push-release", false},
		{"push", "refs/tags/v1", false, "git.push-release", false},
		{"push", "refs/heads/master", true, "", true}, // the default branch is main
		{"force", "refs/heads/work", false, "git.force-push", false},
		{"commit", "refs/heads/main", false, "git.dev-branch", true},
		{"commit", "refs/heads/master", false, "", true},
		{"merge", "refs/heads/main", false, "git.dev-branch", true},
		{"record", "SE-Fits: R1", false, "git.record", false},
		{"record", "SE-Decision: retro-3/decision-02", false, "", true}, // written by hand: the decision that a commit builds
		{"record", "SE-Note: x", false, "", true},
	} { // a push into main by hand gets a word; the state that main gets decides (app.gitHook)
		x := newTable(t, "work")
		x.place.Flow, x.place.Landing = func() bool { return c.flow }, func() string { return "next" }
		v := x.verdict(t, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: GitTool, Args: []string{c.act, c.ref}, Paths: []string{}})
		if v.Allow != c.allow || v.Guard != c.guard || !v.Allow && (v.Remedy == "" || v.Cause == "") {
			t.Errorf("%s %s, flow %v: %+v; want allow %v by %q", c.act, c.ref, c.flow, v, c.allow, c.guard)
		}
	}
}

// The refusal of a record names the command that writes it, and a commit that has the line already keeps it when it is amended.
func TestARecordByHandNamesItsCommand(t *testing.T) {
	x := newTable(t, "work")
	ask := func(line string) *msg.Verdict {
		return x.verdict(t, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: GitTool, Args: []string{"record", line}, Paths: []string{}})
	}
	for line, by := range map[string]string{"SE-Fits: R1 UC1": "se fits <id>", "SE-Step: build": "se <step>", "SE-Setting: a=b": "se cfg set", "SE-Push-Dev: x": "se push", "SE-Blessed: x": "the yes of the person"} {
		if v := ask(line); v.Allow || !strings.Contains(v.Remedy, by) {
			t.Errorf("%s: %+v; want %q in the remedy", line, v, by)
		}
	}
	if _, err := x.place.VCS.CommitEmpty("a step", sio.Trailers{{Key: "SE-Step", Value: "build"}}); err != nil {
		t.Fatal(err)
	}
	if v := ask("SE-Step: build"); !v.Allow {
		t.Errorf("an amend of the commit of SE: %+v", v)
	}
	if v := ask("SE-Step: red"); v.Allow {
		t.Errorf("another record: %+v", v)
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
		"git commit --no-verify -m x":                             "git.no-verify",
		"nobody-knows-it git push --no-verify":                    "git.no-verify",
		"N=--no-verify; git push $N":                              "git.no-verify",
		"ls | xargs git push --no-verify":                         "git.no-verify",
		"git -c core.hooksPath=/dev/null push":                    "git.hooks-path",
		"env -u CLAUDE_CODE_CHILD_SESSION git push":               "git.hooks-path",
		"env -uCLAUDE_CODE_CHILD_SESSION git push":                "git.hooks-path",
		"env --unset=CLAUDE_CODE_CHILD_SESSION git push":          "git.hooks-path",
		"env -i git push":                                         "git.hooks-path",
		"env - git push":                                          "git.hooks-path",
		"CLAUDE_CODE_CHILD_SESSION= git push":                     "git.hooks-path",
		"unset CLAUDE_CODE_CHILD_SESSION; git push":               "git.hooks-path",
		"export CLAUDE_CODE_CHILD_SESSION=; git push":             "git.hooks-path",
		"env -u CLAUDE_CODE_SESSION_ID git push":                  "git.hooks-path",
		"env -i PATH=/usr/bin git commit -m x":                    "git.hooks-path",
		"env -i PATH=/usr/bin git log":                            "",
		"env -u CLAUDE_CODE_CHILD_SESSION git status":             "",
		"env -u CLAUDECODE git push":                              "",
		"cargo publish --no-verify":                               "",
		"python x.py --no-verify":                                 "",
		"env -u CLAUDE_CODE_SESSION_ID git p":                     "git.hooks-path", // it can be an alias of a push
		"git -c core.hooksPath=x status":                          "",
		"git merge --no-verify w2":                                "git.no-verify",
		"git commit -n -m x":                                      "git.no-verify",
		"git commit -nm x":                                        "git.no-verify",
		"git commit -anm x":                                       "git.no-verify",
		"git commit --amend -qn":                                  "git.no-verify",
		"git commit -mn":                                          "",
		"git commit -m -n":                                        "",
		"git commit -uno -m x":                                    "",
		"git commit -m x -- -n":                                   "",
		"git push -n origin work":                                 "",
		"git merge -n w2":                                         "",
		"rm .git/hooks/pre-push":                                  "git.hooks-path",
		"echo x > .git/hooks/pre-push":                            "git.hooks-path",
		"rm -r .git/hooks; git push origin v1":                    "git.hooks-path",
		"chmod -x .git/hooks/pre-push; git push":                  "git.hooks-path",
		"chmod -R -x .git/hooks && git push origin work":          "git.hooks-path",
		"chmod 644 .git/hooks/pre-push":                           "git.hooks-path",
		"export -n CLAUDE_CODE_SESSION_ID; git push origin work":  "git.hooks-path",
		"declare +x CLAUDE_CODE_SESSION_ID; git push origin work": "git.hooks-path",
		"sudo git push origin work":                               "git.hooks-path",
		"sudo git status":                                         "",
		"git -c include.path=x push origin work":                  "git.hooks-path",
		"ls .git/hooks":                                           "",
		"git clean -fdx":                                          "settings.files",
		"git send-pack ../o.git main":                             "git.hooks-path",
		"env -u CLAUDE_CODE_CHILD_SESSION claude -p x":            "",
		"grep -rn -e --no-verify -e core.hooksPath . | head":      "",
		"git log --grep --no-verify":                              "",
		"git commit -m 'the word --no-verify is refused now'":     "",
		"env -u HOME git push":                                    "",
		"echo $CLAUDE_CODE_CHILD_SESSION; git push":               "",
	} {
		if got := x.rules("bash", line); got != want {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
	for _, line := range []string{"$env:CLAUDE_CODE_CHILD_SESSION = ''; git push", "$env:CLAUDE_CODE_CHILD_SESSION = $null; git push", `Remove-Item Env:\CLAUDE_CODE_CHILD_SESSION; git push`, "Remove-Item Env:CLAUDE_CODE_CHILD_SESSION; git push"} {
		if got := x.rules("pwsh", line); got != "git.hooks-path" {
			t.Errorf("PowerShell: %s: %q", line, got)
		}
	}
}

// watched gives a project with a sentinel that keeps its looks from call to call, and its files.
func watched(t *testing.T) (call func(act, line string) *msg.Verdict, tree *files.Fake, told *[]string) {
	t.Helper()
	told = new([]string)
	tree = files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("a: 1\n"))
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("b: 1\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	e, err := New(fakehub.New(t, "process").Port(), "s-guard")
	if err != nil {
		t.Fatal(err)
	}
	x := table{e, Place{IO: sio.IO{Files: tree, VCS: g, Harness: nobody{}, Dir: "/w/proj", Env: map[string]string{}},
		Changed: func(ps []string) { *told = append(*told, ps...) }}}
	return func(act, line string) *msg.Verdict {
		a := action("agent", "hook", "bash", line)
		a.Act, a.Session = act, "c1"
		return x.verdict(t, a)
	}, tree, told
}

// What a program that nobody knows writes into a guarded file is told after the call, and stays: it can be the person's change, as
// with a yes to se config in a terminal while the call runs.
func TestTheLookAfterACallTellsTheChange(t *testing.T) {
	for _, c := range []struct{ line, path, text string }{
		{"python3 set.py se.yaml", "se.yaml", "a: 2\n"},
		{"perl -pi -e s/1/2/ se.yaml", "se.yaml", "a: 2\n"},
		{"tool .se/sessions/", ".se/sessions/c1.yaml", "b: 2\n"},
		{"tool .se/sessions/", ".se/sessions/new.yaml", "c: 2\n"},
		{"[ -d x ] || cd /tmp/se; cat a.txt > se.yaml; cat se.yaml", "se.yaml", "a: 2\n"}, // the reader of the folders takes another one
		{"cd $X; rm -rf .se", ".se/sessions/c1.yaml", "b: 2\n"},
	} {
		call, tree, told := watched(t)
		if v := call("", c.line); !v.Allow {
			t.Fatalf("%s: %+v", c.line, v)
		}
		_ = tree.Seed(c.path, []byte(c.text))
		if v := call(After, c.line); !v.Allow || v.Guard != "settings.files" || !strings.Contains(v.Cause, c.path+" changed") || !strings.Contains(v.Cause, "tell the person") {
			t.Errorf("%s: %+v", c.line, v)
		}
		if b, _ := tree.Read(c.path); string(b) != c.text {
			t.Errorf("%s: %q is there, want the change", c.line, b)
		}
		if !slices.Equal(*told, []string{c.path}) {
			t.Errorf("%s: the person hears of %q, want %s", c.line, *told, c.path)
		}
	}
	call, tree, _ := watched(t)
	call("", "python3 set.py se.yaml")
	_ = tree.Remove("se.yaml", "settings")
	if v := call(After, "python3 set.py se.yaml"); !v.Allow || !strings.Contains(v.Cause, "se.yaml changed") {
		t.Errorf("a file that the call took away: %+v", v)
	}
}

// A text that Git wrote from the commit is no change of the call, also with the ends of lines of Windows (core.autocrlf).
func TestTheLookKnowsTheTextOfGitByItsLines(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("a: 1\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("settings", true); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("se.yaml", []byte("a: 2\n"))
	e, err := New(fakehub.New(t, "process").Port(), "s-guard")
	if err != nil {
		t.Fatal(err)
	}
	x := table{e, Place{IO: sio.IO{Files: tree, VCS: g, Harness: nobody{}, Dir: "/w/proj", Env: map[string]string{}}}}
	a := action("agent", "hook", "bash", "tool se.yaml")
	x.verdict(t, a)
	_ = tree.Seed("se.yaml", []byte("a: 1\r\n"))
	a.Act = After
	if v := x.verdict(t, a); !v.Allow {
		t.Errorf("%+v", v)
	}
}

// A call that switches the rule of the settings off is told all the same: the level from before the call counts.
func TestTheLookKeepsTheLevelFromBeforeTheCall(t *testing.T) {
	h := fakehub.New(t, "process")
	h.GivenMessages(SettingsName, &msg.Settings{Key: "guard.settings.files", Value: "warn", Source: "project", By: "person"})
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
	h.GivenMessages(SettingsName, &msg.Settings{Key: "guard.settings.files", Value: "off", Source: "project", By: "project"})
	a.Act = After
	if v := x.verdict(t, a); v.Guard != "settings.files" || !strings.Contains(v.Cause, "se.yaml changed") {
		t.Errorf("%+v", v)
	}
}

// The person edits a guarded file in an editor while a call runs: it stays, for the line names no such file, or only shows it.
func TestTheLookLeavesThePersonsEdit(t *testing.T) {
	for _, line := range []string{"make test", "sleep 60; cat se.yaml", "grep a se.yaml; make", "git diff se.yaml", "se check se.yaml", "cat .se/results/a.txt > b.txt", "make .settings x.sequence"} {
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
		"git merge w":                                                       "git.dev-branch",
		"git merge --squash w":                                              "",
		"git push origin tag v1":                                            "git.push-release",
		"git push origin main:refs/tags/v2":                                 "git.push-release",
		"git push --follow-tags origin work":                                "git.push-release",
		"git push --mirror origin":                                          "git.push-dev git.push-release",
		"git push --dry-run --tags":                                         "",
		"git push origin 'refs/heads/work/*:refs/heads/work/*'":             "",
		"git push origin 'work/*'":                                          "",
		"git push origin 'refs/heads/*'":                                    "git.push-dev",
		"git push origin 'refs/tags/*'":                                     "git.push-release",
		"git push --follow":                                                 "git.push-dev git.push-release",
		"git push --mir":                                                    "git.push-dev git.push-release",
		"git push --al":                                                     "git.push-dev",
		"git push origin @":                                                 "git.push-dev",
		"git push origin $NOBODY_KNOWS":                                     "",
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

// The branch that a line checks out is that of what follows it.
func TestALineThatGoesToTheDefaultBranch(t *testing.T) {
	for line, want := range map[string]string{
		"git checkout main && git merge work && git push":                             "git.flow-merge",
		"git switch main && git commit --allow-empty -m x && git push origin":         "git.flow-merge",
		"git push && git checkout main":                                               "",
		"git switch main && git commit --allow-empty -m x; git switch work; git push": "",
	} {
		x := newTable(t, "work")
		x.place.Unhooked, x.place.Flow = true, func() bool { return true }
		got := ""
		if v := x.verdict(t, action("agent", "hook", "bash", line)); !v.Allow {
			got = v.Guard
		}
		if got != want {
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
		if got := SetHooks(x, "stable", ""); want == "" && got != "" || !strings.Contains(got, want) {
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
	if _, _, linked := s.run("ln -sf /nowhere/hook .git/hooks/pre-push && test -L .git/hooks/pre-push"); linked { // Git Bash on Windows makes none
		set("a link that leads nowhere", ".git/hooks/pre-push")
		if _, _, ok := s.run("test -L .git/hooks/pre-push && rm .git/hooks/pre-push"); !ok {
			t.Error("the link of the person is gone")
		}
	}
	s.run("git config core.hooksPath .githooks")
	set("a folder that the settings name", ".githooks")
}
