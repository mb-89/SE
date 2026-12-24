package checks

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/cli"
	sio "se/internal/io"
)

// oldFiles are the files of a project that lived without SE: its own forms at the places that SE uses too, and long
// sentences.
func oldFiles() map[string]string {
	fs := map[string]string{"docs/decisions/0001-use-go.md": "# Use Go\n\nWe use Go.\n", "README.md": "[gone](gone.md)\n"}
	for i := range 30 {
		fs[fmt.Sprintf("docs/%s/p%02d.md", []string{"guide", "guide", "api"}[i%3], i)] = strings.Repeat(strings.Repeat("word ", 30)+"end.\n\n", 2)
		fs[fmt.Sprintf("src/f%02d.go", i)] = "package src\n"
	}
	return fs
}

// Every rule holds for every file from the first check on, also in a project that was there before SE. The answer can be
// read: the rules with the most findings first, some examples, the folders, and what to run next.
func TestTheFirstCheckOfAnOldProject(t *testing.T) {
	x := ruleWorld(t, oldFiles())
	a := Check(x, []string{"--all"})
	ls := strings.Split(a.Result, "\n")
	if a.Kind != cli.Done || len(ls) > 25 || ls[0] != "checked 63 files: 63 findings, 2 rules not checked" || !strings.HasPrefix(ls[1], "60 chk-009 warning in 30 files; ") {
		t.Fatalf("%d lines:\n%s", len(ls), a.Result)
	}
	for _, want := range []string{"  where: docs/guide 40, docs/api 20", "1 chk-030 warning; se help", "1 chk-038 warning; se help",
		"1 chk-028 warning; se help", "30 code files with no serves line, such as src/f00.go", "for example: se check chk-009 docs/api", "a release needs every finding closed"} {
		if !strings.Contains(a.Result, want) {
			t.Errorf("no %q in:\n%s", want, a.Result)
		}
	}
	for _, c := range []struct{ args, first, has string }{
		{"chk-009 docs/api", "checked 10 files: 20 findings", "docs/api/p02.md:1: chk-009 warning"},
		{"docs/decisions", "checked 1 files: 1 finding", "docs/decisions/0001-use-go.md:1: chk-038 warning"},
		{"chk-038", "checked 63 files: 1 finding", "chk-038 warning"},
		{"chk-033 src", "checked 30 files: 0 findings, 1 rule not checked", ""},
	} {
		a := Check(x, strings.Fields(c.args))
		if first, _, _ := strings.Cut(a.Result, "\n"); a.Kind != cli.Done || first != c.first || !strings.Contains(a.Result, c.has) {
			t.Errorf("se check %s: %+v; want %q with %q", c.args, a, c.first, c.has)
		}
	}
	if o, err := store.Open(x); err != nil || len(o.Findings) != 63 {
		t.Errorf("%d open findings, %v; want all 63", len(o.Findings), err)
	}
}

// The answer names commands to go on with. Each of them runs, and lists as many findings as the answer said: also of the rules that
// need the whole trace.
func TestTheCommandsOfTheReportTellTheSame(t *testing.T) {
	x, write, _ := chain(t)
	reqs := map[string]string{"docs/requirements.md": chainReq, "docs/a-requirements.md": "# More\n\n", "docs/more/requirements.md": "# More\n\n"}
	for i := range 60 { // each of them rests on the use case that changes
		p := slices.Sorted(maps.Keys(reqs))[i%3]
		reqs[p] += fmt.Sprintf("- R%d: the fee of hour %d is two euros\n  serves: UC1\n", i+10, i+10)
	}
	for p, text := range reqs {
		write(p, text)
	}
	if _, err := x.VCS.Commit("more", nil, []string{"."}); err != nil {
		t.Fatal(err)
	}
	pushed(t, x)
	write("docs/use-cases.md", strings.ReplaceAll(useCases, "15", "20"))
	whole := Check(x, []string{"--all"}).Result
	counts := regexp.MustCompile(`(?m)^(\d+) (\S+) (?:error|warning|info)\b.*\n(?:  .*\n)*?  where: (.*)$`).FindAllStringSubmatch(whole, -1)
	looks := false
	for _, c := range counts {
		looks = looks || c[2] == trace.LookRule
		for _, place := range strings.Split(c[3], ", ") {
			at, n, _ := strings.Cut(place, " ")
			if a := Check(x, []string{c[2], at}); !strings.Contains(": "+a.Result, ": "+n+" finding") {
				t.Errorf("se check %s %s: %.120s; the report said %s", c[2], at, a.Result, n)
			}
		}
	}
	if !looks {
		t.Fatalf("no open look with its places in:\n%s", whole)
	}
	_, next, _ := strings.Cut(whole, "for example: se check ")
	next, _, _ = strings.Cut(next, "\n")
	if a := Check(x, strings.Fields(next)); a.Kind != cli.Done || strings.Contains(": "+a.Result, ": 0 findings") {
		t.Errorf("se check %s: %+v", next, a)
	}
}

// A comment that names nothing with the form of an ID is no trace, whatever the age of its file: the file has no serves line.
func TestACommentThatIsNoTrace(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/S1.md": "---\nid: S1\nkind: story\n---\n", "a/a.go": "// serves: static files\npackage a\n",
		"a/b.go": "// serves: R9\npackage a\n"})
	for p, want := range map[string]string{"a/a.go": "chk-028:a/a.go has no serves line", "a/b.go": "chk-028:a/b.go serves nothing (no item R9)"} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q; want %q", p, got, want)
		}
	}
}

// A modules.yaml of another tool is not SE's list, which is missing then: no rule reads it, and the check of the tree goes on.
func TestModulesYamlOfAnotherTool(t *testing.T) {
	x := ruleWorld(t, map[string]string{"modules.yaml": "modules:\n  - src: a.wasm\n", "a.go": "package a\n"})
	a := Check(x, []string{"--all"})
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "chk-033, chk-036 not checked") ||
		!strings.Contains(a.Warnings[0].Cause, "of another tool") || strings.Contains(a.Result, "modules.yaml") {
		t.Errorf("%+v; want an answer with one warning, and no finding on the file", a)
	}
}

// A picture beside the decisions is no text, so it lacks no format line; a page beside them does.
func TestAPictureHasNoFormatLine(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/decisions/a.png": "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR", "docs/decisions/a.md": "# A\n"})
	if got := rulesOf(t, x, "docs/decisions/a.png"); got != "" {
		t.Errorf("the picture: %q; want nothing", got)
	}
	if got := rulesOf(t, x, "docs/decisions/a.md"); !strings.HasPrefix(got, "chk-038:") {
		t.Errorf("the page: %q; want chk-038", got)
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
		"site/v1/docs/intro.md": "chk-030:the link guide/gone.md does not resolve: no site/v1/docs/guide/gone.md",
		"README.md": "chk-030:the link docs/none.md does not resolve: no docs/none.md; " +
			"chk-030:the link /site/none.md does not resolve: no site/none.md; chk-030:the link none does not resolve: no none"} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q; want %q", p, got, want)
		}
	}
}

// The first edit of a central file reaches every test of the project. The answer names some and counts the rest, and all are
// kept.
func TestAnEditThatReachesManyTests(t *testing.T) {
	x := ruleWorld(t, map[string]string{"a/a.go": "package a\n"})
	many := func(sio.IO, string, string) (fs []store.Finding, line string) {
		for i := range 279 {
			fs = append(fs, store.Finding{Rule: "chk-034", Path: fmt.Sprintf("a/a%d_test.go", i), Severity: "error", Cause: "TestA has no pass", Remedy: "se test"})
		}
		return fs, "tests: 279 open"
	}
	a := After(x, sio.Event{Name: "Write", Args: `{"file_path": "a/a.go"}`}, nil, many)
	if n := strings.Count(a.Result, "\n"); n > 8 || !strings.Contains(a.Result, "and 274 more of chk-034; remedy: se test\ntests: 279 open") {
		t.Errorf("%d lines:\n%s", n, a.Result)
	}
	if o, err := store.Open(x); err != nil || len(o.Findings) != 279 {
		t.Errorf("%d open findings, %v; want 279", len(o.Findings), err)
	}
}
