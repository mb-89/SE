package template

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The verb scaffold writes each of SE's code templates' files into a project, each passing the
// template that claims it, its marker naming the template and version; a second scaffold of the
// same path is refused, naming the file, and writes nothing; a document template does not
// scaffold (scaffold.go).
func TestScaffoldWritesEachCodeTemplatesFilesAndRefusesOneThatExists(t *testing.T) {
	root := t.TempDir()
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	serving(t, root, "project", se, false)
	for _, c := range []struct{ template, path string }{
		{"python-script", "scripts/new_thing.py"},
		{"python-module", "scripts/new_part.py"},
		{"go-module", "tools/probe"},
		{"python-component", ".se/components/my-probe"},
	} {
		request := `{"template": "` + c.template + `", "path": "` + c.path + `", "says": "Does one thing."}`
		answer, err := Ask(context.Background(), "scaffold", strings.NewReader(request))
		if err != nil {
			t.Fatalf("scaffold %s answers %v", c.template, err)
		}
		made := answer.(Scaffolded)
		if made.Template != c.template || len(made.Files) == 0 {
			t.Fatalf("scaffold %s answers %+v, and wants its files", c.template, made)
		}
		for _, file := range made.Files {
			text, err := os.ReadFile(file)
			if err != nil || !strings.Contains(string(text), "se:template se/"+c.template+" "+made.Version) {
				t.Fatalf("%s holds %q (%v), and wants the marker of %s %s", file, text, err, c.template, made.Version)
			}
		}
		if _, err := Ask(context.Background(), "scaffold", strings.NewReader(request)); err == nil || !strings.Contains(err.Error(), "exists") {
			t.Fatalf("a second scaffold of %s answers %v, and wants the refusal naming the file", c.path, err)
		}
	}
	if _, err := Ask(context.Background(), "scaffold", strings.NewReader(`{"template": "work", "path": "x.md", "says": "X."}`)); err == nil || !strings.Contains(err.Error(), "only a code template scaffolds") {
		t.Fatalf("scaffold of a document template answers %v, and wants its refusal", err)
	}
}

const codeNote = "---\nname: thing\nversion: 1.0.0\nkind: code\nreader: fleet\nsays: \"A thing.\"\ntags: [\"code\"]\n" +
	"applies:\n  actions: [\"file.write\"]\n  paths: [\"things/*.txt\"]\nadapter:\n  lines:\n    - pattern: \"# thing\"\n      says: \"the marker\"\n---\n\n"

func loadCode(body string) (Catalog, error) {
	return Load(Layer{"project", map[string]string{"thing.md": codeNote + body}, func(name string) string { return "templates/" + name }})
}

// A code template whose body is not its files does not load, naming what is wrong; one with fields
// neither (codeFiles).
func TestACodeTemplateWhoseBodyIsNotItsFilesDoesNotLoad(t *testing.T) {
	for body, want := range map[string]string{
		"Text.\n":                    "a code template's body holds only `## <path>` headings",
		"## a.txt\n\nNo fence.\n":    "the file a.txt has no fenced block under its heading",
		"## a.txt\n\n```\n# thing\n": "the fenced block of a.txt is never closed",
		"":                           "a code template's body holds the files it scaffolds",
		"## a.txt\n\n```\nx\n```\n\n## a.txt\n\n```\ny\n```\n": "names each file once; it names a.txt twice",
		"## a.txt\n\n```\n{{nope}}\n```\n":                     "{{nope}} in a.txt is no placeholder",
	} {
		if _, err := loadCode(body); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("a code template whose body is %q loads with %v, and wants %q", body, err, want)
		}
	}
	withFields := strings.Replace(codeNote, "tags:", "fields: [{\"name\": \"x\", \"kind\": \"line\"}]\ntags:", 1)
	_, err := Load(Layer{"project", map[string]string{"thing.md": withFields + "## a.txt\n\n```\n# thing\n```\n"}, func(name string) string { return "templates/" + name }})
	if err == nil || !strings.Contains(err.Error(), "a code template has no fields") {
		t.Errorf("a code template with fields loads with %v, and wants its refusal", err)
	}
}

// A code template keeps a longer fence and the fences inside it, and Scaffold fills its
// placeholders and checks its arguments, writing nothing.
func TestACodeTemplateKeepsALongerFenceAndScaffoldChecksItsArguments(t *testing.T) {
	templates, err := loadCode("## {{name}}.txt\n\n````text\n# thing\n```\ninner\n```\n{{says}} ({{folder}})\n````\n")
	if err != nil {
		t.Fatal(err)
	}
	made, err := Scaffold(templates["thing"], "probe.txt", "Says it.", "", "things")
	if err != nil || made["probe.txt"] != "# thing\n```\ninner\n```\nSays it. (things)\n" {
		t.Fatalf("scaffold answers %q (%v), and wants the file with its inner fences", made, err)
	}
	for _, c := range []struct{ name, says, want string }{
		{"Bad", "Echo.", "no name for a scaffolded file"},
		{"ok", "Echo `x`.", "says is the one line"},
		{"ok", "  ", "says is the one line"},
	} {
		if _, err := Scaffold(templates["thing"], "x.txt", c.says, c.name, "things"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("scaffold of name %q, says %q answers %v, and wants %q", c.name, c.says, err, c.want)
		}
	}
}
