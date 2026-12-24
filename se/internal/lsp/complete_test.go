package lsp

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/sedoc"
	"se/std"
)

const workItem = `template: {name: "work", version: "1.0.0", home: "front-matter"}

#Work: {
	id!: string
	template?: string
	// The kind of work.
	kind!: "spike" | "feature" | "port"
	design_api?: bool
	guidance?: [...("work agent" | "Go code" | "contracts" | "1.0")]
	sipoc?: {role!: "designer" | "builder"}
}
`

// projectTemplates gives the files of a project whose own set of templates has the kinds of item pump and work.
func projectTemplates(t *testing.T) *fakefiles.Fake {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})
	layout := "layout: #Document & {node: \"document\", title: \"/id\", children: []}\n"
	for p, text := range map[string]string{"module.yaml": "templates:\n  data: [pump, work]\n", "work/content.cue": workItem, "work/layout.cue": layout,
		"pump/content.cue": pumpItem, "pump/layout.cue": layout} {
		if err := tree.Seed(sedoc.ProjectDir+"/"+p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	return tree
}

// written gives the lines of front matter as an item of the template work; the mark | is the cursor.
func written(lines string) string {
	return "---\nid: CK1\ntemplate: work\n" + lines + "\n---\n\n# Text\n"
}

// put gives text after the editor takes the offer.
func put(text string, i item) string {
	lines := strings.Split(text, "\n")
	r := i.TextEdit.Range
	l := lines[r.Start.Line]
	lines[r.Start.Line] = l[:bytesOf(l, r.Start.Character)] + i.TextEdit.NewText + l[bytesOf(l, r.End.Character):]
	return strings.Join(lines, "\n")
}

// F44.e, T1 to T7 of CK6.2: what is offered at the cursor, and the line after the first offer is taken.
func TestAFieldIsOfferedTheValuesOfItsTemplate(t *testing.T) {
	ask := (&sedoc.Service{Std: std.FS, Files: projectTemplates(t)}).Choices
	for _, c := range []struct{ in, want, line string }{
		{written("kind: |"), "spike feature port", "kind: spike"},
		{written("kind:   | # why"), "spike feature port", "kind:   spike # why"},
		{written("kind: fe|"), "feature", "kind: feature"},
		{written("kind: FE|"), "feature", "kind: feature"},
		{written("kind: fe|ature # why"), "feature", "kind: feature # why"},
		{written("kind: |port"), "spike feature port", "kind: spike"},
		{written(`kind: "fe|"`), "feature", `kind: "feature"`},
		{written("kind: x|"), "", ""},
		{written("kind:|"), "", ""},
		{written("ki|nd: port"), "", ""},
		{written("kind: port # a|"), "", ""},
		{written("kind: [|]"), "", ""},
		{written("design_api: |"), "true false", "design_api: true"},
		{written("guidance: [work agent, |]"), "Go code/contracts/1.0", "guidance: [work agent, Go code]"},
		{written("guidance: [work agent,|]"), "Go code/contracts/1.0", "guidance: [work agent,Go code]"},
		{written("guidance: [wo|, contracts]"), "work agent", "guidance: [work agent, contracts]"},
		{written("guidance: [contracts, 1|"), "1.0", `guidance: [contracts, "1.0"`},
		{written("guidance: [contracts, |"), "work agent/Go code/1.0", "guidance: [contracts, work agent"},
		{written(`guidance: ["Go code", 'c|']`), "contracts", `guidance: ["Go code", 'contracts']`},
		{written("guidance: [contracts]|"), "", ""},
		{written("guidance: |"), "work agent/Go code/contracts/1.0", "guidance: [work agent]"},
		{written("guidance:\n  - contracts\n  - |\n  # more\n  - '1.0'"), "work agent/Go code", "  - work agent"},
		{written("guidance:\n- G|\n- contracts"), "Go code", "- Go code"},
		{written("guidance: x\n- |"), "", ""},
		{written("- |"), "", ""},
		{written("sipoc:\n  role: |"), "designer builder", "  role: designer"},
		{written("role: |"), "", ""},
		{written("id: |"), "", ""},
		{written("ghost: |"), "", ""},
		{written("kind: port") + "kind: |\n", "", ""},
		{"kind: |\n", "", ""},
		{"|---\n---\n", "", ""},
		{"---\nkind: |\n---\n", "", ""},
		{"---\ntemplate: ghost\nkind: |\n---\n", "", ""},
		{"---\nkind: |\ntemplate: \"work@0a1b2c3d\" # frozen", "spike feature port", "kind: spike"},
		{"---\r\ntemplate: work\r\nkind: |\r\n---\r\n", "spike feature port", "kind: spike"},
		{written("x: 1\n😀: 😀\nkind: p|"), "port", "kind: port"},
	} {
		text, at := place(c.in)
		got := completeField(text, at, ask)
		sep := " "
		if strings.Contains(c.in, "guidance") {
			sep = "/"
		}
		if s := strings.Join(labels(got), sep); s != c.want {
			t.Errorf("%q: offered %q; want %q", c.in, s, c.want)
			continue
		}
		if len(got) == 0 {
			continue
		}
		if l := strings.Split(strings.ReplaceAll(put(text, got[0]), "\r", ""), "\n")[at.Line]; l != c.line {
			t.Errorf("%q: the line becomes %q; want %q", c.in, l, c.line)
		}
	}
}

// The editor shows what the template says of the field, keeps the order of the template, and compares a quoted text.
func TestHowAnOfferLooks(t *testing.T) {
	ask := (&sedoc.Service{Std: std.FS, Files: projectTemplates(t)}).Choices
	look := func(in string) string {
		text, at := place(written(in))
		i := completeField(text, at, ask)[0]
		return fmt.Sprintf("%s %d %s|%s|%s|%s", i.Label, i.Kind, i.Detail, i.Doc, i.Sort, i.Filter)
	}
	for in, want := range map[string]string{
		"kind: |":       "spike 20 kind|The kind of work.|0000|",
		"kind: fe|":     "feature 20 kind|The kind of work.|0001|",
		`kind: "|"`:     `spike 20 kind|The kind of work.|0000|"spike`,
		"design_api: |": "true 12 design_api||0000|",
	} {
		if got := look(in); got != want {
			t.Errorf("%s: %q; want %q", in, got, want)
		}
	}
}

// A template of a document of SE's own module lists its values too.
func TestATemplateOfSEsModuleIsOffered(t *testing.T) {
	docs := &sedoc.Service{Std: std.FS}
	for in, want := range map[string]string{
		"kind: s|":  "spike",
		"status: |": "draft review done",
		"do: |":     "",
	} {
		text, at := place("---\ntemplate: se-std/item/card\n" + in + "\n---\n")
		got := completeField(text, at, docs.Choices)
		if s := strings.Join(labels(got), " "); s != want {
			t.Errorf("%s: offered %q; want %q", in, s, want)
		}
	}
	if _, ok := docs.Choices("se-std/ghost", []string{"kind"}); ok {
		t.Error("a template that is not there has values")
	}
}

// T8 of CK6.2 (F44.e): the values reach an editor through the protocol, only for an item of an SE project.
func TestTheEditorIsOfferedTheValuesOfAField(t *testing.T) {
	w := newWorld(t, "/w")
	e, _ := w.open("a", "file:///w")
	ask := func(uri string) []string {
		s, at := place(written("kind: |"))
		r := e.post(true, false, text("didOpen", uri, s, 1), asks(uri, at))
		for _, m := range r.Messages {
			if strings.Contains(string(m), `"id":5`) {
				return labels(answered(t, reply{Messages: r.Messages[len(r.Messages)-1:]}))
			}
		}
		return labels(answered(t, e.post(true, false)))
	}
	if got := ask("file:///w/docs/CK1.md"); !slices.Equal(got, []string{"spike", "feature", "port"}) {
		t.Errorf("offered %v", got)
	}
	if got := ask("file:///other/CK1.md"); len(got) != 0 {
		t.Errorf("outside a project: offered %v", got)
	}
}
