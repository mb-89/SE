package template

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The command line's door answers fill as the bus's verb does: SE's retro-deck template filled from
// its example's fields gives its document, and a fill that misses a required field is refused,
// naming it, with nothing made (cli.go, scripts/template_door.py).
func TestAskFillsAndRefusesAsTheVerbDoes(t *testing.T) {
	s.mu.Lock()
	s.root, s.repository, s.se = filepath.Join("..", ".."), SERepository, ""
	s.mu.Unlock()
	request := `{"template": "retro-deck", "raw": "", "fields": {"title": "example: Retro #12", "subtitle": "Retro report", "steps": "### Step\n\nIt ran.", "decisions": "None."}}`
	answer, err := Ask(context.Background(), "fill", strings.NewReader(request))
	if err != nil {
		t.Fatalf("fill of retro-deck's fields answers %v, and wants its document", err)
	}
	out, _ := json.Marshal(answer)
	var filled struct{ Document string }
	if json.Unmarshal(out, &filled) != nil || !strings.Contains(filled.Document, "## Steps\n\n### Step\n\nIt ran.") {
		t.Fatalf("fill answers %s, and wants the document with its steps", out)
	}
	if _, err := Ask(context.Background(), "fill", strings.NewReader(`{"template": "retro-deck", "raw": "", "fields": {"title": "T", "subtitle": "S", "decisions": "None."}}`)); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("a fill without the required steps answers %v, and wants its refusal", err)
	}
	if _, err := Ask(context.Background(), "accept", bytes.NewReader(nil)); err == nil || !strings.Contains(err.Error(), "fill, check") {
		t.Fatalf("an unknown verb answers %v, and wants the verbs it takes", err)
	}
}

// The command line's parse, render and show answer as the engine reads, writes and describes a
// template: the overhaul's nested questions are shown with their sections at the level asked, a
// body rendered from fields parses back to the same fields, and a field with no nested template
// is refused, naming it (verbs.go, scripts/template_door.py).
func TestAskParsesRendersAndShowsATemplate(t *testing.T) {
	serving(t, filepath.Join("..", ".."), SERepository, "", false)
	ask := func(verb, request string) map[string]any {
		t.Helper()
		answer, err := Ask(context.Background(), verb, strings.NewReader(request))
		if err != nil {
			t.Fatalf("%s %s answers %v", verb, request, err)
		}
		out, _ := json.Marshal(answer)
		var got map[string]any
		_ = json.Unmarshal(out, &got)
		return got
	}
	shown := ask("show", `{"template": "overhaul", "nested": ["questions"], "level": 3}`)
	fields, _ := shown["fields"].([]any)
	first, _ := fields[0].(map[string]any)
	heading, _ := first["heading"].(string)
	if sections, _ := shown["sections"].(string); len(fields) == 0 || !strings.HasPrefix(sections, "### "+heading+"\n\n<!-- ") {
		t.Fatalf("show of overhaul/questions answers %v, and wants its fields and sections at level 3", shown)
	}
	rendered := ask("render", `{"template": "retro-deck", "fields": {"title": "Retro #12", "subtitle": "Retro report", "steps": "### Step\n\nIt ran.", "decisions": "None."}}`)
	document, _ := rendered["document"].(string)
	request, _ := json.Marshal(map[string]any{"template": "retro-deck", "body": document})
	parsed := ask("parse", string(request))
	if got, _ := parsed["fields"].(map[string]any); got["steps"] != "### Step\n\nIt ran." || got["decisions"] != "None." {
		t.Fatalf("parse of the rendered deck answers %v, and wants its fields back", parsed)
	}
	if _, err := Ask(context.Background(), "show", strings.NewReader(`{"template": "retro-deck", "nested": ["steps"]}`)); err == nil || !strings.Contains(err.Error(), "no field steps with a nested template") {
		t.Fatalf("show of a field without a nested template answers %v, and wants its refusal", err)
	}
}

// stamp marks a body as a document of its template, once, and answers reads a fielded template's
// answered fields only: the standing questions answered `None` are left out (verbs.go).
func TestAskStampsAndAnswers(t *testing.T) {
	serving(t, filepath.Join("..", ".."), SERepository, "", true)
	answer, err := Ask(context.Background(), "stamp", strings.NewReader(`{"template": "retro", "body": "# Draft\n"}`))
	if err != nil {
		t.Fatalf("stamp answers %v", err)
	}
	stamped := answer.(Stamped).Document
	if !strings.HasPrefix(stamped, FleetMarker+"\n<!-- se:template se/retro ") || !strings.HasSuffix(stamped, "\n# Draft\n") {
		t.Fatalf("stamp answers %q, and wants the fleet marker, the retro's marker, then the body", stamped)
	}
	again, _ := Ask(context.Background(), "stamp", strings.NewReader(`{"template": "retro", "body": `+string(mustJSON(stamped))+`}`))
	if again.(Stamped).Document != stamped {
		t.Fatalf("a stamped body stamped again answers %q, and wants it unchanged", again.(Stamped).Document)
	}
	shown := Show(mustTemplate(t, "standing-questions"), 3)
	body := "### " + shown.Fields[0].Heading + "\n\nThe tests.\n\n### " + shown.Fields[1].Heading + "\n\nNone.\n"
	answered, err := Ask(context.Background(), "answers", strings.NewReader(`{"template": "standing-questions", "body": `+string(mustJSON(body))+`}`))
	if err != nil {
		t.Fatalf("answers answers %v", err)
	}
	if got := answered.(Parsed).Fields; len(got.Keys()) != 1 || got.Value(shown.Fields[0].Name) != "The tests." {
		t.Fatalf("answers answers %v, and wants the one answered question", got)
	}
}

func mustJSON(v any) []byte {
	out, _ := json.Marshal(v)
	return out
}

func mustTemplate(t *testing.T, name string) *Template {
	t.Helper()
	templates, err := catalog()
	if err != nil {
		t.Fatal(err)
	}
	return templates[name]
}

// serving sets the engine's state for one test, as the command line's flags do, and restores the
// state it found when the test ends.
func serving(t *testing.T, root, repository, se string, tree bool) {
	t.Helper()
	s.mu.Lock()
	before := struct {
		root, repository, se, at string
		tree                     bool
	}{s.root, s.repository, s.se, s.at, s.tree}
	s.root, s.repository, s.se, s.tree, s.at = root, repository, se, tree, ""
	s.mu.Unlock()
	t.Cleanup(func() {
		s.mu.Lock()
		s.root, s.repository, s.se, s.tree, s.at = before.root, before.repository, before.se, before.tree, before.at
		s.mu.Unlock()
	})
}

// front reads a text in the YAML subset as data, and refuses one that is not, naming where.
func TestAskReadsFrontData(t *testing.T) {
	answer, err := Ask(context.Background(), "front", strings.NewReader(`{"text": "generators:\n  - generator: a\n", "where": "generated.yaml"}`))
	if err != nil {
		t.Fatalf("front answers %v", err)
	}
	entries, _ := answer.(Fronted).Data.Value("generators").([]any)
	if len(entries) != 1 {
		t.Fatalf("front answers %v, and wants one generator", answer)
	}
	if _, err := Ask(context.Background(), "front", strings.NewReader(`{"text": "a: [\n", "where": "x.yaml"}`)); err == nil || !strings.Contains(err.Error(), "x.yaml") {
		t.Fatalf("front of a broken text answers %v, and wants its refusal naming where", err)
	}
}

func TestAskReadsEachTemplateNoteOfAFolderWithItsOverlaysTags(t *testing.T) {
	folder := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("alpha.md", "---\nname: alpha\nversion: 1.0.0\ntags: [\"issue\"]\n---\n")
	write("alpha.overlay.md", "---\nextends: alpha\ntags: [\"meeting\"]\n---\n")
	write("broken.md", "no front matter\n")
	write("binary.md", "---\nname: \xff\n---\n")
	request := `{"folder": ` + strconv.Quote(folder) + `, "where": "mod:templates/"}`
	answer, err := Ask(context.Background(), "notes", strings.NewReader(request))
	if err != nil {
		t.Fatalf("notes answers %v", err)
	}
	notes := answer.(NotesRead).Notes
	if len(notes) != 3 {
		t.Fatalf("notes answers %+v, and wants the three notes, the overlay read with its template", notes)
	}
	if notes[0].File != "alpha.md" || notes[0].Name != "alpha" || fmt.Sprint(notes[0].Tags) != "[issue meeting]" || notes[0].Error != "" {
		t.Fatalf("notes answers %+v for alpha, and wants its name and its tags with its overlay's", notes[0])
	}
	if notes[1].File != "binary.md" || !strings.Contains(notes[1].Error, "mod:templates/binary.md: not UTF-8") {
		t.Fatalf("notes answers %+v for binary.md, and wants it named not UTF-8", notes[1])
	}
	if notes[2].File != "broken.md" || !strings.HasPrefix(notes[2].Error, "mod:templates/broken.md: a template opens with its front matter") {
		t.Fatalf("notes answers %+v for broken.md, and wants its reading's refusal naming where", notes[2])
	}
}

// The verb interfaces answers each interface template's generated file as the committed one holds
// it, key order included (scripts/interfaces/<name>.json, which interfaces.py write writes as JSON).
func TestAskAnswersTheCommittedInterfaceFiles(t *testing.T) {
	s.mu.Lock()
	s.root, s.repository, s.se = filepath.Join("..", ".."), SERepository, ""
	s.mu.Unlock()
	answer, err := Ask(context.Background(), "interfaces", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("interfaces answers %v", err)
	}
	files := answer.(InterfacesRead).Interfaces
	folder := filepath.Join("..", "..", "scripts", "interfaces")
	committed, _ := filepath.Glob(filepath.Join(folder, "*.json"))
	if len(files) == 0 || len(files) != len(committed) {
		t.Fatalf("interfaces answers %d files, and %d are committed", len(files), len(committed))
	}
	for _, file := range files {
		text, err := os.ReadFile(filepath.Join(folder, file.Name+".json"))
		if err != nil {
			t.Fatalf("%s: %v", file.Name, err)
		}
		want, err := pyJSON(string(text))
		if err != nil {
			t.Fatalf("%s: %v", file.Name, err)
		}
		got, _ := json.Marshal(file.Data)
		wanted, _ := json.Marshal(want)
		if string(got) != string(wanted) {
			t.Errorf("%s: interfaces answers\n%s\nand the committed file holds\n%s", file.Name, got, wanted)
		}
	}
}
