package frame

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/programs"
)

// The real suite meets obs, obs-html and the style (SE_REAL=1). It needs obs-html of the branch
// claude/se-ui-provisional with obs's programs on the PATH, and a checkout of obs-html-style-generic on that branch
// in SE_OBS_STYLE:
//
//	uv tool install "git+https://github.com/mb-89/obs-html@claude/se-ui-provisional" --with-executables-from obs
//	git clone -b claude/se-ui-provisional https://github.com/mb-89/obs-html-style-generic
const install = `uv tool install "git+https://github.com/mb-89/obs-html@claude/se-ui-provisional" --with-executables-from obs; ` +
	`git clone -b claude/se-ui-provisional https://github.com/mb-89/obs-html-style-generic and set SE_OBS_STYLE to it`

func realFrame(t *testing.T) Frame {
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
	return Frame{ // the doors as a main builds them (AT1.5 B9)
		Programs: func(env []string) Runner { return programs.Real{Env: append(os.Environ(), env...)} },
		Files:    tempFiles(),
		Clock:    clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)),
		Style:    style,
		Temp:     t.TempDir(),
	}
}

// T12, the card's test: a page with two views opens offline in one file.
func TestRealPageOpensOfflineInOneFile(t *testing.T) {
	f := realFrame(t)
	dir := t.TempDir()
	out := filepath.Join(dir, "page.html")
	if err := f.Build(page(), out); err != nil {
		t.Fatal(err)
	}
	left, _ := os.ReadDir(dir)
	if len(left) != 1 {
		t.Errorf("the output folder holds %d files; want one", len(left))
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if loads := Offline(b); len(loads) != 0 {
		t.Errorf("the page loads from outside: %q", loads)
	}
	for _, want := range []string{`data-layout="app"`, "[data-top-band] .live-status { display: none; }"} {
		if !bytes.Contains(b, []byte(want)) {
			t.Errorf("the page lacks %s", want)
		}
	}
	// The page stores its chapters packed; obs-html prints each as its text.
	for slug, want := range map[string]string{"cockpit": "Cockpit\nThe cockpit.", "item-a": "Item A\nAn item.", "queue": "Queue\nThe queue."} {
		res, err := exec.Command("obs-html", "--print-chapter", out, slug, "--chapter-format", "text").Output()
		if err != nil || !bytes.Contains(res, []byte(want)) {
			t.Errorf("chapter %s: %q, %v; want %q", slug, res, err, want)
		}
	}
	// obs-html's own rendered check opens the page in a headless Chromium and fails on a console error.
	if res, err := exec.Command("obs-html", "--check-rendered", out).CombinedOutput(); err != nil {
		t.Errorf("obs-html --check-rendered: %v\n%s", err, res)
	}
	if left, _ := os.ReadDir(f.Temp); len(left) != 0 {
		t.Errorf("the temporary vault stayed: %v", left)
	}
}

// T13: the same page and time give the same bytes (F10).
func TestRealSameInputSameBytes(t *testing.T) {
	f := realFrame(t)
	var pages [2][]byte
	for i := range pages {
		out := filepath.Join(t.TempDir(), "page.html")
		if err := f.Build(page(), out); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		pages[i] = b
	}
	if !bytes.Equal(pages[0], pages[1]) {
		t.Errorf("two builds differ: %d and %d bytes", len(pages[0]), len(pages[1]))
	}
}
