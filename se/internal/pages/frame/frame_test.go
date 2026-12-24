package frame

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
)

func page() Page {
	return Page{Title: "SE cockpit", Views: []View{
		{Note: Note{Slug: "cockpit", Title: "Cockpit", Body: "The cockpit."},
			Items: []Note{{Slug: "item-a", Title: "Item A", Fields: map[string]any{"state": "open", "priority": 2}, Body: "An item."}}},
		{Note: Note{Slug: "queue", Title: "Queue", Body: "The queue."}},
	}}
}

// readNote splits a note into its front matter and its body.
func readNote(t *testing.T, note string) (map[string]any, string) {
	t.Helper()
	rest, ok := strings.CutPrefix(note, "---\n")
	if !ok {
		t.Fatalf("no front matter:\n%s", note)
	}
	fm, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatalf("front matter not closed:\n%s", note)
	}
	m := map[string]any{}
	if err := yaml.Unmarshal([]byte(fm), &m); err != nil {
		t.Fatalf("front matter: %v\n%s", err, fm)
	}
	return m, body
}

func vault(t *testing.T, p Page) map[string]string {
	t.Helper()
	v, err := Vault(p)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// T1: the manifest has the page's title, the app layout, the system appearance and the band snippet (F2, F13).
func TestVaultHasAppLayout(t *testing.T) {
	v := vault(t, page())
	fm, _ := readNote(t, v["manifest.md"])
	if fm["title"] != "SE cockpit" {
		t.Errorf("title %v", fm["title"])
	}
	want := map[string]any{"layout": "app", "appearance": "system", "cssSnippets": []any{"se-band"}}
	if !reflect.DeepEqual(fm["obsHtml"], want) {
		t.Errorf("obsHtml %v; want %v", fm["obsHtml"], want)
	}
	css := v[".obsidian/snippets/se-band.css"]
	if !strings.Contains(css, ".live-status") || !strings.Contains(css, "display: none") {
		t.Errorf("the band snippet does not hide the live status:\n%s", css)
	}
}

// T2: each view is a top-level chapter in SE's order; its items are its children (F3).
func TestEachViewIsAChapter(t *testing.T) {
	v := vault(t, page())
	_, body := readNote(t, v["manifest.md"])
	var got []string
	for _, l := range strings.Split(body, "\n") {
		if strings.Contains(l, "[[") {
			got = append(got, l)
		}
	}
	want := []string{"- [[cockpit|Cockpit]]", "  - [[item-a|Item A]]", "- [[queue|Queue]]"}
	if !slices.Equal(got, want) {
		t.Errorf("reading order %q; want %q", got, want)
	}
	for _, n := range []string{"cockpit.md", "item-a.md", "queue.md"} {
		if _, ok := v[n]; !ok {
			t.Errorf("no note %s in %v", n, keys(v))
		}
	}
}

// T3: an item's front matter reads back with the same fields and values; its body follows (F3).
func TestItemNoteKeepsFrontMatter(t *testing.T) {
	v := vault(t, page())
	fm, body := readNote(t, v["item-a.md"])
	want := map[string]any{"title": "Item A", "state": "open", "priority": 2}
	if !reflect.DeepEqual(fm, want) {
		t.Errorf("front matter %v; want %v", fm, want)
	}
	if !strings.Contains(body, "An item.") {
		t.Errorf("body %q", body)
	}
}

// T4: a bad slug or title is refused with a remedy.
func TestBadSlugIsRefused(t *testing.T) {
	cases := map[string]func(*Page){
		"duplicate":      func(p *Page) { p.Views[1].Slug = "item-a" },
		"empty":          func(p *Page) { p.Views[0].Slug = "" },
		"slash":          func(p *Page) { p.Views[0].Items[0].Slug = "a/b" },
		"dots":           func(p *Page) { p.Views[0].Slug = ".." },
		"manifest":       func(p *Page) { p.Views[1].Slug = "manifest" },
		"bar in title":   func(p *Page) { p.Views[0].Title = "A | B" },
		"no views":       func(p *Page) { p.Views = nil },
		"title in field": func(p *Page) { p.Views[0].Items[0].Fields["title"] = "other" },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			p := page()
			change(&p)
			_, err := Vault(p)
			if err == nil || !strings.Contains(err.Error(), "remedy:") {
				t.Fatalf("got %v; want a refusal with a remedy", err)
			}
		})
	}
}

// tempFiles is the real files door with the system's temp folder, where the tests put the style, the vault and
// the page.
func tempFiles() sio.Files { return files.Real{Rules: files.Rules{Temp: os.TempDir()}} }

func styleDir(t *testing.T, files ...string) string {
	t.Helper()
	d := t.TempDir()
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(d, f), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

// T5: a folder without style.css or assets.json is refused; the refusal names the folder and what brings the style (F4).
func TestStyleFolderIsChecked(t *testing.T) {
	if err := CheckStyle(tempFiles(), styleDir(t, "style.css", "assets.json")); err != nil {
		t.Fatalf("a style folder is refused: %v", err)
	}
	for _, d := range []string{styleDir(t, "style.css"), styleDir(t, "assets.json"), filepath.Join(t.TempDir(), "none")} {
		err := CheckStyle(tempFiles(), d)
		if err == nil || !strings.Contains(err.Error(), d) || !strings.Contains(err.Error(), "RUNME setup install obs") {
			t.Errorf("%s: got %v; want a refusal naming the folder and what brings the style", d, err)
		}
	}
}

const goodPage = `<!doctype html><html><head><style>body{background:url(data:image/png;base64,AA)}</style>
<script>var a = "<img src='https://x.example/a.png'>";</script></head><body><a href="https://example.org">a link</a></body></html>`

// rig is a frame on the fake programs and the fake clock; obs-html writes html.
type rig struct {
	f         Frame
	fake      *programs.Fake
	env       []string
	vaultSeen string // the vault folder obs-document read
	html      string
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{fake: programs.NewFake(), html: goodPage}
	r.f = Frame{
		Programs: func(env []string) Runner { r.env = env; return r.fake },
		Files:    tempFiles(),
		Clock:    clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)),
		Style:    styleDir(t, "style.css", "assets.json"),
		Temp:     t.TempDir(),
	}
	r.fake.TeachProgram("obs-document", func(args []string, _ string) sio.Result {
		if len(args) != 4 || args[0] != "--source" || args[2] != "--document" {
			return sio.Result{Exit: 2, Stderr: "obs-document: bad arguments"}
		}
		r.vaultSeen = filepath.Dir(args[1])
		if _, err := os.Stat(args[1]); err != nil {
			return sio.Result{Exit: 2, Stderr: "obs-document: no manifest"}
		}
		if err := os.WriteFile(args[3], []byte("{}"), 0o600); err != nil {
			return sio.Result{Exit: 2, Stderr: err.Error()}
		}
		return sio.Result{}
	})
	r.fake.TeachProgram("obs-html", func(args []string, _ string) sio.Result {
		if len(args) != 4 || args[2] != "--style" {
			return sio.Result{Exit: 2, Stderr: "obs-html: bad arguments"}
		}
		if err := os.WriteFile(args[1], []byte(r.html), 0o600); err != nil {
			return sio.Result{Exit: 2, Stderr: err.Error()}
		}
		return sio.Result{}
	})
	return r
}

func (r *rig) build(t *testing.T) (string, error) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "page.html")
	return out, r.f.Build(page(), out)
}

// T6: obs-document, then obs-html with the Document, the page and the style (F5, F9).
func TestBuildCallsObsDocumentThenObsHtml(t *testing.T) {
	r := newRig(t)
	out, err := r.build(t)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(out); err != nil || string(b) != goodPage {
		t.Fatalf("page %q, %v", b, err)
	}
	if r.vaultSeen == "" {
		t.Fatal("obs-document did not run")
	}
	doc := filepath.Join(filepath.Dir(r.vaultSeen), "document.json")
	want := []string{
		programs.Line("obs-document", []string{"--source", filepath.Join(r.vaultSeen, "manifest.md"), "--document", doc}),
		programs.Line("obs-html", []string{doc, out, "--style", r.f.Style}),
	}
	if got := r.fake.SealedLines; !slices.Equal(got, want) {
		t.Errorf("runs %q; want %q", got, want)
	}
}

// T7: obs-html gets the clock's time as SOURCE_DATE_EPOCH (F10).
func TestBuildTimeComesFromTheClock(t *testing.T) {
	r := newRig(t)
	if _, err := r.build(t); err != nil {
		t.Fatal(err)
	}
	want := "SOURCE_DATE_EPOCH=" + "1797238800"
	if !slices.Contains(r.env, want) {
		t.Errorf("env %q; want %s", r.env, want)
	}
}

// T8: a tool that fails fails the build with its message; no page stays behind.
func TestBuildFailsOnAToolError(t *testing.T) {
	for tool, said := range map[string]sio.Result{ // a program that says nothing on its error output says it on the other one
		"obs-document": {Exit: 1, Stderr: "manifest.md: broken link", Stdout: "one note"}, "obs-html": {Exit: 1, Stderr: "\n", Stdout: "manifest.md: broken link"},
	} {
		t.Run(tool, func(t *testing.T) {
			r := newRig(t)
			r.fake.TeachProgram(tool, func([]string, string) sio.Result { return said })
			out, err := r.build(t)
			if err == nil || err.Error() != tool+" failed (exit 1): manifest.md: broken link" {
				t.Fatalf("got %v; want the tool's message", err)
			}
			if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("a page stayed behind: %v", err)
			}
		})
	}
}

// T9: each load from outside the file is one finding that names it, by each way that HTML and CSS have; a link, a data: URI, a fragment and
// the text of a page are none (F6).
func TestOfflineFindsEachLoad(t *testing.T) {
	loads := map[string]string{
		`<script src="https://cdn.example/x.js"></script>`:               "https://cdn.example/x.js",
		`<img src="http://x.example/a.png">`:                             "http://x.example/a.png",
		`<link rel="stylesheet" href="//x.example/s.css">`:               "//x.example/s.css",
		`<style>body{background:url("https://x.example/b.png")}</style>`: "https://x.example/b.png",
		`<style>@import "theme.css";</style>`:                            "theme.css",
		`<img src="pics/local.png">`:                                     "pics/local.png",
		`<div style="background: url(other.png)"></div>`:                 "other.png",
		`<img srcset="a.png 1x, data:image/png;base64,AA 2x">`:           "a.png",
		`<video poster=" a.png ">`:                                       "a.png", `<object data="a.pdf">`: "a.pdf", `<body background="a.png">`: "a.png", `<svg><use xlink:href="a.svg#x"/></svg>`: "a.svg#x",
		`<svg><image href="a.png"/></svg>`: "a.png", `<style>@import 'a.css'; b{background:url('b.png')}</style>`: "b.png a.css", `<style>b{background:url( c.png )}</style>`: "c.png",
		`<img srcset="a.png, b.png 2x, data:image/png;base64,AA 3x,c.png">`: "a.png b.png c.png", `<img src="FILE:///a"><img src="ws://a"><img src="a b:c.png">`: "FILE:///a ws://a a b:c.png",
		`<a href="a.html" xlink:href="b">x</a><style>b{background:url(#a) url()}</style><p style="color:red" title="url(a.png)">url(a.png)</p><img src=""><img src="#a"><img src="blob:x"><img src="DATA:,x">`: "",
	}
	for tag, want := range loads {
		var got []string
		for _, l := range Offline([]byte("<html><body>" + tag + "</body></html>")) {
			_, u, _ := strings.Cut(l, "> loads ")
			got = append(got, u)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s loads %q; want %q", tag, got, want)
		}
	}
	if got := Offline([]byte(goodPage)); len(got) != 0 {
		t.Errorf("a self-contained page: got %q", got)
	}
}

// T10: a page that loads from outside fails the build, which names the load and removes the page (F6).
// serves: F59.a, IF4.c
func TestBuildRefusesAPageThatLoads(t *testing.T) {
	r := newRig(t)
	r.html = `<html><body><img src="https://x.example/a.png"></body></html>`
	out, err := r.build(t)
	if err == nil || !strings.Contains(err.Error(), "https://x.example/a.png") {
		t.Fatalf("got %v; want a refusal naming the load", err)
	}
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the page stayed: %v", err)
	}
}

// T11: after a build, good or failed, the temporary vault is gone (F11).
func TestTemporaryVaultIsRemoved(t *testing.T) {
	for _, fail := range []bool{false, true} {
		r := newRig(t)
		if fail {
			r.fake.TeachProgram("obs-html", func([]string, string) sio.Result { return sio.Result{Exit: 1, Stderr: "no"} })
		}
		_, err := r.build(t)
		if (err != nil) != fail {
			t.Fatalf("fail %v: got %v", fail, err)
		}
		left, _ := os.ReadDir(r.f.Temp)
		if r.vaultSeen == "" || len(left) != 0 {
			t.Errorf("fail %v: vault %q, left in the temporary folder %v", fail, r.vaultSeen, left)
		}
	}
}

// The style is checked before any program runs (F4).
func TestBuildChecksTheStyleFirst(t *testing.T) {
	r := newRig(t)
	r.f.Style = filepath.Join(t.TempDir(), "none")
	if _, err := r.build(t); err == nil || len(r.fake.SealedLines) != 0 {
		t.Errorf("got %v after runs %q; want a refusal before any run", err, r.fake.SealedLines)
	}
}

func keys(m map[string]string) []string {
	var k []string
	for n := range m {
		k = append(k, n)
	}
	slices.Sort(k)
	return k
}

// PG3.1: a page may set its layout and add files beside the manifest; a file must not leave the vault or replace a
// file the frame writes.
func TestVaultTakesLayoutAndFiles(t *testing.T) {
	p := page()
	p.Layout = "paged"
	p.Files = map[string]string{"manifest.comments.ana.json": "{}"}
	v, err := Vault(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(v["manifest.md"], "layout: paged") {
		t.Errorf("the manifest has not the layout of the page:\n%s", v["manifest.md"])
	}
	if v["manifest.comments.ana.json"] != "{}" {
		t.Errorf("the vault lacks the added file: %v", keys(v))
	}
	for _, bad := range []string{"manifest.md", "cockpit.md", "../out.json", "/etc/x.json", "a/../../x.json", ""} {
		p.Files = map[string]string{bad: "{}"}
		if _, err := Vault(p); err == nil || !strings.Contains(err.Error(), "remedy:") {
			t.Errorf("the file %q gives %v; want a refusal with a remedy", bad, err)
		}
	}
}

// T15 (PG1.4 V9): an unlisted note is a file of the vault and not a line of the manifest; its slug is checked.
func TestUnlistedNotesAreNotInTheContents(t *testing.T) {
	p := page()
	p.Views[1].Unlisted = []Note{{Slug: "row-a", Title: "Row A", Fields: map[string]any{"state": "open"}, Body: "A row."}}
	v := vault(t, p)
	note, ok := v["row-a.md"]
	if !ok {
		t.Fatalf("the vault lacks row-a.md: %q", keys(v))
	}
	if fm, _ := readNote(t, note); fm["state"] != "open" {
		t.Errorf("row-a front matter %v; want state open", fm)
	}
	if strings.Contains(v["manifest.md"], "row-a") {
		t.Errorf("the manifest lists the unlisted note:\n%s", v["manifest.md"])
	}
	for _, bad := range []Note{{Slug: "Row", Title: "x"}, {Slug: "queue", Title: "Twice"}, {Slug: "manifest", Title: "x"}} {
		p := page()
		p.Views[0].Unlisted = []Note{bad}
		if _, err := Vault(p); err == nil || !strings.Contains(err.Error(), "remedy:") {
			t.Errorf("unlisted %q: got %v; want a refusal with a remedy", bad.Slug, err)
		}
	}
}
