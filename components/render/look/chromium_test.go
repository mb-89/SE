package look

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// planted is a page with a row wider than any screen, an empty chapter and a script that throws.
const planted = `<!doctype html>
<html><head><meta name="viewport" content="width=device-width, initial-scale=1">
<style>body {margin: 0; font: 16px sans-serif} section {padding: 8px}</style></head>
<body>
<section id="wide"><h2>Wide</h2><div class="row" style="width: 2000px">A row wider than any screen.</div></section>
<section id="blank"></section>
<section id="fine"><h2>Fine</h2><p>Text that fits.</p></section>
<script>throw new Error("planted");</script>
</body></html>
`

// The contract test of the browser half: it runs the real Chromium the machine has, and skips
// where it has none.
func TestLookFindsThePlantedOverflowEmptyChapterAndScriptErrorAndShootsOnRequest(t *testing.T) {
	if _, skip := findChromium(); skip != "" {
		t.Skip(skip)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "planted.html")
	if err := os.WriteFile(path, []byte(planted), 0o644); err != nil {
		t.Fatal(err)
	}
	shots := filepath.Join(dir, "shots")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var out, errs bytes.Buffer
	if code := Look(ctx, path, nil, shots, Chromium, &out, &errs); code != 1 {
		t.Fatalf("Look = %d, stdout %q, stderr %q", code, out.String(), errs.String())
	}
	want := []string{
		`look: wide (every view): div.row "A row wider than any screen.": overflow: reaches past the viewport`,
		"look: blank (every view): chapter: empty: no text and no media",
		"look: page (every view): script: script error: planted",
		"look: 3 finding(s) in planted.html, 3 chapter(s) at phone-light, phone-dark, desktop-light, desktop-dark",
	}
	if got := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n"); !reflect.DeepEqual(got, want) {
		t.Fatalf("stdout:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	var shot []string
	for _, chapter := range []string{"wide", "blank", "fine"} {
		for _, device := range []string{"phone", "desktop"} {
			shot = append(shot, chapter+"-"+device+"-light.png")
		}
	}
	sort.Strings(shot)
	if got := names(t, shots); !reflect.DeepEqual(got, shot) {
		t.Fatalf("shots %v, want %v", got, shot)
	}
	for _, name := range shot {
		data, err := os.ReadFile(filepath.Join(shots, name))
		if err != nil || !bytes.HasPrefix(data, []byte("\x89PNG")) {
			t.Fatalf("%s is no PNG (%v)", name, err)
		}
	}
}
