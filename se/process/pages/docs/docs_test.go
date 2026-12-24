package docs

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/help"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/programs"
	"se/internal/pages/frame"
	"se/internal/sedoc"
	"se/internal/testkit/real"
	"se/std"
	kit "se/tests/pages"
)

// shipped gives the entries of the manifests and the templates built into SE, as the page gets them.
func shipped(t *testing.T) []help.Entry {
	t.Helper()
	es, err := help.EntriesOf(sio.Value{})
	if err != nil {
		t.Fatal(err)
	}
	ts := help.Templates((&sedoc.Service{Std: std.FS}).ItemTemplates())
	return append(append(es, help.TemplateEntries(ts)...), help.FieldEntries(ts)...)
}

func content(t *testing.T, in Input) frame.Page {
	t.Helper()
	p, err := Content(in)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// F8.g: each topic, each topic that another one sees and each field of a template has one heading, and each link leads to one.
func TestEveryHelpLinkResolves(t *testing.T) {
	es := shipped(t)
	heads := map[string]int{}
	var links []string
	for _, v := range content(t, Input{Entries: es}).Views {
		for _, l := range strings.Split(v.Body, "\n") {
			if h, ok := strings.CutPrefix(l, "## "); ok {
				heads[v.Slug+"#"+h]++
				heads[strings.ToLower(h)]++
			}
		}
		for _, m := range regexp.MustCompile(`\[\[([^\]|]+)\|`).FindAllStringSubmatch(v.Body, -1) {
			links = append(links, m[1])
		}
	}
	fields := 0
	for _, e := range es {
		if e.Kind == "field" {
			fields++
		}
		for _, topic := range append([]string{e.Topic}, e.See...) {
			if heads[strings.ToLower(topic)] != 1 {
				t.Errorf("%s: the topic %s has %d headings, not one", e.Topic, topic, heads[strings.ToLower(topic)])
			}
		}
	}
	for _, l := range links {
		if heads[l] != 1 {
			t.Errorf("the link %s leads to %d headings", l, heads[l])
		}
	}
	if fields == 0 || len(links) == 0 {
		t.Errorf("%d fields and %d links", fields, len(links))
	}
}

// Q4.b: the README is one page: what this is, how to run it, who it is for and further reading, with both addresses of the
// documentation.
func TestReadmeIsOnePage(t *testing.T) {
	b, err := os.ReadFile("../../../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	var heads []string
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	for _, l := range lines {
		if strings.HasPrefix(l, "#") {
			heads = append(heads, strings.TrimSpace(l))
		}
	}
	if want := []string{"# SE", "## Install", "## Run the showcase", "## Who it is for", "## Further reading"}; !slices.Equal(heads, want) {
		t.Errorf("the parts are %q; want %q", heads, want)
	}
	if len(lines) > 50 {
		t.Errorf("%d lines; want at most 50", len(lines))
	}
	for _, at := range []string{"(https://mb-89.github.io/SE/)", "(https://mb-89.github.io/SE/dev/)"} {
		if !strings.Contains(string(b), at) {
			t.Errorf("no link to %s", at)
		}
	}
}

// The chapters stand in their order, and one with nothing in it is left out.
func TestChapters(t *testing.T) {
	titles := func(in Input) (out []string) {
		p, err := Content(in)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range p.Views {
			out = append(out, c.Title)
		}
		return out
	}
	all := []string{"Learning path", "Commands", "Settings", "Glossary", "Rules and errors", "Templates"}
	if got := titles(Input{Entries: shipped(t), Path: []byte("# Path\n\nGo.")}); !slices.Equal(got, all) {
		t.Errorf("the chapters: %q; want %q", got, all)
	}
	if got := titles(Input{Entries: []help.Entry{{Topic: "DSM", Kind: "term", Text: "A matrix."}}}); !slices.Equal(got, []string{"Glossary"}) {
		t.Errorf("the chapters of one term: %q", got)
	}
}

// Every kind of entry that SE has stands in a chapter: none gets lost.
func TestEveryKindHasAChapter(t *testing.T) {
	var kinds []string
	for _, c := range chapters() {
		kinds = append(kinds, c.kinds...)
	}
	for _, e := range shipped(t) {
		if !slices.Contains(kinds, e.Kind) {
			t.Errorf("%s: the kind %s has no chapter", e.Topic, e.Kind)
		}
	}
}

// An entry shows the text of the help as it is and the way to it: a command its places, a setting the command for its value.
func TestEntryShowsHowToReachIt(t *testing.T) {
	es := []help.Entry{
		{Topic: "cockpit", Kind: "command", Text: "Opens <it> or *that*.", Places: map[string]string{"shell": "x", "session": "x"}},
		{Topic: "Cockpit", Kind: "term", Text: "The page.", See: []string{"cockpit", "workers.cap", "nothing"}},
		{Topic: "workers.cap", Kind: "parameter", Text: "The most workers.", Element: "work"}}
	vs := content(t, Input{Entries: es}).Views
	if len(vs) != 2 || strings.Count(vs[0].Body, "## ") != 1 { // two kinds of one topic share a heading
		t.Fatalf("%+v", vs)
	}
	got := vs[0].Body + vs[1].Body
	for _, want := range []string{"## cockpit\n\nOpens \\<it> or \\*that\\*.\n", "The page.", "se cockpit in the shell, /se:cockpit in a session",
		"se cfg get workers.cap", "See [[settings#workers.cap|workers.cap]], nothing."} {
		if !strings.Contains(got, want) {
			t.Errorf("the page lacks %q:\n%s", want, got)
		}
	}
}

// The learning path has no front matter and no title of its own, its links lead to GitHub, and it ends before what is for its
// authors.
func TestLearningPath(t *testing.T) {
	src := "---\nkind: learning-path\n---\n\n# Top\n\n## Start\n\n1. [Front](../README.md)\n\nFull: [[story-01|Story 1]]\n\n" +
		"[Here](#start) [web](https://x.example/a)\n\n" + authors + "\n- hidden\n"
	want := "## Start\n\n1. [Front](https://github.com/mb-89/SE/blob/main/stories/../README.md)\n\n" +
		"Full: [Story 1](https://github.com/mb-89/SE/blob/main/stories/story-01.md)\n\n[Here](#start) [web](https://x.example/a)"
	if got := path(src); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// IF4.c: obs-html makes one file of the documentation of SE. It loads nothing from outside, holds each topic, and does not
// scroll to the side on a phone.
func TestRealDocsOffline(t *testing.T) {
	style := real.Obs(t)
	b, err := os.ReadFile("../../../../" + PathFile)
	if err != nil {
		t.Fatal(err)
	}
	es := shipped(t)
	dir := t.TempDir()
	f := frame.Frame{Programs: func(env []string) frame.Runner { return programs.Real{Env: append(os.Environ(), env...)} },
		Files: files.Real{Rules: filerules.Rules{Temp: os.TempDir()}}, Clock: clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)), Style: style, Temp: dir}
	out := filepath.Join(dir, "docs.html")
	if err := f.Build(content(t, Input{Entries: es, Path: b}), out); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"commands", "rules", "templates"} {
		text, err := exec.Command("obs-html", "--print-chapter", out, c, "--chapter-format", "text").Output()
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range es {
			if c == "commands" && e.Kind == "command" || c == "rules" && e.Kind == "rule" || c == "templates" && e.Kind == "field" {
				if !strings.Contains(string(text), e.Topic) {
					t.Errorf("the chapter %s lacks %s", c, e.Topic)
				}
			}
		}
	}
	page, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	r := kit.Kit{Programs: programs.Real{}}.Check(out, page, func(string) (bool, string) { return true, "" }, nil)
	for _, f := range r.Findings {
		if f.Where != "a" || !strings.HasPrefix(f.Msg, `"Learning path" is `) { // the small breadcrumb that obs-html puts beside its tabs
			t.Error(f)
		}
	}
}
