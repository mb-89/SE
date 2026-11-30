package docs

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"se/components/render/obs"
)

const notes = "src/skills/work-model/references/"

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func files(t *testing.T, root string) map[string]string {
	t.Helper()
	found := map[string]string{}
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			found[path] = read(t, path)
		}
		return nil
	})
	return found
}

// builder is a build whose door starts no program: any start fails the test.
func builder(t *testing.T) (*Builder, *bytes.Buffer) {
	errs := &bytes.Buffer{}
	door := &obs.Door{Env: []string{obs.Variable + "=" + filepath.Join(t.TempDir(), "no-obs")}, Stderr: errs,
		Run: func(_ context.Context, c obs.Call) obs.Result { t.Fatalf("started %v", c.Argv); return obs.Result{} }}
	return &Builder{Door: door, Stdout: &bytes.Buffer{}, Stderr: errs}, errs
}

func TestADestinationInsideTheManifestFolderIsRefusedBeforeAnyCopy(t *testing.T) {
	b, errs := builder(t)
	vault := filepath.Join(t.TempDir(), "vault")
	write(t, filepath.Join(vault, "docs.md"), "---\ntitle: t\n---\n")
	destination := filepath.Join(vault, "site", "index.html")
	if code := b.Build(context.Background(), Options{Source: filepath.Join(vault, "docs.md"), Destination: destination}); code != 2 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(errs.String(), destination) || !strings.Contains(errs.String(), vault) {
		t.Fatalf("said %q", errs)
	}
	if entries, _ := os.ReadDir(vault); len(entries) != 1 {
		t.Fatalf("vault holds %v", entries)
	}
}

// ruleNotes writes a tree of rule notes: the note of ids and shape, a section and its one rule.
func ruleNotes(t *testing.T, vault string) {
	t.Helper()
	tree := filepath.Join(vault, RuleTree)
	write(t, filepath.Join(tree, RuleHead), "---\nname: rule-ids\ndescription: 'Ids.'\n---\n\n# Rules\n")
	write(t, filepath.Join(tree, "gen", "rules-gen.md"), "---\nname: rules-gen\ndescription: 'Gen.'\n---\n\n# gen: everything\n\nAbout it.\n")
	write(t, filepath.Join(tree, "gen", "gen-001.md"), "---\nname: gen-001\ndescription: 'A rule.'\n---\n\n# gen-001 A rule\n\nOne sentence.\n")
}

func TestTheRuleNotesShowAsOneTableAndEachRuleNoteInItsPlace(t *testing.T) {
	vault := t.TempDir()
	ruleNotes(t, vault)
	rule := "guidance/rules/gen/gen-001.md"
	write(t, filepath.Join(vault, "README.md"), "[a]("+rule+")\n")
	write(t, filepath.Join(vault, "docs", "other.md"), "[a](../"+rule+") [b](../README.md)\n")
	if err := RuleTable(vault); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(vault, "README.md")); got != "[a]("+rule+")\n" {
		t.Fatalf("%q", got)
	}
	if got := read(t, filepath.Join(vault, "docs", "other.md")); got != "[a]("+rule+") [b](../README.md)\n" {
		t.Fatalf("%q", got)
	}
	note := read(t, filepath.Join(vault, filepath.FromSlash(rule)))
	if !strings.HasSuffix(note, "\nOne sentence.\n") || !strings.Contains(note, "kind: rule") {
		t.Fatalf("%q", note)
	}
	page := read(t, filepath.Join(vault, RuleTree, RuleHead))
	if !strings.Contains(page, "```base") || !strings.Contains(page, "About it.") {
		t.Fatalf("%q", page)
	}
}

func TestAVaultWithoutRuleNotesIsLeftAsItIs(t *testing.T) {
	vault := t.TempDir()
	write(t, filepath.Join(vault, "README.md"), "x\n")
	if err := RuleTable(vault); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(vault); len(entries) != 1 {
		t.Fatalf("%v", entries)
	}
}

func TestNoNoteOfTheCopyAsksForAVerdict(t *testing.T) {
	for text, want := range map[string]string{
		"---\nobs: {bless: pending}\n---\n\n# T\n":                "\n# T\n",
		"---\ntitle: t\nobs: {bless: pending, k: 1}\n---\n":       "---\ntitle: t\nobs: {k: 1}\n---\n",
		"---\nobs:\n  bless:\n    a: 1\n  k: 2\ntitle: t\n---\nb": "---\nobs:\n  k: 2\ntitle: t\n---\nb",
		"---\nobs:\n  bless: pending\n---\nb":                     "b",
		"---\ntitle: t\nobs: {other: 1}\n---\nb":                  "---\ntitle: t\nobs: {other: 1}\n---\nb",
		"no frontmatter\n":                                        "no frontmatter\n",
	} {
		if got := WithoutVerdict(text); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
}

func TestTheReadingCopyLeavesOutDotEntriesAndCachesAndAsksNoVerdict(t *testing.T) {
	folder, copy := t.TempDir(), filepath.Join(t.TempDir(), "copy")
	write(t, filepath.Join(folder, "a.md"), "---\nobs: {bless: pending}\n---\n# A\n")
	write(t, filepath.Join(folder, ".hidden", "b.md"), "b")
	write(t, filepath.Join(folder, "__pycache__", "c.pyc"), "c")
	write(t, filepath.Join(folder, "d", "e.txt"), "e")
	if err := ReadingCopy(folder, copy); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for path, text := range files(t, copy) {
		rel, _ := filepath.Rel(copy, path)
		got[filepath.ToSlash(rel)] = text
	}
	if !reflect.DeepEqual(got, map[string]string{"a.md": "# A\n", "d/e.txt": "e"}) {
		t.Fatalf("%v", got)
	}
}

const ruleShape = "### %s %s\n\nState the rule in one sentence.\n\n- **Why:** a reason.\n- **Without it:** what we lose.\n" +
	"- **Prevents:** drift between two copies.\n- **Implementations:**\n  - se: [a check](scripts/rule_book.py).\n- **Related:** none\n"

func ruleText(id, name, extra string) string {
	return strings.Replace(strings.Replace(ruleShape, "%s", id, 1), "%s", name, 1) + extra
}

func TestTheDocumentationShowsTheBookAsOneTableAndANotePerRule(t *testing.T) {
	text := "# Rules\n\nReader: anyone.\n\n## Ids\n\nAn id is short.\n\n## gen: everything we do\n\n" + ruleText("gen-001", "A rule", "") + "\n" +
		"## pub: publishing\n\nThe public check enforces these.\n\n" + ruleText("pub-001", "An old rule", "- **Retired:** its intent no longer holds.\n") + "\n" +
		"## Old principle numbers\n\n| Principle | Rule |\n|---|---|\n| 1 | gen-001 |\n"
	shown := RuleBook(text)
	page := shown.Page
	if !strings.HasPrefix(page, "# Rules\n\nReader: anyone.\n\n## Ids\n\nAn id is short.\n\n## Rules\n\n") || strings.Count(page, "```base") != 1 {
		t.Fatalf("%q", page)
	}
	for _, want := range []string{`      groupOrder: ["gen: everything we do", "pub: publishing"]`, "      detailFields: []", "    order: [file.name, name]\n",
		"## Sections\n\n### pub: publishing\n\nThe public check enforces these.\n"} {
		if !strings.Contains(page, want) {
			t.Fatalf("no %q in %q", want, page)
		}
	}
	if regexp.MustCompile(`(?m)^#+ (gen|pub)-\d{3}`).MatchString(page) || strings.Contains(strings.SplitN(page, "## Sections", 2)[1], "gen: everything we do\n\n") {
		t.Fatalf("%q", page)
	}
	if !strings.HasSuffix(page, "## Old principle numbers\n\n| Principle | Rule |\n|---|---|\n| 1 | gen-001 |\n") {
		t.Fatalf("%q", page)
	}
	if !reflect.DeepEqual(shown.Order, []string{"gen-001.md", "pub-001.md"}) {
		t.Fatalf("%v", shown.Order)
	}
	body := strings.SplitN(strings.TrimRight(ruleText("gen-001", "A rule", ""), "\n"), "\n", 3)[2]
	if got := shown.Notes["gen-001.md"]; got != "---\ntitle: \"gen-001 A rule\"\nkind: rule\nname: \"A rule\"\nsection: \"gen: everything we do\"\nwhy: \"a reason.\"\n---\n\n"+body+"\n" {
		t.Fatalf("%q", got)
	}
	if got := shown.Notes["pub-001.md"]; !strings.HasSuffix(got, "- **Retired:** its intent no longer holds.\n") || !strings.Contains(got, `section: "pub: publishing"`) {
		t.Fatalf("%q", got)
	}
	if !reflect.DeepEqual(shown.Anchors, map[string]string{"gen-001-a-rule": "gen-001", "pub-001-an-old-rule": "pub-001"}) {
		t.Fatalf("%v", shown.Anchors)
	}
}

func TestAHeadingAnchorIsTheOneGitHubGives(t *testing.T) {
	if got := Anchor("wrk-007 One piece of work, one issue; no command files issues on its own"); got != "wrk-007-one-piece-of-work-one-issue-no-command-files-issues-on-its-own" {
		t.Fatal(got)
	}
}

func TestSEsOwnBookShowsEveryRuleAsANoteWithItsWhy(t *testing.T) {
	text, err := AssembleRules(filepath.Join("..", "..", "..", RuleTree))
	if err != nil {
		t.Fatal(err)
	}
	shown := RuleBook(text)
	headings := regexp.MustCompile(`(?m)^### (\S+-\d{3,}) `).FindAllStringSubmatch(text, -1)
	if len(shown.Notes) != len(headings) || len(headings) == 0 {
		t.Fatalf("%d notes of %d rules", len(shown.Notes), len(headings))
	}
	for _, note := range shown.Notes {
		if strings.Contains(note, "\nwhy: \"\"\n") {
			t.Fatalf("a note without its Why: %q", note)
		}
	}
}
