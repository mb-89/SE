package land

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/vcs"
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

// noChange is a Git that cannot say what changed.
type noChange struct{ sio.VersionControl }

func (noChange) Changed(string) ([]string, error) { return nil, vcs.ErrNoRepo }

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

// The hook is off until a person switches it on: then the project holds the script, and the clone names its folder. A clone
// with hooks of its own stays as it is.
func TestTheHookIsSwitchedOnByAPerson(t *testing.T) {
	x, tree, g := world(t)
	asked(x, lineTo(t, x, "main", none))
	if folder, _, _ := g.Hooks(); folder != "" {
		t.Fatalf("switched on by itself: %q", folder)
	}
	a := PrePush(x, schema(), []string{"--on"}, nil)
	b, _ := tree.Read(".githooks/pre-push")
	attr, _ := tree.Read(".gitattributes")
	if folder, _, _ := g.Hooks(); a.Kind != cli.Done || folder != ".githooks" || string(b) != hookScript || !strings.Contains(string(attr), ".githooks/* text eol=lf") ||
		!strings.Contains(a.Result, "wrote .githooks/pre-push, .gitattributes") {
		t.Errorf("%+v %q", a, folder)
	}
	if a := PrePush(x, schema(), []string{"--on"}, nil); a.Kind != cli.Done || strings.Contains(a.Result, "wrote") {
		t.Errorf("again: %+v", a)
	}
	for where, set := range map[string]func(){".git/hooks": func() { g.SetOwnHook() }, ".husky": func() { _ = g.SetHooks(".husky") }} {
		x, tree, g = world(t)
		set()
		was, _, _ := g.Hooks()
		if a := PrePush(x, schema(), []string{"--on"}, nil); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, " in "+where+":") || !strings.Contains(a.Note.Remedy, "se pre-push") {
			t.Errorf("a hook of its own: %+v", a)
		}
		if _, err := tree.Read(".githooks/pre-push"); err == nil {
			t.Error("the script was written beside the person's own hook")
		}
		if now, _, _ := g.Hooks(); now != was {
			t.Errorf("the folder of the hooks is %q now", now)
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

// The script in SE's own repository is the one that SE writes.
func TestTheScriptOfThisRepository(t *testing.T) {
	b, err := os.ReadFile("../../../.githooks/pre-push")
	if err != nil || string(b) != hookScript {
		t.Errorf("%v; remedy: copy se/internal/land/pre-push.sh to .githooks/pre-push", err)
	}
}

// F26.d: Git itself runs the script. A refusal of se (exit code 2) stops the push; a fault of se, a missing se, a se that is
// older than the script and SE's own push do not. The lines of Git reach se.
func TestHookOfARealPush(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	dir := t.TempDir()
	proj, bin := filepath.Join(dir, "proj"), filepath.Join(dir, "bin")
	run := func(env []string, name string, args ...string) (string, error) {
		c := exec.Command(name, args...)
		c.Dir = proj
		c.Env = append(append(os.Environ(), "GIT_AUTHOR_NAME=x", "GIT_AUTHOR_EMAIL=x@example.com", "GIT_COMMITTER_NAME=x", "GIT_COMMITTER_EMAIL=x@example.com"), env...)
		b, err := c.CombinedOutput()
		return string(b), err
	}
	for _, d := range []string{filepath.Join(proj, ".githooks"), bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(proj, ".githooks", "pre-push"), []byte(hookScript), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][]string{{"init", "-q", "-b", "main"}, {"init", "-q", "--bare", "../far.git"}, {"remote", "add", "origin", "../far.git"}, {"add", "."}, {"commit", "-qm", "one"}} {
		if out, err := run(nil, "git", c...); err != nil {
			t.Fatalf("git %v: %s", c, out)
		}
	}
	r := vcs.At(proj)
	if folder, active, err := r.Hooks(); folder != "" || active || err != nil {
		t.Fatalf("a new clone: %q %v %v", folder, active, err)
	}
	if err := r.SetHooks(".githooks"); err != nil {
		t.Fatal(err)
	}
	if folder, active, err := r.Hooks(); folder != ".githooks" || !active || err != nil {
		t.Fatalf("switched on: %q %v %v", folder, active, err)
	}
	if out, _ := run(nil, "git", "ls-files", "-s", ".githooks"); !strings.HasPrefix(out, "100755 ") {
		t.Errorf("Git does not know that the script can run: %s", out)
	}
	said := filepath.ToSlash(filepath.Join(dir, "said")) // sh takes a backslash away
	answers := func(help, code string) {                 // the exit codes of se pre-push -h, and of the question
		text := "#!/bin/sh\nif [ \"$*\" = 'pre-push -h' ]; then exit " + help + "; fi\n" +
			"echo \"$@\" > '" + said + "'\ncat >> '" + said + "'\necho 'se: refused' >&2\nexit " + code + "\n"
		if err := os.WriteFile(filepath.Join(bin, "se"), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	dirs := []string{bin} // and the folders of PATH with no se: the stand-in, a script of sh, is the only one
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if found, _ := filepath.Glob(filepath.Join(d, "se*")); !slices.ContainsFunc(found, func(p string) bool {
			return filepath.Base(p) == "se" || filepath.Base(p) == "se.exe"
		}) {
			dirs = append(dirs, d)
		}
	}
	path := []string{"PATH=" + strings.Join(dirs, string(filepath.ListSeparator))}
	answers("0", "2")
	if out, err := run(path, "git", "push", "-q", "origin", "main"); err == nil || !strings.Contains(out, "se: refused") {
		t.Errorf("a refusal: %v %s", err, out)
	}
	told, _ := os.ReadFile(said)
	if !strings.HasPrefix(string(told), "pre-push origin --refs -\nrefs/heads/main ") || !strings.Contains(string(told), " refs/heads/main "+none) {
		t.Errorf("se got %q", told)
	}
	if out, err := run(append(path, "SE_PUSH=1"), "git", "push", "-q", "origin", "main:own"); err != nil {
		t.Errorf("SE's own push: %s", out)
	}
	if err := r.Push("origin", "main:refs/heads/own2"); err != nil {
		t.Errorf("a push through the port of SE: %v", err)
	}
	answers("0", "1")
	if out, err := run(path, "git", "push", "-q", "origin", "main:broken"); err != nil || !strings.Contains(out, "goes unchecked") {
		t.Errorf("a fault of se: %v %s", err, out)
	}
	answers("2", "2") // an older SE refuses each command that it does not know with 2
	if out, err := run(path, "git", "push", "-q", "origin", "main:older"); err != nil || !strings.Contains(out, "older") || !strings.Contains(out, "goes unchecked") {
		t.Errorf("a se that is older than the script: %v %s", err, out)
	}
	if err := os.Remove(filepath.Join(bin, "se")); err != nil {
		t.Fatal(err)
	}
	if out, err := run(path, "git", "push", "-q", "origin", "main:without"); err != nil || !strings.Contains(out, "goes unchecked") || !strings.Contains(out, "https://github.com/mb-89/SE") {
		t.Errorf("without se: %v %s", err, out)
	}
}

// A hook of the person in the folder of the project's hooks stays as it is, also one made from SE's. SE's own is written anew.
func TestAHookOfThePersonStays(t *testing.T) {
	for name, own := range map[string]string{"their own": "#!/bin/sh\nmake lint\n", "SE's with a line of theirs": hookScript + "make lint\n"} {
		x, tree, g := world(t)
		if err := tree.Seed(hookPath, []byte(own)); err != nil {
			t.Fatal(err)
		}
		a := PrePush(x, schema(), []string{"--on"}, nil)
		b, _ := tree.Read(hookPath)
		if folder, _, _ := g.Hooks(); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, hookPath) || string(b) != own || folder != "" {
			t.Errorf("%s: %+v, %q, the file is now %q", name, a, folder, b)
		}
	}
	x, tree, _ := world(t)
	if err := tree.Seed(hookPath, []byte(strings.ReplaceAll(hookScript, "\n", "\r\n"))); err != nil {
		t.Fatal(err)
	}
	a := PrePush(x, schema(), []string{"--on"}, nil)
	if b, _ := tree.Read(hookPath); a.Kind != cli.Done || string(b) != hookScript {
		t.Errorf("SE's script with the line ends of Windows: %+v", a)
	}
}
