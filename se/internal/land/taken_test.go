package land

import (
	"fmt"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/derived"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// A commit can come from a clone where no hook of SE looks, or where the project has a hook of its own. So each way out looks at the five
// things that no commit takes: se push, and the push by hand of the default branch and of any other. The two rules on heavy files go by
// their level; many binary files are a warning until the project makes them more.
func TestEachPushLooksAtTheFilesOfItsCommits(t *testing.T) {
	page := string(derived.Stamp("a.html", "docs/a.md", "note@1", []byte("<html><head></head></html>")))
	level := func(rule, l string) string {
		return "components:\n  se:\n    config:\n      process:\n        guard." + rule + ": {value: " + l + ", why: a test}\n"
	}
	pictures := map[string]string{}
	for i := range 6 {
		pictures[fmt.Sprintf("img/%d.bin", i)] = "\x00" + strings.Repeat("a", 300<<10)
	}
	ways := map[string]func(x sio.IO, g *vcs.Fake) cli.Answer{
		"se push":                 func(x sio.IO, _ *vcs.Fake) cli.Answer { return Push(x, schema(), "") },
		"by hand, main":           func(x sio.IO, _ *vcs.Fake) cli.Answer { return asked(x, lineTo(t, x, "main", none)) },
		"by hand, another branch": func(x sio.IO, _ *vcs.Fake) cli.Answer { return asked(x, lineTo(t, x, "topic", none)) },
	}
	for name, c := range map[string]struct {
		files      map[string]string
		yaml       string
		stop, warn string
	}{
		"nothing":               {files: map[string]string{"b.txt": "a text\n"}},
		"a handover":            {files: map[string]string{"docs/handover.md": "# H\n"}, stop: "adds a handover (docs/handover.md)"},
		"a retro":               {files: map[string]string{"docs/retros/retro-1.md": "# R\n"}, stop: "adds a retro (docs/retros/retro-1.md)"},
		"a derived page":        {files: map[string]string{"docs/a.html": page}, stop: "1 derived file in the commit: docs/a.html"},
		"a program":             {files: map[string]string{"bin/x": "\x7fELF\x02"}, stop: "adds bin/x"},
		"a program, lower":      {files: map[string]string{"bin/x": "\x7fELF\x02"}, yaml: level("git.big-files", "warn"), warn: "adds bin/x"},
		"many pictures":         {files: pictures, warn: "img/"},
		"many pictures, higher": {files: pictures, yaml: level("git.many-binaries", "block"), stop: "img/"},
	} {
		for way, push := range ways {
			x, tree, g := world(t)
			far(t, g)
			if c.yaml != "" {
				_ = tree.Seed("se.yaml", []byte(c.yaml))
			}
			seedAll(tree, c.files)
			if _, err := g.CommitAll("work: no hook of SE looked", false); err != nil {
				t.Fatal(err)
			}
			a := push(x, g)
			said := a.Note.Cause + a.Note.Remedy
			for _, n := range a.Each {
				said += "\n" + n.Cause
			}
			warned := ""
			for _, n := range a.Warnings {
				warned += "\n" + n.Cause
			}
			if (a.Kind == cli.Refusal) != (c.stop != "") || !strings.Contains(said, c.stop) || !strings.Contains(warned, c.warn) {
				t.Errorf("%s, %s: %v %q, warned %q; want a stop by %q and a warning %q", name, way, a.Kind, said, warned, c.stop, c.warn)
			}
			if n := strings.Count(said, "retro-1.md"); c.stop != "" && n > 1 {
				t.Errorf("%s, %s: the retro is named %d times: %s", name, way, n, said)
			}
		}
	}
}

func seedAll(tree *files.Fake, fs map[string]string) {
	for p, s := range fs {
		_ = tree.Seed(p, []byte(s))
	}
}

// A push by hand is judged by its commit, not by the folder: another branch can be checked out, and a file that the remote holds already
// is not new.
func TestAPushByHandIsJudgedByItsCommit(t *testing.T) {
	x, tree, g := world(t)
	far(t, g)
	_ = tree.Seed("handover.md", []byte("# H\n"))
	id, err := g.CommitAll("work: a handover", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	send := func(old string) cli.Answer { return asked(x, "refs/heads/work "+id+" refs/heads/work "+old+"\n") }
	if a := send(none); a.Kind != cli.Refusal || !strings.Contains(fmt.Sprintf("%+v", a), "adds a handover (handover.md)") {
		t.Errorf("another branch is checked out: %+v", a)
	}
	if a := send(id); a.Kind != cli.Done {
		t.Errorf("the remote has it: %+v", a)
	}
}
