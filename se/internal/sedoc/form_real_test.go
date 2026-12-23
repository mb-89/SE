package sedoc_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"se/internal/io/programs"
	"se/internal/sedoc"
	"se/std"
	"se/tests/pages"
)

// The real suite (SE_REAL=1): the pages with a picture, a grid, a wide table and long texts show no fault of the page test
// kit in Chromium, on a phone and on a wide screen. SE_SHOTS keeps an agent's pictures.
func TestRealFormPages(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	if err := exec.Command("node", "-e", "require('playwright')").Run(); err != nil {
		t.Skipf("node with Playwright is not there: %v; remedy: %s", err, pages.Install)
	}
	for _, name := range []string{"context", "applicability-matrix", "options", "modules", "vision"} {
		tp, err := sedoc.Load(std.FS, "form/"+name)
		if err != nil {
			t.Fatal(err)
		}
		page, _, err := tp.Render(sedoc.Doc{Template: tp.Ref(), ID: "D1", State: sedoc.Complete, Instance: tp.Valid["bike-light.json"]})
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(t.TempDir(), name+".html")
		if err := os.WriteFile(p, page, 0o600); err != nil {
			t.Fatal(err)
		}
		kit := pages.Kit{Programs: programs.Real{}, Shots: os.Getenv("SE_SHOTS")}
		if r := kit.Check(p, page, func(string) (bool, string) { return true, "" }, nil); len(r.Findings) > 0 {
			t.Error(r)
		}
	}
}
