// Package forms brings a filled form back into the project (PG2.2, IF5.b). It reads the answers of a returned page, asks
// the check of the template, takes each good answer and names each bad one. It has no check of its own.
package forms

import (
	"encoding/json"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/msg"
	"se/internal/pages/forms/widgets"
	"se/internal/sedoc"
	"se/internal/templates"
)

// Rule is the rule of a bad answer. Its finding stands in the answer of pages/form only: a bad answer never gets into the
// project, so it is no open finding.
const Rule = "pages.form-answer"

// Module reads returned forms in one workspace.
type Module struct {
	Call  func(name string, args map[string]any) (msg.Message, error) // an ask of the hub, for the person of the form
	Std   fs.FS                                                       // se-std, with the document templates
	Items *templates.Set                                              // the item templates of the process
}

// Result is what became of a returned form.
type Result struct {
	Item     string            // the file that got the answers; "" when nothing was written
	Saved    int               // how many answers were taken
	Problems []widgets.Problem // each bad answer with its place, in the order of the form
	Template string            // the template of the form
	Home     string            // the file that the form was made for; "" for something new
	Answers  map[string]any    // what came back, for the form that is drawn again
}

// Text gives the result in one line for the person.
func (r Result) Text() string {
	n, bad := strconv.Itoa(r.Saved)+" answers", ""
	if r.Saved == 1 {
		n = "1 answer"
	}
	switch len(r.Problems) {
	case 0:
	case 1:
		bad = " 1 answer needs a look:"
	default:
		bad = " " + strconv.Itoa(len(r.Problems)) + " answers need a look:"
	}
	if r.Item == "" {
		return "Saved nothing." + bad
	}
	return "Saved " + n + " in " + r.Item + "." + bad
}

func refuse(id, cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{ID: "form/" + id, Cause: cause, Expectation: expectation, Remedy: remedy}
}

// bad is a problem of a value, and whether the value is wrong: a missing one, or a rule across fields that does not hold
// yet, stops no other answer.
type bad struct {
	widgets.Problem
	wrong bool
}

// Read takes the answers of the returned form page. to is the file for a new document or item; "" takes the file that the
// page names.
func (m *Module) Read(page []byte, to string) (Result, error) {
	d, err := sedoc.Pull(page)
	if err != nil {
		return Result{}, refuse("no-form", "the file is no form of SE: "+err.Error(), "a form page that SE made, as it came back",
			"ask for the file again, or send a new form")
	}
	was, _ := d.Instance.(map[string]any)
	answers, err := answersOf(page, was)
	if err != nil {
		return Result{}, err
	}
	home := sedoc.Meta(page, sedoc.HomeMeta)
	k, err := m.kind(d.Template)
	if err != nil {
		return Result{}, err
	}
	switch {
	case home == "" && to == "":
		return Result{}, refuse("no-file", "the form is for a new "+k.name+", and no file is named for it", "a new document or item gets a file in the project",
			"name the file with --to, such as --to docs/"+k.name+".md")
	case home != "":
		if err := k.same(m, home, d); err != nil {
			return Result{}, err
		}
	default:
		home = to
	}
	isNew := sedoc.Meta(page, sedoc.HomeMeta) == ""

	found := k.check(answers)
	keep, wrong := answers, false
	for _, p := range slices.Backward(slices.SortedFunc(slices.Values(found), func(a, b bad) int { return byPlace(a.Pointer, b.Pointer) })) {
		if p.wrong { // the last place first: a removed entry of a list moves those behind it
			keep = back(keep, was, p.Pointer)
		}
	}
	open := false
	for _, p := range k.check(keep) {
		wrong, open = wrong || p.wrong, open || !p.wrong
	}
	res := Result{Template: d.Template, Home: sedoc.Meta(page, sedoc.HomeMeta), Answers: answers}
	order := func(ps string) []int { return nil }
	if fields, err := widgets.Fields(k.schema, answers); err == nil {
		order = func(p string) []int { return rank(fields, strings.Split(strings.TrimPrefix(p, "/"), "/")) }
	}
	slices.SortStableFunc(found, func(a, b bad) int { return slices.Compare(order(a.Pointer), order(b.Pointer)) })
	for _, p := range found {
		res.Problems = append(res.Problems, p.Problem)
	}
	if !wrong {
		saved := changed(was, keep)
		if saved > 0 || isNew {
			if err := k.write(m, home, d, was, keep, isNew, open); err != nil {
				return Result{}, err
			}
		}
		res.Item, res.Saved = home, saved
	}
	return res, nil
}

var answersBlock = regexp.MustCompile(`(?s)<script type="application/json" id="se-answers">(.*?)</script>`)

// answersOf gives the answers of the page: the block se-answers (PG2.1). A page without it is a form that nobody drew
// fields on, and its document counts.
func answersOf(page []byte, was map[string]any) (map[string]any, error) {
	b := answersBlock.FindSubmatch(page)
	if b == nil {
		return was, nil
	}
	var out map[string]any
	if err := json.Unmarshal(b[1], &out); err != nil || out == nil {
		return nil, refuse("no-form", "the answers in the file cannot be read", "the block se-answers with one JSON object",
			"open the file in a browser, press Save, and send that file")
	}
	return out, nil
}

// back gives answers with the value at the pointer p as it was before, or without it. Below a list, the value before counts
// only when the rest of its item is the same: a row can be another one now.
func back(answers, was map[string]any, p string) map[string]any {
	before, had := value(was, p)
	if i := strings.LastIndex(p, "/"); had && i > 0 {
		a, _ := value(answers, p[:i])
		b, _ := value(was, p[:i])
		am, ok1 := a.(map[string]any)
		bm, ok2 := b.(map[string]any)
		had = ok1 && ok2 && sedoc.Hash(less(am, p[i+1:])) == sedoc.Hash(less(bm, p[i+1:]))
	}
	op := sedoc.Op{Op: "remove", Path: p}
	if had {
		op = sedoc.Op{Op: "replace", Path: p, Value: before}
	}
	if out, err := sedoc.Apply(answers, []sedoc.Op{op}, ""); err == nil {
		if m, ok := out.(map[string]any); ok {
			return m
		}
	}
	return answers
}

// value gives the value at the pointer p of v.
func value(v any, p string) (any, bool) {
	x, err := sedoc.At(v, p)
	return x, err == nil
}

func less(m map[string]any, key string) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		if k != key {
			out[k] = v
		}
	}
	return out
}

// changed counts the answers that differ from the document as it went out.
func changed(was, now map[string]any) int {
	before, n := map[string]string{}, 0
	for _, r := range sedoc.Rows(was, "") {
		before[r.Pointer] = r.Value
	}
	for _, r := range sedoc.Rows(now, "") {
		if v, ok := before[r.Pointer]; !ok || v != r.Value {
			n++
		}
		delete(before, r.Pointer)
	}
	return n + len(before)
}

// byPlace compares two pointers so that an index counts as a number.
func byPlace(a, b string) int {
	return slices.CompareFunc(strings.Split(a, "/"), strings.Split(b, "/"), func(x, y string) int {
		i, err1 := strconv.Atoi(x)
		j, err2 := strconv.Atoi(y)
		if err1 == nil && err2 == nil {
			return i - j
		}
		return strings.Compare(x, y)
	})
}

// rank gives the place of the tokens of a pointer in the order of the form: the number of the field at each level, or the
// index of the item. What the template does not have comes last.
func rank(fields []widgets.Field, ts []string) []int {
	if len(ts) == 0 {
		return nil
	}
	if i, err := strconv.Atoi(ts[0]); err == nil {
		return append([]int{i}, rank(fields, ts[1:])...)
	}
	for i, f := range fields {
		if f.Name == strings.NewReplacer("~1", "/", "~0", "~").Replace(ts[0]) {
			return append([]int{i}, rank(f.Fields, ts[1:])...)
		}
	}
	return []int{len(fields)}
}
