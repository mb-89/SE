package docs

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/help"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/msg"
	kit "se/tests/pages"
)

// shipped gives the entries of the manifests and the templates built into SE, as the page gets them.
func shipped(t *testing.T) []help.Entry {
	t.Helper()
	es, err := help.EntriesOf(sio.Value{})
	if err != nil {
		t.Fatal(err)
	}
	ts, err := help.Templates()
	if err != nil {
		t.Fatal(err)
	}
	return append(append(es, help.TemplateEntries(ts)...), help.FieldEntries(ts)...)
}

func page(t *testing.T, in Input) string {
	t.Helper()
	p, err := Content(in)
	if err != nil {
		t.Fatal(err)
	}
	return string(p.HTML())
}

// F8.g: each topic, each topic that another one sees and each field of a template has its place on the page.
func TestEveryHelpLinkResolves(t *testing.T) {
	es := shipped(t)
	got := page(t, Input{Entries: es})
	_, slugs, err := group(es)
	if err != nil {
		t.Fatal(err)
	}
	fields := 0
	for _, e := range es {
		if e.Kind == "field" {
			fields++
		}
		for _, topic := range append([]string{e.Topic}, e.See...) {
			if at := slugs[strings.ToLower(topic)]; at == "" || strings.Count(got, ` id="`+at+`"`) != 1 {
				t.Errorf("%s: the topic %s has the address %q, not one place on the page", e.Topic, topic, at)
			}
		}
	}
	if fields == 0 || !strings.Contains(got, ` id="requirement.status"`) {
		t.Errorf("%d fields of templates on the page", fields)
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
		for _, c := range p.Parts {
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

// An entry shows the text of the help and the way to it: a command its places, a setting the command for its value.
func TestEntryShowsHowToReachIt(t *testing.T) {
	es := []help.Entry{
		{Topic: "cockpit", Kind: "command", Text: "Opens <it>.", Purpose: "open the cockpit", Places: map[string]string{"shell": "x", "session": "x"}},
		{Topic: "Cockpit", Kind: "term", Text: "The page.", See: []string{"cockpit", "workers.cap", "nothing"}},
		{Topic: "workers.cap", Kind: "parameter", Text: "The most workers.", Element: "work"}}
	p, err := Content(Input{Entries: es})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Parts) != 2 || len(p.Parts[0].Rows) != 1 { // two kinds of one topic share a row
		t.Fatalf("%+v", p.Parts)
	}
	got := string(p.HTML())
	for _, want := range []string{"Opens &lt;it&gt;.", "The page.", "se cockpit in the shell, /se:cockpit in a session", "open the cockpit",
		"se cfg get workers.cap", `See <a href="#workers.cap">workers.cap</a>, nothing`} {
		if !strings.Contains(got, want) {
			t.Errorf("the page lacks %q:\n%s", want, got)
		}
	}
}

// Two topics with one address are refused, and the refusal names both.
func TestTwoTopicsWithOneAddress(t *testing.T) {
	_, err := Content(Input{Entries: []help.Entry{{Topic: "a b", Kind: "term"}, {Topic: "a-b", Kind: "term"}}})
	var r *msg.Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Cause, "a b") || !strings.Contains(r.Cause, "a-b") {
		t.Errorf("%v; want a refusal that names both", err)
	}
}

// The learning path keeps its headings, lists, code, bold text and links, and ends before what is for its authors.
func TestLearningPath(t *testing.T) {
	src := "---\nkind: learning-path\n---\n\n# Top\n\n## Start\n\n1. **One.** Type `se <x>`.\n   more\n2. [Front](../README.md)\n\n" +
		"Full: [[story-01|Story 1]]\nand <b>.\n\n- a\n- b\n\n```sh\nse new\n```\n\n[Here](#start) [web](https://x.example/a)\n\n" + authors + "\n- hidden\n"
	want := "<h3>Start</h3>\n<ol>\n<li><strong>One.</strong> Type <code>se &lt;x&gt;</code>.\nmore</li>\n" +
		"<li><a href=\"https://github.com/mb-89/SE/blob/main/stories/../README.md\">Front</a></li>\n</ol>\n" +
		"<p>Full: <a href=\"https://github.com/mb-89/SE/blob/main/stories/story-01.md\">Story 1</a>\nand &lt;b&gt;.</p>\n" +
		"<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n<pre>se new</pre>\n<p>Here <a href=\"https://x.example/a\">web</a></p>\n"
	if got := markdown(src); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func free(string) (bool, string) { return true, "" }

// IF4.c: the page of SE's own help passes the page test kit at the width of a phone and of a desktop, light and dark.
func TestRealDocsOffline(t *testing.T) {
	path, err := os.ReadFile("../../../../" + PathFile)
	if err != nil {
		t.Fatal(err)
	}
	b := []byte(page(t, Input{Entries: shipped(t), Path: path}))
	for _, f := range kit.Static(b, free) {
		t.Error(f)
	}
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	open := strings.ReplaceAll(string(b), "<details ", "<details open ")
	for name, page := range map[string]string{"folded": string(b), "open": open} {
		p := filepath.Join(t.TempDir(), name+".html")
		if err := os.WriteFile(p, []byte(page), 0o600); err != nil {
			t.Fatal(err)
		}
		if r := (kit.Kit{Programs: programs.Real{}}).Check(p, []byte(page), free, nil); len(r.Findings) > 0 || r.Stage != 2 {
			t.Errorf("%s:\n%s", name, r)
		}
	}
}
