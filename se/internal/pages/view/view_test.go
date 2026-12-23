package view

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/items"
	"se/internal/pages/frame"
)

func load(t *testing.T, name string) Template {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	tp, err := ParseTemplate(b)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return tp
}

// pkg is a work-package item with every field, a callout of its own, an unknown field and text.
func pkg() items.Entry {
	return items.Entry{
		ID: "PG1.4", Template: "work-package",
		Fields: map[string]any{
			"title": "One style, view and form", "template": "work-package", "state": "design input",
			"estimate_min": 170, "blessed": true, "serves": []any{"IF4.c", "F44.c"}, "due": "2026-12-15",
			"owner": "worker", "budget": map[string]any{"instructions": 1000}, "group": "PG1",
		},
		Body: "Some words before.\n\n> [!bluf]\n> One content per item, in three modes.\n\n## Decisions\n\nV1 and more.\n",
	}
}

func plain(id, state string) items.Entry {
	return items.Entry{ID: id, Template: "work-package",
		Fields: map[string]any{"template": "work-package", "title": "Item " + id, "state": state, "estimate_min": 10},
		Body:   "The first paragraph of " + id + ".\n\nMore text.\n"}
}

func content(t *testing.T, tp Template, e items.Entry) frame.Note {
	t.Helper()
	n, err := Content(tp, e)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// templates gives the fixtures and every template schema that SE ships (V14).
func templates(t *testing.T) map[string]Template {
	t.Helper()
	out := map[string]Template{}
	for _, f := range []string{"work-package.schema.json", "note.schema.json"} {
		out[f] = load(t, f)
	}
	root, _ := filepath.Abs(filepath.Join("..", "..", ".."))
	shipped := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(p, ".schema.json") {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			tp, err := ParseTemplate(b)
			if err != nil {
				t.Errorf("shipped template %s: %v", p, err)
				return nil
			}
			out[p] = tp
			shipped++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("shipped templates: %d", shipped)
	return out
}

// entryFor gives an item that fills each field of the template with a value of its type.
func entryFor(tp Template) items.Entry {
	f := map[string]any{"template": tp.Name, "title": "An item of " + tp.Title}
	for _, fd := range tp.Fields {
		switch {
		case len(fd.Enum) > 0:
			f[fd.Name] = fd.Enum[0]
		case fd.Type == "integer" || fd.Type == "number":
			f[fd.Name] = 3
		case fd.Type == "boolean":
			f[fd.Name] = true
		case fd.Type == "array":
			f[fd.Name] = []any{"a", "b"}
		case fd.Type == "object":
			f[fd.Name] = map[string]any{"k": 1}
		default:
			f[fd.Name] = "text"
		}
	}
	return items.Entry{ID: "item-1", Template: tp.Name, Fields: f, Body: "Its text."}
}

func host(p Part) frame.Page {
	return frame.Page{Title: "Host", Views: []frame.View{{Note: frame.Note{Slug: "host", Title: "Host", Body: p.Markdown}, Unlisted: p.Notes}}}
}

// V-1, the card's test: every template renders in each mode, and the frame takes each.
// serves: IF4.c
func TestEveryTemplateRendersInEachMode(t *testing.T) {
	for name, tp := range templates(t) {
		e := entryFor(tp)
		if _, err := Content(tp, e); err != nil {
			t.Errorf("%s: content: %v", name, err)
		}
		ip, err := Page(tp, e)
		if err != nil {
			t.Errorf("%s: page: %v", name, err)
		} else if _, err := frame.Vault(ip.Page); err != nil {
			t.Errorf("%s: the frame refuses the page: %v", name, err)
		}
		em, err := Embed(tp, e)
		if err != nil {
			t.Errorf("%s: embed: %v", name, err)
		} else if _, err := frame.Vault(host(em)); err != nil {
			t.Errorf("%s: the frame refuses the embed: %v", name, err)
		}
		var cols []string
		for _, f := range tp.Fields {
			if len(cols) < 3 {
				cols = append(cols, f.Name)
			}
		}
		tb, err := Table(tp, []items.Entry{e}, cols)
		if err != nil {
			t.Errorf("%s: table: %v", name, err)
		} else if _, err := frame.Vault(host(tb)); err != nil {
			t.Errorf("%s: the frame refuses the table: %v", name, err)
		}
		if len(e.Fields) < 2 || len(tp.Fields) == 0 {
			t.Errorf("%s: the template has no field: %+v", name, tp)
		}
	}
}

// V-2: the content starts with the bottom line; it comes from the item's callout, else its first paragraph, else
// its title, and it is not written twice.
func TestBottomLineFirst(t *testing.T) {
	tp := load(t, "work-package.schema.json")
	noText := plain("A", "waiting")
	noText.Body = "## Only a heading\n\nText under it.\n"
	cases := []struct {
		name string
		e    items.Entry
		lead string
		gone string
	}{
		{"callout", pkg(), "One content per item, in three modes.", "> One content per item"},
		{"first paragraph", plain("B", "waiting"), "The first paragraph of B.", "The first paragraph of B."},
		{"title", noText, "Item A", ""},
	}
	for _, c := range cases {
		b := content(t, tp, c.e).Body
		want := "> [!bluf]\n> " + c.lead + "\n\n^lead\n"
		if !strings.HasPrefix(b, want) {
			t.Errorf("%s: the content starts\n%.120q\nwant the prefix %q", c.name, b, want)
			continue
		}
		if c.gone != "" && strings.Count(b, c.gone) != 1 {
			t.Errorf("%s: %q appears %d times; want once", c.name, c.gone, strings.Count(b, c.gone))
		}
		if strings.Contains(b, "\n\n\n") {
			t.Errorf("%s: an empty line twice:\n%s", c.name, b)
		}
		if strings.Count(b, "[!bluf]") != 1 {
			t.Errorf("%s: %d bottom lines; want one", c.name, strings.Count(b, "[!bluf]"))
		}
	}
}

// V-3: the fields follow the schema order, each with its help, "required" and the enum values, once.
func TestFieldsInTemplateOrderWithHelp(t *testing.T) {
	tp := load(t, "work-package.schema.json")
	want := []string{"state", "estimate_min", "blessed", "serves", "due", "owner", "budget"}
	var got []string
	for _, f := range tp.Fields {
		got = append(got, f.Name)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("fields %q; want %q", got, want)
	}
	if tp.Name != "work-package" || tp.Title != "Work package" || tp.Help != "One unit of work that a worker builds." {
		t.Errorf("template %q %q %q", tp.Name, tp.Title, tp.Help)
	}
	b := content(t, tp, pkg()).Body
	fields, _, ok := strings.Cut(b[strings.Index(b, "## Fields\n")+1:], "\n## ")
	if !ok || !strings.Contains(b, "## Fields\n") {
		t.Fatalf("no Fields section:\n%s", b)
	}
	last := -1
	for _, f := range tp.Fields {
		at := strings.Index(fields, "- **"+f.Title+":**")
		if at < 0 || at < last {
			t.Errorf("field %s at %d after %d:\n%s", f.Name, at, last, fields)
		}
		last = at
	}
	for _, s := range []string{"Where the item is in the queue.", "Required.", "One of: waiting, design input, build, output, done.",
		"The agent's own guess of the build time.", "Who builds it.", "- **State:** design input", "- **Serves:** IF4.c, F44.c"} {
		if n := strings.Count(fields, s); n != 1 && s != "Required." {
			t.Errorf("%q appears %d times; want once:\n%s", s, n, fields)
		}
	}
	if n := strings.Count(fields, "Required."); n != 2 {
		t.Errorf("Required appears %d times; want 2 (state, estimate_min)", n)
	}
}

// V-4: a field the template lacks is under "Other fields" and stays in the front matter.
func TestUnknownFieldsShown(t *testing.T) {
	n := content(t, load(t, "work-package.schema.json"), pkg())
	_, other, ok := strings.Cut(n.Body, "## Other fields\n")
	if !ok || !strings.Contains(other, "- **group:** PG1") {
		t.Errorf("no Other fields with group:\n%s", n.Body)
	}
	if n.Fields["group"] != "PG1" || n.Fields["state"] != "design input" {
		t.Errorf("front matter %v; want group and state kept", n.Fields)
	}
	if _, ok := n.Fields["title"]; ok || n.Title != "One style, view and form" {
		t.Errorf("title %q, fields %v: the title goes into Title, not Fields", n.Title, n.Fields)
	}
	other, _, _ = strings.Cut(other, "\n## ")
	if strings.Contains(other, "**template:**") || strings.Contains(other, "**title:**") {
		t.Errorf("template and title are no other fields:\n%s", other)
	}
}

// V-5: a value of the wrong type shows as its text.
func TestWrongTypeShownAsText(t *testing.T) {
	e := pkg()
	e.Fields["estimate_min"] = "about two hours"
	n := content(t, load(t, "work-package.schema.json"), e)
	if !strings.Contains(n.Body, "- **Estimate min:** about two hours") {
		t.Errorf("the text value is not shown:\n%s", n.Body)
	}
}

// V-6: a schema the view cannot read is refused with cause, expectation and remedy.
func TestBadSchemaRefused(t *testing.T) {
	for name, s := range map[string]string{
		"no properties": `{"title": "X", "type": "object"}`,
		"bad ref":       `{"title": "X", "type": "object", "properties": {"a": {"$ref": "#/$defs/none"}}}`,
		"not an object": `{"title": "X", "type": "array", "properties": {"a": {"type": "string"}}}`,
		"not JSON":      `{"title": `,
	} {
		_, err := ParseTemplate([]byte(s))
		var r *sio.Refused
		if !errors.As(err, &r) || !strings.Contains(err.Error(), "want") || !strings.Contains(err.Error(), "remedy:") {
			t.Errorf("%s: got %v; want a refusal with cause, expectation (want) and remedy", name, err)
		}
	}
}

// V-7: mode 1 is a page with one view, the item.
func TestPageHasOneView(t *testing.T) {
	ip, err := Page(load(t, "work-package.schema.json"), pkg())
	if err != nil {
		t.Fatal(err)
	}
	if ip.Page.Title != "One style, view and form" || len(ip.Page.Views) != 1 {
		t.Fatalf("page %q with %d views; want the item's title and one view", ip.Page.Title, len(ip.Page.Views))
	}
	if v := ip.Page.Views[0]; v.Slug != "pg1-4" || !strings.HasPrefix(v.Body, "> [!bluf]") {
		t.Errorf("view %q starts %.40q; want pg1-4 with its content", v.Slug, v.Body)
	}
	if ip.Holds != HoldsAll || ip.View != ViewDocument {
		t.Errorf("holds %v, view %v; want HoldsAll and the document view as its default", ip.Holds, ip.View)
	}
}

// V-8: mode 2 is a block embed of the bottom line, a link to the item's note, and the note.
func TestEmbedIsBottomLineAndLink(t *testing.T) {
	p, err := Embed(load(t, "work-package.schema.json"), pkg())
	if err != nil {
		t.Fatal(err)
	}
	want := "![[pg1-4#^lead]]\n\n[[pg1-4|Open the full item]]\n"
	if p.Markdown != want {
		t.Errorf("markdown %q; want %q", p.Markdown, want)
	}
	if len(p.Notes) != 1 || p.Notes[0].Slug != "pg1-4" || !strings.Contains(p.Notes[0].Body, "\n^lead\n") {
		t.Errorf("notes %+v; want the item's note with ^lead", p.Notes)
	}
}

type baseFence struct {
	Filters    any                          `yaml:"filters"`
	Properties map[string]map[string]string `yaml:"properties"`
	Views      []struct {
		Type    string         `yaml:"type"`
		Name    string         `yaml:"name"`
		Order   []string       `yaml:"order"`
		ObsHTML map[string]any `yaml:"obsHtml"`
	} `yaml:"views"`
}

func readBase(t *testing.T, md string) baseFence {
	t.Helper()
	body, ok := strings.CutPrefix(md, "```base\n")
	if !ok || !strings.HasSuffix(body, "```\n") {
		t.Fatalf("no base fence:\n%s", md)
	}
	var b baseFence
	if err := yaml.Unmarshal([]byte(strings.TrimSuffix(body, "```\n")), &b); err != nil {
		t.Fatalf("base: %v\n%s", err, body)
	}
	return b
}

// V-9: the host chooses the columns; the view filters on the template and the items; an opened row shows the note.
func TestTableColumnsChosenByHost(t *testing.T) {
	tp := load(t, "work-package.schema.json")
	es := []items.Entry{plain("A", "waiting"), plain("B", "build")}
	p, err := Table(tp, es, []string{"state", "estimate_min"})
	if err != nil {
		t.Fatal(err)
	}
	b := readBase(t, p.Markdown)
	want := map[string]any{"and": []any{`template == "work-package"`, map[string]any{"or": []any{`file.name == "a"`, `file.name == "b"`}}}}
	if !reflect.DeepEqual(b.Filters, want) {
		t.Errorf("filters %v; want %v", b.Filters, want)
	}
	if len(b.Views) != 1 || b.Views[0].Type != "table" || b.Views[0].Name != "Work package" {
		t.Fatalf("views %+v; want one table named Work package", b.Views)
	}
	if !slices.Equal(b.Views[0].Order, []string{"title", "state", "estimate_min"}) {
		t.Errorf("order %q", b.Views[0].Order)
	}
	heads := map[string]map[string]string{"title": {"displayName": "Title"}, "state": {"displayName": "State"}, "estimate_min": {"displayName": "Estimate min"}}
	if !reflect.DeepEqual(b.Properties, heads) {
		t.Errorf("properties %v; want %v (the column heads are the field titles)", b.Properties, heads)
	}
	if d, ok := b.Views[0].ObsHTML["detailFields"].([]any); !ok || len(d) != 0 {
		t.Errorf("obsHtml %v; want detailFields [] (the note's text holds the fields)", b.Views[0].ObsHTML)
	}
	if len(p.Notes) != 2 || p.Notes[0].Slug != "a" || p.Notes[1].Slug != "b" {
		t.Errorf("notes %+v", p.Notes)
	}
	for name, cols := range map[string][]string{
		"unknown":  {"colour"},
		"title":    {"title"},
		"fourth":   {"state", "estimate_min", "owner", "due"},
		"twice":    {"state", "state"},
		"no field": {"group"},
	} {
		if _, err := Table(tp, es, cols); err == nil || !strings.Contains(err.Error(), "remedy:") {
			t.Errorf("%s %q: got %v; want a refusal with a remedy", name, cols, err)
		}
	}
	other := plain("C", "waiting")
	other.Template = "note"
	if _, err := Table(tp, []items.Entry{other}, nil); err == nil || !strings.Contains(err.Error(), "remedy:") {
		t.Errorf("an item of another template: got %v; want a refusal", err)
	}
}

// V-10: the three modes carry the same content.
func TestSameContentInEveryMode(t *testing.T) {
	tp := load(t, "work-package.schema.json")
	e := pkg()
	ip, _ := Page(tp, e)
	em, _ := Embed(tp, e)
	tb, _ := Table(tp, []items.Entry{e}, []string{"state"})
	if len(ip.Page.Views) != 1 || len(em.Notes) != 1 || len(tb.Notes) != 1 {
		t.Fatalf("page %d views, embed %d notes, table %d notes; want one each", len(ip.Page.Views), len(em.Notes), len(tb.Notes))
	}
	b := ip.Page.Views[0].Body
	if b == "" || em.Notes[0].Body != b || tb.Notes[0].Body != b {
		t.Errorf("the bodies differ:\npage  %.80q\nembed %.80q\ntable %.80q", b, em.Notes[0].Body, tb.Notes[0].Body)
	}
}

// V-11: the slug comes from the ID; two IDs with one slug are refused, naming both.
func TestSlugFromID(t *testing.T) {
	for id, want := range map[string]string{"PG1.4": "pg1-4", "Work Package 7": "work-package-7", "--a__b--": "a-b", "ÄÖ": ""} {
		if got := Slug(id); got != want {
			t.Errorf("Slug(%q) = %q; want %q", id, got, want)
		}
	}
	_, err := Table(load(t, "work-package.schema.json"), []items.Entry{plain("PG1.4", "waiting"), plain("pg1-4", "build")}, nil)
	if err == nil || !strings.Contains(err.Error(), "PG1.4") || !strings.Contains(err.Error(), "pg1-4") || !strings.Contains(err.Error(), "remedy:") {
		t.Errorf("got %v; want a refusal naming both IDs", err)
	}
}

var htmlTag = regexp.MustCompile(`<[A-Za-z/!]`)

// V-12: nothing the view writes holds HTML, a style or a snippet.
func TestNoHTMLInTheView(t *testing.T) {
	for name, tp := range templates(t) {
		e := entryFor(tp)
		e.Fields["note"] = "a <b>bold</b> <script>x()</script> value"
		ip, _ := Page(tp, e)
		em, _ := Embed(tp, e)
		tb, _ := Table(tp, []items.Entry{e}, nil)
		texts := []string{em.Markdown, tb.Markdown}
		for _, v := range ip.Page.Views {
			texts = append(texts, v.Body)
		}
		for _, n := range append(em.Notes, tb.Notes...) {
			texts = append(texts, n.Body)
		}
		if len(texts) < 4 {
			t.Errorf("%s: %d texts; want at least 4", name, len(texts))
		}
		for _, s := range texts {
			if htmlTag.MatchString(s) || strings.Contains(s, "cssSnippets") {
				t.Errorf("%s: HTML or a snippet in\n%s", name, s)
			}
		}
	}
}

// V-13: what a snapshot holds; the host's choice wins.
func TestSnapshotHolds(t *testing.T) {
	tp := load(t, "work-package.schema.json")
	em, _ := Embed(tp, plain("A", "waiting"))
	tb, _ := Table(tp, []items.Entry{plain("B", "waiting"), plain("C", "build")}, nil)
	slugs := func(ns []frame.Note) []string {
		var s []string
		for _, n := range ns {
			s = append(s, n.Slug)
		}
		return s
	}
	if em.Holds != HoldsAll || tb.Holds != HoldsAll {
		t.Errorf("default holds %v %v; want HoldsAll", em.Holds, tb.Holds)
	}
	for _, c := range []struct {
		h       Holds
		em, tbl []string
	}{
		{HoldsAll, []string{"a"}, []string{"b", "c"}},
		{HoldsShown, []string{"a"}, nil},
		{HoldsNone, nil, nil},
	} {
		if got := slugs(c.h.Keep(em)); !slices.Equal(got, c.em) {
			t.Errorf("%v embed keeps %q; want %q", c.h, got, c.em)
		}
		if got := slugs(c.h.Keep(tb)); !slices.Equal(got, c.tbl) {
			t.Errorf("%v table keeps %q; want %q", c.h, got, c.tbl)
		}
	}
	tb.Holds = HoldsNone
	if got := tb.Holds.Keep(tb); len(got) != 0 {
		t.Errorf("the host's HoldsNone keeps %q", slugs(got))
	}
}

// V-14 (V17, the seam for comments on every page): an item's content lives only in its own note.
func TestContentLivesOnlyInTheItemNote(t *testing.T) {
	tp := load(t, "work-package.schema.json")
	e := pkg()
	n := content(t, tp, e)
	em, _ := Embed(tp, e)
	tb, _ := Table(tp, []items.Entry{e}, []string{"state"})
	for _, host := range []string{em.Markdown, tb.Markdown} {
		for _, line := range strings.Split(n.Body, "\n") {
			if len(line) > 8 && strings.Contains(host, line) {
				t.Errorf("the host holds the content line %q:\n%s", line, host)
			}
		}
	}
	if ip, _ := Page(tp, e); ip.View != ViewDocument {
		t.Errorf("mode 1 opens in view %v; want the document view as its default", ip.View)
	}
}
