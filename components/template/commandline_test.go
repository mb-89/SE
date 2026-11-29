package template

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"kern/v4/cli"
)

var addCommands sync.Once

// run is `se templates <args>` against SE's own templates as the working tree holds them.
func run(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	addCommands.Do(func() { cli.Add(Commands) })
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	saved := guidanceNotes
	guidanceNotes = func(_, _ string, t *Template) []any {
		return []any{Object{{"name", "a-note"}, {"path", "guidance/a-note.md"}, {"text", "Say it plainly."}}}
	}
	t.Cleanup(func() {
		guidanceNotes = saved
		s.mu.Lock()
		s.root, s.repository, s.se, s.tree = filepath.Join("..", ".."), SERepository, "", false
		s.mu.Unlock()
	})
	var out, err bytes.Buffer
	code := cli.Run("se", append([]string{"templates", args[0], "--se", se, "--tree"}, args[1:]...), &out, &err)
	return out.String(), err.String(), code
}

func writeFile(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// list names every template, and with --owned the paths the file templates claim; draft prints a
// template's empty Markdown, or its fields as JSON; an unknown name is refused naming every one.
func TestTheCommandsListAndDraftSEsTemplates(t *testing.T) {
	out, _, code := run(t, "list")
	if code != 0 || !strings.Contains(out, "work (fleet): issue.create, issue.edit: ") {
		t.Fatalf("list answers %d:\n%s", code, out)
	}
	out, _, _ = run(t, "list", "--owned")
	if !strings.Contains(out, "scripts/*.py: python-script") {
		t.Fatalf("list --owned answers:\n%s", out)
	}
	out, _, _ = run(t, "draft", "work")
	if !strings.HasPrefix(out, "<!-- se:fleet -->\n") || !strings.Contains(out, "\n## Goal\n") {
		t.Fatalf("draft answers:\n%s", out)
	}
	out, _, _ = run(t, "draft", "work", "--json") // a flag after the name, as the Python commands took it
	if !strings.HasPrefix(out, "{\n  \"template\": \"work\",\n") {
		t.Fatalf("draft --json answers:\n%s", out)
	}
	_, errText, code := run(t, "draft", "nosuch")
	if code != 2 || !strings.HasPrefix(errText, "se templates: no template 'nosuch'; the templates are ") {
		t.Fatalf("draft of an unknown template answers %d: %s", code, errText)
	}
}

// check names every finding and refuses a text that breaks its template, exit 1; with --render it
// prints the Markdown to file where nothing refuses.
func TestTheCommandCheckRefusesAndRendersAsAFilingWould(t *testing.T) {
	folder := t.TempDir()
	body := writeFile(t, filepath.Join(folder, "body.md"), "## Goal\n\nA thing.\n")
	out, _, code := run(t, "check", "work", "--body-file", body)
	if code != 1 || !strings.Contains(out, "refuse: situation [required]") {
		t.Fatalf("check of a thin body answers %d:\n%s", code, out)
	}
	fields := `{"situation":"S.","problem":"P.","goal":"G.","approach":"A.\nNot picked: B, because C.","package_kind":"standard","blocked_by":["None"],"requirements":["One."],"acceptance":[{"done":false,"text":"A test."}],"verification":"uv run pytest"}`
	out, _, code = run(t, "check", "work", "--fields-json", fields, "--title", "plain-titles", "--render")
	if code != 0 || !strings.Contains(out, "<!-- se:template se/work ") || !strings.Contains(out, "## Situation\n\nS.\n") {
		t.Fatalf("check --render of whole fields answers %d:\n%s", code, out)
	}
	out, _, code = run(t, "check", "--action", "message.send", "--body", "field report in PR #7 for b")
	if code != 0 || strings.TrimSpace(out) != "delivery-notice: no findings" {
		t.Fatalf("check --action answers %d:\n%s", code, out)
	}
}

// fill without fields answers the instructions, the guidance notes among them; with fields and the
// raw input it writes the document, or refuses, writing nothing.
func TestTheCommandFillAnswersTheInstructionsAndWritesTheDocument(t *testing.T) {
	out, _, code := run(t, "fill", "retro-deck", "--prompt", "Write it")
	if code != 0 || !strings.Contains(out, "\"prompt\": \"Write it\"") || !strings.Contains(out, "\"name\": \"a-note\"") {
		t.Fatalf("fill without fields answers %d:\n%s", code, out)
	}
	target := filepath.Join(t.TempDir(), "deck.md")
	fields := `{"title":"example: Retro #12","subtitle":"Retro report","steps":"### Step\n\nIt ran.","decisions":"None."}`
	out, _, code = run(t, "fill", "retro-deck", "--fields-json", fields, "--input-text", "x", "--out", target)
	written, _ := os.ReadFile(target)
	if code != 0 || out != "wrote "+target+": retro-deck 3.0.0\n" || !strings.Contains(string(written), "## Steps\n\n### Step\n\nIt ran.\n") {
		t.Fatalf("fill --out answers %d: %s\n%s", code, out, written)
	}
	refused := filepath.Join(t.TempDir(), "none.md")
	out, _, code = run(t, "fill", "retro-deck", "--fields-json", `{"title":"x"}`, "--input-text", "x", "--out", refused)
	if _, err := os.Stat(refused); code != 1 || err == nil || !strings.HasSuffix(out, "se templates fill: nothing was written; fix every finding and fill again\n") {
		t.Fatalf("a refused fill answers %d:\n%s", code, out)
	}
}

// renew records the template's newest inputs in a document; stale names a document an older version
// made; documents checks each document of a folder and names each section its material left empty.
func TestTheCommandsRenewAndCheckAFoldersDocuments(t *testing.T) {
	folder := t.TempDir()
	body := writeFile(t, filepath.Join(folder, "issue.md"), "<!-- se:fleet -->\n## Goal\n\nA thing.\n")
	out, _, code := run(t, "renew", "work", "--body-file", body)
	renewed, _ := os.ReadFile(body)
	if code != 0 || !strings.HasPrefix(out, "Recorded new inputs: work ") || !strings.Contains(string(renewed), "<!-- se:inputs work ") {
		t.Fatalf("renew answers %d: %s\n%s", code, out, renewed)
	}
	documents := filepath.Join(folder, "documents")
	writeFile(t, filepath.Join(documents, "old.md"), "---\nderived_from: {template: handover, version: \"0.1.0\"}\n---\n\n# Handover\n")
	writeFile(t, filepath.Join(documents, ".hidden", "skipped.md"), "---\nderived_from: {template: handover, version: \"0.1.0\"}\n---\n")
	out, _, code = run(t, "stale", "--path", documents, "--root", folder)
	if code != 0 || !strings.HasPrefix(out, "old.md: derived from handover 0.1.0; the template is at ") || strings.Contains(out, "skipped") {
		t.Fatalf("stale answers %d:\n%s", code, out)
	}
	out, _, code = run(t, "documents", "--path", documents, "--root", folder)
	if code != 1 || !strings.Contains(out, "old.md: ") || !strings.Contains(out, "\nold.md: State: empty\n") || !strings.Contains(out, "1 document: refused; fix every finding and fill again; 5 sections") {
		t.Fatalf("documents answers %d:\n%s", code, out)
	}
	empty := t.TempDir()
	out, _, code = run(t, "documents", "--path", empty)
	if code != 1 || !strings.Contains(out, "no document here derives from a template") {
		t.Fatalf("documents of an empty folder answers %d:\n%s", code, out)
	}
}

// pyDumps writes JSON as Python's json.dumps(indent=2) does: every character outside ASCII escaped.
func TestPyDumpsWritesPythonsJSON(t *testing.T) {
	got := pyDumps(Object{{"a", []any{1, "é—\U0001F600"}}, {"b", Object{}}, {"c", nil}, {"d", true}}, 2)
	want := "{\n  \"a\": [\n    1,\n    \"\\u00e9\\u2014\\ud83d\\ude00\"\n  ],\n  \"b\": {},\n  \"c\": null,\n  \"d\": true\n}"
	if got != want {
		t.Fatalf("pyDumps answers\n%s\nand wants\n%s", got, want)
	}
}
