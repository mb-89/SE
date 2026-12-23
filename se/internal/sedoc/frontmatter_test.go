package sedoc

import (
	"bytes"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/errid"
	"se/std"
)

// The front-matter home and the card template (SET1.4). The cards below are the examples of se-std/item/card.

func card(t *testing.T) *Template {
	t.Helper()
	tp, err := Load(std.FS, "item/card")
	if err != nil {
		t.Fatal(err)
	}
	return tp
}

func okCard(t *testing.T) map[string]any {
	t.Helper()
	m, ok := card(t).Valid["package-card.json"].(map[string]any)
	if !ok {
		t.Fatal("se-std/item/card has no valid example package-card.json")
	}
	return m
}

// T1 (SET1.4, card): a card with no estimate_min is refused with its path and a remedy; a right card is written as
// front matter, and reads back as the same instance.
func TestCardThroughTheGate(t *testing.T) {
	s, fsys := service(t)
	bad := okCard(t)
	delete(bad, "estimate_min")
	_, err := s.Create(req(CreateName, map[string]any{"template": "se-std/item/card@2.0.0", "path": "cards/PS2.6.md",
		"state": Complete, "instance": bad}))
	if err == nil || !strings.Contains(err.Error(), "/estimate_min") || !strings.Contains(err.Error(), "is missing") || !strings.Contains(err.Error(), "Remedy: add /estimate_min") {
		t.Fatalf("a card without estimate_min: want a refusal at /estimate_min, got %v", err)
	}
	if _, rerr := fsys.Read("cards/PS2.6.md"); rerr == nil {
		t.Error("the refused card was written")
	}
	a, err := s.Create(req(CreateName, map[string]any{"template": "se-std/item/card@2.0.0", "path": "cards/PS2.6.md",
		"state": Complete, "instance": okCard(t)}))
	if err != nil {
		t.Fatalf("a right card: %v", err)
	}
	home, _ := fsys.Read("cards/PS2.6.md")
	if !bytes.HasPrefix(home, []byte("---\nid: PS2.6\n")) || bytes.Contains(home, []byte("```")) {
		t.Errorf("the home is no front matter home:\n%s", home)
	}
	g, err := s.Get(req(GetName, map[string]any{"path": "cards/PS2.6.md"}))
	if err != nil {
		t.Fatalf("a read of the card: %v", err)
	}
	if hashOf(t, g) != hashOf(t, a) {
		t.Error("the card read back is another instance")
	}
	patch := []any{map[string]any{"op": "replace", "path": "/estimate_min", "value": -1}}
	if _, err := s.Patch(req(PatchName, map[string]any{"path": "cards/PS2.6.md", "patch": patch})); err == nil {
		t.Error("a patch with a negative estimate_min passed")
	}
}

// T2 (SET1.4): home to instance to home is byte for byte the same for each card example, and for a body.
func TestFrontMatterHomeCanonical(t *testing.T) {
	tp := card(t)
	if len(tp.Valid) == 0 {
		t.Fatal("no card examples")
	}
	for name, v := range tp.Valid {
		inst := v.(map[string]any)
		d := Doc{Template: tp.Ref(), ID: inst["id"].(string), State: Complete, Instance: v}
		h1, err := tp.Home(d)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		d2, err := ReadHome(h1)
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, h1)
		}
		h2, err := tp.Home(d2)
		if err != nil || !bytes.Equal(h1, h2) {
			t.Errorf("%s: home to instance to home changed:\n%s\n--\n%s", name, h1, h2)
		}
		if d2.State != Complete || d2.Template != tp.Ref() || d2.ID != d.ID {
			t.Errorf("%s: the header read back is %+v", name, d2)
		}
		if errs := tp.Check(d2.Instance, Complete); len(errs) != 0 {
			t.Errorf("%s: %+v", name, errs)
		}
	}
	// A draft keeps its state; a body of parts is written by its headings and reads back the same.
	h := []byte("---\nid: X1\ntitle: T\ntemplate: se-std/item/card@2.0.0\nse-state: draft\n---\n\nLead text.\n\n## A\n\nText a.\n\n### A1\n\nSub.\n\n## B\n\nText b.\n")
	d, err := ReadHome(h)
	if err != nil || d.State != Draft {
		t.Fatalf("a draft home: %+v %v", d, err)
	}
	body := d.Instance.(map[string]any)["body"].(map[string]any)
	if body["outline"] != "A\nB" {
		t.Errorf("the body outline is %q", body["outline"])
	}
	out, err := card(t).Home(d)
	if err != nil || !bytes.Equal(out, h) {
		t.Errorf("a body did not come back the same (%v):\n%s", err, out)
	}
}

// T4 (SET1.4): a child template that widens a parent field fails at load with doc.template.conflict; a narrowing
// loads and keeps the parent's fields.
func TestChildOnlyNarrows(t *testing.T) {
	parent := "template: {name: \"base\", version: \"1.0.0\", ancestry: []}\nBase: {\n\tid!: string\n\tstatus: \"draft\" | \"review\" | \"done\"\n}\n#Base: Base\n"
	layout := fstest.MapFS{"structure/structure.cue": {Data: mustRead(t, "structure/structure.cue")},
		"style/tokens.json": {Data: mustRead(t, "style/tokens.json")},
		"base/layout.cue":   {Data: []byte("layout: #Document & {node: \"document\", title: \"/id\", children: []}")},
		"base/content.cue":  {Data: []byte(parent)},
		"kid/layout.cue":    {Data: []byte("layout: #Document & {node: \"document\", title: \"/id\", children: []}")}}
	kid := func(field string) fstest.MapFS {
		m := fstest.MapFS{}
		for k, v := range layout {
			m[k] = v
		}
		m["kid/content.cue"] = &fstest.MapFile{Data: []byte("template: {name: \"kid\", version: \"1.0.0\", ancestry: [\"se-std/base\"]}\nKid: {\n\tBase\n\t" + field + "\n\tnote?: string\n}\n#Kid: Kid\n")}
		return m
	}
	for _, widen := range []string{`status: "draft" | "archived"`, `status: string`, `status: int`} {
		_, err := Load(kid(widen), "kid")
		if err == nil || !strings.Contains(err.Error(), errid.DocTemplateConflict.String()) {
			t.Errorf("%s: want %s at load, got %v", widen, errid.DocTemplateConflict, err)
		}
		var ce *ConflictError
		if err != nil && !errors.As(err, &ce) {
			t.Errorf("%s: the error is no *ConflictError: %v", widen, err)
		}
	}
	tp, err := Load(kid(`status: "review" | "done"`), "kid")
	if err != nil {
		t.Fatalf("a narrowing: %v", err)
	}
	if errs := tp.Check(map[string]any{"id": "a", "status": "draft"}, Complete); len(errs) != 1 || errs[0].Path != "/status" {
		t.Errorf("the narrowed status: %+v", errs)
	}
	if errs := tp.Check(map[string]any{"id": "a", "status": "done", "note": "x"}, Complete); len(errs) != 0 {
		t.Errorf("a right instance: %+v", errs)
	}
	if errs := tp.Check(map[string]any{"status": "done"}, Complete); len(errs) != 1 || errs[0].Rule != RuleMissing {
		t.Errorf("the parent's required id: %+v", errs)
	}
}

func mustRead(t *testing.T, p string) []byte {
	t.Helper()
	b, err := fs.ReadFile(std.FS, p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// T5 (SET1.4): CheckItem gives the gate's errors for a template and an instance without writing; a card of the
// kind a person wrote by hand is checked the same.
func TestCheckWithoutWriting(t *testing.T) {
	s, _ := service(t)
	bad := okCard(t)
	bad["kind"] = "story"
	check := func(ref string, inst map[string]any) ([]Error, error) {
		t, err := s.ItemTemplate(ref)
		if err != nil {
			return nil, err
		}
		return s.CheckItem(t, inst, ""), nil
	}
	errs, err := check("se-std/item/card@2.0.0", bad)
	if err != nil || len(errs) != 1 || errs[0].Path != "/kind" || errs[0].Rule != RuleValue {
		t.Fatalf("a wrong kind: %+v %v", errs, err)
	}
	if errs, err := check("se-std/item/card@2.0.0", okCard(t)); err != nil || len(errs) != 0 {
		t.Errorf("a right card: %+v %v", errs, err)
	}
	if _, err := check("se-std/item/nothing@1.0.0", bad); err == nil {
		t.Error("an unknown template gave no error")
	}
	if _, err := check("se-std/item/card@9.0.0", bad); err == nil {
		t.Error("another version gave no error")
	}
}

// A patch of a body writes over the lines of its section alone: the other sections, their headings, the empty lines and
// what no field holds stay byte for byte.
func TestABodyKeepsWhatDidNotChange(t *testing.T) {
	const old = "---\nid: X1 # mine\ntitle:  'T'\ntemplate: se-std/item/card@1.0.0\n---\n\n\n  Lead.\n\n\n##  A  \nText a.\n### A1\n\n\nSub.  \n\n" +
		"~~~\ncode\n~~~\n\n\n## B\n\n\n- one\n\n\n- two\n## B\nAgain.\n\n\n"
	set := func(path ...string) func(map[string]any, any) {
		return func(m map[string]any, v any) {
			for _, k := range path[:len(path)-1] {
				m = m[k].(map[string]any)
			}
			if m[path[len(path)-1]] = v; v == nil {
				delete(m, path[len(path)-1])
			}
		}
	}
	type step struct {
		at func(map[string]any, any)
		v  any
	}
	part := map[string]any{"lead": "New.", "outline": "", "sections": map[string]any{}}
	for _, c := range []struct {
		name     string
		steps    []step
		old, now string
	}{
		{"nothing", nil, "", ""},
		{"a field", []step{{set("title"), "N"}}, "title:  'T'", "title: 'N'"},
		{"the lead", []step{{set("body", "lead"), "First.\n\nMore."}}, "  Lead.\n", "First.\n\nMore.\n"},
		{"a section in a section", []step{{set("body", "sections", "A", "sections", "A1", "lead"), "Other."}}, "Sub.  \n\n~~~\ncode\n~~~\n", "Other.\n"},
		{"the second of a name", []step{{set("body", "sections", "B (2)", "lead"), "Third."}}, "Again.\n", "\nThird.\n"},
		{"a new section", []step{{set("body", "outline"), "A\nC\nB\nB (2)"}, {set("body", "sections", "C"), part}}, "~~~\n\n\n## B\n", "~~~\n\n\n## C\n\nNew.\n\n## B\n"},
		{"a section gone", []step{{set("body", "outline"), "A\nB (2)"}, {set("body", "sections", "B"), nil}}, "## B\n\n\n- one\n\n\n- two\n", ""},
	} {
		for _, form := range []func(string) string{func(s string) string { return s },
			func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }} {
			home := []byte(form(old))
			was, err := ReadHome(home)
			if err != nil {
				t.Fatal(err)
			}
			d := was
			d.Instance = clone(was.Instance)
			for _, s := range c.steps {
				s.at(d.Instance.(map[string]any), s.v)
			}
			got, err := card(t).Over(home, was, d)
			want := form(strings.Replace(old, c.old, c.now, 1))
			if err != nil || string(got) != want {
				t.Errorf("%s: %v\n%q\nwant\n%q", c.name, err, got, want)
			}
		}
	}
}
