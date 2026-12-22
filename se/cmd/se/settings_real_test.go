package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// SE_REAL=1: se check right after an edit of se.yaml by hand goes by the new setting, each time.
func TestRealACheckSeesTheSettingOfNow(t *testing.T) {
	r := newFaultRig(t)
	put := func(p, text string) {
		t.Helper()
		f := filepath.Join(r.proj, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	level := func(l string) {
		put("se.yaml", "project:\n  name: proj\ncomponents: {se: {config: {checks: {rule.chk-001.level: "+l+"}}}}\n")
	}
	put("docs/need.md", "# Need\n\n## Checks\n\n- R1: It holds the pressure. Check: look whether the rig holds the pressure.\n")
	level("warning")
	r.commit()
	r.run("check", "--all")
	for i := range 6 {
		l, want := "off", false
		if i%2 == 1 {
			l, want = "warning", true
		}
		level(l)
		if got := r.run("check", "docs/need.md"); strings.Contains(got, "R1 has no example") != want {
			t.Errorf("edit %d, chk-001 is %s: %q", i, l, got)
		}
	}
}
