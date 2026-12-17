package review

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/pages/frame"
)

// The real suite needs obs and obs-html from their provisional branches and a style folder, as PG1.1's real suite
// (se/internal/pages/frame/real_test.go) says. Browser tests at 412 px wait for O8 and the page test kit (PG1.5).

func realFrame(t *testing.T) frame.Frame {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	for _, p := range []string{"obs-document", "obs-html"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Fatalf("%s is not installed; remedy: install obs-html as the frame's real suite says", p)
		}
	}
	style := os.Getenv("SE_OBS_STYLE")
	if style == "" {
		t.Fatal("SE_OBS_STYLE is not set; remedy: check out obs-html-style-generic as the frame's real suite says")
	}
	return frame.Frame{ // the doors as a main builds them (AT1.5 B9)
		Programs: func(env []string) frame.Runner { return programs.Real{Env: append(os.Environ(), env...)} },
		Files:    files.Real{Rules: files.Rules{Temp: os.TempDir()}},
		Clock:    clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)),
		Style:    style,
		Temp:     t.TempDir(),
	}
}

// queuePage has the chapters and the row the fixtures name.
func queuePage() frame.Page {
	return frame.Page{Title: "Queue", Views: []frame.View{{
		Note: frame.Note{Slug: "queue", Title: "Queue", Body: "Press Bless to bless.\n\n| ID | estimate |\n|---|---|\n| PG1.2 | 300 |\n"},
		Items: []frame.Note{
			{Slug: "pg3-1", Title: "PG3.1", Body: "Review copy, shown paged."},
			{Slug: "pg1-2", Title: "PG1.2", Body: "Snapshots."},
		},
	}}}
}

// buildReal stores the fixtures, feeds them into the page in the view and builds it with obs.
func buildReal(t *testing.T, f frame.Frame, view string, fixtures ...string) (string, *Intake) {
	t.Helper()
	in, s, _ := rig()
	for _, name := range fixtures {
		take(t, in, fixture(t, name))
	}
	files, err := Feed(s)
	if err != nil {
		t.Fatal(err)
	}
	p := queuePage()
	p.Files = files
	if p, err = View(p, view); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "queue.html")
	if err := f.Build(p, out); err != nil {
		t.Fatalf("obs refused the stored comments: %v", err)
	}
	return out, in
}

// R-R1: the stored comments of every fixture pass obs's own check at the build.
func TestRealFixturesPassObsSchema(t *testing.T) {
	f := realFrame(t)
	buildReal(t, f, "page", "ana-all.json", "ben-one.json")
}

// R-R2: the page carries the stored comments; obs-html extracts them, and the intake sees them as the same.
func TestRealSnapshotCarriesComments(t *testing.T) {
	f := realFrame(t)
	out, in := buildReal(t, f, "page", "ana-all.json", "ben-one.json")
	dir := t.TempDir()
	res, err := exec.Command("obs-html", "--extract-comments", out, "--comments-output", filepath.Join(dir, "back.json")).CombinedOutput()
	if err != nil {
		t.Fatalf("obs-html --extract-comments: %v\n%s", err, res)
	}
	for file, want := range map[string]Result{"back.ana-lima.json": {Same: 7}, "back.ben-okafor.json": {Same: 1}} {
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatalf("obs-html wrote no %s: %v\n%s", file, err, res)
		}
		got, err := in.Take(queue, b)
		if err != nil || got != want {
			t.Errorf("%s gives %+v, %v; want %+v", file, got, err, want)
		}
	}
}

// R-R3: the document view opens paged; the page view keeps the app layout.
func TestRealDocumentView(t *testing.T) {
	f := realFrame(t)
	for view, want := range map[string]string{"document": `data-layout="paged"`, "page": `data-layout="app"`} {
		out, _ := buildReal(t, f, view, "ana-one.json")
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(b, []byte(want)) {
			t.Errorf("view %s: the page lacks %s", view, want)
		}
	}
}
