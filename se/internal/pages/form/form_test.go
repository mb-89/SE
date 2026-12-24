package form_test

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/form"
	"se/internal/pages/forms"
	"se/internal/pages/forms/widgets"
	"se/internal/sedoc"
)

func shipped(t *testing.T) form.Input {
	t.Helper()
	in, err := forms.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	in.Find = func(home string) (form.Existing, error) {
		switch home {
		case "docs/f1.md":
			return form.Existing{Home: home, Template: "requirement", ID: "F1", State: sedoc.Draft,
				Instance: map[string]any{"id": "F1", "title": "A </script> title", "verification": "test", "status": "review", "legacy": "x"}}, nil
		case "docs/other.md":
			return form.Existing{Home: home, Template: "stepitem", ID: "S1"}, nil
		}
		return form.Existing{}, errors.New("no such file")
	}
	return in
}

func pagesOf(t *testing.T) map[string]data.Page {
	t.Helper()
	ps, err := form.Pages(shipped(t))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]data.Page{}
	for _, p := range ps {
		out[p.Name] = p
	}
	return out
}

func bytesOf(t *testing.T, p data.Page, item string) string {
	t.Helper()
	b, err := p.Bytes(data.Ask{}, map[string]string{form.Item: item})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// F-1 (IF4.c): every template of both sets has one form page, with a widget for each of its fields.
func TestEveryTemplateHasAFormPage(t *testing.T) {
	ps, in := pagesOf(t), shipped(t)
	for _, name := range []string{"form-requirement", "form-stepitem", "form-item", "form-raid", "form-card", "form-se-std-pugh"} {
		if ps[name].Bytes == nil {
			t.Errorf("no page %s", name)
		}
	}
	if len(ps) != len(in.Docs)+5 {
		t.Errorf("%d pages for %d documents and 5 items", len(ps), len(in.Docs))
	}
	if page := bytesOf(t, ps["form-stepitem"], form.New); !strings.Contains(page, "<h1>New step item</h1>") {
		t.Error("the name of a template is not in words")
	}
	ts, err := form.Templates(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, tp := range ts {
		page := bytesOf(t, ps["form-"+tp.Slug], form.New)
		fields, err := widgets.Fields(tp.Schema, map[string]any{})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range fields {
			if !strings.Contains(page, `data-n="`+f.Name+`"`) {
				t.Errorf("%s has no field %s", tp.Slug, f.Name)
			}
		}
	}
}

// F-2: a form for something new is empty, names the defaults, and holds no file.
func TestBlankFormHasDefaults(t *testing.T) {
	page := bytesOf(t, pagesOf(t)["form-requirement"], form.New)
	d, err := sedoc.Pull([]byte(page))
	if err != nil || d.ID != form.New || len(d.Instance.(map[string]any)) != 0 || sedoc.Meta([]byte(page), sedoc.HomeMeta) != "" {
		t.Errorf("%+v %v", d, err)
	}
	if blank := bytesOf(t, pagesOf(t)["form-item"], form.New); !strings.Contains(blank, "Not set (SE uses draft)") {
		t.Error("the default is not named")
	}
}

// F-3: the form of an item has its values, its file and its hash; a value that the template does not know is shown.
func TestItemFormHasValuesAndHash(t *testing.T) {
	page := bytesOf(t, pagesOf(t)["form-requirement"], "docs/f1.md")
	d, err := sedoc.Pull([]byte(page))
	if err != nil || d.ID != "F1" || d.Instance.(map[string]any)["verification"] != "test" || sedoc.Meta([]byte(page), sedoc.HomeMeta) != "docs/f1.md" {
		t.Errorf("%+v %v", d, err)
	}
	if !strings.Contains(page, `data-n="legacy" data-k="gone"`) {
		t.Error("a value that no field shows is lost")
	}
	if !strings.Contains(page, `<p class="fixed">F1</p>`) || strings.Contains(bytesOf(t, pagesOf(t)["form-requirement"], form.New), `class="fixed"`) {
		t.Error("the ID of an item stays as it is, and a new one gets its ID here")
	}
}

// F-4 (DEC-U81): the three refusals have an ID, a cause, an expectation and a remedy.
func TestRefusalsHaveIDs(t *testing.T) {
	p := pagesOf(t)["form-requirement"]
	_, wrong := p.Bytes(data.Ask{}, map[string]string{form.Item: "docs/other.md"})
	_, none := p.Bytes(data.Ask{}, map[string]string{form.Item: "docs/none.md"})
	in := shipped(t)
	in.Docs = append(in.Docs, in.Docs[0])
	_, twice := form.Pages(in)
	for id, err := range map[errid.ID]error{errid.PagesFormOther: wrong, errid.PagesFormGone: none, errid.PagesFormTwice: twice} {
		var r *msg.Refusal
		if !errors.As(err, &r) || r.ID != id || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
			t.Errorf("%s: %+v", id, err)
		}
	}
}

// F-5: a snapshot asks for the item first.
func TestSnapshotAsksForItem(t *testing.T) {
	l := &data.List{}
	if err := l.Register(pagesOf(t)["form-requirement"]); err != nil {
		t.Fatal(err)
	}
	r, err := data.Snapshot(l, data.Doors{}, data.Ask{}, "form-requirement", nil)
	if err != nil || r.Path != "" || len(r.Questions) != 1 || r.Questions[0].Key != form.Item {
		t.Errorf("%+v %v", r, err)
	}
}

// F-6: the sentence stands first, and the page has one button of its own, Save.
func TestBottomLineFirst(t *testing.T) {
	page := bytesOf(t, pagesOf(t)["form-requirement"], form.New)
	at := []int{strings.Index(page, "<h1>New requirement</h1>"), strings.Index(page, "Fill each field of a requirement. Then press Save"), strings.Index(page, `class="se-form"`), strings.Index(page, `id="se-act">Save</button>`)}
	if at[0] < 0 || !slices.IsSorted(at) || strings.Count(page, `<button`) != strings.Count(page, `class="btn"`)+1 {
		t.Errorf("the order is %v, with %d buttons", at, strings.Count(page, `<button`))
	}
}

// F-7: no value becomes markup.
func TestOneShellAndNoMarkup(t *testing.T) {
	page := bytesOf(t, pagesOf(t)["form-requirement"], "docs/f1.md")
	if strings.Contains(page, "A </script>") || !strings.Contains(page, "<h1>F1 A &lt;/script&gt; title</h1>") {
		t.Error("a title ends a script")
	}
}

// A phone zooms in at a field with a text below 16 px, and a finger needs 44 px. The browser of the real suite measures it; this
// reads the style: each field a person writes in stands in a part whose rule gives both, also a field outside the form.
func TestEachFieldHasTheSizeForAPhone(t *testing.T) {
	size := map[string]bool{} // ".part field" with a rule that gives both
	for _, rule := range regexp.MustCompile(`(?m)^([^{}\n]+)\{([^{}\n]*)\}`).FindAllStringSubmatch(bytesOf(t, pagesOf(t)["form-requirement"], form.New), -1) {
		text := strings.Contains(rule[2], "font: inherit") && !regexp.MustCompile(`font-size: (0|1[0-5]px)`).MatchString(rule[2])
		if text && regexp.MustCompile(`min-height: (44px|2\.75rem)`).MatchString(rule[2]) {
			for _, one := range strings.Split(rule[1], ",") {
				size[strings.TrimSuffix(strings.TrimSpace(one), "[type=text]")] = true
			}
		}
	}
	for name, p := range pagesOf(t) {
		doc, err := html.Parse(strings.NewReader(bytesOf(t, p, form.New)))
		if err != nil {
			t.Fatal(err)
		}
		for n := range doc.Descendants() {
			if n.Data != "textarea" && n.Data != "select" && (n.Data != "input" || !slices.Contains(n.Attr, html.Attribute{Key: "type", Val: "text"})) {
				continue
			}
			ok := false
			for up := range n.Ancestors() {
				for _, a := range up.Attr {
					ok = ok || a.Key == "class" && slices.ContainsFunc(strings.Fields(a.Val), func(c string) bool { return size["."+c+" "+n.Data] })
				}
			}
			if !ok {
				t.Errorf("%s: no rule gives the %s %v 16 px of text and 44 px of height", name, n.Data, n.Attr)
			}
		}
	}
}

// V-11: the name of a page comes from the name of its template.
func TestThePageHasTheNameOfItsTemplate(t *testing.T) {
	for id, want := range map[string]string{"PG1.4": "pg1-4", "Work Package 7": "work-package-7", "--a__b--": "a-b", "pugh@v1": "pugh"} {
		if got := form.PageOf(id); got != "form-"+want {
			t.Errorf("PageOf(%q) = %q; want form-%s", id, got, want)
		}
	}
}
