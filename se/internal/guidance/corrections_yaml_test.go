package guidance

import (
	"strings"
	"testing"
)

// T4 (ST1.9 D4): se correct keeps corrections in .se/corrections.yaml; a new file starts with its format line; a
// second correction keeps the person's comment and check line; the same words again are kept once.
func TestCorrectionsYAML(t *testing.T) {
	if correctionsPath != ".se/corrections.yaml" {
		t.Fatalf("path %s", correctionsPath)
	}
	x, tree := seProject(t, nil)
	if a := Correct(x, []string{"Use tabs"}); a.Result != "kept as c-001; proposed check: none (derive one from the words)" {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read(correctionsPath)
	if !strings.HasPrefix(string(b), "format: corrections/1\n") {
		t.Fatalf("new file:\n%s", b)
	}
	_ = tree.Seed(correctionsPath, []byte(strings.Replace(string(b), "words: Use tabs", "words: Use tabs\n    # the team agreed\n    check: fmt-001", 1)))
	if a := Correct(x, []string{"Never commit generated files"}); a.Result != "kept as c-002; proposed check: none (derive one from the words)" {
		t.Fatalf("%+v", a)
	}
	if a := Correct(x, []string{"use tabs."}); a.Result != "c-001 already kept; its check is fmt-001" {
		t.Fatalf("%+v", a)
	}
	b, _ = tree.Read(correctionsPath)
	for _, s := range []string{"# the team agreed", "check: fmt-001", "id: c-002", "words: Never commit generated files"} {
		if !strings.Contains(string(b), s) {
			t.Errorf("no %q in\n%s", s, b)
		}
	}
}
