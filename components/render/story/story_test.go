package story

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func p(s string) *string { return &s }

func slide(part *string, claim, evidence, titled *string) string {
	var out []string
	if part != nil {
		out = append(out, "---", "part: "+*part, "---")
	}
	if titled != nil {
		out = append(out, "# "+*titled, "")
	}
	if claim != nil {
		out = append(out, "## Claim", "", *claim, "")
	}
	if evidence != nil {
		out = append(out, "## Evidence", "", *evidence, "")
	}
	return strings.Join(out, "\n")
}

func step(part string) *string {
	return p(slide(p(part), p("The actor does one thing."), p("It ran."), p("A slide")))
}

func arc(extra map[string]*string) map[string]*string {
	notes := map[string]*string{"p": step("problem"), "s": step("start"), "a": step("step"), "r": step("result")}
	for k, v := range extra {
		notes[k] = v
	}
	return notes
}

func manifest(names []string, actor *string) string {
	front := []string{"---", "title: A story"}
	if actor != nil {
		front = append(front, *actor)
	}
	front = append(front, "---", "")
	for _, name := range names {
		front = append(front, "- [["+name+"|"+strings.ToUpper(name[:1])+name[1:]+"]]")
	}
	return strings.Join(front, "\n") + "\n"
}

func problems(notes map[string]*string, names []string, actor *string) []string {
	return Check("deck.md", manifest(names, actor), notes).Problems
}

func run(t *testing.T, path string) []string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	notes := map[string]*string{}
	for _, name := range Slides(string(text)) {
		notes[name] = readText(filepath.Join(filepath.Dir(path), name+".md"))
	}
	return Render(Check(filepath.Base(path), string(text), notes))
}

var alice = p("actor: alice")

func TestTheExampleTellsTheWholeArcWithFourClaimsNotYetRun(t *testing.T) {
	want := []string{"story: Copilot install pass", "actor: The owner", "slides: 6, steps: 3", "not yet run: 4 of 6 evidence halves", "problems: none"}
	if got := run(t, filepath.Join("copilot-install", "deck.md")); !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestTheBareTemplateLacksExactlyTheProblemStartAndResult(t *testing.T) {
	var got []string
	for _, line := range run(t, filepath.Join("template", "deck.md")) {
		if strings.Contains(line, ".md: ") {
			got = append(got, line)
		}
	}
	if !reflect.DeepEqual(got, []string{"deck.md: no problem slide", "deck.md: no start slide", "deck.md: no result slide"}) {
		t.Fatalf("%q", got)
	}
}

func TestAMissingEvidenceSectionAndAnEmptyClaimAreNamedWithTheirSlide(t *testing.T) {
	notes := arc(map[string]*string{"a": p(slide(p("step"), p("c"), nil, p("A"))), "b": p(slide(p("step"), p(""), p("e"), p("B")))})
	if got := problems(notes, []string{"p", "s", "a", "b", "r"}, alice); !reflect.DeepEqual(got, []string{"a.md: no evidence half", "b.md: no claim half"}) {
		t.Fatalf("%q", got)
	}
}

func TestEachProblemPrintsForItsCase(t *testing.T) {
	order := []string{"p", "s", "a", "r"}
	seven := arc(nil)
	sevenNames := []string{"p", "s", "a"}
	for n := 0; n < 6; n++ {
		seven[fmt.Sprintf("a%d", n)] = step("step")
		sevenNames = append(sevenNames, fmt.Sprintf("a%d", n))
	}
	sevenNames = append(sevenNames, "r")
	for _, c := range []struct {
		name  string
		notes map[string]*string
		names []string
		actor *string
		want  []string
	}{
		{"no actor", arc(nil), order, nil, []string{"deck.md: no actor"}},
		{"an empty actor", arc(nil), order, p("actor:   # nobody yet"), []string{"deck.md: no actor"}},
		{"two actor lines", arc(nil), order, p("actor: alice\nactor: bob"), []string{"deck.md: more than one actor"}},
		{"an actor list", arc(nil), order, p("actor: [alice, bob]"), []string{"deck.md: more than one actor"}},
		{"an indented actor list", arc(nil), order, p("actor:\n  - alice\n  - bob"), []string{"deck.md: more than one actor"}},
		{"no part", arc(map[string]*string{"a": p(slide(nil, p("c"), p("e"), p("A")))}), order, alice, []string{"deck.md: no step slide", "a.md: no part"}},
		{"an unknown part", arc(map[string]*string{"a": step("middle")}), order, alice, []string{"deck.md: no step slide", "a.md: unknown part middle"}},
		{"a second result", arc(map[string]*string{"r2": step("result")}), append(append([]string{}, order...), "r2"), alice, []string{"r2.md: result out of order"}},
		{"seven steps", seven, sevenNames, alice, []string{"a5.md: more than six steps"}},
		{"a result before the steps", arc(nil), []string{"p", "s", "r", "a"}, alice, []string{"a.md: step out of order"}},
		{"a missing part", map[string]*string{"p": step("problem"), "a": step("step"), "r": step("result")}, []string{"p", "a", "r"}, alice, []string{"deck.md: no start slide"}},
		{"a link to a missing note", arc(map[string]*string{"gone": nil}), []string{"p", "s", "a", "gone", "r"}, alice, []string{"gone.md: no such note"}},
		{"no title", arc(map[string]*string{"a": p(slide(p("step"), p("c"), p("e"), nil))}), order, alice, []string{"a.md: no title"}},
		{"evidence above the claim", arc(map[string]*string{"a": p("---\npart: step\n---\n# A\n\n## Evidence\n\nIt ran.\n\n## Claim\n\nOne thing.\n")}), order, alice,
			[]string{"a.md: evidence before claim"}},
		{"a claim with a list", arc(map[string]*string{"a": p(slide(p("step"), p("It does:\n\n1. one\n2. two"), p("e"), p("A")))}), order, alice, []string{"a.md: claim holds a list"}},
	} {
		if got := problems(c.notes, c.names, c.actor); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}

func TestEveryListMarkerMakesAClaimAList(t *testing.T) {
	for _, bullet := range []string{"- ", "* ", "+ ", "12. "} {
		notes := arc(map[string]*string{"a": p(slide(p("step"), p(bullet+"one"), p("e"), p("A")))})
		if got := problems(notes, []string{"p", "s", "a", "r"}, alice); !reflect.DeepEqual(got, []string{"a.md: claim holds a list"}) {
			t.Errorf("%q: %q", bullet, got)
		}
	}
}

func TestTheManifestsProblemsPrintBeforeTheSlidesInLinkOrder(t *testing.T) {
	notes := arc(map[string]*string{"a": p(slide(p("step"), p("c"), p("e"), nil)), "s": p(slide(p("start"), p("c"), nil, p("S")))})
	want := []string{"deck.md: no actor", "deck.md: no result slide", "s.md: no evidence half", "a.md: no title"}
	if got := problems(notes, []string{"p", "s", "a"}, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestSplitFindsTheClaimAndTheEvidenceSections(t *testing.T) {
	found := Split("---\npart: step\n---\n# T\n\n## Claim\n\nOne claim.\n\n### Detail\n\nMore.\n\n" +
		"## Evidence\n\n```\n## Claim\n```\n\n# Other\n\nNot evidence.\n")
	if *found.Claim != "One claim.\n\n### Detail\n\nMore." || *found.Evidence != "```\n## Claim\n```" || found.EvidenceFirst {
		t.Fatalf("%q %q", *found.Claim, *found.Evidence)
	}
	if got := Split("# T\n\nNo sections.\n"); got != (Halves{}) {
		t.Fatalf("%+v", got)
	}
}

func TestTheTemplatesEvidenceIsTheFixedBlock(t *testing.T) {
	if got := Split(*readText(filepath.Join("template", "slide.md"))); got.Evidence == nil || *got.Evidence != NotYetRun {
		t.Fatal(got.Evidence)
	}
}

func TestOnlyTheFixedBlockCountsAsNotYetRun(t *testing.T) {
	count := func(evidence string) int {
		return Check("deck.md", manifest([]string{"a"}, nil), map[string]*string{"a": p(slide(p("step"), p("c"), p(evidence), p("A")))}).NotYetRun
	}
	if count("\n\n"+NotYetRun+"\n\n") != 1 || count(strings.ReplaceAll(NotYetRun, "\n", "\r\n")) != 1 ||
		count("The self-test printed 10 passed.") != 0 || count(NotYetRun+"\n\nThe self-test printed 10 passed.") != 0 {
		t.Fatal("not yet run miscounted")
	}
}

func TestMainExits0OnAStoryWithProblemsAnd2OnAMissingManifest(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "deck.md"), []byte(manifest([]string{"a", "gone"}, nil)), 0o644)
	os.WriteFile(filepath.Join(dir, "a.md"), []byte(*step("step")), 0o644)
	out, errs := &bytes.Buffer{}, &bytes.Buffer{}
	if code := Main(filepath.Join(dir, "deck.md"), out, errs); code != 0 {
		t.Fatal(code)
	}
	want := []string{"story: A story", "actor: ", "slides: 2, steps: 1", "not yet run: 0 of 2 evidence halves",
		"deck.md: no actor", "deck.md: no problem slide", "deck.md: no start slide", "deck.md: no result slide", "gone.md: no such note"}
	if got := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n"); !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
	if code := Main(filepath.Join(dir, "missing.md"), out, errs); code != 2 || !strings.Contains(errs.String(), "cannot read") {
		t.Fatal(code, errs)
	}
}

// TestNothingOutsideTheRenderComponentNamesTheChecker holds that the checker is opt-in: nothing calls
// it, and only the render component, which serves it, names its command.
func TestNothingOutsideTheRenderComponentNamesTheChecker(t *testing.T) {
	root, _ := filepath.Abs(filepath.Join("..", "..", ".."))
	name := "story" + "-check"
	suffixes := map[string]bool{".py": true, ".go": true, ".md": true, ".sh": true, ".toml": true, ".json": true, ".yml": true}
	for _, top := range []string{"scripts", "components", "src", ".github"} {
		filepath.Walk(filepath.Join(root, top), func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if info.IsDir() {
				if info.Name() == "__pycache__" || info.Name() == ".venv" || strings.HasPrefix(rel, "components/render") {
					return filepath.SkipDir
				}
				return nil
			}
			if rel == "scripts/story_check.py" || rel == "components/README.md" { // its own forward, and its component's table
				return nil
			}
			if data, err := os.ReadFile(path); err == nil && suffixes[filepath.Ext(path)] && strings.Contains(string(data), name) {
				t.Errorf("%s names the checker", rel)
			}
			return nil
		})
	}
}
