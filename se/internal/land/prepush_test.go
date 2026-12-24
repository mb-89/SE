package land

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/io/vcs/gitwords"
	"se/internal/state"
)

// lineTo gives the line of Git's hook for a push of what is checked out to the branch, which the remote has at far.
func lineTo(t *testing.T, x sio.IO, branch, far string) string {
	t.Helper()
	head, err := x.VCS.Head("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return "refs/heads/x " + head.ID + " refs/heads/" + branch + " " + far + "\n"
}

// asked is se pre-push with the lines of Git's hook.
func asked(x sio.IO, lines string) cli.Answer {
	return PrePush(x, schema(), []string{"origin", "--refs", "-"}, strings.NewReader(lines))
}

// F26.d: a push by hand to the default branch is refused while an error is open, with the counts.
func TestOpenErrorRefusedWithCounts(t *testing.T) {
	x, _, _ := world(t)
	broken := api.Finding{Rule: "chk-034", Path: "a.md", Line: 1, Severity: "error", Cause: "TestA failed", Remedy: "fix it, then se test"}
	given(t, x, broken, api.Finding{Rule: "chk-041", Path: "x", Severity: "critical", Cause: "SE failed", Remedy: "again"})
	a := asked(x, lineTo(t, x, "main", none))
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "the push to main stops: 1 error;") || !strings.Contains(a.Note.Cause, "TestA failed") {
		t.Errorf("%+v", a)
	}
	if b := PrePush(x, schema(), nil, nil); b.Kind != cli.Refusal || !strings.Contains(b.Note.Cause, "1 error") { // by hand, with no lines
		t.Errorf("by hand: %+v", b)
	}
	given(t, x, api.Closed("chk-034", "a.md"))
	if a := asked(x, lineTo(t, x, "main", none)); a.Kind != cli.Done || a.Result != "" || len(a.Warnings) > 0 {
		t.Errorf("nothing open: %+v", a)
	}
	if b := PrePush(x, schema(), nil, nil); b.Kind != cli.Done || b.Result != "a push of this commit to main may go" {
		t.Errorf("by hand, nothing open: %+v", b)
	}
}

// F26.a: a warning stops no push to the default branch. It stops one to the release branch.
func TestWarningPassesDev(t *testing.T) {
	x, _, _ := world(t)
	given(t, x, api.Finding{Rule: "chk-042", Path: "a.md", Severity: "warning", Cause: "tests not run", Remedy: "se test"})
	if a := asked(x, lineTo(t, x, "main", none)); a.Kind != cli.Done || len(a.Warnings) > 0 {
		t.Errorf("main: %+v", a)
	}
	if a := asked(x, lineTo(t, x, "release", none)); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "1 warning") {
		t.Errorf("release: %+v", a)
	}
}

// F26.a, F44.d: a requirement that does not fit its form stops the push that holds it, of each kind and to each of the two branches.
func TestAWrongRequirementStopsThePush(t *testing.T) {
	x, tree, g := world(t)
	x = withIndex(t, x)
	const good = "---\nid: F1\ntitle: One\ntemplate: requirement\nstatement: SE shall do it.\nfacets: [{verification: {methods: [test], pass: Test}}]\nstatus: done\nkind: functional\nphases: [\"5a\"]\nwhy: So\ntraces: [every]\n---\n"
	put(t, tree, g, "docs/F1.md", strings.Replace(good, "title: One\n", "title: One\ncolour: red\n", 1))
	for name, a := range map[string]cli.Answer{"se push": Push(x, schema(), ""), "to main": asked(x, lineTo(t, x, "main", none)), "to release": asked(x, lineTo(t, x, "release", none))} {
		said := a.Note.Cause
		for _, n := range a.Each { // the release branch has a warning more
			said += "\n" + n.Cause
		}
		if a.Kind != cli.Refusal || !strings.Contains(said, "itm-006") || !strings.Contains(said, "docs/F1.md:4") {
			t.Errorf("%s: %+v", name, a)
		}
	}
	put(t, tree, g, "docs/F1.md", good)
	if a := asked(x, lineTo(t, x, "main", none)); a.Kind != cli.Done {
		t.Errorf("repaired: %+v", a)
	}
}

// What needs no verdict goes with no word, also while an error is open.
func TestOtherBranchAsksNothing(t *testing.T) {
	x, _, _ := world(t)
	given(t, x, api.Finding{Rule: "chk-034", Path: "a.md", Severity: "error", Cause: "TestA failed", Remedy: "fix it"})
	tag := strings.Replace(lineTo(t, x, "v1", none), "refs/heads/v1", "refs/tags/main", 1)
	for name, lines := range map[string]string{"a work branch": lineTo(t, x, "work", none), "a tag": tag, "nothing to push": "",
		"a delete": "(delete) " + none + " refs/heads/main 1234\n"} {
		if a := asked(x, lines); a.Kind != cli.Done || a.Result != "" || len(a.Warnings) > 0 {
			t.Errorf("%s: %+v", name, a)
		}
	}
	if a := asked(x, "refs/heads/main 123\n"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "refs/heads/main 123") {
		t.Errorf("a line that is none of Git's: %+v", a)
	}
}

// SE looks at the files in the folder: a push of anything else is refused, not passed as checked.
func TestNotCheckedOutIsRefused(t *testing.T) {
	x, tree, g := world(t)
	line := lineTo(t, x, "main", none)
	_ = tree.Seed("a.md", []byte("changed\n"))
	if a := asked(x, line); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "not committed (a.md)") {
		t.Errorf("an uncommitted change: %+v", a)
	}
	if _, err := g.CommitAll("more", false); err != nil {
		t.Fatal(err)
	}
	if a := asked(x, line); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "another commit is checked out") {
		t.Errorf("an older commit: %+v", a)
	}
}

// A SE that cannot give a verdict keeps nobody from a push: it says so.
func TestNoVerdictPassesUnchecked(t *testing.T) {
	x, _, _ := world(t)
	line := lineTo(t, x, "main", none)
	x.VCS = noChange{x.VCS}
	a := asked(x, line)
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "goes unchecked") {
		t.Errorf("%+v", a)
	}
}

// Git's hook gives a line for each branch of a push. A warning on one, as of a project with code and no modules.yaml, leaves the next one
// to be judged.
func TestAWarningOnOneBranchEndsNoPush(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("a.py", []byte("x = 1\n"))
	if _, err := g.Commit("code", nil, []string{"a.py"}); err != nil {
		t.Fatal(err)
	}
	line := lineTo(t, x, "main", none)
	if a := asked(x, line); a.Kind != cli.Done || len(a.Warnings) == 0 {
		t.Fatalf("one branch: %+v; want a warning", a)
	}
	x.Home = ""
	_ = tree.Seed(".se/private.local", []byte("Jane Roe\n"))
	g.InitBare("https://github.com/o/r.git")
	if err := g.AddRemote("origin", "https://github.com/o/r.git"); err != nil {
		t.Fatal(err)
	}
	if err := g.Tag("v1", "for Jane Roe"); err != nil {
		t.Fatal(err)
	}
	tag := strings.Replace(strings.Replace(line, "refs/heads/x", "refs/tags/v1", 1), "refs/heads/main", "refs/tags/v1", 1)
	if a := asked(x, line+tag); a.Kind != cli.Refusal || a.Note.ID == nil {
		t.Errorf("the tag after it holds a private text: %+v", a)
	}
}

// A line with no verdict ends nothing: what stops the push can be on the next one.
//
// serves: F26.d, F54.d
func TestALineWithNoVerdictLeavesTheNextOne(t *testing.T) {
	x, tree, g := world(t)
	line := lineTo(t, x, "main", none)
	x.Home = ""
	_ = tree.Seed(".se/private.local", []byte("Jane Roe\n"))
	g.InitBare("https://github.com/o/r.git")
	if err := errors.Join(g.AddRemote("origin", "https://github.com/o/r.git"), g.Tag("v1", "for Jane Roe")); err != nil {
		t.Fatal(err)
	}
	tag := strings.NewReplacer("refs/heads/x", "refs/tags/v1", "refs/heads/main", "refs/tags/v1").Replace(line)
	x.VCS = noChange{x.VCS}
	if a := asked(x, line+tag); a.Kind != cli.Refusal || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "goes unchecked") {
		t.Errorf("%+v", a)
	}
}

// The hook of SE knows a refusal by its own exit code, for a program that breaks can end with the one of any other refusal.
//
// serves: F26.d
func TestTheHookKnowsARefusalFromABreak(t *testing.T) {
	x, _, _ := world(t)
	given(t, x, api.Finding{Rule: "chk-034", Path: "a.md", Severity: "error", Cause: "TestA failed", Remedy: "fix it"})
	for _, c := range []struct {
		branch string
		hook   []string
		code   int
	}{{"main", []string{"--hook"}, HookRefusal}, {"main", nil, 2}, {"work", []string{"--hook"}, 0}} {
		a := PrePush(x, schema(), append([]string{"origin", "--refs", "-"}, c.hook...), strings.NewReader(lineTo(t, x, c.branch, none)))
		var out, errs strings.Builder
		if code := a.Write("pre-push", &out, &errs); code != c.code {
			t.Errorf("%s %v: exit %d; want %d: %s", c.branch, c.hook, code, c.code, errs.String())
		}
	}
}

// noChange is a Git that cannot say what changed.
type noChange struct{ sio.VersionControl }

func (noChange) Changed(string) ([]string, error) { return nil, gitwords.ErrNoRepo }

// F54.d: a push by hand to a public host is read for private data, on each branch and tag. A host that the private list names is
// not public, and a list that cannot be read stops the push.
func TestSeededPushByHandRefused(t *testing.T) {
	const far = "https://github.com/o/r.git"
	for _, c := range []struct {
		list, text, tag string
		want            cli.Kind
	}{
		{"Jane Roe\n", "Ask Jane Roe.\n", "", cli.Refusal},
		{"Jane Roe\n", "Ask the team.\n", "", cli.Done},
		{"Jane Roe\n", "Ask the team.\n", "for Jane Roe", cli.Refusal},
		{"Jane Roe\nhost:github\\.com\n", "Ask Jane Roe.\n", "", cli.Done},
		{"Jane (Roe\n", "Ask the team.\n", "", cli.Refusal},
	} {
		x, tree, g := world(t)
		x.Home = "" // the list is then beside the settings of the project
		_ = tree.Seed(".se/private.local", []byte(c.list))
		g.InitBare(far)
		if err := g.AddRemote("origin", far); err != nil {
			t.Fatal(err)
		}
		if err := g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		_ = tree.Seed("notes/b.md", []byte(c.text))
		if _, err := g.Commit("work: ask", nil, []string{"notes/b.md"}); err != nil {
			t.Fatal(err)
		}
		line := lineTo(t, x, "work", none)
		if c.tag != "" {
			if err := g.Tag("v1", c.tag); err != nil {
				t.Fatal(err)
			}
			line = strings.NewReplacer("refs/heads/x", "refs/tags/v1", "refs/heads/work", "refs/tags/v1").Replace(line)
		}
		a := asked(x, line)
		if a.Kind != c.want || strings.Contains(a.Note.Cause, "Roe") || c.want == cli.Refusal && !strings.Contains(a.Note.Remedy, "git push") {
			t.Errorf("list %q, text %q, tag %q: %+v", c.list, c.text, c.tag, a)
		}
		if a := asked(x, "(delete) "+none+" refs/heads/work 1234\n"); a.Kind != cli.Done { // it sends nothing
			t.Errorf("a delete: %+v", a)
		}
	}
}

// A person who is refused hears the word that goes past it, also of a commit that is not checked out. An agent never hears it, and a push
// that goes names it to nobody.
//
// serves: F26.d
func TestOnlyAPersonHearsTheWordThatGoesPast(t *testing.T) {
	const word = "git push --no-verify"
	broken := api.Finding{Rule: "chk-034", Path: "a.md", Line: 1, Severity: "error", Cause: "TestA failed", Remedy: "fix it, then se test"}
	for name, c := range map[string]struct {
		env   map[string]string
		error bool
		kind  cli.Kind
		hears bool
	}{
		"a person":                           {nil, true, cli.Refusal, true},
		"an agent":                           {map[string]string{"SE_CHAT": "c1"}, true, cli.Refusal, false},
		"a script in a session":              {map[string]string{"CLAUDE_CODE_SESSION_ID": "s"}, true, cli.Refusal, false},
		"a person, and nothing is open":      {nil, false, cli.Done, false},
		"an agent, and nothing stops a push": {map[string]string{"SE_CHAT": "c1"}, false, cli.Done, false},
	} {
		x, _, _ := world(t)
		if c.error {
			given(t, x, broken)
		}
		x.Env = c.env
		if a := asked(x, lineTo(t, x, "main", none)); a.Kind != c.kind || strings.Contains(a.Note.Cause+a.Note.Remedy+a.Result, word) != c.hears {
			t.Errorf("%s: %+v", name, a)
		}
	}
}

// An SE that breaks on the way stops no push: it says that the push goes unchecked.
//
// serves: F26.d
func TestABrokenSEStopsNoPush(t *testing.T) {
	x, _, _ := world(t)
	line := lineTo(t, x, "main", none)
	x.VCS = breaks{x.VCS}
	if a := asked(x, line); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "SE broke: no such branch") {
		t.Errorf("%+v", a)
	}
}

// breaks is a Git with a fault of SE in it.
type breaks struct{ sio.VersionControl }

func (breaks) DefaultBranch() (string, string, error) { panic("no such branch") }

// The hook of SE asks the check by itself. A person who switched it off switches it on again. A clone with hooks of its own stays as it is.
func TestTheHookIsSwitchedOnAgainByAPerson(t *testing.T) {
	x, _, g := world(t)
	x.Install = "/se"
	if err := g.SetConfig(OnKey, "false"); err != nil {
		t.Fatal(err)
	}
	if a := PrePush(x, schema(), []string{"--on"}, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "Off: git config se.pre-push false") || g.Config(OnKey) != "true" || !strings.Contains(g.Config("hook.pre-push"), OnKey) {
		t.Errorf("%+v", a)
	}
	if a := PrePush(x, schema(), []string{"--on"}, nil); a.Kind != cli.Done || strings.Contains(a.Result, "wrote") {
		t.Errorf("again: %+v", a)
	}
	for _, own := range []string{"core.hooksPath", "hook.pre-push"} {
		x, _, g = world(t)
		x.Install = "/se"
		if err := g.SetConfig(own, "#!/bin/sh\nmake lint\n"); err != nil {
			t.Fatal(err)
		}
		if a := PrePush(x, schema(), []string{"--on"}, nil); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "se pre-push") || g.Config(OnKey) != "" || g.Config(own) != "#!/bin/sh\nmake lint\n" {
			t.Errorf("%s of its own: %+v", own, a)
		}
	}
}

// F10.b: a file of the installed SE that changed after the start of the session is found at the push.
func TestMachineryBeforeThePush(t *testing.T) {
	x, tree, _ := world(t)
	x.Install = "/se"
	lock := `{"format": "apm-lock/1", "se": "7.2.0", "components": {}, "files": {"bin/se": "5891b5b522d5df086d0ff0b110fbd9d21bb4fc7163af34d08286a2e846f6be03"}}`
	_, _ = tree.Seed("/se/apm.lock", []byte(lock)), tree.Seed("/se/bin/se", []byte("hello\n"))
	if a := asked(x, lineTo(t, x, "main", none)); a.Kind != cli.Done {
		t.Fatalf("as installed: %+v", a)
	}
	_ = tree.Seed("/se/bin/se", []byte("another\n"))
	for name, a := range map[string]cli.Answer{"se pre-push": asked(x, lineTo(t, x, "main", none)), "se push": Push(x, schema(), "")} {
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "bin/se") {
			t.Errorf("%s: %+v", name, a)
		}
	}
	_ = tree.Seed("/se/bin/se", []byte("hello\n"))
	if a := asked(x, lineTo(t, x, "main", none)); a.Kind != cli.Done {
		t.Errorf("repaired: %+v", a)
	}
}

// F26.d: Git itself runs the hook, and nobody switches it on. A refusal of se (HookRefusal) stops the push of a person and of an agent; a
// fault of se, a missing se, SE's own push, the word --no-verify and the switch false do not. The lines of Git reach se.
func TestHookOfARealPush(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	dir := t.TempDir()
	proj, bin := filepath.Join(dir, "proj"), filepath.Join(dir, "home", "bin")
	run := func(env []string, name string, args ...string) (string, error) {
		c := exec.Command(name, args...)
		c.Dir = proj
		c.Env = append(append(os.Environ(), "CLAUDE_CODE_SESSION_ID=", "CLAUDE_CODE_CHILD_SESSION=", "GIT_AUTHOR_NAME=x", "GIT_AUTHOR_EMAIL=x@example.com", "GIT_COMMITTER_NAME=x", "GIT_COMMITTER_EMAIL=x@example.com"), env...)
		b, err := c.CombinedOutput()
		return string(b), err
	}
	for _, d := range []string{proj, bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range [][]string{{"init", "-q", "-b", "main"}, {"init", "-q", "--bare", "../far.git"}, {"remote", "add", "origin", "../far.git"}, {"commit", "-q", "--allow-empty", "-m", "one"}} {
		if out, err := run(nil, "git", c...); err != nil {
			t.Fatalf("git %v: %s", c, out)
		}
	}
	r := vcs.At(proj)
	said := filepath.ToSlash(filepath.Join(dir, "said")) // sh takes a backslash away
	answers := func(code string) {                       // the exit code of se
		text := "#!/bin/sh\necho \"$@\" > '" + said + "'\ncat >> '" + said + "'\necho 'se: refused' >&2\nexit " + code + "\n"
		if err := os.WriteFile(filepath.Join(bin, "se"), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	answers("4")
	x := sio.IO{VCS: r, Install: filepath.ToSlash(filepath.Dir(bin))}
	if missing := state.SetHooks(x, "release"); missing != "" {
		t.Fatal(missing)
	}
	for _, off := range []string{"false", "no", "0"} {
		if out, err := run(nil, "git", "-c", OnKey+"="+off, "push", "-q", "origin", "main:off"+off); err != nil {
			t.Errorf("switched off with %s: %s", off, out)
		}
	}
	if out, err := run(nil, "git", "push", "-q", "--no-verify", "origin", "main:past"); err != nil {
		t.Errorf("past it: %s", out)
	}
	for _, on := range []string{"true", "a slip"} {
		if out, err := run(nil, "git", "-c", OnKey+"="+on, "push", "-q", "origin", "main"); err == nil || !strings.Contains(out, "se: refused") {
			t.Errorf("a refusal, with the switch at %q: %v %s", on, err, out)
		}
	}
	if out, err := run(nil, "git", "push", "-q", "origin", "main"); err == nil || !strings.Contains(out, "se: refused") {
		t.Errorf("a refusal: %v %s", err, out)
	}
	told, _ := os.ReadFile(said)
	if !strings.HasPrefix(string(told), "pre-push origin --refs - --hook\nrefs/heads/main ") || !strings.Contains(string(told), " refs/heads/main "+none) {
		t.Errorf("se got %q", told)
	}
	if out, err := run([]string{"SE_PUSH=1"}, "git", "push", "-q", "origin", "main:own"); err != nil {
		t.Errorf("SE's own push: %s", out)
	}
	if err := r.Push("origin", "main:refs/heads/own2"); err != nil {
		t.Errorf("a push through the port of SE: %v", err)
	}
	for _, code := range []string{"1", "2"} { // SE's own failure, and a program that broke
		answers(code)
		if out, err := run(nil, "git", "push", "-q", "origin", "main:broken"+code); err != nil || !strings.Contains(out, "goes unchecked") {
			t.Errorf("a fault of se, %s: %v %s", code, err, out)
		}
	}
	if err := os.Remove(filepath.Join(bin, "se")); err != nil {
		t.Fatal(err)
	}
	if out, err := run(nil, "git", "push", "-q", "origin", "main:without"); err != nil || !strings.Contains(out, "goes unchecked") {
		t.Errorf("without se: %v %s", err, out)
	}
}

// The hook of SE stands where the one of Git LFS would, so it calls that one: with its words and with the lines of Git, for a push by hand and for
// SE's own, and only where the clone uses it. What Git LFS refuses stops the push, and what SE refuses never reaches it.
//
// serves: F26.d
func TestTheHookOfGitLFSRunsToo(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	dir := t.TempDir()
	proj, bin, home := filepath.Join(dir, "proj"), filepath.Join(dir, "path"), filepath.Join(dir, "home", "bin")
	run := func(line string) (string, error) {
		c := exec.Command("sh", "-c", line)
		c.Dir = proj
		c.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "CLAUDE_CODE_SESSION_ID=", "CLAUDE_CODE_CHILD_SESSION=",
			"GIT_AUTHOR_NAME=x", "GIT_AUTHOR_EMAIL=x@example.com", "GIT_COMMITTER_NAME=x", "GIT_COMMITTER_EMAIL=x@example.com")
		b, err := c.CombinedOutput()
		return string(b), err
	}
	said := filepath.Join(dir, "said")
	program := func(p, text string) {
		t.Helper()
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	lfs := func(code string) {
		program(filepath.Join(bin, "git-lfs"), "echo \"$@\" >> '"+filepath.ToSlash(said)+"'\n[ $1 != pre-push ] || cat >> '"+filepath.ToSlash(said)+"'\nexit "+code+"\n")
	}
	for _, d := range []string{proj, bin, home} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	program(filepath.Join(home, "se"), "cat > /dev/null\nexit 0\n")
	lfs("0")
	if out, err := run("git init -q -b main && git init -q --bare ../far.git && git remote add origin ../far.git && git commit -q --allow-empty -m one && git branch side && git commit -q --allow-empty -m two"); err != nil {
		t.Fatal(out)
	}
	if missing := state.SetHooks(sio.IO{VCS: vcs.At(proj), Install: filepath.ToSlash(filepath.Dir(home))}, "release"); missing != "" {
		t.Fatal(missing)
	}
	heard := func() string {
		b, _ := os.ReadFile(said)
		_ = os.Remove(said)
		return string(b)
	}
	step := func(line string, goes bool, want string) {
		t.Helper()
		out, err := run(line)
		if got := heard(); (err == nil) != goes || !strings.HasPrefix(got, want) || want == "" && got != "" {
			t.Errorf("%s: %v %s; git-lfs heard %q; want %q", line, err, out, got, want)
		}
	}
	step("git push -q origin main:a", true, "") // nobody uses it here
	if err := os.WriteFile(filepath.Join(proj, ".gitattributes"), []byte("*.bin filter=lfs diff=lfs merge=lfs -text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	step("git push -q origin main:b", true, "pre-push origin ../far.git\nrefs/heads/main ")
	step("SE_PUSH=1 git push -q origin main:c", true, "pre-push origin ../far.git\nrefs/heads/main ")
	step("git checkout -q side && git merge -q --ff-only main", true, "post-merge 0\n")
	lfs("2")
	step("git push -q origin main:d", false, "pre-push origin ../far.git\n")
	lfs("0")
	program(filepath.Join(home, "se"), "cat > /dev/null\nexit "+strconv.Itoa(HookRefusal)+"\n")
	step("git push -q origin main:e", false, "")
}
