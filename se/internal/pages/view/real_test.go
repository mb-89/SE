package view

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/items"
	"se/internal/pages/frame"
	"se/internal/testkit/filtertable"
	"se/internal/testkit/real"
)

// The real suite meets obs, obs-html and the style (SE_REAL=1), as PG1.1's: obs-html of the branch
// claude/se-ui-provisional with obs's programs on the PATH, and a checkout of obs-html-style-generic on that branch
// in SE_OBS_STYLE.

func realFrame(t *testing.T, tools ...string) frame.Frame {
	t.Helper()
	style := real.Obs(t, tools...)
	return frame.Frame{ // the doors as a main builds them (AT1.5 B9)
		Programs: func(env []string) frame.Runner { return programs.Real{Env: append(os.Environ(), env...)} },
		Files:    files.Real{Rules: files.Rules{Temp: os.TempDir()}},
		Clock:    clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)),
		Style:    style,
		Temp:     t.TempDir(),
	}
}

func chapter(t *testing.T, page, slug string) string {
	t.Helper()
	b, err := exec.Command("obs-html", "--print-chapter", page, slug, "--chapter-format", "text").Output()
	if err != nil {
		t.Fatalf("print chapter %s: %v", slug, err)
	}
	return string(b)
}

// build builds p as its snapshot would (HoldsAll) and checks the one offline file.
func build(t *testing.T, f frame.Frame, p frame.Page) string {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "page.html")
	if err := f.Build(p, out); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Errorf("the output folder holds %d files; want one", len(left))
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if loads := frame.Offline(b); len(loads) != 0 {
		t.Errorf("the page loads from outside: %q", loads)
	}
	return out
}

// V-R1: the three modes build with obs and obs-html. obs takes the unlisted item notes into the page, the block
// embed of mode 2 resolves (obs refuses one whose block is missing), and each item's bottom line is in the page.
func TestRealThreeModes(t *testing.T) {
	f := realFrame(t)
	tp := load(t, "work-package.schema.json")
	em, err := Embed(tp, pkg())
	if err != nil {
		t.Fatal(err)
	}
	tb, err := Table(tp, []items.Entry{plain("A", "waiting"), plain("B", "build")}, []string{"state", "estimate_min"})
	if err != nil {
		t.Fatal(err)
	}
	host := build(t, f, frame.Page{Title: "Host", Views: []frame.View{
		{Note: frame.Note{Slug: "plan", Title: "Plan", Body: "Before.\n\n" + em.Markdown + "\nAfter.\n"}, Unlisted: em.Holds.Keep(em)},
		{Note: frame.Note{Slug: "queue", Title: "Queue", Body: tb.Markdown}, Unlisted: tb.Holds.Keep(tb)},
	}})
	plan := chapter(t, host, "plan")
	for _, s := range []string{"Bottom line", "One content per item, in three modes.", "Open the full item", "After."} {
		if !strings.Contains(plan, s) {
			t.Errorf("the plan lacks %q:\n%s", s, plan)
		}
	}
	for slug, want := range map[string]string{"pg1-4": "One content per item", "a": "The first paragraph of A.", "b": "The first paragraph of B."} {
		if c := chapter(t, host, slug); !strings.Contains(c, want) || !strings.Contains(c, "State:") {
			t.Errorf("the unlisted note %s lacks its content:\n%s", slug, c)
		}
	}
	ip, err := Page(tp, pkg())
	if err != nil {
		t.Fatal(err)
	}
	one := build(t, f, ip.Page)
	if c := chapter(t, one, "pg1-4"); !strings.Contains(c, "One content per item") || !strings.Contains(c, "Decisions") {
		t.Errorf("mode 1 lacks the content:\n%s", c)
	}
}

// PG5 (IF4.e): each filter of the one table leaves the same items on a page as in the shell and in a session.
// TestOneFilterLanguage of internal/items/filter gives the table to SE's own filter.
func TestRealOneFilterLanguage(t *testing.T) {
	f := realFrame(t, "node")
	table := filtertable.Read(t)
	var es []items.Entry
	for _, it := range table.Items {
		es = append(es, items.Entry{ID: it.ID, Template: filtertable.Template, Fields: it.Fields, Body: it.Text + "\n"})
	}
	tb, err := Table(load(t, filtertable.Template+".schema.json"), es, []string{"state", "owner"})
	if err != nil {
		t.Fatal(err)
	}
	page := build(t, f, frame.Page{Title: "Work", Views: []frame.View{{Note: frame.Note{Slug: "queue", Title: "Queue", Body: tb.Markdown}, Unlisted: tb.Holds.Keep(tb)}}})
	var texts []string
	for _, x := range table.Cases {
		texts = append(texts, x.Filter)
	}
	b, err := json.Marshal(texts)
	if err != nil {
		t.Fatal(err)
	}
	typed := filepath.Join(t.TempDir(), "filters.json")
	if err := os.WriteFile(typed, b, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", filepath.Join("testdata", "filter.cjs"), page, typed)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err = cmd.Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	var got struct {
		Out []struct {
			Refused bool
			Rows    []string
		}
		Errors []string
	}
	if err := json.Unmarshal(b, &got); err != nil || len(got.Out) != len(texts) || len(got.Errors) > 0 {
		t.Fatalf("%v, %d answers, %v", err, len(got.Out), got.Errors)
	}
	for i, x := range table.Cases {
		var want []string
		for _, id := range x.Finds {
			want = append(want, Slug(id))
		}
		switch g := got.Out[i]; {
		case g.Refused != x.Refused:
			t.Errorf("%q: refused %v; want %v", x.Filter, g.Refused, x.Refused)
		case !g.Refused && !slices.Equal(g.Rows, want):
			t.Errorf("%q leaves %v; want %v", x.Filter, g.Rows, want)
		}
	}
}
