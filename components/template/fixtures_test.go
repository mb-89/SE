package template

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The engine's fixture sets (testdata/<set>.json): template files and what they load to, fill to or
// refuse, the expected answers the tests below hold the engine to.

// fixture is the set testdata/<name>.json.
func fixture(t *testing.T, name string) Object {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := decodeJSON(string(data))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return expandInputs(v.(Object))
}

// expandInputs is a set with each `$inputs:<n>$` replaced by the recorded inputs it names, which a
// set stores once.
func expandInputs(set Object) Object {
	list, _ := set.Value("inputs").([]any)
	if len(list) == 0 {
		return set
	}
	pairs := make([]string, 0, 2*len(list))
	for i, payload := range list {
		pairs = append(pairs, "$inputs:"+itoa(i)+"$", payload.(string))
	}
	replacer := strings.NewReplacer(pairs...)
	var walk func(v any) any
	walk = func(v any) any {
		switch x := v.(type) {
		case string:
			return replacer.Replace(x)
		case []any:
			out := make([]any, len(x))
			for i, item := range x {
				out[i] = walk(item)
			}
			return out
		case Object:
			out := make(Object, len(x))
			for i, pair := range x {
				out[i] = Pair{pair.Key, walk(pair.Value)}
			}
			return out
		}
		return v
	}
	expanded := walk(set).(Object)
	expanded.Delete("inputs")
	return expanded
}

func seTemplates(t *testing.T) Catalog {
	t.Helper()
	folder := filepath.Join("..", "..", TemplatesFolder)
	catalog, err := LoadFolder(folder, SERepository)
	if err != nil {
		t.Fatalf("SE's templates do not load in Go: %v", err)
	}
	return catalog
}

func TestEveryOneOfSEsTemplatesLoads(t *testing.T) {
	catalog := seTemplates(t)
	names := sortedKeys(catalog)
	sort.Strings(names)
	if len(names) < 17 {
		t.Fatalf("Go loads %d of SE's templates: %v", len(names), names)
	}
}

func TestATemplateReadsTheSameWithAnyLineEnding(t *testing.T) {
	const source = `---
name: sample
version: 1.0.0
kind: document
tags: ["test"]
reader: owner
says: A template.
applies:
  actions: ["issue.create"]
fields:
  - name: goal
    kind: text
    required: true
---

## Goal

<!-- goal: The goal. -->
`
	loadDigest := func(t *testing.T, newline string, viaFolderFiles bool) string {
		t.Helper()
		folder := t.TempDir()
		sample := filepath.Join(folder, "sample.md")
		text := strings.ReplaceAll(source, "\n", newline)
		if err := os.WriteFile(sample, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		var catalog Catalog
		var err error
		if viaFolderFiles {
			files, readErr := folderFiles(folder)
			if readErr != nil {
				t.Fatal(readErr)
			}
			catalog, err = Load(Layer{ProjectRepository, files, func(name string) string {
				return path.Join(TemplatesFolder, name)
			}})
		} else {
			catalog, err = LoadFolder(folder, ProjectRepository)
		}
		if err != nil {
			t.Fatal(err)
		}
		return catalog["sample"].Digest
	}

	want := loadDigest(t, "\n", false)
	readers := []struct {
		name string
		load bool
	}{{"LoadFolder", false}, {"folderFiles", true}}
	lineEndings := []struct {
		name string
		text string
	}{{"CRLF", "\r\n"}, {"CR", "\r"}}
	for _, reader := range readers {
		for _, lineEnding := range lineEndings {
			t.Run(reader.name+"/"+lineEnding.name, func(t *testing.T) {
				if got := loadDigest(t, lineEnding.text, reader.load); got != want {
					t.Fatalf("template digest = %s; LF digest = %s", got, want)
				}
			})
		}
	}
}

func fixtureFiles(set Object) map[string]string {
	files := map[string]string{}
	for _, pair := range set.Value("files").(Object) {
		files[pair.Key] = pair.Value.(string)
	}
	return files
}

func loadFixture(files map[string]string) (Catalog, error) {
	return Load(Layer{ProjectRepository, files, func(name string) string { return path.Join(TemplatesFolder, name) }})
}

func asJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(data)
}

func findingsJSON(found []Finding) string {
	rows := []any{}
	for _, f := range found {
		rows = append(rows, []any{f.Field, f.Rule, f.Severity, f.Fix})
	}
	return asJSON(rows)
}

func correctionsJSON(found []Correction) string {
	rows := []any{}
	for _, c := range found {
		rows = append(rows, []any{c.Field, toAny(c.Kinds), c.Before, c.After})
	}
	return asJSON(rows)
}

// wantedCorrections are a case's corrections, none where it names none.
func wantedCorrections(cs Object) string {
	if want, ok := cs.Get("corrections"); ok {
		return asJSON(want)
	}
	return "[]"
}

func digest(text string) string {
	sum := sha256.Sum256([]byte(text))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func optional(v any) *string {
	if s, ok := v.(string); ok {
		return &s
	}
	return nil
}

type checker struct {
	t      *testing.T
	failed int
}

func (c *checker) same(where, what, got, want string) {
	c.t.Helper()
	if got == want {
		return
	}
	c.failed++
	if c.failed <= 40 {
		c.t.Errorf("%s: %s differs from the expected\n got:  %s\n want: %s", where, what, got, want)
	}
}

func TestATemplateThatBreaksTheFormatDoesNotLoadAndSaysWhy(t *testing.T) {
	set := fixture(t, "load-errors")
	c := &checker{t: t}
	errors := set.Value("errors").([]any)
	for _, e := range errors {
		cs := e.(Object)
		_, err := loadFixture(fixtureFiles(cs))
		got := "<loads>"
		if err != nil {
			got = err.Error()
		}
		c.same(cs.Value("name").(string), "load error", got, cs.Value("error").(string))
	}
	if c.failed > 0 {
		t.Errorf("%d of %d load errors differ from the expected", c.failed, len(errors))
	}
}

func TestEveryRuleCarriesItsReasonAndEveryFindingNamesIt(t *testing.T) {
	for _, rule := range append(append([]string{nodeRule, versionRule, quoteRule, slotRule, "checker", "line", "title", "template"}, refuseRules...), warnRules...) {
		if Reasons[rule] == "" {
			t.Errorf("the rule %s carries no reason", rule)
		}
	}
	f := Finding{"goal", "required", Refuse, "Goal is empty: write `## Goal`"}
	if got, want := f.String(), "refuse: goal [required]: Goal is empty: write `## Goal` (why: "+Reasons["required"]+")"; got != want {
		t.Errorf("a finding reads %q, not %q", got, want)
	}
	data, _ := json.Marshal(f)
	if !strings.Contains(string(data), `"why":"a reader acts on every required section`) {
		t.Errorf("a finding's JSON carries no reason: %s", data)
	}
}

// The correction pass's cases (testdata/corrections.json): each fill by its fields or by a whole
// body gives its document, corrections and findings, and makes a filled template exactly where the
// fill refuses nothing.
func TestTheEngineCorrectsAndFillsItsCases(t *testing.T) {
	set := fixture(t, "corrections")
	catalog, err := loadFixture(fixtureFiles(set))
	if err != nil {
		t.Fatal(err)
	}
	brief := catalog["brief"]
	c := &checker{t: t}
	cases := set.Value("cases").([]any)
	for _, e := range cases {
		cs := e.(Object)
		at := "corrections: " + cs.Value("name").(string)
		fields, _ := cs.Value("fields").(Object)
		var body *string
		if b, ok := cs.Get("body"); ok {
			text := b.(string)
			body = &text
		}
		raw, title := cs.Value("raw").(string), optional(cs.Value("title"))
		f, err := fill(brief, fields.Copy(), raw, title, "", body)
		if want, ok := cs.Get("error"); ok {
			got := "<no error>"
			if err != nil {
				got = err.Error()
			}
			c.same(at, "error", got, want.(string))
			continue
		}
		if err != nil {
			c.same(at, "error", err.Error(), "")
			continue
		}
		c.same(at, "document", f.document, cs.Value("document").(string))
		c.same(at, "corrections", correctionsJSON(f.corrections), asJSON(cs.Value("corrections")))
		c.same(at, "findings", findingsJSON(f.found), asJSON(cs.Value("findings")))
		var v Filled
		if body != nil {
			v, err = FillBody(brief, *body, raw, title)
		} else {
			v, err = Fill(brief, fields.Copy(), raw, title, "")
		}
		if cs.Value("made").(bool) {
			if err != nil || !v.Valid() || v.Document() != f.document || correctionsJSON(v.Corrections()) != correctionsJSON(f.corrections) {
				c.same(at, "filled", "<none: "+errText(err)+">", "a filled template of the corrected document")
			}
			continue
		}
		var refusal *Refusal
		if v.Valid() || !errors.As(err, &refusal) {
			c.same(at, "filled", "<made>", "a refusal, nothing made")
			continue
		}
		for _, line := range strings.Split(refusal.Error(), "\n")[1:] {
			if strings.HasPrefix(line, "refuse: ") && !strings.Contains(line, " (why: ") {
				c.same(at, "refusal line", line, "the field, what fails, the fix and why")
			}
		}
	}
	if c.failed > 0 {
		t.Errorf("%d answers of %d cases differ from the expected", c.failed, len(cases))
	}
}

func errText(err error) string {
	if err == nil {
		return "no error"
	}
	return err.Error()
}

// No correction changes a word of content: every kind is made by a shared case, and each
// correction's text holds the same words before and after, case aside.
// No correction changes a word of content: every kind is made by a case, and each
// correction's text holds the same words before and after, case aside.
func TestNoCorrectionChangesAWordOfContent(t *testing.T) {
	set := fixture(t, "corrections")
	word := regexp.MustCompile(`[\pL\pN_]+`)
	words := func(text string) string { return asJSON(toAny(word.FindAllString(strings.ToLower(text), -1))) }
	made := map[string]bool{}
	for _, e := range set.Value("cases").([]any) {
		corrections, _ := e.(Object).Value("corrections").([]any)
		for _, row := range corrections {
			r := row.([]any)
			for _, kind := range r[1].([]any) {
				made[kind.(string)] = true
			}
			before, after := r[2].(string), r[3].(string)
			if words(before) != words(after) {
				t.Errorf("the correction %v changes a word: %s, %s", r, words(before), words(after))
			}
		}
	}
	for _, kind := range Corrections {
		if !made[kind] {
			t.Errorf("no case makes the correction %s", kind)
		}
	}
}

func itoa(i int) string { data, _ := json.Marshal(i); return string(data) }

func TestTheDraftOfAMessageIsItsLineAndEachFieldsInstruction(t *testing.T) {
	got := Draft(seTemplates(t)["delivery-notice"])
	want := "field report in PR #{pr} for {branch}\n" +
		"<!-- pr: The number of the work pull request, digits alone. -->\n" +
		"<!-- branch: The work branch, named like the work issue's title. -->\n"
	if got != want {
		t.Fatalf("the draft is\n%s\nnot\n%s", got, want)
	}
}

// The engine's template kinds and readers are SE's enums of those names (templates/enums/kind,
// templates/enums/reader): each entry note one value.
func TestTheTemplateKindsAndReadersAreSEsEnums(t *testing.T) {
	for _, c := range []struct {
		enum  string
		named []string
	}{{"kind", templateKinds}, {"reader", readers}} {
		paths, _ := filepath.Glob(filepath.Join("..", "..", TemplatesFolder, "enums", c.enum, "*.md"))
		var entries []string
		for _, path := range paths {
			if name := strings.TrimSuffix(filepath.Base(path), ".md"); name != c.enum {
				entries = append(entries, name)
			}
		}
		named := append([]string{}, c.named...)
		sort.Strings(named)
		if strings.Join(entries, " ") != strings.Join(named, " ") {
			t.Errorf("the enum %s holds %v; the engine's %v", c.enum, entries, named)
		}
	}
}

// An imported note records what it was written from (`imported: sha256:<hex>`, the package doc's
// "Template files"), which its adapter reads: the engine loads it as any note.
func TestAnImportedNoteLoadsWithTheDigestItWasWrittenFrom(t *testing.T) {
	note := "---\nname: meeting\nversion: 1.0.0\nkind: document\ntags: [\"meeting\"]\nreader: owner\nsays: \"A meeting.\"\n" +
		"applies:\n  actions: [\"issue.create\"]\nimported: \"sha256:00\"\nfields:\n  - name: notes\n    kind: text\n---\n\n## Notes\n\n<!-- notes: What was said. -->\n"
	catalog, err := loadFixture(map[string]string{"meeting.md": note})
	if err != nil || catalog["meeting"] == nil {
		t.Fatalf("the imported note does not load: %v", err)
	}
}
