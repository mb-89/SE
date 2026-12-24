package checks

import (
	"slices"
	"testing"

	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/resolve"
)

// chk-030 (C05, IF3): a Markdown link that does not resolve to an existing document is a warning, at its line.
// Links to the web, to an anchor of the same file or to an existing file (with an anchor) are fine.
func TestBrokenLinks(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("docs/b.md", []byte("# B\n"))
	_ = tree.Seed("README.md", []byte("# R\n"))
	_ = tree.Seed("docs/a.md", []byte("# A\n\nSee [the plan](plan.md), [B](b.md#top), [web](https://example.com),\n"+
		"[top](#a), [up](../README.md) and ![pic](img/x.png \"title\").\n"))
	x := doorset.IO{Files: tree, VCS: repo(tree), Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{}}
	res, err := Paths(x, "", []string{"docs/a.md"})
	if err != nil {
		t.Fatal(err)
	}
	var got []Finding
	for _, f := range res.Found {
		if f.Rule == "chk-030" {
			got = append(got, f)
		}
	}
	if len(got) != 2 || got[0].Line != 3 || got[0].Severity != "warning" || got[0].Cause != "the link plan.md does not resolve: no docs/plan.md" ||
		got[1].Line != 4 || got[1].Cause != "the link img/x.png does not resolve: no docs/img/x.png" {
		t.Fatalf("%+v", got)
	}
	if got[0].Remedy != "fix the link, or add docs/plan.md" {
		t.Fatalf("%q", got[0].Remedy)
	}
}

// A link is read as Markdown reads it: with percent codes, in < > with spaces, and with brackets in the name. Code holds
// no link. The remedy names the file, and the finding goes when that file comes.
func TestLinksAsMarkdownReadsThem(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/über uns/plan eins.md": "# P\n", "docs/50%.md": "# H\n", "docs/a%20b.md": "# N\n", "docs/f(x).md": "# F\n",
		"docs/a.md": "[u](%C3%BCber%20uns/plan%20eins.md#top) [s](<über uns/plan eins.md>) [h](50%.md) [n](a%20b.md) [b](f(x).md)\n" +
			"`[text](url.md)` and [`code`](50%.md)\n\n```go\nm[key](arg.md)\n```\n"})
	if got := w.open(); len(got) != 0 {
		t.Errorf("good links and code: %q; want no finding", got)
	}
	w.edit("docs/a.md", "[u](%C3%BCber%20uns/zwei.md) [s](<über uns/drei vier.md>)\n")
	o, err := Open(w.x)
	var remedies []string
	for _, f := range o.Findings {
		remedies = append(remedies, f.Remedy)
	}
	slices.Sort(remedies)
	want := []string{"fix the link, or add docs/über uns/drei vier.md", "fix the link, or add docs/über uns/zwei.md"}
	if err != nil || !slices.Equal(remedies, want) {
		t.Errorf("broken links: %q %v; want %q", remedies, err, want)
	}
	w.edit("docs/über uns/zwei.md", "# Z\n")
	if got := w.open(); len(got) != 1 {
		t.Errorf("one file came: %q; want the other finding only", got)
	}
}

// Code ends where Markdown ends it: a fence at its own mark, also in a list or a quote, and a span at as many marks as it
// began with. A broken link after the code is still found.
func TestLinksAroundCode(t *testing.T) {
	for text, want := range map[string]int{
		"```a``` b\n\n[e](gone.md)\n":                               3, // no fence: the marks close on the line
		"~~~\n[x](c.md)\n```\n[x](c.md)\n~~~\n\n[e](gone.md)\n":     7,
		"````md\n```\n[x](c.md)\n```\n````\n[e](gone.md)\n":         6,
		"```\n[x](c.md)\n``` no end\n[x](c.md)\n```\n[e](gone.md)":  6,
		"- ```\n  [x](c.md)\n  ```\n1. ~~~\n   ~~~\n[e](gone.md)\n": 6,
		"> ```\n> [x](c.md)\n> ```\n[e](gone.md)\n":                 4,
		"``[x](c.md) ` [x](c.md)`` ` `` ` [e](gone.md)":             1,
	} {
		x := ruleWorld(t, map[string]string{"docs/a.md": text})
		if got := brokenLinks(x, newRun(x), "docs/a.md", []byte(text)); len(got) != 1 || got[0].Line != want || got[0].Remedy != "fix the link, or add docs/gone.md" {
			t.Errorf("%q: %+v; want the link in line %d only", text, got, want)
		}
	}
}
