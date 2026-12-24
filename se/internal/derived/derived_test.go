// serves: F44.c
package derived

import (
	"strings"
	"testing"

	"se/internal/io/files"
)

const from = "docs/a \"b\".md"

func tree(t *testing.T, m map[string]string) *files.Fake {
	t.Helper()
	f := files.NewFake(files.Rules{})
	for p, s := range m {
		if err := f.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// PS2.4 (F44.c): the mark of each format is found again, with the source it names, whatever the line ends.
func TestStampRoundTrip(t *testing.T) {
	for p, plain := range map[string]string{
		"a.html":        "<!doctype html>\n<html lang=\"en\">\n<HEAD class=\"x\">\n<title>T</title>\n</head></html>\n",
		"b.htm":         "<p>no head</p>",
		"a.md":          "---\nid: A1\n---\n\n# A\n",
		"b.md":          "# No front matter\n",
		"win.md":        "---\r\nid: A1\r\n---\r\n\r\n# A\r\n",
		"a.yaml":        "id: A1\n",
		"b.yml":         "---\nid: A1\n",
		"a.json":        "{\n  \"type\": \"object\"\n}\n",
		"b.json":        "{}",
		"in a dir/x.md": "",
	} {
		if s, ok := From(p, []byte(plain)); ok {
			t.Errorf("%s: derived from %q with no mark", p, s)
		}
		marked := Stamp(p, from, "se-std/pugh@1.0.0", []byte(plain))
		if s, ok := From(p, marked); !ok || s != from {
			t.Errorf("%s: %q %v; want %q\n%s", p, s, ok, from, marked)
		}
	}
	if b := []byte("x"); string(Stamp("a.txt", from, "v@1", b)) != "x" {
		t.Error("a format with no mark changed")
	}
}

// PS2.4: only the mark in its place counts: not the name of a file, nor a text that names the mark.
func TestDerivedOnlyByItsMark(t *testing.T) {
	for p, s := range map[string]string{
		"note.md":      "---\nid: A1\n---\n\nse-derived: a\n",
		"fence.md":     "# A\n\n---\nse-derived: a@b\n---\n",
		"deep.yaml":    "a:\n  se-derived: x\n",
		"deep.json":    `{"a": {"x-se-derived": "x"}, "b": ["x-se-derived"]}`,
		"list.json":    `["x-se-derived"]`,
		"bad.json":     `{"a": `,
		"quote.html":   "<html><head></head><body><code>&lt;meta name=\"se-derived\" content=\"from=a\"&gt;</code></body></html>",
		"far.html":     strings.Repeat(" ", markIn) + `<meta name="se-derived" content="from=a; template=b">`,
		"x.render.md":  "# A\n",
		"mark.txt":     "se-derived: a@b\n",
		"template.cue": "se-derived: a@b\n",
	} {
		if from, ok := From(p, []byte(s)); ok {
			t.Errorf("%s: derived from %q", p, from)
		}
	}
	if s, ok := From("review/x.html", []byte(`<html><head><meta name="se-snapshot" content="page=status; rule=all; id=1; made=x">`)); !ok || s != "status" {
		t.Errorf("a snapshot: %q %v", s, ok)
	}
}

// PS2.4: the check names each derived file with its source, at most three; an item and a file that is gone pass.
func TestHomeRefusesDerivedView(t *testing.T) {
	page := string(Stamp("a.html", "docs/a.md", "note@1", []byte("<html><head></head></html>")))
	f := tree(t, map[string]string{"docs/a.md": "---\nid: A1\n---\n", "docs/a.html": page, "b.html": page, "c.html": page, "d.html": page})
	if cause, _ := Home(f, []string{"docs/a.md", "gone.html"}); cause != "" {
		t.Fatalf("an item and a deleted view: %s", cause)
	}
	cause, remedy := Home(f, []string{"docs/a.md", "docs/a.html"})
	if cause != "1 derived file in the commit: docs/a.html (from docs/a.md)" || !strings.Contains(remedy, "docs/a.html") {
		t.Fatalf("%s; %s", cause, remedy)
	}
	for p, word := range map[string]string{"docs/a b.html": "'docs/a b.html'", "a;touch${IFS}pwned.html": "'a;touch${IFS}pwned.html'", "$(x).html": "'$(x).html'", "-r.html": "./-r.html"} {
		_ = f.Seed(p, []byte(page))
		if _, remedy := Home(f, []string{p}); !strings.Contains(remedy, "git rm --cached "+word+")") {
			t.Errorf("the path %s: %s", p, remedy)
		}
	}
	cause, _ = Home(f, []string{"docs/a.html", "b.html", "c.html", "d.html"})
	if !strings.HasPrefix(cause, "4 derived files in the commit: ") || !strings.HasSuffix(cause, "and 1 more") {
		t.Fatal(cause)
	}
}
