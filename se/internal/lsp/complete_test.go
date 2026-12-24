package lsp

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/templates"
)

// ticket is a template with each kind of field whose values the server offers.
const ticket = `package templates

#Ticket: {
	id!: string
	// The kind of work.
	kind!: "spike" | "feature" | "fix"
	// Whether an API session can run the design.
	design_api?: bool
	// What the agent reads.
	guidance?: [..."work agent" | "Go code" | "prose"]
	// Where the item is.
	status: "draft" | "done" | *"draft"
	names?: [...string]
	template?: string
}
`

// opened is an editor with the text of one document, in a workspace with the template ticket, and the items at its mark |.
func opened(t *testing.T, marked string) []item {
	t.Helper()
	w := newWorld(t, "/w")
	set, found := templates.Load(fstest.MapFS{"ticket.cue": {Data: []byte(ticket)}})
	if len(found) > 0 {
		t.Fatal(found)
	}
	w.set = set
	e, _ := w.open("a", "file:///w")
	const uri = "file:///w/docs/T1.md"
	doc, at := place(marked)
	// One post for both: a text with no finding gives no message of its own to wait for.
	r := e.post(true, false, text("didOpen", uri, doc, 1), asks(uri, at))
	r.Messages = slices.DeleteFunc(r.Messages, func(m json.RawMessage) bool { return strings.Contains(string(m), "publishDiagnostics") })
	return answered(t, r)
}

func labelsOf(items []item) []string {
	out := []string{}
	for _, i := range items {
		out = append(out, i.Label)
	}
	return out
}

func front(line string) string { return "---\nid: T1\ntemplate: ticket\n" + line + "\n---\n\nText.\n" }

// T1 and T8 (F44.e): a real textDocument/completion request gives the values of the enum, in the order of the template.
func TestCompletionOffersTheValuesOfAnEnum(t *testing.T) {
	got := opened(t, front("kind: |"))
	if want := []string{"spike", "feature", "fix"}; !slices.Equal(labelsOf(got), want) {
		t.Fatalf("got %q, want %q", labelsOf(got), want)
	}
	i := got[0]
	if i.Kind != kindEnumMember || i.Detail != "kind" || i.Documentation != "The kind of work." || i.TextEdit.NewText != "spike" ||
		i.TextEdit.Range != (span{position{3, 6}, position{3, 6}}) {
		t.Errorf("the item %+v", i)
	}
}

// T2: the edit replaces the typed prefix, whatever its case.
func TestCompletionReplacesThePrefix(t *testing.T) {
	got := opened(t, front("kind: Fe|"))
	if len(got) != 1 || got[0].Label != "feature" || got[0].TextEdit.Range != (span{position{3, 6}, position{3, 8}}) {
		t.Fatalf("got %+v", got)
	}
}

// T3 to T7: what each place offers.
func TestCompletionByPlace(t *testing.T) {
	for _, c := range []struct {
		name, doc string
		want      []string
	}{
		{"a boolean", front("design_api: |"), []string{"true", "false"}},
		{"a list without what it has", front("guidance: [work agent, |]"), []string{"Go code", "prose"}},
		{"a value behind the cursor counts", front(`guidance: [|, "prose"]`), []string{"work agent", "Go code"}},
		{"a list not closed yet", front("guidance: [Go code, pr|"), []string{"prose"}},
		{"a quoted value", front(`kind: "f|"`), []string{"feature", "fix"}},
		{"a default stands once", front("status: |"), []string{"draft", "done"}},
		{"free text", front("id: |"), []string{}},
		{"a list of free text", front("names: [|]"), []string{}},
		{"a list field with no bracket", front("guidance: |"), []string{}},
		{"a bracket for a field with one value", front("kind: [|"), []string{}},
		{"behind the list", front("guidance: [prose] |"), []string{}},
		{"in a comment", front("kind: fix # or |"), []string{}},
		{"no space after the colon", front("kind:|"), []string{}},
		{"in the key", front("ki|nd: fix"), []string{}},
		{"an unknown field", front("color: |"), []string{}},
		{"the body", front("kind: fix") + "kind: |\n", []string{}},
		{"no front matter", "kind: |\n", []string{}},
		{"an unknown template", "---\ntemplate: pump\nkind: |\n---\n", []string{}},
		{"no template", "---\nkind: |\n---\n", []string{}},
		{"a character of two units", front(`guidance: [😀, pr|]`), []string{"prose"}},
		{"a template of se-std", "---\ntemplate: se-std/item/card\nkind: sp|\n---\n", []string{"spike"}},
		{"the lines of Windows", "---\r\ntemplate: ticket\r\nkind: fe|\r\n---\r\n", []string{"feature"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := labelsOf(opened(t, c.doc)); !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
