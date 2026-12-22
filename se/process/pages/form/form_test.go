package form_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/forms"
	"se/internal/pages/forms/widgets"
	"se/internal/sedoc"
	"se/process/pages/form"
)

func shipped(t *testing.T) form.Input {
	t.Helper()
	in, err := forms.Shipped(nil)
	if err != nil {
		t.Fatal(err)
	}
	in.Find = func(home string) (form.Existing, error) {
		switch home {
		case "docs/f1.md":
			return form.Existing{Home: home, Template: "requirement", ID: "F1", State: sedoc.Draft,
				Instance: map[string]any{"id": "F1", "title": "A </script> title", "why": "it is so", "status": "review", "legacy": "x"}}, nil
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

func bytesOf(t *testing.T, p data.Page, served bool, item string) string {
	t.Helper()
	b, err := p.Bytes(data.Ask{Served: served}, map[string]string{form.Item: item})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// F-1 (IF4.c): every template of a document or an item has one form page, with a widget for each of its fields.
func TestEveryTemplateHasAFormPage(t *testing.T) {
	ps, in := pagesOf(t), shipped(t)
	for _, name := range []string{"form-requirement", "form-stepitem", "form-item", "form-card", "form-se-std-pugh", "form-se-std-step-delta", "form-se-std-release"} {
		if ps[name].Bytes == nil {
			t.Errorf("no page %s", name)
		}
	}
	if len(ps) != len(in.Docs)+4 {
		t.Errorf("%d pages for %d documents and 4 items", len(ps), len(in.Docs))
	}
	ts, err := form.Templates(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, tp := range ts {
		page := bytesOf(t, ps["form-"+tp.Slug], true, form.New)
		fields, err := widgets.Fields(tp.Value(), map[string]any{})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range fields {
			if has, set := strings.Contains(page, `data-n="`+f.Name+`"`), tp.Bare != "" && f.Name == "template"; has == set {
				t.Errorf("%s: the field %s; an item gets its template from SE", tp.Slug, f.Name)
			}
		}
	}
}

// F-2: a form for something new is empty, names the defaults, and holds no file.
func TestBlankFormHasDefaults(t *testing.T) {
	page := bytesOf(t, pagesOf(t)["form-requirement"], true, form.New)
	d, err := sedoc.Pull([]byte(page))
	if err != nil || d.ID != form.New || len(d.Instance.(map[string]any)) != 0 || sedoc.Meta([]byte(page), sedoc.HomeMeta) != "" {
		t.Errorf("%+v %v", d, err)
	}
	if blank := bytesOf(t, pagesOf(t)["form-item"], true, form.New); !strings.Contains(blank, "Not set (SE uses draft)") {
		t.Error("the default is not named")
	}
}

// F-3: the form of an item has its values, its file and its hash; a value that the template does not know is shown.
func TestItemFormHasValuesAndHash(t *testing.T) {
	page := bytesOf(t, pagesOf(t)["form-requirement"], false, "docs/f1.md")
	d, err := sedoc.Pull([]byte(page))
	if err != nil || d.ID != "F1" || d.Instance.(map[string]any)["why"] != "it is so" || sedoc.Meta([]byte(page), sedoc.HomeMeta) != "docs/f1.md" {
		t.Errorf("%+v %v", d, err)
	}
	if !strings.Contains(page, `data-n="legacy" data-k="gone"`) {
		t.Error("a value that no field shows is lost")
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
	for id, err := range map[string]error{"form/wrong-template": wrong, "form/no-item": none, "form/duplicate-slug": twice} {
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

// F-6: the sentence stands first, with Send where SE serves the page and with Save in a file.
func TestBottomLineFirst(t *testing.T) {
	p := pagesOf(t)["form-requirement"]
	for served, want := range map[bool][]string{true: {`data-mode="send"`, ">Send</button>"}, false: {`data-mode="file"`, ">Save</button>"}} {
		page := bytesOf(t, p, served, form.New)
		at := []int{strings.Index(page, "<h1>New requirement</h1>"), strings.Index(page, "Fill each field of a requirement."), strings.Index(page, `class="se-form"`), strings.Index(page, `id="se-act"`)}
		if at[0] < 0 || !slices.IsSorted(at) {
			t.Errorf("served %v: the order is %v", served, at)
		}
		for _, w := range want {
			if !strings.Contains(page, w) {
				t.Errorf("served %v: no %s", served, w)
			}
		}
	}
}

// F-7: no value becomes markup.
func TestOneShellAndNoMarkup(t *testing.T) {
	page := bytesOf(t, pagesOf(t)["form-requirement"], true, "docs/f1.md")
	if strings.Contains(page, "A </script>") || !strings.Contains(page, "<h1>F1 A &lt;/script&gt; title</h1>") {
		t.Error("a title ends a script")
	}
}

// F-8: an answer that SE refused stands at its field, with what was typed.
func TestDrawnProblemsStandAtTheirField(t *testing.T) {
	in := shipped(t)
	ts, _ := form.Templates(in)
	i := slices.IndexFunc(ts, func(x form.Template) bool { return x.Slug == "se-std-pugh" })
	var doc map[string]any
	_ = json.Unmarshal([]byte(`{"title": "T", "criteria": [{"key": "a", "label": "A", "weight": "ten"}]}`), &doc)
	b, err := form.Draw(form.Drawing{Template: ts[i], Served: true, Answers: doc, Problems: []widgets.Problem{{Pointer: "/criteria/0/weight", Text: "ten is no number"}}, Says: "Saved nothing.", Failed: true, To: "store.md"}, in.Tokens)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{`value="ten" aria-invalid="true"`, "<p>ten is no number</p>", ` class="bad">Saved nothing.`, `value="store.md"`} {
		if !strings.Contains(string(b), w) {
			t.Errorf("no %s", w)
		}
	}
}
