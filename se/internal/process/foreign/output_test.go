package foreign_test

import (
	"regexp"
	"strings"
	"testing"

	"se/internal/process/foreign"
)

// The lines say how SE works in a foreign project, what the project may get and how its own skills run, in sentences of at most 25 words.
func TestOutputLines(t *testing.T) {
	lines := foreign.Output()
	want := [][]string{{"where the project says nothing else", "none of SE's rules", "CLAUDE.md, AGENTS.md or any other file"}, {"obs", "standalone HTML", "never a source vault"}, {"as written", "process wins"}, {"rounds the project names", "go on"}}
	if len(lines) != len(want) {
		t.Fatalf("%d lines, want %d", len(lines), len(want))
	}
	for i, words := range want {
		for _, w := range words {
			if !strings.Contains(lines[i], w) {
				t.Errorf("line %d lacks %q: %s", i+1, w, lines[i])
			}
		}
		for _, s := range regexp.MustCompile(`\.\s|\.$`).Split(lines[i], -1) {
			if n := len(strings.Fields(s)); n > 25 {
				t.Errorf("%d words: %s", n, s)
			}
		}
	}
}

// The statement ends with these lines in their order, after the house rules.
func TestStatementHoldsTheOutputLines(t *testing.T) {
	text := foreign.Rules{Written: []string{"AGENTS.md"}}.Text()
	house, found := strings.CutSuffix(text, "\n"+strings.Join(foreign.Output(), "\n"))
	if !found || !strings.HasSuffix(house, "Follow the style that the code shows.") {
		t.Errorf("the statement:\n%s", text)
	}
}
