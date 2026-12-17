package pages

import (
	"os"
	"os/exec"
	"path/filepath"
	"se/internal/io/files"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/programs"
	"se/internal/pages/frame"
)

// The real suite opens pages in Chromium through Node and Playwright (SE_REAL=1). With SE_REAL=1 and no node or
// Playwright, it fails and names the install (K3).
func realKit(t *testing.T) Kit {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	if err := exec.Command("node", "-e", "require('playwright')").Run(); err != nil {
		t.Fatalf("node with Playwright is not there (%v); remedy: %s", err, Install)
	}
	return Kit{Programs: programs.Real{}}
}

// page writes a fixture page into a temporary folder: the clean page with a fault at a marker, or a whole change.
func page(t *testing.T, b []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "page.html")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

var stale = []Refusal{{Request: "answers/submit", Cause: "The answer is stale.", Expectation: "An answer to the item as it is now.", Remedy: "Reload the page and answer again."}}

func checks(r Report) string {
	var c []string
	for _, f := range r.Findings {
		c = append(c, f.Check)
	}
	return strings.Join(c, " ")
}

// B-1, the card: a clipped label, an overflow and an enabled unavailable action each fail the kit in a real
// browser; the clean page passes. Each fault passes stage 1, so stage 2 finds it.
func TestRealCardFaults(t *testing.T) {
	k := realKit(t)
	clean := []byte(clean(t))
	if r := k.Check(page(t, clean), clean, avail, stale); len(r.Findings) != 0 || r.Stage != 2 {
		t.Fatalf("the clean page:\n%s", r)
	}
	for _, c := range []struct{ name, marker, text, check, want string }{
		{"clipped label", "main", `<p class="label" style="width: 80px; white-space: nowrap; overflow: hidden">A long label that is cut off</p>`, "clipped", "p.label"},
		{"overflow", "main", `<div class="wide" style="width: 900px">Wide</div>`, "overflow", "412px"},
		{"enabled unavailable action", "script", `<script>document.getElementById("start").disabled = false;</script>`, "unavailable", "work/start"},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := fault(t, c.marker, c.text)
			r := k.Check(page(t, b), b, avail, nil)
			found := false
			for _, f := range r.Findings {
				found = found || (f.Check == c.check && strings.Contains(f.Where+" "+f.Msg, c.want))
			}
			if r.Stage != 2 || !found {
				t.Errorf("want a stage 2 %s finding naming %s; got:\n%s", c.check, c.want, r)
			}
		})
	}
}

// B-2: a refusal shows its cause, expectation and remedy; a page that drops the remedy fails.
func TestRealRefusalShows(t *testing.T) {
	k := realKit(t)
	b := []byte(strings.Replace(clean(t), "[v.cause, v.expectation, v.remedy]", "[v.cause, v.expectation]", 1))
	r := k.Check(page(t, b), b, avail, stale)
	if checks(r) != "refusal" || !strings.Contains(r.Findings[0].Msg, "Reload the page and answer again.") {
		t.Errorf("want one refusal finding naming the remedy; got:\n%s", r)
	}
}

// B-3: with Shots set, four screenshots, light and dark at 412 px and 1280 px; the report names none.
func TestRealScreenshots(t *testing.T) {
	k := realKit(t)
	k.Shots = t.TempDir()
	b := []byte(clean(t))
	r := k.Check(page(t, b), b, avail, nil)
	for _, n := range []string{"412-light.png", "412-dark.png", "1280-light.png", "1280-dark.png"} {
		if st, err := os.Stat(filepath.Join(k.Shots, n)); err != nil || st.Size() == 0 {
			t.Errorf("screenshot %s: %v", n, err)
		}
	}
	if strings.Contains(r.String(), ".png") {
		t.Errorf("the report names a screenshot:\n%s", r)
	}
}

// B-4: with no node on the PATH, stage 2 fails and names the install.
func TestRealNoBrowser(t *testing.T) {
	k := realKit(t)
	t.Setenv("PATH", t.TempDir())
	b := []byte(clean(t))
	r := k.Check(page(t, b), b, avail, nil)
	if checks(r) != "browser" || !strings.Contains(r.Findings[0].Msg, Install) {
		t.Errorf("want one browser finding naming the install; got:\n%s", r)
	}
}

// B-5: a page built by PG1.1's frame runs both stages. Its findings are obs-html's and the style's, logged for the
// person's obs work; this test fails only when a stage cannot run.
func TestRealFramePage(t *testing.T) {
	k := realKit(t)
	style := os.Getenv("SE_OBS_STYLE")
	if _, err := exec.LookPath("obs-html"); err != nil || style == "" {
		t.Fatal("obs-html and SE_OBS_STYLE are needed, as for PG1.1's real suite (se/internal/pages/frame/real_test.go)")
	}
	f := frame.Frame{ // the doors as a main builds them (AT1.5 B9)
		Programs: func(env []string) frame.Runner { return programs.Real{Env: append(os.Environ(), env...)} },
		Files:    files.Real{Rules: files.Rules{Temp: os.TempDir()}},
		Style:    style,
	}
	f.Clock = clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	f.Temp = t.TempDir()
	out := filepath.Join(t.TempDir(), "page.html")
	p := frame.Page{Title: "SE cockpit", Views: []frame.View{
		{Note: frame.Note{Slug: "cockpit", Title: "Cockpit", Body: "The cockpit."},
			Items: []frame.Note{{Slug: "item-a", Title: "Item A", Fields: map[string]any{"state": "open"}, Body: "An item."}}},
		{Note: frame.Note{Slug: "queue", Title: "Queue", Body: "The queue."}},
	}}
	if err := f.Build(p, out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	stage1 := Static(b, avail)
	t.Logf("stage 1 on the file: %d findings", len(stage1))
	for _, f := range stage1 {
		t.Log(f)
	}
	s, err := k.snapshot(out, nil)
	if err != nil {
		t.Fatal(err)
	}
	stage2 := Layout(s, avail, nil)
	t.Logf("stage 2: %d findings", len(stage2))
	for _, f := range stage2 {
		t.Log(f)
	}
}
