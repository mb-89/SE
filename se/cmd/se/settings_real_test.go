package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
		put("se.yaml", "project:\n  name: proj\ncomponents: {se: {config: {sentinel: {rule.chk-001.level: "+l+"}}}}\n")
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

// PS1.4 (SE_REAL=1): a person sets the full process while the daemon runs. Then se next proposes a step of the
// chapters, and se <step> tells what the steps of chapters 5 to 7 need, each with its inputs.
func TestRealTheChaptersAreTheProcess(t *testing.T) {
	r := newFaultRig(t)
	r.commit()
	if got := r.run("next"); !strings.Contains(got, "need") {
		t.Fatalf("se next of a new project: %q; want the step need", got)
	}
	y := "project:\n  name: proj\ncomponents: {se: {config: {process: {process.size: full}}}}\n"
	if err := os.WriteFile(filepath.Join(r.proj, "se.yaml"), []byte(y), 0o600); err != nil {
		t.Fatal(err)
	}
	r.until("se next proposes the kickoff of chapter 1", 10*time.Second, func() bool { return strings.HasPrefix(r.run("next"), "next: 1.0") })
	for step, input := range map[string]string{"5.1": "ch4/decision-criteria/", "6.1": "ch6/kickoff/", "7.1": "ch6/work-plan/"} {
		if got := r.run(step); !strings.HasPrefix(got, step+" ") || !strings.Contains(got, input) {
			t.Errorf("se %s: %q; want the step with its input %s", step, got, input)
		}
	}
}
