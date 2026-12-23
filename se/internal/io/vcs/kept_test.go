package vcs

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The kept process of the real module (VC1.1 B7, SP10): one `git cat-file --batch-command` for the object reads,
// started on the first read, restarted once when its pipe breaks, ended by Close. Real only, local repositories.
func keptRepo(t *testing.T) *Real {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "a.md"}, {"commit", "-q", "-m", "start"}} {
		if args[0] == "add" {
			if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("a\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		c := exec.Command("git", args...)
		c.Dir, c.Env = dir, append(os.Environ(), author...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	return real(t, &Real{Dir: dir, Env: author})
}

func show(t *testing.T, r *Real) {
	t.Helper()
	if b, err := r.Show("HEAD", "a.md"); err != nil || string(b) != "a\n" {
		t.Fatalf("show: %q %v", b, err)
	}
}

func TestKeptStartsOnFirstRead(t *testing.T) { // K1
	r := keptRepo(t)
	if pid := r.keptPid(); pid != 0 {
		t.Fatalf("a kept process before the first read: %d", pid)
	}
	show(t, r)
	first := r.keptPid()
	if first == 0 {
		t.Fatal("no kept process after the first read")
	}
	show(t, r)
	if _, err := r.Files("HEAD"); err != nil {
		t.Fatal(err)
	}
	if pid := r.keptPid(); pid != first {
		t.Fatalf("the reads started a second process: %d, then %d", first, pid)
	}
}

// Head asks the kept process first: a ref that did not move costs no process, and a new commit is seen at once.
func TestHeadOfAQuietRefStartsNoProcess(t *testing.T) {
	r := keptRepo(t)
	first, err := r.Head("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	path := os.Getenv("PATH")
	show(t, r) // the kept process runs
	t.Setenv("PATH", "")
	if c, err := r.Head("HEAD"); err != nil || !reflect.DeepEqual(c, first) {
		t.Errorf("with no git to start: %+v, %v; want %+v", c, err, first)
	}
	t.Setenv("PATH", path)
	id, err := r.CommitEmpty("next", nil)
	if err != nil {
		t.Fatal(err)
	}
	if c, err := r.Head("HEAD"); err != nil || c.ID != id || c.Message != "next" {
		t.Errorf("after a commit: %+v, %v; want %s", c, err, id)
	}
}

func TestKeptRestartsOnceWhenItsPipeBreaks(t *testing.T) { // K2
	r := keptRepo(t)
	show(t, r)
	first := r.keptPid()
	p, err := os.FindProcess(first)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Kill(); err != nil {
		t.Fatal(err)
	}
	show(t, r)
	if pid := r.keptPid(); pid == 0 || pid == first {
		t.Fatalf("not restarted: %d, then %d", first, pid)
	}
}

func TestKeptEndsOnClose(t *testing.T) { // K3
	r := keptRepo(t)
	show(t, r)
	first := r.keptPid()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if pid := r.keptPid(); pid != 0 {
		t.Fatalf("still kept after Close: %d", pid)
	}
	if p, _ := os.FindProcess(first); p != nil && p.Signal(syscall.Signal(0)) == nil {
		// Close waits for the process, so it is reaped: a process that still answers runs
		t.Fatalf("the kept process %d still runs after Close", first)
	}
	show(t, r)
	if pid := r.keptPid(); pid == 0 || pid == first {
		t.Fatalf("a read after Close: %d", pid)
	}
}

// An idle process ends by itself, so that no program of SE stands in the person's folder; a later read starts one.
func TestKeptEndsWhenIdle(t *testing.T) {
	r := keptRepo(t)
	r.kept.idle = 30 * time.Millisecond
	show(t, r)
	for end := time.Now().Add(5 * time.Second); r.keptPid() != 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the kept process stands with no ask")
		}
	}
	show(t, r)
	if r.keptPid() == 0 {
		t.Error("no kept process for a read after the rest")
	}
}

// A person removes a project and starts it again at the same path while SE's daemon runs: the reads see the new one.
func TestKeptFollowsARepositoryMadeAgain(t *testing.T) {
	r := keptRepo(t)
	show(t, r)
	if err := os.RemoveAll(r.Dir); err != nil { // Windows refuses this while the kept process works in the folder
		t.Fatal(err)
	}
	if err := os.Mkdir(r.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", r.Dir, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(r.Dir, "b.md"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit("again", nil, []string{"b.md"}); err != nil {
		t.Fatal(err)
	}
	if b, err := r.Show("HEAD", "b.md"); err != nil || string(b) != "b\n" {
		t.Errorf("show: %q %v; want the file of the new repository", b, err)
	}
	if fs, err := r.Files("HEAD"); err != nil || len(fs) != 1 {
		t.Errorf("files: %v %v; want b.md", fs, err)
	}
}

// In a linked worktree .git is a file. The shallow mark is in the main repository, and a worktree that is made again at
// the same path is another place.
func TestLinkedWorktree(t *testing.T) {
	r := keptRepo(t)
	run := func(dir string, args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = dir, append(os.Environ(), author...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run(r.Dir, "commit", "-q", "--allow-empty", "-m", "second")
	top := t.TempDir()
	clone, tree := filepath.Join(top, "clone"), filepath.Join(top, "tree")
	run(top, "clone", "-q", "--depth", "1", "file://"+filepath.ToSlash(r.Dir), clone)
	run(clone, "worktree", "add", "-q", "-b", "side", tree)
	for dir, want := range map[string]bool{r.Dir: false, clone: true, tree: true} {
		if on, err := real(t, &Real{Dir: dir, Env: author}).Shallow(); on != want || err != nil {
			t.Errorf("%s: shallow %v %v; want %v", dir, on, err, want)
		}
	}
	was := placeOf(tree)
	if !was.same(placeOf(tree)) {
		t.Error("the same worktree is another place")
	}
	if err := os.WriteFile(filepath.Join(tree, ".git"), []byte("gitdir: another repository\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if was.same(placeOf(tree)) {
		t.Error("the worktree of another repository is the same place")
	}
}

// run runs git in dir as another program would.
func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir, c.Env = dir, append(os.Environ(), author...)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// A repository may name its objects by SHA-256: the IDs are longer.
func TestSHA256(t *testing.T) {
	r := keptRepo(t)
	from := t.TempDir()
	run(t, from, "init", "-q", "-b", "main", "--object-format=sha256")
	put(t, from, "a.md", "a\n")
	if err := os.Mkdir(filepath.Join(from, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	put(t, from, "d/x", "x\n")
	big := real(t, &Real{Dir: from, Env: author})
	id, err := big.Commit("all", nil, []string{"."})
	if err != nil || len(id) != 64 {
		t.Fatalf("commit: %q %v", id, err)
	}
	show(t, big)
	for ref, want := range map[string][]string{"HEAD": {"a.md", "d/x"}, id + ":d": {"d/x"}} {
		if fs, err := big.Files(ref); err != nil || !reflect.DeepEqual(fs, want) {
			t.Errorf("files at %s: %v %v; want %v", ref, fs, err, want)
		}
	}
	if c, err := big.Head("HEAD"); err != nil || c.ID != id {
		t.Errorf("head: %+v %v", c, err)
	}
	if _, id, err := (big.MergeInto("main", "new", "m", nil)); err != nil {
		t.Errorf("merge into a new branch: %v %v", id, err)
	}
	if err := big.Tag("v1", "one"); err != nil {
		t.Fatal(err)
	}
	if b, err := r.ShowRemote(from, "v1", "a.md"); err != nil || string(b) != "a\n" { // from a repository with short IDs
		t.Errorf("a file of a tag there: %q %v", b, err)
	}
}

// The hub keeps the temp folder of the call that started it, and lives longer than that folder.
func TestTheTempFolderIsGone(t *testing.T) {
	r := keptRepo(t)
	for _, k := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(k, filepath.Join(r.Dir, "gone"))
	}
	show(t, r)
	if _, err := r.CommitEmpty("next", nil); err != nil {
		t.Errorf("commit: %v", err)
	}
}

// git gives GIT_DIR to its hooks. Whatever repository git takes then, all answers are of the same one.
func TestOneRepositoryUnderAHook(t *testing.T) {
	a, b := keptRepo(t), keptRepo(t)
	run(t, a.Dir, "commit", "-q", "--allow-empty", "-m", "of a")
	t.Setenv("GIT_DIR", filepath.Join(a.Dir, ".git"))
	id, err := b.CommitEmpty("next", nil)
	if err != nil {
		t.Fatal(err)
	}
	if c, err := b.Head("HEAD"); err != nil || c.ID != id || c.Message != "next" {
		t.Errorf("head: %+v %v; want the commit %s that was made", c, err, id)
	}
}

// A submodule names its working tree in its settings, and git takes ./a.md from there.
func TestAPathWithADotInASubmodule(t *testing.T) {
	sub, top := keptRepo(t), keptRepo(t)
	run(t, top.Dir, "-c", "protocol.file.allow=always", "submodule", "--quiet", "add", sub.Dir, "sub")
	r := real(t, &Real{Dir: filepath.Join(top.Dir, "sub"), Env: author})
	show(t, r)
	if b, err := r.Show("HEAD", "./a.md"); err != nil || string(b) != "a\n" {
		t.Errorf("./a.md: %q %v", b, err)
	}
	if fs, err := r.Files("HEAD:./a.md"); err != nil || !reflect.DeepEqual(fs, []string{"a.md"}) {
		t.Errorf("files at ./a.md: %v %v", fs, err)
	}
	if _, err := r.Show("HEAD", "../a.md"); err == nil || !strings.Contains(err.Error(), "fatal: ") {
		t.Errorf("../a.md: %v; want what git says when its process ends", err)
	}
}

// Where a shallow clone is cut changes with each fetch that brings older commits; nothing cuts a whole repository.
func TestCutFollowsAFetch(t *testing.T) {
	r := keptRepo(t)
	for range 3 {
		run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", "more")
	}
	top := t.TempDir()
	run(t, top, "clone", "-q", "--depth", "1", "file://"+filepath.ToSlash(r.Dir), "clone")
	clone := real(t, &Real{Dir: filepath.Join(top, "clone"), Env: author})
	cut := func() string {
		t.Helper()
		s, err := clone.Cut()
		if on, serr := clone.Shallow(); err != nil || serr != nil || on != (s != "") {
			t.Fatalf("cut %q %v, shallow %v %v", s, err, on, serr)
		}
		return s
	}
	first := cut()
	run(t, clone.Dir, "fetch", "-q", "--deepen=1")
	second := cut()
	run(t, clone.Dir, "fetch", "-q", "--unshallow")
	if last := cut(); first == "" || second == "" || first == second || last != "" {
		t.Errorf("cut %q, then %q, then %q; want two marks and none", first, second, last)
	}
}

// A file that a commit removed and that is back: git tells its mode and a link from the file, as after a commit of it.
func TestAFileThatIsBackWithAnotherMode(t *testing.T) {
	r := keptRepo(t)
	base := strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "HEAD"))
	run(t, r.Dir, "rm", "-q", "a.md")
	run(t, r.Dir, "commit", "-q", "-m", "gone")
	want := func(what string, want ...string) {
		t.Helper()
		if ch, err := r.Changed(base); err != nil || !slices.Equal(ch, want) {
			t.Errorf("%s: changed %v %v; want %v", what, ch, err, want)
		}
	}
	put(t, r.Dir, "a.md", "a\n")
	want("as before")
	p := filepath.Join(r.Dir, "a.md")
	if err := os.Chmod(p, 0o755); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode()&0o100 == 0 {
		t.Skip("no such mode here") // Windows
	}
	want("a file that runs", "a.md")
	if st := gitOut(t, r.Dir, "status", "--porcelain"); st != "?? a.md\n" {
		t.Errorf("the index of the person: %q; want it as it was", st)
	}
}

// A file that a commit removed and that is back as a link: git tells it from the file with the same bytes. The index
// says that it is a link, and the disk keeps the plain file, as on a system with core.symlinks off (test.link).
func TestAFileThatIsBackAsALink(t *testing.T) {
	r := keptRepo(t)
	base := strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "HEAD"))
	blob := strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "HEAD:a.md"))
	run(t, r.Dir, "rm", "-q", "a.md")
	run(t, r.Dir, "commit", "-q", "-m", "gone")
	put(t, r.Dir, "a.md", "a\n")
	run(t, r.Dir, "config", "core.symlinks", "false")
	run(t, r.Dir, "update-index", "--add", "--cacheinfo", "120000,"+blob+",a.md")
	before := gitOut(t, r.Dir, "status", "--porcelain")
	if ch, err := r.Changed(base); err != nil || !slices.Equal(ch, []string{"a.md"}) {
		t.Errorf("a link: changed %v %v; want a.md", ch, err)
	}
	if st := gitOut(t, r.Dir, "status", "--porcelain"); st != before {
		t.Errorf("the index of the person: %q; want %q, as it was", st, before)
	}
}
