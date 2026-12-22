package checks

import (
	"fmt"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
)

// oldFiles are the files of a project that lived without SE: its own forms at the places that SE uses too, a comment that
// is no trace, and a contracts.json of another tool.
func oldFiles() map[string]string {
	return map[string]string{
		"docs/decisions/0001-use-go.md": "# Use Go\n\nWe use Go.\n",
		"docs/raid.md":                  "# Raid\n\n" + strings.Repeat("word ", 60) + "end.\n",
		"docs/guide.md":                 "# Guide\n\n" + strings.Repeat("word ", 60) + "end.\n",
		"api/contracts.json":            `{"contracts": {"C1": {"uses": ["a"]}}}`,
		"a/a.go":                        "package a\n",
		"a/b.go":                        "// serves: static files\npackage a\n",
	}
}

// A project that was there before SE keeps the form of its old files: its first check finds nothing, also with an item
// in the project. A file that comes later has the form of SE.
func TestFilesFromBeforeSEKeepTheirForm(t *testing.T) {
	x := ruleWorld(t, oldFiles())
	tree, g := x.Files.(*files.Fake), x.VCS.(*vcs.Fake)
	before, err := g.Head("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("reqs/R1.md", []byte("---\nid: R1\nkind: story\n---\n"))
	if a := Check(x, []string{"--all"}); !strings.Contains(a.Result, "se-002") || !strings.Contains(a.Result, "trc-001") {
		t.Fatalf("a project that began with SE: %s; want its findings", a.Result)
	}
	_ = tree.Seed("se.yaml", []byte("project:\n  name: old\n  before: "+before.ID+"\n"))
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "checked 7 files: 0 findings") {
		t.Errorf("the first check: %+v; want no finding", a)
	}
	for p, want := range map[string]string{"docs/decisions/0002-new.md": "se-002", "a/new.go": "trc-001", "b/contracts.json": "tst-002"} {
		text := "text\n"
		if p == "b/contracts.json" {
			text = oldFiles()["api/contracts.json"]
		}
		_ = tree.Seed(p, []byte(text))
		if got := rulesOf(t, x, p); !strings.Contains(got, want) {
			t.Errorf("%s, a new file: %q; want %s", p, got, want)
		}
	}
	_ = tree.Seed("a/a.go", []byte("// serves: REQ-7K3MQ\npackage a\n"))
	if got := rulesOf(t, x, "a/a.go"); !strings.Contains(got, "no item REQ-7K3MQ") {
		t.Errorf("an old file with a trace of SE to no item: %q; want trc-001", got)
	}
}

// A clone that lacks the commit before SE says so once: it cannot tell the old files, and it is no reason to stop.
func TestNoCommitFromBeforeSE(t *testing.T) {
	x := ruleWorld(t, oldFiles())
	_ = x.Files.(*files.Fake).Seed("se.yaml", []byte("project:\n  name: old\n  before: "+strings.Repeat("5", 40)+"\n"))
	a := Check(x, []string{"--all"})
	if a.Kind != cli.Done || len(a.Warnings) != 2 || !strings.Contains(a.Warnings[0].Cause+a.Warnings[1].Cause, state.BeforeKey+" is missing") {
		t.Errorf("%+v; want a warning that names %s", a, state.BeforeKey)
	}
}

// A modules.yaml of another tool is no list of SE's: the check goes on, and says that the two rules did not run.
func TestModulesYamlOfAnotherTool(t *testing.T) {
	x := ruleWorld(t, map[string]string{"modules.yaml": "modules:\n  - src: a.wasm\n", "a.go": "package a\n"})
	a := Check(x, []string{"--all"})
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "mod-001, tst-003 not checked") ||
		!strings.Contains(a.Warnings[0].Cause, "of another tool") {
		t.Errorf("%+v; want an answer with one warning", a)
	}
}

// A page of a docs site has an id and links of its own: its address in the site is no ID of an item, and an address of the
// site is no file. A file that it names is found from the top of the site too; a file that is nowhere is a finding.
func TestPagesOfADocsSite(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"site/docs/intro.md":     "---\nid: intro\n---\n[a](/docs/start) [b](../start?tab=2#x) [c](guide/use.md) [d](/img/x.png)\n",
		"site/v1/docs/intro.md":  "---\nid: intro\ntitle: Intro\n---\n[gone](guide/gone.md)\n",
		"site/docs/guide/use.md": "# Use\n",
		"site/docs/guide/b.md":   "---\nid: 1_b\n---\n[from the top](guide/use.md)\n",
		"README.md":              "[no ending](site/docs/intro) [gone](docs/none.md) [gone too](/site/none.md) [and this](none)\n",
	})
	for p, want := range map[string]string{"site/docs/intro.md": "", "site/docs/guide/b.md": "",
		"site/v1/docs/intro.md": "doc-001:the link guide/gone.md does not resolve: no site/v1/docs/guide/gone.md",
		"README.md": "doc-001:the link docs/none.md does not resolve: no docs/none.md; " +
			"doc-001:the link /site/none.md does not resolve: no site/none.md; doc-001:the link none does not resolve: no none"} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q; want %q", p, got, want)
		}
	}
}

// The first edit of a central file reaches every test of the project. The answer names some and counts the rest, and all are
// kept.
func TestAnEditThatReachesManyTests(t *testing.T) {
	x := ruleWorld(t, map[string]string{"a/a.go": "package a\n"})
	many := func(sio.IO, string, string) (fs []Finding, line string) {
		for i := range 279 {
			fs = append(fs, Finding{Rule: "tst-001", Path: fmt.Sprintf("a/a%d_test.go", i), Severity: "error", Cause: "TestA has no pass", Remedy: "se test"})
		}
		return fs, "tests: 279 open"
	}
	a := After(x, sio.Event{Name: "Write", Args: `{"file_path": "a/a.go"}`}, many)
	if n := strings.Count(a.Result, "\n"); n > 8 || !strings.Contains(a.Result, "and 274 more of tst-001; remedy: se test\ntests: 279 open") {
		t.Errorf("%d lines:\n%s", n, a.Result)
	}
	if o, err := Open(x); err != nil || len(o.Findings) != 279 {
		t.Errorf("%d open findings, %v; want 279", len(o.Findings), err)
	}
}
