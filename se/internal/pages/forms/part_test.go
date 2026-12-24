package forms

import (
	"html"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/pages/data"
	"se/internal/pages/forms/widgets"
	"se/internal/pages/frame"
	"se/internal/sedoc"
	"se/process/pages/form"
)

// PG2.3 (IF5.a): se snapshot makes the form of an item by its ID, or by its file, into the folder that Git leaves out.
func TestSnapshotOfAnItem(t *testing.T) {
	w := newWorld(t, map[string]string{"docs/req/f1.md": requirement})
	ask := func(item string) ([]msg.Message, error) {
		return w.agent.Call(data.SnapshotName, &msg.Request{Kind: data.SnapshotName, Actor: "agent", Session: "s-1", Args: map[string]any{"page": "form-requirement", "choices": "item=" + item}})
	}
	stop, err := w.pages.Serve()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	for _, item := range []string{"F1", "docs/req/f1.md"} {
		ms, err := ask(item)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := w.tree.Read(ms[0].(*msg.Answer).Link)
		d, err := sedoc.Pull(b)
		if err != nil || d.ID != "F1" || sedoc.Meta(b, sedoc.HomeMeta) != "docs/req/f1.md" || !strings.Contains(string(b), "<h1>F1 Old</h1>") {
			t.Errorf("%s: %+v %v", item, d, err)
		}
	}
	if b, _ := w.tree.Read("review/.gitignore"); string(b) != "*\n" {
		t.Errorf("review/ goes into Git: %q", b)
	}
	_, err = ask("F9")
	if r, ok := err.(*msg.Refusal); !ok || r.ID != errid.PagesFormGone {
		t.Errorf("an ID that nothing has: %v", err)
	}
	// the project gets a template of its own, and the next form is of that one
	_ = w.tree.Seed("templates/module.yaml", []byte("templates:\n  data: [requirement]\n"))
	_ = w.tree.Seed("templates/requirement/content.cue", []byte("template: {name: \"requirement\", version: \"1.0.0\", extends: \"se-std/item/requirement\"}\n\n#Requirement: open & {\n\t// Who answers.\n\towner!: string\n}\n"))
	ms, err := ask("new")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := w.tree.Read(ms[0].(*msg.Answer).Link); !strings.Contains(string(b), "project/requirement@1.0.0") {
		t.Error("the form is not of the template that the project has now")
	}
	stop()
	if _, err := ask("new"); err == nil {
		t.Error("a form is made after the stop")
	}
}

// PG15 (IF4.c): se snapshot docs makes the documentation as one file. It holds the help of SE and the learning path of the
// project. PG8: se snapshot process makes the process view. An unknown page names those that there are.
func TestSnapshotOfAPageThatShows(t *testing.T) {
	w := newWorld(t, map[string]string{"stories/README.md": "---\nkind: learning-path\n---\n\n# Path\n\nThe first day.\n"})
	w.pages.Build = func(p frame.Page) ([]byte, error) { // the notes, as obs gets them
		files, err := frame.Vault(p)
		return []byte("<html><head></head><body>" + strings.Join(slices.Sorted(maps.Values(files)), "\n") + "</body></html>"), err
	}
	stop, err := w.pages.Serve()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	ask := func(page string) ([]msg.Message, error) {
		return w.agent.Call(data.SnapshotName, &msg.Request{Kind: data.SnapshotName, Actor: "agent", Session: "s-1", Args: map[string]any{"page": page}})
	}
	ms, err := ask("docs")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := w.tree.Read(ms[0].(*msg.Answer).Link)
	for _, want := range []string{"The first day.", "## chk-001\n", "## requirement.status\n", "One of: review, done. Required.", "Static snapshot of docs"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if ms, err = ask("process"); err != nil {
		t.Fatal(err)
	}
	if b, _ := w.tree.Read(ms[0].(*msg.Answer).Link); !strings.Contains(string(b), "# SE does not know the step states yet") {
		t.Errorf("the process view: %.300s", b)
	}
	if _, err := ask("nosuch"); err == nil || !strings.Contains(err.Error(), "docs") {
		t.Errorf("an unknown page: %v", err)
	}
}

// PG15: without obs, obs-html or the style of the pages, no page is made, and the refusal says how to get them.
func TestAPageNeedsObs(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Temp: "/tmp"})
	for _, name := range []string{"style.css", "assets.json"} {
		if err := tree.Seed("/tmp/style/"+name, []byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	for want, c := range map[string]struct{ has, style string }{
		"obs-document is not on the PATH": {"obs-html", "/tmp/style"}, "obs-html is not on the PATH": {"obs-document", "/tmp/style"}, "the folder /none holds no style": {"obs-document obs-html", "/none"}} {
		_, err := builder(frame.Frame{Files: tree, Style: c.style, Temp: "/tmp"}, func(p string) bool { return slices.Contains(strings.Fields(c.has), p) })(frame.Page{})
		if r, ok := err.(*msg.Refusal); !ok || r.ID != errid.PagesObs || r.Cause != want || !strings.Contains(r.Remedy, "uv tool install") {
			t.Errorf("%v; want %q", err, want)
		}
	}
	if s := sio.ObsStyle(map[string]string{"HOME": "/h"}); s != "/h/.se/obs-style" {
		t.Errorf("the style is %s", s)
	}
}

// The style lies in the installation (sio.ObsStyle). When SE may not read there, the page says so, and not that there is no style.
func TestARefusedStyleIsNoMissingStyle(t *testing.T) {
	env := map[string]string{"HOME": "/h"}
	tree := fakefiles.NewFake(filerules.Rules{Install: "/h/.se", Home: "/h", Temp: "/tmp"})
	for _, name := range []string{"style.css", "assets.json"} {
		if err := tree.Seed(sio.ObsStyle(env)+"/"+name, []byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	if err := frame.CheckStyle(gate.Files(pages.ModuleName, env, tree, nil), sio.ObsStyle(env)); err != nil {
		t.Errorf("the pages cannot read their style: %v", err)
	}
	_, err := builder(frame.Frame{Files: gate.Files("log", env, tree, nil), Style: sio.ObsStyle(env)}, func(string) bool { return true })(frame.Page{})
	if !gate.Refused(err) {
		t.Errorf("a refused style: %v", err)
	}
}

// PG2.3: two files with one ID are refused, for nobody knows which one is meant.
func TestAnIDOfTwoFilesIsRefused(t *testing.T) {
	w := newWorld(t, map[string]string{"docs/req/a.md": requirement, "docs/req/b.md": requirement})
	if _, err := w.pages.find(&msg.Request{Actor: "person"}, "F1"); err == nil || !strings.Contains(err.Error(), "docs/req/a.md, docs/req/b.md") {
		t.Errorf("%v", err)
	}
}

// code finds what only the makers of a template read: CUE, and the number of a decision or a requirement in brackets.
var code = regexp.MustCompile(`=~|!=|\s& |_\|_|\[\.\.\.|\bDEC-|\([A-Z]+\d+(\.\w+)?[),]|\bstring\b|\bint\b|\bSET\d|>=\d`)

var markup = regexp.MustCompile(`(?s)<style.*?</style>|<script.*?</script>|<[^>]*>`)

// PG2.3 (IF4.c): a person never reads CUE or the number of a decision, in no form and in no message, whatever is wrong
// with the answers.
func TestAPersonReadsWords(t *testing.T) {
	w := newWorld(t, nil)
	ts, err := form.Templates(w.pages.in)
	if err != nil {
		t.Fatal(err)
	}
	for _, tp := range ts {
		k, err := w.kind(tp.Ref)
		if err != nil {
			t.Fatal(err)
		}
		say := func(what, s string) {
			if hit := code.FindString(s); hit != "" {
				t.Errorf("%s, %s: %q in %s", tp.Slug, what, hit, s)
			}
		}
		page, err := form.Draw(tp, nil, w.pages.in.Tokens)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range markup.Split(string(page), -1) {
			say("the page", html.UnescapeString(x))
		}
		fields, err := widgets.Fields(k.Schema(), map[string]any{})
		if err != nil {
			t.Fatal(err)
		}
		wrong := map[string]any{}
		for _, f := range fields {
			wrong[f.Name] = map[string]any{"no": 1.0}
		}
		for _, doc := range []map[string]any{{}, wrong, {"colour": "red"}} {
			for _, p := range k.check(doc) {
				say(p.Pointer, p.Text)
				if !strings.HasSuffix(p.Text, ".") || strings.Contains(p.Text, ": .") {
					t.Errorf("%s: %s says %q", tp.Slug, p.Pointer, p.Text)
				}
			}
		}
	}
	doc := pugh(t)
	k, _ := w.kind(ref(t, "pugh"))
	var broken func(at string, v any)
	broken = func(at string, v any) {
		for _, x := range []any{"?!", nil} {
			for _, p := range k.check(set(t, doc, at, x)) {
				if hit := code.FindString(p.Text); hit != "" {
					t.Errorf("pugh, %s: %q in %s", at, hit, p.Text)
				}
			}
		}
		switch y := v.(type) {
		case map[string]any:
			for _, n := range slices.Sorted(maps.Keys(y)) {
				broken(at+"/"+n, y[n])
			}
		case []any:
			broken(at+"/"+strconv.Itoa(0), y[0])
		}
	}
	for _, n := range slices.Sorted(maps.Keys(doc)) {
		broken("/"+n, doc[n])
	}
}

// Two projects, or two tasks of one, can make a page at the same time: each has a file of its own in the temp folder.
func TestTwoPagesAtOnceHaveAFileEach(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Temp: "/tmp"})
	for _, name := range []string{"style.css", "assets.json"} {
		if err := tree.Seed("/tmp/style/"+name, []byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	make := func(text string, meanwhile func()) (page string) {
		run := programs.NewFake()
		run.TeachProgram("obs-document", func([]string, string) sio.Result { return sio.Result{} })
		run.TeachProgram("obs-html", func(args []string, _ string) sio.Result {
			if err := tree.Seed(args[1], []byte(text)); err != nil {
				t.Fatal(err)
			}
			meanwhile()
			return sio.Result{}
		})
		f := frame.Frame{Files: tree, Clock: clock.NewFake(time.Unix(0, 0)), Style: "/tmp/style", Temp: "/tmp",
			Programs: func([]string) frame.Runner { return run }}
		b, err := builder(f, func(string) bool { return true })(frame.Page{Title: "T", Views: []frame.View{{Note: frame.Note{Slug: "n", Title: "N", Body: "b"}}}})
		if err != nil {
			t.Errorf("the page %q: %v", text, err)
		}
		return string(b)
	}
	other := ""
	first := make("<html>one</html>", func() { other = make("<html>two</html>", func() {}) })
	if first != "<html>one</html>" || other != "<html>two</html>" {
		t.Errorf("the pages are %q and %q", first, other)
	}
}
