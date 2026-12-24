package land

import (
	"errors"
	"fmt"
	"se/internal/api"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/derived"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state/githook"
)

// A commit can come from a clone where no hook of SE looks, or where the project has a hook of its own. So each way out looks at the five
// things that no commit takes: se push, and the push by hand of the default branch and of any other. The two rules on heavy files go by
// their level; many binary files are a warning until the project makes them more.
func TestEachPushLooksAtTheFilesOfItsCommits(t *testing.T) {
	page := string(derived.Stamp("a.html", "docs/a.md", "note@1", []byte("<html><head></head></html>")))
	level := func(rule, l string) string {
		return "components:\n  se:\n    config:\n      process:\n        " + api.LevelKey(register.RuleID(rule)) + ": {value: " + l + ", why: a test}\n"
	}
	pictures := map[string]string{}
	for i := range 6 {
		pictures[fmt.Sprintf("img/%d.bin", i)] = "\x00" + strings.Repeat("a", 300<<10)
	}
	ways := map[string]func(x sio.IO, g *vcs.Fake) cli.Answer{
		"se push":                 func(x sio.IO, _ *vcs.Fake) cli.Answer { return Push(x, schema(), "", verify) },
		"by hand, main":           func(x sio.IO, _ *vcs.Fake) cli.Answer { return asked(x, lineTo(t, x, "main", none)) },
		"by hand, another branch": func(x sio.IO, _ *vcs.Fake) cli.Answer { return asked(x, lineTo(t, x, "topic", none)) },
	}
	for name, c := range map[string]struct {
		files      map[string]string
		yaml       string
		stop, warn string
	}{
		"nothing":               {files: map[string]string{"b.txt": "a text\n"}},
		"a handover":            {files: map[string]string{"docs/handover.md": "# H\n"}, stop: "adds a handover (docs/handover.md"},
		"a retro":               {files: map[string]string{"docs/retros/retro-1.md": "# R\n"}, stop: "adds a retro (docs/retros/retro-1.md"},
		"a derived page":        {files: map[string]string{"docs/a.html": page}, stop: "1 derived file in the commit: docs/a.html"},
		"a program":             {files: map[string]string{"bin/x": "\x7fELF\x02"}, stop: "bin/x"},
		"a program, lower":      {files: map[string]string{"bin/x": "\x7fELF\x02"}, yaml: level("git.big-files", "warning"), warn: "bin/x"},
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
			if n := strings.Count(said, "adds a retro") + strings.Count(said, "a retro report"); n > 1 {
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

// The remote keeps each commit, so a file counts also when a later commit takes it out or makes it small; and nothing counts that the remote
// has: a text with a new name, one of another branch there, or what was there before.
func TestAPushLooksAtWhatEachCommitBrings(t *testing.T) {
	page := string(derived.Stamp("a.html", "docs/a.md", "note@1", []byte("<html><head></head></html>")))
	big := strings.Repeat("a", 2<<20)
	type step map[string]string // the files of one commit; "": it goes
	ways := map[string]func(x sio.IO) cli.Answer{
		"se push":                 func(x sio.IO) cli.Answer { return Push(x, schema(), "", verify) },
		"by hand, main":           func(x sio.IO) cli.Answer { return asked(x, lineTo(t, x, "main", none)) },
		"by hand, another branch": func(x sio.IO) cli.Answer { return asked(x, lineTo(t, x, "topic", none)) },
	}
	for name, c := range map[string]struct {
		there step // what the remote has on main
		steps []step
		stop  string
	}{
		"a handover comes and goes":     {steps: []step{{"docs/handover.md": "# H\n"}, {"docs/handover.md": ""}}, stop: "the push adds a handover (docs/handover.md in the commit "},
		"a handover changes":            {steps: []step{{"handover.md": "# H\n"}, {"handover.md": "# H2\n"}, {"handover.md": ""}}, stop: "the push adds a handover (handover.md in the commit "},
		"a retro comes and goes":        {steps: []step{{"docs/retros/retro-1.md": "# R\n"}, {"docs/retros/retro-1.md": ""}}, stop: "the push adds a retro ("},
		"a large file comes and goes":   {steps: []step{{"b.txt": big}, {"b.txt": ""}}, stop: "the push adds a large file (b.txt in the commit "},
		"a large file is made small":    {steps: []step{{"b.txt": big}, {"b.txt": "small\n"}}, stop: "the push adds a large file ("},
		"an archive comes and goes":     {steps: []step{{"b.zip": "PK"}, {"b.zip": ""}}, stop: "the push adds a large file ("},
		"a program comes and goes":      {steps: []step{{"b": "\x7fELF\x02"}, {"b": ""}}, stop: "the push adds a large file ("},
		"a held file grows and shrinks": {there: step{"b.txt": "small\n"}, steps: []step{{"b.txt": big}, {"b.txt": "small\n"}}, stop: "the push adds a large file ("},
		"a derived page comes and goes": {steps: []step{{"docs/a.html": page}, {"docs/a.html": ""}}},
		"a small file comes and goes":   {steps: []step{{"b.txt": "small\n"}, {"b.txt": ""}}},
		"a large file gets a new name":  {there: step{"b.txt": big}, steps: []step{{"b.txt": "", "c.txt": big}}},
		"and its old name again":        {there: step{"b.txt": big}, steps: []step{{"b.txt": "", "c.txt": big}, {"b.txt": big, "c.txt": ""}}},
		"a held large file changes":     {there: step{"b.txt": big}, steps: []step{{"b.txt": big + "b"}}},
		"a held handover changes":       {there: step{"handover.md": "# H\n"}, steps: []step{{"handover.md": "# H2\n"}}},
		"Git LFS keeps it":              {there: step{".gitattributes": "*.bin filter=lfs\n"}, steps: []step{{"b.bin": big}, {"b.bin": ""}}},
	} {
		for way, push := range ways {
			x, tree, g := world(t)
			put := func(m string, s step) {
				for p, text := range s {
					if tree.Delete(p); text != "" {
						_ = tree.Seed(p, []byte(text))
					}
				}
				if _, err := g.CommitAll(m, false); err != nil {
					t.Fatal(err)
				}
			}
			if c.there != nil {
				if err := g.Checkout("main"); err != nil {
					t.Fatal(err)
				}
				put("there", c.there)
				if err := g.CheckoutNew("topic"); err != nil {
					t.Fatal(err)
				}
			}
			far(t, g)
			for _, s := range c.steps {
				put("work: a step", s)
			}
			a := push(x)
			said := a.Note.Cause + "; remedy: " + a.Note.Remedy
			for _, n := range a.Each {
				said += "\n" + n.Cause + "; remedy: " + n.Remedy
			}
			if (a.Kind == cli.Refusal) != (c.stop != "") || !strings.Contains(said, c.stop) || c.stop != "" && !strings.Contains(said, "git reset -q --soft ") {
				t.Errorf("%s, %s: %v %s; want a stop by %q, and the way out", name, way, a.Kind, said, c.stop)
			}
		}
	}
}

// A push by hand is judged by its commit, not by the folder: another branch can be checked out. Where nobody here knows what the place of the
// push has, SE stops a handover that no remote has, and warns of one that another remote has.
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
	line := func(old string) string { return "refs/heads/work " + id + " refs/heads/work " + old + "\n" }
	if a := asked(x, line(none)); a.Kind != cli.Refusal || !strings.Contains(fmt.Sprintf("%+v", a), "the push adds a handover (handover.md in the commit ") {
		t.Errorf("another branch is checked out: %+v", a)
	}
	if a := asked(x, line(id)); a.Kind != cli.Done || len(a.Warnings) > 0 {
		t.Errorf("the remote has it: %+v", a)
	}
	elsewhere := func() cli.Answer {
		return PrePush(x, schema(), []string{"/r/elsewhere.git", "--refs", "-"}, strings.NewReader(line(none)), githook.StartHooks, verify)
	}
	if a := elsewhere(); a.Kind != cli.Refusal || !strings.Contains(fmt.Sprintf("%+v", a), "the push adds a handover (handover.md in the commit ") || strings.Contains(fmt.Sprintf("%+v", a), "a join") {
		t.Errorf("no remote has it, so it is new at any place: %+v", a)
	}
	if err := errors.Join(g.Push("origin", "work"), g.Fetch("origin", "work")); err != nil {
		t.Fatal(err)
	}
	a := elsewhere()
	if a.Kind != cli.Done || !strings.Contains(fmt.Sprint(a.Warnings), "never fetched") || !strings.Contains(fmt.Sprint(a.Warnings), "the push adds a handover") {
		t.Errorf("a place that nobody here knows: %+v", a)
	}
}

// A push by hand to the release branch is judged by the whole tree: a file that the push does not change can break by one that it takes away.
func TestAPushByHandToTheReleaseChecksTheWholeTree(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("docs/a.md", []byte("See [it](gone.md).\n"))
	_ = tree.Seed("docs/gone.md", []byte("It.\n"))
	old, err := g.CommitAll("both", false)
	if err != nil {
		t.Fatal(err)
	}
	if a := asked(x, lineTo(t, x, "release", old)); a.Kind != cli.Done {
		t.Fatalf("both are there: %+v", a)
	}
	tree.Delete("docs/gone.md")
	if _, err := g.CommitAll("it goes", false); err != nil {
		t.Fatal(err)
	}
	if a := asked(x, lineTo(t, x, "release", old)); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "docs/a.md") {
		t.Errorf("docs/a.md names a file that is gone: %+v; want a refusal", a)
	}
}

// The check of a release reads each file from the disk. So a change that is not committed stops a push by hand to the release branch, also in a file
// that the push leaves alone: it can hide an error that goes out. To another branch it stops nothing, and a file that Git does not track neither.
func TestAPushByHandToTheReleaseStopsForEachLocalChange(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("docs/a.md", []byte("See [it](gone.md).\n"))
	old, err := g.CommitAll("the link goes nowhere", false)
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/b.md", []byte("B.\n"))
	if _, err := g.CommitAll("work", false); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("draft.txt", []byte("not tracked\n"))
	if a := asked(x, lineTo(t, x, "release", old)); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "chk-030") {
		t.Fatalf("the error of docs/a.md: %+v; want it named", a)
	}
	_ = tree.Seed("docs/a.md", []byte("See it.\n"))
	if a := asked(x, lineTo(t, x, "release", old)); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "not committed (docs/a.md)") {
		t.Errorf("a local change hides the error: %+v; want a refusal that names docs/a.md alone", a)
	}
	if a := asked(x, lineTo(t, x, "main", old)); a.Kind != cli.Done {
		t.Errorf("to main: %+v", a)
	}
}
