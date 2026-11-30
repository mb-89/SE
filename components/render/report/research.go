package report

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"se/components/render/deck"
	"se/components/render/pyjson"
	"se/components/template"
)

// The research report: a researcher's one output (src/agents/researcher.md), the research-report
// template (templates/research-report.md, ResearchTemplate) filled and built into one deck as the
// retro's is. The template owns what the report holds; this file owns how its fields become a
// document, an obs vault and one HTML file.
//
// `se render research-report build --fields FILE --destination HTML [--host HOST]`: FILE holds the
// template's fields as one JSON object: `title`, `question`, `sources` (a list, one source each),
// `findings`, `recommendation` and `work_issue` (`None` where no work follows). The engine fills the
// template with them, refusing a missing or empty field by its name; the recommendation must be a
// note of the decision template, its headings one level down (`### Current situation`, `### The
// problem`, `### What others do`, then the `pugh` fence), refused otherwise, naming each finding.
// The vault is the manifest, whose cover is the title and ResearchType, then one chapter per section
// in the template's order, the recommendation the one that asks for the person's bless. The deck
// builds it into HTML, the one file written, with the answers bundle for HOST, quoted, as the retro
// deck is. Exit code 0: built; 1: the fields break the template or the build failed; 2: a usage error.

// ResearchTemplate is the template a research report is a document of.
const ResearchTemplate = "research-report"

// ResearchType is the cover's second line, the kind of document the deck is.
const ResearchType = "Research report"

// ResearchChapters are the chapters in the template's order, each a field and its heading; the
// recommendation asks.
var ResearchChapters = [][2]string{{"question", "Question"}, {"sources", "Sources"}, {"findings", "Findings"},
	{"recommendation", "Recommendation"}, {"work_issue", "Work issue"}}

const asks = "recommendation"

// fieldText is a field's value as Python's str() writes it.
func fieldText(v any) string {
	switch t := v.(type) {
	case nil:
		return "None"
	case string:
		return t
	case bool:
		if t {
			return "True"
		}
		return "False"
	}
	return pyjson.Compact(v)
}

// ResearchDocument is the research-report document the engine fills from fields, after the
// recommendation is checked as a decision note; an error names every finding.
func (e *Engine) ResearchDocument(fields pyjson.Object) (string, error) {
	recommendation := ""
	if v := fields.Value(asks); truthy(v) {
		recommendation = fieldText(v)
	}
	problems, err := e.DecisionProblems(Demoted(strings.TrimSpace(recommendation), -1))
	if err != nil {
		return "", err
	}
	if len(problems) > 0 {
		return "", fmt.Errorf("the recommendation is no note of the decision template (templates/decision.md), its headings one level down: %s",
			strings.Join(problems, "; "))
	}
	values := template.Object{}
	for _, p := range fields {
		values = append(values, template.Pair{Key: p.Key, Value: plain(p.Value)})
	}
	document, err := e.Fill(ResearchTemplate, values)
	if err != nil {
		return "", fmt.Errorf("the report breaks the research-report template (templates/%s.md): %v", ResearchTemplate, err)
	}
	return document, nil
}

// plain is a decoded JSON value as the template engine takes its fields: an object as its Object,
// a number as its text's value.
func plain(v any) any {
	switch t := v.(type) {
	case pyjson.Object:
		o := template.Object{}
		for _, p := range t {
			o = append(o, template.Pair{Key: p.Key, Value: plain(p.Value)})
		}
		return o
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = plain(x)
		}
		return out
	}
	return v
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case string:
		return t != ""
	case bool:
		return t
	case []any:
		return len(t) > 0
	case pyjson.Object:
		return len(t) > 0
	}
	return true
}

// researchChapter is a section's value as a chapter note's body.
func researchChapter(value any) string {
	if items, ok := value.([]any); ok {
		var lines []string
		for _, item := range items {
			lines = append(lines, "- "+words(fieldText(item)))
		}
		return strings.Join(lines, "\n")
	}
	return Demoted(strings.TrimSpace(fieldText(value)), -1)
}

// ResearchVault writes the report of fields into folder as obs notes: the manifest with the cover,
// then one note per chapter, the recommendation asking for the person's bless.
func ResearchVault(fields pyjson.Object, folder, home string) error {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	var links []string
	for index, c := range ResearchChapters {
		name := fmt.Sprintf("chapter-%02d", index+1)
		body := Times(Homeless(researchChapter(fields.Value(c[0])), home))
		front := ""
		if c[0] == asks {
			front = "---\nobs: {bless: pending}\n---\n"
		}
		if err := os.WriteFile(filepath.Join(folder, name+".md"), []byte(front+"# "+c[1]+"\n\n"+body+"\n"), 0o644); err != nil {
			return err
		}
		links = append(links, "- [["+name+"|"+Label(c[1])+"]]")
	}
	manifest := append([]string{"---", "title: " + Yaml(words(fieldText(fields.Value("title")))),
		"document type: " + Yaml(ResearchType), "obsHtml: {layout: paged, pages: [{page: cover}]}", "---", ""}, links...)
	return os.WriteFile(filepath.Join(folder, "manifest.md"), []byte(strings.Join(append(manifest, ""), "\n")), 0o644)
}

// Research is `research-report build`: it reads the fields file, refuses fields it lacks, and builds
// the report into destination. Its messages go to stdout, as the researcher reads them there.
func (e *Engine) Research(ctx context.Context, b *deck.Builder, fieldsFile, destination, host, home string, stdout io.Writer) int {
	data, err := os.ReadFile(fieldsFile)
	var value any
	if err == nil {
		value, err = pyjson.Decode(string(data))
	}
	if err != nil {
		fmt.Fprintf(stdout, "render research-report: cannot read the fields %s: %v\n", fieldsFile, err)
		return 2
	}
	fields, isObject := value.(pyjson.Object)
	var missing []string
	for _, name := range append([]string{"title"}, chapterNames()...) {
		if _, ok := fields.Get(name); !isObject || !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(stdout, "render research-report: the fields lack %s: give every field of templates/%s.md\n", strings.Join(missing, ", "), ResearchTemplate)
		return 1
	}
	if _, err := e.ResearchDocument(fields); err != nil {
		fmt.Fprintf(stdout, "render research-report: %v\n", err)
		return 1
	}
	code := BuiltVault(ctx, b, func(folder string) (bool, error) { return true, ResearchVault(fields, folder, home) }, destination, host, "")
	if code == 0 {
		fmt.Fprintf(stdout, "built %s\n", destination)
	}
	return code
}

func chapterNames() []string {
	var names []string
	for _, c := range ResearchChapters {
		names = append(names, c[0])
	}
	return names
}
