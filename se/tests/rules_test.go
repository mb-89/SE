package tests

import (
	"os"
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
