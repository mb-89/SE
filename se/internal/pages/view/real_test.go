package view

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/items"
	"se/internal/pages/frame"
)

// The real suite meets obs, obs-html and the style (SE_REAL=1), as PG1.1's: obs-html of the branch
// claude/se-ui-provisional with obs's programs on the PATH, and a checkout of obs-html-style-generic on that branch
// in SE_OBS_STYLE.
const install = `uv tool install "git+https://github.com/mb-89/obs-html@claude/se-ui-provisional" --with-executables-from obs; ` +
	`git clone -b claude/se-ui-provisional https://github.com/mb-89/obs-html-style-generic and set SE_OBS_STYLE to it`

func realFrame(t *testing.T) frame.Frame {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	for _, p := range []string{"obs-document", "obs-html"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Fatalf("%s is not installed; remedy: %s", p, install)
		}
	}
	style := os.Getenv("SE_OBS_STYLE")
	if style == "" {
		t.Fatalf("SE_OBS_STYLE is not set; remedy: %s", install)
	}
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
