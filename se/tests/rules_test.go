package tests

import (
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

// No build says that a test reads the text of an agent from the disk, so .github/checks.yaml names each such test: a changed sentence
// runs them, and not each test of SE. This test finds the ones that name a text. One that walks a folder must be put there by hand.
// serves: C10
func TestTheListNamesEachReaderOfAnAgentText(t *testing.T) {
	list, err := os.ReadFile("../../.github/checks.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := regexp.MustCompile("[\"`]((?:\\.\\./)*agents|(?:\\.\\./)+[a-z/]+/agents)/[a-z-]+\\.md[\"`]")
	built := "se/internal/install/" // its build holds the texts
	found := 0
	err = filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		name := "se" + strings.TrimPrefix(filepath.ToSlash(p), "..")
		for _, m := range text.FindAllString(string(b), -1) {
			if _, err := os.Stat(filepath.Join(filepath.Dir(p), strings.Trim(m, "\"`"))); err != nil {
				continue // the path of another tree
			}
			found++
			if !strings.Contains(string(list), "- "+name+"\n") && !strings.HasPrefix(name, built) {
				t.Errorf("%s reads %s; name it at the check \"texts of the agents\" in .github/checks.yaml", name, m)
			}
		}
		return nil
	})
	if err != nil || found < 5 {
		t.Fatalf("%d readers found, %v", found, err)
	}
}
