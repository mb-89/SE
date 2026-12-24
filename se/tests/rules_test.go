package tests

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// HND1: the standing rules and the design principles reach the prompt of every agent. CLAUDE.md, which the harness loads at the
// start of each session and each worker, imports both files, and no text that an agent gets repeats a rule of them.
func TestTheRulesLoadIntoEachPrompt(t *testing.T) {
	read := func(p string) string {
		t.Helper()
		b, err := os.ReadFile("../../" + p)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "\r", "")
	}
	head := read("CLAUDE.md")
	var loads []string
	for _, l := range strings.Split(head, "\n") { // an import counts only as a line of its own: in code it is plain text
		if f, ok := strings.CutPrefix(l, "@"); ok {
			loads = append(loads, f)
		}
	}
	if want := []string{"RULES.md", "PRINCIPLES.md"}; !slices.Equal(loads, want) {
		t.Fatalf("CLAUDE.md loads %v; want %v", loads, want)
	}
	texts := map[string]string{"CLAUDE.md": head, "the agent se": read("se/internal/agent/agents/se.md")}
	for _, f := range loads {
		rules := regexp.MustCompile(`(?m)^- \*\*([^*]+)\*\*`).FindAllStringSubmatch(read(f), -1)
		if len(rules) == 0 {
			t.Errorf("%s has no rule", f)
		}
		for _, r := range rules {
			for name, text := range texts {
				if strings.Contains(text, r[1]) {
					t.Errorf("%s repeats %q of %s; one of the two gets old", name, r[1], f)
				}
			}
		}
	}
}

// se test finds the tests that read a changed text from the disk by the paths in their code (testsel, readers). It does not look into
// the test kits and the helpers of se/tests, so a kit names no path that leads out of its folder: the test that uses it hands the path in.
// serves: C10
func TestNoTestKitReadsTheTree(t *testing.T) {
	leads := regexp.MustCompile("[\"`/]\\.\\.[\"`/]|\\b(Getwd|runtime\\.Caller|PWD)\\b|--show-(toplevel|cdup)|Command\\(\"go\"")
	may := map[string]string{
		"../internal/testkit/golden/golden.go": "it reads the testdata of the test that calls it",
		"../internal/testkit/hubkit/hubkit.go": "it reads the contracts, and each test that uses it is built with them",
	}
	kits := 0
	look := func(p string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		if strings.Contains(string(b), "\npackage main\n") {
			return err // a command, no kit
		}
		kits++
		name := filepath.ToSlash(p)
		if at := leads.Find(regexp.MustCompile(`(?m)^\s*//.*`).ReplaceAll(b, nil)); (at != nil) != (may[name] != "") {
			t.Errorf("%s: it leads out of its folder with %q, and the reason for it is %q", name, at, may[name])
		}
		return err
	}
	err := errors.Join(filepath.WalkDir("../internal/testkit", look), filepath.WalkDir(".", look))
	if err != nil || kits < 10 {
		t.Fatalf("%d files of kits, %v", kits, err)
	}
}
