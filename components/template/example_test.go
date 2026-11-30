package template

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Filling templates from material (docs/templates.md "Filling templates from material"): the
// worked example, examples/fill-templates/pump-x, filled again and checked as it stands, and the
// fill-templates skill's two ends, every document passing and each gap named.

var example = filepath.Join("..", "..", "examples", "fill-templates", "pump-x")

// exampleRepository is the worked example's small repository under a folder of the test's, its
// templates and material alone: the documents are the fill's to write.
func exampleRepository(t *testing.T) string {
	t.Helper()
	repository := filepath.Join(t.TempDir(), "pump-x")
	for _, folder := range []string{"templates", "material"} {
		if err := os.CopyFS(filepath.Join(repository, folder), os.DirFS(filepath.Join(example, folder))); err != nil {
			t.Fatal(err)
		}
	}
	return repository
}

func TestTheWorkedExampleFillsTwoDocumentsThatPassLinkTheMaterialAndNameTheirTemplates(t *testing.T) {
	repository := exampleRepository(t)
	material := filepath.Join(repository, "material")
	out, _, code := run(t, "list", "--root", repository)
	if code != 0 || !strings.Contains(out, "label-spec (owner): file.write: documents/label-*.md: A product label") ||
		!strings.Contains(out, "test-plan (owner): a node of a document: One test plan per product.") {
		t.Fatalf("list answers %d:\n%s", code, out)
	}
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	catalog, err := CatalogAt(repository, ProjectRepository, se)
	if err != nil {
		t.Fatal(err)
	}
	readme, _ := os.ReadFile(filepath.Join(example, "README.md"))
	link := regexp.MustCompile(`\]\((\.\./material/[^)]+)\)`)
	for _, each := range [][2]string{{"label-pump.md", "label-spec"}, {"test-plan-pump.md", "test-plan"}} {
		document, name := each[0], each[1]
		tmpl := catalog[name]
		if tmpl == nil || tmpl.Repository != ProjectRepository {
			t.Fatalf("%s resolves to %+v, not the project's", name, tmpl)
		}
		expected, _ := os.ReadFile(filepath.Join(example, "documents", document))
		fields := Parse(tmpl, string(expected), nil).Fields
		target := filepath.Join(repository, "documents", document)
		where := "--out"
		if tmpl.IsFile() {
			where = "--path"
		}
		common := []string{"fill", name, where, target, "--root", repository, "--input", material}
		out, _, code = run(t, common...)
		var told map[string]any
		if code != 0 || json.Unmarshal([]byte(out), &told) != nil || told["template"] != name {
			t.Fatalf("fill %s without fields answers %d:\n%s", name, code, out)
		}
		given, _ := json.Marshal(fields)
		out, _, code = run(t, append(common, "--fields-json", string(given))...)
		if code != 0 || !strings.HasSuffix(out, ": "+name+" "+tmpl.Version+"\n") {
			t.Fatalf("fill %s answers %d:\n%s", name, code, out)
		}
		written, _ := os.ReadFile(target)
		text := string(written)
		if got := inputsPattern.ReplaceAllString(text, ""); got != string(expected) {
			t.Fatalf("%s is filled as\n%s\nnot as committed:\n%s", document, got, expected)
		}
		links := link.FindAllStringSubmatch(text, -1)
		if len(links) == 0 || strings.Contains(text, "{{slot}}") || strings.Contains(inputsPattern.ReplaceAllString(text, ""), "<!--") {
			t.Fatalf("%s links %v and holds a slot or a comment:\n%s", document, links, text)
		}
		for _, l := range links {
			if _, err := os.Stat(filepath.Join(filepath.Dir(target), l[1])); err != nil {
				t.Fatalf("%s links %s, which is no file", document, l[1])
			}
		}
		row := "| [" + document + "](documents/" + document + ") | " + name + " | " + tmpl.Version + " |"
		if !strings.Contains(string(readme), row) {
			t.Fatalf("the example's README lacks the row %s", row)
		}
	}
	out, _, code = run(t, "documents", "--path", filepath.Join(repository, "documents"), "--root", repository, "--input", material)
	want := "label-pump.md: Languages: not in input\n2 documents: pass; 1 section the material did not fill, named above: tell the person each\n"
	if code != 0 || out != want {
		t.Fatalf("documents answers %d:\n%s", code, out)
	}
	docs, _ := os.ReadFile(filepath.Join("..", "..", "docs", "templates.md"))
	if !strings.Contains(string(docs), "```text\n"+out+"```") {
		t.Fatalf("docs/templates.md does not show the documents answer:\n%s", out)
	}
	if _, _, code = run(t, "documents", "--path", filepath.Join(example, "documents"), "--root", example); code != 0 {
		t.Fatalf("the committed documents do not pass as they stand: %d", code)
	}
}

func TestMaterialWithoutAMandatorySectionsContentEndsWithItNamedAndNoSlot(t *testing.T) {
	repository := exampleRepository(t)
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	catalog, err := CatalogAt(repository, ProjectRepository, se)
	if err != nil {
		t.Fatal(err)
	}
	expected, _ := os.ReadFile(filepath.Join(example, "documents", "label-pump.md"))
	fields := Parse(catalog["label-spec"], string(expected), nil).Fields
	for i := range fields {
		if fields[i].Key == "warnings" || fields[i].Key == "languages" {
			fields[i].Value = "Not in input"
		}
	}
	documents := filepath.Join(repository, "documents")
	label, _ := json.Marshal(fields)
	plan := filepath.Join(documents, "test-plan-pump.md")
	for _, fill := range [][]string{
		{"fill", "label-spec", "--path", filepath.Join(documents, "label-pump.md"), "--fields-json", string(label)},
		{"fill", "test-plan", "--out", plan, "--fields-json", `{"scope": "Both warnings.", "cases": "Not in input"}`},
	} {
		if out, _, code := run(t, append(fill, "--root", repository, "--input-text", "")...); code != 0 {
			t.Fatalf("%v answers %d:\n%s", fill, code, out)
		}
	}
	out, _, code := run(t, "documents", "--path", documents, "--root", repository)
	want := "label-pump.md: Warnings: not in input\nlabel-pump.md: Languages: not in input\ntest-plan-pump.md: Test cases: not in input\n" +
		"2 documents: pass; 3 sections the material did not fill, named above: tell the person each\n"
	if code != 0 || out != want {
		t.Fatalf("documents answers %d:\n%s", code, out)
	}
	written, _ := os.ReadFile(plan)
	writeFile(t, plan, strings.Replace(string(written), "Both warnings.", "Both warnings.\n\n{{slot}}", 1))
	out, _, code = run(t, "documents", "--path", documents, "--root", repository)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if code != 1 || !strings.Contains(out, "test-plan-pump.md: refuse: scope [slot]: section Scope still holds the fill slot") ||
		!strings.HasPrefix(lines[len(lines)-1], "2 documents: refused; fix every finding and fill again") {
		t.Fatalf("documents with a slot answers %d:\n%s", code, out)
	}
	writeFile(t, plan, strings.Replace(string(written), "## Scope\n\nBoth warnings.\n", "", 1))
	if out, _, code = run(t, "documents", "--path", documents, "--root", repository); code != 1 || !strings.Contains(out, "test-plan-pump.md: refuse: scope [required]") {
		t.Fatalf("documents without Scope answers %d:\n%s", code, out)
	}
}
