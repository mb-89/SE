package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"se/internal/checks/edits"
	"se/internal/checks/takes"
	views "se/internal/derived"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness/chatwords"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel"
	sentinelpart "se/internal/sentinel/part"
	"se/internal/settings"
)

// walks counts the looks at the whole tree.
type walks struct {
	sio.VersionControl
	n *int
}

func (w walks) Uncommitted() ([]string, []string, error) {
	*w.n++
	return w.VersionControl.Uncommitted()
}
func (w walks) Changed(b string) ([]string, error) { *w.n++; return w.VersionControl.Changed(b) }
func (w walks) Untracked() ([]string, error)       { *w.n++; return w.VersionControl.Untracked() }

// guarded gives an SE project with SE installed, and its sentinel.
func guarded(t *testing.T, yaml string) (x sio.IO, tree *files.Fake, git *vcs.Fake, looks *int) {
	t.Helper()
	x, _ = world(t, true)
	x.Hub = busOf(t, x)
	tree = files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r", Install: "/se", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte(yaml))
	_ = tree.Seed("docs/old.html", []byte("<p>held</p>\n"))
	git = vcs.NewFake(tree)
	git.Init("main")
	if _, err := git.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	if err := git.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	looks = new(int)
	x.Files, x.VCS, x.Install, x.Dir = tree, walks{git, looks}, "/se", "/r"
	x.Env = map[string]string{chatwords.SessionVar: "c1"}
	port, err := x.Hub.Port(sentinel.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	e, err := sentinelpart.Sentinel(port, nil, edits.NewIn, takes.LineTakes, func(string) (sio.IO, func()) { return x, func() {} })
	if err != nil {
		t.Fatal(err)
	}
	stop, err := e.Serve()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	sp, err := x.Hub.Port(settings.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := (&settings.Service{Port: sp, Files: tree}).Serve(x.Clock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner)
	return x, tree, git, looks
}

// The hook of a commit stops each file that no commit takes, at the level that the project gave the rule, and it does not walk
// the tree. A usual commit asks nobody. What a merge brings from a branch passes, and what is new in the merge does not.
func TestTheHookOfACommitLooksAtItsFiles(t *testing.T) {
	page := string(views.Stamp("a.html", "docs/a.md", "note@1", []byte("<html><head></head></html>")))
	pictures := map[string]string{}
	for i := range 5 {
		pictures[fmt.Sprint(i+1, ".bin")] = "\x00" + strings.Repeat("a", 300<<10)
	}
	for name, c := range map[string]struct {
		files map[string]string
		takes string // the paths that Git names, with a comma between them
		merge bool
		yaml  string
		code  int
		says  string
	}{
		"a usual commit":         {files: map[string]string{"a.go": "package a\n"}, takes: "a.go"},
		"no file":                {},
		"a handover":             {files: map[string]string{"docs/handover.md": "# H\n"}, takes: "docs/handover.md", code: 1, says: "git.handover: "},
		"a retro":                {files: map[string]string{"docs/retros/retro-1.md": "# R\n"}, takes: "docs/retros/retro-1.md", code: 1, says: "git.retro: "},
		"a program":              {files: map[string]string{"bin/x": "\x7fELF\x02"}, takes: "a.go,bin/x", code: 1, says: "git.big-files: "},
		"a derived page":         {files: map[string]string{"docs/a.html": page}, takes: "docs/a.html", code: 1, says: "templates.home: "},
		"a page of the person":   {files: map[string]string{"docs/a.html": "<p>a</p>\n"}, takes: "docs/a.html"},
		"not in this commit":     {files: map[string]string{"docs/handover.md": "# H\n", "a.go": "package a\n"}, takes: "a.go"},
		"a lower rule":           {files: map[string]string{"bin/x": "\x7fELF\x02"}, takes: "bin/x", yaml: "rule.prc-024.level: {value: warning, why: a test}", says: "warning: "},
		"a higher size":          {files: map[string]string{"b.txt": strings.Repeat("a", 2<<20)}, takes: "b.txt", yaml: "process.file-limit-kb: {value: 4096, why: a test}"},
		"over the size":          {files: map[string]string{"b.txt": strings.Repeat("a", 2<<20)}, takes: "b.txt", code: 1, says: "git.big-files: "},
		"a merge brings it":      {files: map[string]string{"docs/old.html": page}, takes: "docs/old.html", merge: true},
		"a merge, and new":       {files: map[string]string{"handover.md": "# H\n"}, takes: "handover.md", merge: true, code: 1, says: "git.handover: "},
		"many pictures":          {files: pictures, takes: "1.bin,2.bin,3.bin,4.bin,5.bin", says: "git.many-binaries warns"},
		"two, and one of a warn": {files: map[string]string{"bin/x": "\x7fELF\x02", "handover.md": "# H\n"}, takes: "bin/x,handover.md", yaml: "rule.prc-024.level: {value: warning, why: a test}", code: 1, says: "git.handover: "},
	} {
		t.Run(name, func(t *testing.T) {
			yaml := "{}\n"
			if c.yaml != "" {
				yaml = "components:\n  se:\n    config:\n      process:\n        " + c.yaml + "\n"
			}
			x, tree, git, looks := guarded(t, yaml)
			for p, s := range c.files {
				_ = tree.Seed(p, []byte(s))
			}
			args := []string{"files"}
			if head, err := git.Tip("HEAD"); err == nil && c.merge {
				args = append(args, head)
			}
			var said strings.Builder
			in := ""
			if c.takes != "" {
				in = raw(tree, strings.Split(c.takes, ",")...)
			}
			if code := gitHook(x, args, strings.NewReader(in), &said); code != c.code || !strings.Contains(said.String(), c.says) || c.says == "" && said.Len() > 0 {
				t.Errorf("the hook ends with %d and says %q; want %d and %q", code, said.String(), c.code, c.says)
			}
			if *looks > 0 {
				t.Errorf("%d walks of the tree", *looks)
			}
		})
	}
	x, tree, _, _ := guarded(t, "{}\n")
	_ = tree.Seed("handover.md", []byte("# H\n"))
	x.Hub = nil
	var said strings.Builder
	if code := gitHook(x, []string{"files"}, strings.NewReader(raw(tree, "handover.md")), &said); code != 2 {
		t.Errorf("no sentinel answers: %d %q; want 2, so the hook says that nobody judged it", code, said.String())
	}
	if code := gitHook(x, []string{"files"}, breaks{}, &said); code != 2 {
		t.Errorf("the names do not come: %d; want 2", code)
	}
}

// The hook of a push stops what a commit took where nobody looked.
func TestAPushByTheAgentLooksAtItsFiles(t *testing.T) {
	x, tree, git, _ := guarded(t, "{}\n")
	git.InitBare("/o.git")
	if err := errors.Join(git.AddRemote("origin", "/o.git"), git.Push("origin", "main"), git.Fetch("origin", "main")); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("handover.md", []byte("# H\n"))
	id, err := git.CommitAll("a commit that no hook saw", false)
	if err != nil {
		t.Fatal(err)
	}
	var said strings.Builder
	if code := gitHook(x, []string{"sent", "origin", id, strings.Repeat("0", 40)}, strings.NewReader(""), &said); code != 1 || !strings.Contains(said.String(), "git.handover: ") {
		t.Errorf("a handover goes out: %d %q", code, said.String())
	}
	said.Reset()
	if code := gitHook(x, []string{"sent", "origin", id, id}, strings.NewReader(""), &said); code != 0 || said.Len() > 0 {
		t.Errorf("the remote has it: %d %q", code, said.String())
	}
	if code := gitHook(x, []string{"sent", "/elsewhere.git", id, ""}, strings.NewReader(""), &said); code != 1 || !strings.Contains(said.String(), "git.handover: ") {
		t.Errorf("no remote has it, so it is new at any place: %d %q; want a refusal", code, said.String())
	}
	on, _ := git.Branch()
	if err := errors.Join(git.Push("origin", on), git.Fetch("origin", on)); err != nil {
		t.Fatal(err)
	}
	said.Reset()
	if code := gitHook(x, []string{"sent", "/elsewhere.git", id, ""}, strings.NewReader(""), &said); code != 0 || !strings.Contains(said.String(), "never fetched") || strings.Contains(said.String(), "a join") {
		t.Errorf("another remote has it, so this place can have it too: %d %q; want a warning", code, said.String())
	}
	if code := gitHook(x, []string{"sent", "origin", "nothing", ""}, strings.NewReader(""), &said); code != 2 {
		t.Errorf("a commit that Git does not know: %d; want 2, so the hook says that nobody judged it", code)
	}
}

// heavy is a Git with one blob of the size, whose text it does not give.
type heavy struct {
	sio.VersionControl
	id   string
	size int64
}

func (h heavy) Object(name string, most int) (int64, []byte, error) {
	if name == h.id {
		return h.size, nil, nil
	}
	return h.VersionControl.Object(name, most)
}

// raw is what git diff --cached --raw -z says of the files of the tree; one that is not there goes.
func raw(tree *files.Fake, ps ...string) string {
	out := ""
	for _, p := range ps {
		if b, err := tree.Read(p); err != nil {
			out += ":100644 000000 1111111 0000000 D\x00" + p + "\x00"
		} else {
			out += ":000000 100644 0000000 " + vcs.BlobID(b) + " A\x00" + p + "\x00"
		}
	}
	return out
}

// The hook looks at the texts that the index has, and at what Git holds already: the disk can be another one, a file can have a new name,
// and a merge brings files of its branches.
func TestTheHookOfACommitReadsTheIndex(t *testing.T) {
	big := strings.Repeat("a", 2<<20)
	hook := func(x sio.IO, in string, brings ...string) (int, string) {
		var said strings.Builder
		code := gitHook(x, append([]string{"files"}, brings...), strings.NewReader(in), &said)
		return code, said.String()
	}
	seed := func(tree *files.Fake, p, s string) { _ = tree.Seed(p, []byte(s)) }
	commit := func(git *vcs.Fake, m string) string {
		t.Helper()
		id, err := git.CommitAll(m, true)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}

	x, tree, git, _ := guarded(t, "{}\n")
	seed(tree, "big.txt", big)
	was := commit(git, "a large file that the person allowed")
	tree.Delete("big.txt")
	seed(tree, "bog.txt", big)
	if code, said := hook(x, raw(tree, "big.txt", "bog.txt")); code != 0 || said != "" {
		t.Errorf("a large file with a new name: %d %q", code, said)
	}
	id := vcs.BlobID([]byte(big))
	for _, size := range []int64{17 << 20, 2 << 20} { // Git gives no text of the first one here: its name is enough
		x.VCS = heavy{x.VCS, id, size}
		if code, said := hook(x, ":100644 000000 "+id+" 0000000 D\x00big.txt\x00:000000 100644 0000000 "+id+" A\x00bog.txt\x00"); code != 0 || said != "" {
			t.Errorf("a file of %d bytes with a new name: %d %q", size, code, said)
		}
		if code, said := hook(x, ":000000 100644 0000000 "+id+" A\x00bog.txt\x00"); code != 1 || !strings.Contains(said, "adds bog.txt (") {
			t.Errorf("a new file of %d bytes: %d %q", size, code, said)
		}
	}
	if err := git.Checkout(was); err != nil {
		t.Fatal(err)
	}

	x, tree, git, _ = guarded(t, "{}\n")
	seed(tree, "x.txt", big)
	seed(tree, "handover.md", "# H\n")
	in := raw(tree, "x.txt", "handover.md")
	commit(git, "the double finds a blob in a commit") // the index of the double
	if err := git.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	tree.Delete("x.txt")
	tree.Delete("handover.md")
	if code, said := hook(x, in); code != 1 || !strings.Contains(said, "git.handover: ") || !strings.Contains(said, "git.big-files: ") {
		t.Errorf("staged, and gone from the disk: %d %q", code, said)
	}

	x, tree, git, _ = guarded(t, "{}\n")
	seed(tree, "a.txt", "ok")
	in = raw(tree, "a.txt")
	commit(git, "small")
	seed(tree, "a.txt", big)
	if code, said := hook(x, in); code != 0 {
		t.Errorf("small in the index, and large on the disk: %d %q", code, said)
	}

	// a merge of two branches: one has a large file, the other a handover that Git holds
	x, tree, git, _ = guarded(t, "{}\n")
	seed(tree, "grows.txt", "small")
	base := commit(git, "base")
	var brings []string
	for _, p := range []string{"one.txt", "two.txt"} {
		if err := git.Checkout(base); err != nil {
			t.Fatal(err)
		}
		seed(tree, p, big+p)
		seed(tree, p+"/handover.md", "# H\n")
		brings = append(brings, commit(git, p))
	}
	if err := git.Checkout(base); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"one.txt", "two.txt"} {
		seed(tree, p, big+p)
		seed(tree, p+"/handover.md", "# H\n")
	}
	all := []string{"one.txt", "one.txt/handover.md", "two.txt", "two.txt/handover.md"}
	if code, said := hook(x, raw(tree, all...), brings...); code != 0 || said != "" {
		t.Errorf("what the branches of a merge bring: %d %q", code, said)
	}
	seed(tree, "grows.txt", big)
	if code, said := hook(x, raw(tree, append(all, "grows.txt")...), brings...); code != 1 || !strings.Contains(said, "adds grows.txt (") {
		t.Errorf("a held file that grows in a merge: %d %q", code, said)
	}

	x, tree, _, _ = guarded(t, "{}\n")
	first := vcs.NewFake(tree)
	first.Init("main")
	x.VCS = first
	seed(tree, "handover.md", "# H\n")
	if code, said := hook(x, raw(tree, "handover.md")); code != 1 || !strings.Contains(said, "git.handover: ") {
		t.Errorf("the first commit: %d %q", code, said)
	}
	if code, _ := hook(x, "handover.md\x00"); code != 2 {
		t.Errorf("a form that SE does not know: %d; want 2", code)
	}
}

type breaks struct{}

func (breaks) Read([]byte) (int, error) { return 0, errors.New("the pipe broke") }

// Before the call of a commit the sentinel does not walk the tree: the hook looks. Where the project has a hook of its own in that
// place, no hook of SE looks, so the sentinel does, before the call.
func TestTheSentinelWalksNoTreeWhereTheHookLooks(t *testing.T) {
	for _, own := range []bool{false, true} {
		x, tree, git, looks := guarded(t, "{}\n")
		git.SetConfig("hook.pre-push", "#!/bin/sh\ngit lfs pre-push\n") // as Git LFS does: the look at a commit is not of that hook
		_ = tree.Seed("handover.md", []byte("# H\n"))
		if own {
			git.SetConfig("hook.commit-msg", "#!/bin/sh\nnpx commitlint\n")
		}
		v, err := askSentinel(x, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: "bash", Args: []string{"git add -A && git commit -m x"}, Paths: []string{}, Cwd: "/r", Session: "c1"})
		if err != nil || v.Allow == own || own && v.Rule != takes.HandoverName || (*looks > 0) != own {
			t.Errorf("a hook of the project: %v: %+v, %v, %d walks of the tree", own, v, err, *looks)
		}
	}
}
