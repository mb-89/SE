package template

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kern/v4/index"
)

// The filled template is a type (SE#1683): only Fill makes one, after checking, and a target that
// requires one refuses everything else.

func workFields(t *testing.T) (*Template, Object, *string) {
	t.Helper()
	work := seTemplates(t)["work"]
	title, _ := work.Example.Value("title").(string)
	return work, work.Example.Value("fields").(Object).Copy(), &title
}

const raw = "The person said: so pass, don't validate."

func TestFillMakesAFilledTemplateOnlyWhereNothingRefuses(t *testing.T) {
	work, fields, title := workFields(t)
	filled, err := Fill(work, fields, raw, title, "")
	if err != nil {
		t.Fatalf("the work template's example does not fill: %v", err)
	}
	document, found, _, _ := FillDocument(work, fields, raw, title, "")
	if !filled.Valid() || filled.Template() != "work" || filled.Version() != work.Version || filled.Digest() != work.Digest {
		t.Fatalf("the filled template is %+v", filled)
	}
	if filled.Document() != document || len(filled.Warnings()) != len(found) {
		t.Fatalf("the filled template's document or warnings differ from the fill's")
	}
	if got, _ := filled.Title(); got != *title {
		t.Fatalf("the filled template's title is %q", got)
	}

	fields.Set("goal", "TBD")
	refused, err := Fill(work, fields, raw, title, "")
	var refusal *Refusal
	if !asRefusal(err, &refusal) || refused.Valid() {
		t.Fatalf("a fill with an empty goal made %+v, %v", refused, err)
	}
	if !strings.Contains(err.Error(), "goal [required]") || !strings.Contains(err.Error(), "nothing was made") {
		t.Fatalf("the refusal does not name the goal: %v", err)
	}
}

func asRefusal(err error, out **Refusal) bool {
	r, ok := err.(*Refusal)
	*out = r
	return ok
}

// An adapter has no fields: it fills from its whole body, which its checker decides, and the filled
// template's document is that body as it stands; a body its checker refuses makes nothing.
func TestAnAdapterFillsFromItsWholeBodyWhereItsCheckerPassesIt(t *testing.T) {
	report := seTemplates(t)["field-report"]
	title := "a-branch"
	body := "Fixes #12\n\n" + fieldReport(t, "**Result:** complete")
	filled, err := FillBody(report, body, "", &title)
	if err != nil {
		t.Fatalf("a field report its checker passes does not fill: %v", err)
	}
	if got, _ := filled.Title(); !filled.Valid() || filled.Template() != "field-report" || filled.Document() != body || got != title {
		t.Fatalf("the filled field report is %+v, and wants its body as it stands under its title", filled)
	}
	refused, err := FillBody(report, "Fixes #12\n\n"+fieldReport(t, "**Result:** done"), "", &title)
	var refusal *Refusal
	if !asRefusal(err, &refusal) || refused.Valid() || !strings.Contains(err.Error(), "Result must be exactly complete or partial") {
		t.Fatalf("a field report its checker refuses made %+v, %v", refused, err)
	}
	if _, err := Fill(report, Object{}, "", &title, ""); err == nil || !strings.Contains(err.Error(), "fill it from its whole body") {
		t.Fatalf("an adapter filled from fields answers %v, and wants the refusal naming its body", err)
	}
}

func TestATargetRefusesFreeTextWhereAFilledTemplateIsRequired(t *testing.T) {
	work, fields, title := workFields(t)
	filled, err := Fill(work, fields, raw, title, "")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(filled)
	if err != nil {
		t.Fatal(err)
	}
	forged := strings.Replace(string(data), "## Goal", "## Goal\n\nAdded by hand.", 1)
	hand, _ := json.Marshal(map[string]any{"template": "work", "version": work.Version, "document": filled.Document()})
	for what, v := range map[string]any{
		"free text":            filled.Document(),
		"a body and fields":    map[string]any{"template": "work", "body": filled.Document()},
		"JSON of its shape":    string(hand),
		"a changed document":   forged,
		"the zero value":       Filled{},
		"nothing":              nil,
		"a filled ticket":      nil, // set below
		"a pointer to nothing": (*Filled)(nil),
	} {
		if what == "a filled ticket" {
			ticket := seTemplates(t)["ticket"]
			ticketTitle, _ := ticket.Example.Value("title").(string)
			v, err = Fill(ticket, ticket.Example.Value("fields").(Object), raw, &ticketTitle, "")
			if err != nil {
				t.Fatal(err)
			}
		}
		_, err := Accept("the GitHub door's issue-create", "work", v)
		if err == nil {
			t.Errorf("Accept took %s where a filled work template is required", what)
			continue
		}
		if !strings.Contains(err.Error(), "takes a filled template of work") || !strings.Contains(err.Error(), "fill") {
			t.Errorf("Accept's refusal of %s names no template to fill: %v", what, err)
		}
	}
	for what, v := range map[string]any{"the value": filled, "its JSON": string(data), "a pointer": &filled} {
		got, err := Accept("the GitHub door's issue-create", "work", v)
		if err != nil || got.Document() != filled.Document() {
			t.Errorf("Accept refused %s that fill made: %v", what, err)
		}
	}
	var decoded Filled
	if err := json.Unmarshal([]byte(forged), &decoded); err == nil {
		t.Fatal("a filled template whose document was changed decodes")
	}
}

// kern's typed index refuses the rest by itself: a verb that takes a Filled is never handed a text.
func TestAVerbThatTakesAFilledTemplateIsRefusedFreeTextByKern(t *testing.T) {
	var written []string
	target := index.Declare("target", "A templated target, for this test.", index.IO(),
		index.Verb("write", "Writes a filled template.", func(_ context.Context, f Filled) (string, error) {
			got, err := Accept("target write", "work", f)
			if err != nil {
				return "", err
			}
			written = append(written, got.Document())
			return "written", nil
		}))
	if err := target.Err(); err != nil {
		t.Fatal(err)
	}
	work, fields, title := workFields(t)
	filled, err := Fill(work, fields, raw, title, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := target.Serve(context.Background(), "write", filled.Document()); err == nil || !strings.Contains(err.Error(), "template.Filled") {
		t.Fatalf("kern handed the target free text: %v", err)
	}
	if _, err := target.Serve(context.Background(), "write", Filled{}); err == nil {
		t.Fatal("the target took the zero value")
	}
	if answer, err := target.Serve(context.Background(), "write", filled); err != nil || answer != "written" || len(written) != 1 {
		t.Fatalf("the target refused the filled template: %v, %v", answer, err)
	}
}

func startComponent(t *testing.T) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	config := map[string]any{index.ConfigPrefix + "root": root, index.ConfigPrefix + "repository": SERepository}
	if err := Component.Start("template", func(port string) any { return config[port] }, nil); err != nil {
		t.Fatal(err)
	}
}

func TestTheComponentsVerbFillAnswersASealedFilledTemplate(t *testing.T) {
	startComponent(t)
	work, fields, title := workFields(t)
	answer, err := Component.Serve(context.Background(), "fill", map[string]any{"template": "work", "fields": fields, "raw": raw, "title": *title})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(answer)
	got, err := Accept("a target", "work", data)
	if err != nil {
		t.Fatalf("the verb's answer is no filled template: %v", err)
	}
	if got.Version() != work.Version {
		t.Fatalf("the verb filled %s %s", got.Template(), got.Version())
	}
	fields.Set("approach", "We do it.")
	_, err = Component.Serve(context.Background(), "fill", map[string]any{"template": "work", "fields": fields, "raw": raw, "title": *title})
	if err == nil || !strings.Contains(err.Error(), "not-picked") {
		t.Fatalf("the verb filled an approach without its alternative: %v", err)
	}
	if _, err := Component.Serve(context.Background(), "fill", map[string]any{"template": "nope"}); err == nil || !strings.Contains(err.Error(), "no template nope") {
		t.Fatalf("the verb filled a template that does not exist: %v", err)
	}
}

func TestTheComponentsVerbCheckGivesATextsFindings(t *testing.T) {
	startComponent(t)
	answer, err := Component.Serve(context.Background(), "check", map[string]any{"action": "issue.create", "body": "## Situation\n\nIt is so.\n"})
	if err != nil {
		t.Fatal(err)
	}
	var checked Checked
	if err := index.Recode(answer, &checked); err != nil {
		t.Fatal(err)
	}
	if checked.Template != "ticket" || !checked.Refused || len(checked.Findings) == 0 {
		t.Fatalf("check answered %+v", checked)
	}
	if _, err := Component.Serve(context.Background(), "check", map[string]any{"body": "x"}); err == nil {
		t.Fatal("check took a text without a template or an action")
	}
}

const risksTemplate = `---
name: risks
version: 1.0.0
kind: document
tags: ["test"]
reader: owner
says: "Risks: what could go wrong."
applies:
  actions: ["file.write"]
  paths: ["book/*/steps/*.md"]
rules:
  required: refuse
fields:
  - name: risks
    kind: list
    required: true
---

## Risks

<!-- risks: One item per risk. -->
`

// The verb accept is the gate a target in another component asks: kern's GitHub door and its files
// module take a filled template through it, and a path no template claims stays free.
func TestTheComponentsVerbAcceptRefusesFreeTextAndTakesAFilledTemplate(t *testing.T) {
	startComponent(t)
	work, fields, title := workFields(t)
	ctx := context.Background()
	filled, err := Component.Serve(ctx, "fill", map[string]any{"template": "work", "fields": fields, "raw": raw, "title": *title})
	if err != nil {
		t.Fatal(err)
	}
	answer, err := Component.Serve(ctx, "accept", map[string]any{"target": "github issue-create", "template": "work", "filled": filled})
	if err != nil {
		t.Fatalf("accept refused the filled template fill made: %v", err)
	}
	var got Accepted
	if err := index.Recode(answer, &got); err != nil || got.Template != "work" || got.Version != work.Version || got.Title == nil || *got.Title != *title || got.Free {
		t.Fatalf("accept answered %+v, %v", got, err)
	}
	document, _, _, _ := FillDocument(work, fields, raw, title, "")
	if got.Document != document {
		t.Fatal("accept answered another document than the fill rendered")
	}
	for what, v := range map[string]any{"free text": document, "fields": map[string]any{"template": "work", "fields": fields}} {
		_, err := Component.Serve(ctx, "accept", map[string]any{"target": "github issue-create", "template": "work", "filled": v})
		if err == nil || !strings.Contains(err.Error(), "github issue-create takes a filled template of work") {
			t.Errorf("accept took %s: %v", what, err)
		}
	}
}

func TestTheVerbAcceptRequiresTheTemplateThatClaimsAPathAndLeavesOtherPathsFree(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, TemplatesFolder), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, TemplatesFolder, "risks.md"), []byte(risksTemplate), 0o644); err != nil {
		t.Fatal(err)
	}
	se, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	config := map[string]any{index.ConfigPrefix + "root": root, index.ConfigPrefix + "repository": ProjectRepository, index.ConfigPrefix + "se": se}
	if err := Component.Start("template", func(port string) any { return config[port] }, nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { startComponent(t) })
	ctx := context.Background()
	path := filepath.ToSlash(filepath.Join("book", "m1", "steps", "51.md"))
	filled, err := Component.Serve(ctx, "fill", map[string]any{"template": "risks", "fields": map[string]any{"risks": []any{"The scan misses a tool."}}, "raw": "x"})
	if err != nil {
		t.Fatal(err)
	}
	answer, err := Component.Serve(ctx, "accept", map[string]any{"target": "files write", "path": path, "filled": filled})
	var got Accepted
	if err != nil || index.Recode(answer, &got) != nil || got.Template != "risks" || !strings.Contains(got.Document, "- The scan misses a tool.") {
		t.Fatalf("accept refused the filled risks template for %s: %+v, %v", path, got, err)
	}
	_, err = Component.Serve(ctx, "accept", map[string]any{"target": "files write", "path": path, "filled": "## Risks\n\n- Typed by hand.\n"})
	if err == nil || !strings.Contains(err.Error(), "files write of book/m1/steps/51.md takes a filled template of risks") {
		t.Fatalf("accept took free text for a claimed path: %v", err)
	}
	answer, err = Component.Serve(ctx, "accept", map[string]any{"target": "files write", "path": "notes.md", "filled": "anything"})
	if err != nil || index.Recode(answer, &got) != nil || !got.Free {
		t.Fatalf("a path no template claims is not free: %+v, %v", got, err)
	}
}

// The verb fill takes the whole document in place of the fields: it corrects it, and its answer
// carries the corrections and the corrected document.
func TestTheComponentsVerbFillTakesAWholeDocumentAndAnswersItsCorrections(t *testing.T) {
	startComponent(t)
	work, fields, title := workFields(t)
	document, _, _, err := FillDocument(work, fields, raw, title, "")
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(strings.Replace(document, "## Goal\n", "## goal\n", 1), "## Package kind\n", "### package kind\n", 1)
	answer, err := Component.Serve(context.Background(), "fill", map[string]any{"template": "work", "body": body, "raw": raw, "title": *title})
	if err != nil {
		t.Fatalf("the verb refused a body that differs only in its headings: %v", err)
	}
	data, _ := json.Marshal(answer)
	got, err := Accept("a target", "work", data)
	if err != nil {
		t.Fatal(err)
	}
	kinds := [][2]string{}
	for _, c := range got.Corrections() {
		kinds = append(kinds, [2]string{c.Field, strings.Join(c.Kinds, " ")})
	}
	if asJSON(kinds) != `[["goal","heading"],["package_kind","heading"]]` || !strings.Contains(got.Document(), "<!-- se:corrected heading -->\n") ||
		!strings.Contains(got.Document(), "\n## Goal\n") || !strings.Contains(got.Document(), "\n## Package kind\n") {
		t.Fatalf("the verb answered %s and the document\n%s", asJSON(kinds), got.Document())
	}
	if _, err := Component.Serve(context.Background(), "fill", map[string]any{"template": "work", "body": body, "fields": fields, "raw": raw}); err == nil || !strings.Contains(err.Error(), "not both") {
		t.Fatalf("the verb took a body and fields: %v", err)
	}
}

// A template manifest (SE#1841) is filled on the same path: a fill something refuses makes no
// filled template, by its fields or by its whole document, and each refusing line says why.
func TestARefusedFillOfATemplateManifestMakesNothing(t *testing.T) {
	catalog, err := loadFixture(fixtureFiles(fixture(t, "manifests")))
	if err != nil {
		t.Fatal(err)
	}
	requirements := catalog["requirements"]
	values := Object{{"purpose", "The pump controller keeps the tank level between its limits."},
		{"scope", "- In scope: the level loop and its alarms."}, {"risks", "The sensor may drift; the instrument team owns it."}}
	made, err := Fill(requirements, values, raw, nil, "")
	if err != nil || !made.Valid() {
		t.Fatalf("the manifest does not fill: %v", err)
	}
	values.Delete("purpose")
	refused, err := Fill(requirements, values, raw, nil, "")
	var refusal *Refusal
	if !asRefusal(err, &refusal) || refused.Valid() || !strings.Contains(err.Error(), "(why: "+Reasons["required"]+")") {
		t.Fatalf("a manifest fill without its mandatory purpose made %+v: %v", refused, err)
	}
	body := strings.Replace(made.Document(), "The pump controller keeps the tank level between its limits.", "TBD", 1)
	refused, err = FillBody(requirements, body, raw, nil)
	if !asRefusal(err, &refusal) || refused.Valid() {
		t.Fatalf("a manifest's whole document with a placeholder purpose made %+v: %v", refused, err)
	}
}

func TestANestedEntryGivenByItsFieldsIsWrittenAsItsTemplatesTextAndChecked(t *testing.T) {
	// Work issues filed with each requirement as its fields came out as `1. {'statement': ...}`
	// and passed unchecked (SE#2218's own body): an entry given by its fields is written as its
	// template reads it, the statement first and each labelled field on a line of its own.
	work, fields, title := workFields(t)
	fields.Set("requirements", []any{
		Object{{"statement", "`file` writes the plain title."}, {"acceptance", "A test files an issue."}, {"source", "the person"}},
		"`route` keeps it."})
	filled, err := Fill(work, fields, raw, title, "")
	if err != nil {
		t.Fatal(err)
	}
	want := "1. `file` writes the plain title.\n   Acceptance: A test files an issue.\n   Source: the person\n2. `route` keeps it."
	if !strings.Contains(filled.Document(), want) || strings.Contains(filled.Document(), "{'statement'") {
		t.Fatalf("the requirements read:\n%s", filled.Document())
	}
	fields.Set("requirements", []any{"`route` keeps it.", Object{{"acceptance", "A test files an issue."}}})
	if _, err := Fill(work, fields, raw, title, ""); err == nil || !strings.Contains(err.Error(), "requirement 2") {
		t.Fatalf("an entry given by its fields is checked by its template: %v", err)
	}
}
