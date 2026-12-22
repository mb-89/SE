package forms

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"se/internal/msg"
	"se/internal/pages/forms/widgets"
	"se/internal/sedoc"
	"se/process/pages/form"
)

// kind gives the template that the form was made from, or a refusal for one that SE does not have.
func (m *Module) kind(ref string) (form.Template, error) {
	for _, t := range m.Templates {
		if t.Is(ref) {
			if t.Ref() != ref {
				return t, refuse("template", "the form was made from "+ref+"; SE has "+t.Ref(), "a form of the template that SE has now", "send a new form")
			}
			return t, nil
		}
	}
	return form.Template{}, refuse("template", "SE has no template "+ref, "a form of a template that SE has", "send a form of a template of SE")
}

func stale(home string) error {
	return refuse("changed", home+" changed since the form went out; nothing was written", "a file that is as the form shows it",
		"send a new form of "+home+", and copy the answers over")
}

// store keeps the answers of a form: in a document, which the write gate has, or in an item, which the items have.
type store interface {
	// same refuses a form whose file changed since it went out.
	same(home string, d sedoc.Doc) error
	// write keeps the answers now, which were was. open says that an answer is still missing.
	write(home string, d sedoc.Doc, was, now map[string]any, isNew, open bool) error
}

func (m *Module) store(t form.Template) store {
	if t.Bare != "" {
		return items{m, t}
	}
	return documents{m}
}

type documents struct{ m *Module }

func (s documents) same(home string, d sedoc.Doc) error {
	a, err := s.m.Call(sedoc.GetName, map[string]any{"path": home})
	if err != nil {
		return err
	}
	var now struct{ Template, Hash string }
	if x, ok := a.(*msg.Answer); !ok || len(x.Lines) == 0 || json.Unmarshal([]byte(x.Lines[0]), &now) != nil {
		return refuse("no-item", "no document "+home, "the file of the form", "send a new form")
	}
	if now.Hash != sedoc.Hash(d.Instance) || now.Template != d.Template {
		return stale(home)
	}
	return nil
}

func (s documents) write(home string, d sedoc.Doc, was, now map[string]any, isNew, open bool) error {
	state := sedoc.Complete
	if open {
		state = sedoc.Draft
	}
	if isNew {
		_, err := s.m.Call(sedoc.CreateName, map[string]any{"template": d.Template, "path": home, "state": state, "instance": now})
		return err
	}
	if d.State == sedoc.Draft {
		state = sedoc.Draft // the person says when a draft is done
	}
	ops := []any{map[string]any{"op": "test", "path": sedoc.HashPath, "value": sedoc.Hash(d.Instance)}}
	for _, o := range diff(was, now) {
		ops = append(ops, o)
	}
	_, err := s.m.Call(sedoc.PatchName, map[string]any{"path": home, "patch": ops, "state": state})
	return err
}

type items struct {
	m *Module
	t form.Template
}

func (s items) same(home string, d sedoc.Doc) error {
	it, err := s.m.item(home)
	if err != nil {
		return err
	}
	if !s.t.Is(it.Template) || sedoc.Hash(Answers(it)) != sedoc.Hash(d.Instance) {
		return stale(home)
	}
	return nil
}

func (s items) write(home string, _ sedoc.Doc, was, now map[string]any, isNew, _ bool) error {
	name := s.t.Bare
	if !isNew { // the item goes on naming its template as it does
		it, err := s.m.item(home)
		if err != nil {
			return err
		}
		name, _, _ = strings.Cut(it.Template, "@")
	}
	fields := map[string]any{}
	for _, o := range diff(was, now) {
		k := strings.NewReplacer("~1", "/", "~0", "~").Replace(strings.TrimPrefix(o["path"].(string), "/"))
		fields[k] = o["value"] // none for a cleared answer: null takes the field out
	}
	_, err := s.m.Call("items/put", map[string]any{"path": home, "template": name, "fields": fields})
	return err
}

// diff gives the operations that make the top fields of was those of now.
func diff(was, now map[string]any) []map[string]any {
	var ops []map[string]any
	esc := strings.NewReplacer("~", "~0", "/", "~1")
	for _, k := range slices.Sorted(maps.Keys(was)) {
		if _, ok := now[k]; !ok {
			ops = append(ops, map[string]any{"op": "remove", "path": "/" + esc.Replace(k)})
		}
	}
	for _, k := range slices.Sorted(maps.Keys(now)) {
		if old, ok := was[k]; !ok || sedoc.Hash(old) != sedoc.Hash(now[k]) {
			ops = append(ops, map[string]any{"op": "add", "path": "/" + esc.Replace(k), "value": now[k]})
		}
	}
	return ops
}

// item asks for the item of the file home.
func (m *Module) item(home string) (*msg.Item, error) {
	a, err := m.Call("items/get", map[string]any{"path": home})
	if err != nil {
		return nil, err
	}
	it, ok := a.(*msg.Item)
	if !ok {
		return nil, refuse("no-item", "no item "+home, "the file of an item", "check the path")
	}
	return it, nil
}

// Answers gives the fields of the item it that a form shows: without its template and what SE computes.
func Answers(it *msg.Item) map[string]any {
	out := map[string]any{}
	for k, v := range it.Fields {
		if k != "template" && !strings.HasPrefix(k, "se.") {
			out[k] = v
		}
	}
	return out
}

// problems gives what is wrong with the answers under the template t, each in words.
func problems(t form.Template, answers map[string]any) []bad {
	found := t.Check(answers, sedoc.Complete)
	if len(found) == 0 {
		return nil
	}
	var at []string
	for _, e := range found {
		at = append(at, e.Path)
	}
	allowed, _ := widgets.Allowed(t.Value(), answers, at) // it refuses only a template that gives no form
	var out []bad
	for _, e := range found {
		out = append(out, problem(e, allowed[e.Path]))
	}
	return out
}

// problem says in words what is wrong at the place of e. A person reads no CUE: allowed comes from the template's text.
func problem(e sedoc.Error, allowed string) bad {
	text := ""
	switch {
	case e.Path == "":
		text = "These answers do not go together."
	case e.Rule == sedoc.RuleMissing:
		text = "This answer is missing: " + allowed + "."
	case e.Rule == sedoc.RuleUnknown || allowed == "":
		text = "There is no such field here."
		if e.Rule == sedoc.RuleUnknown && e.Allowed != "" {
			text += " There is: " + strings.ReplaceAll(e.Allowed, "_", " ") + "."
		}
	case e.Rule == sedoc.RuleBroken:
		text = "This does not hold yet: " + widgets.Plain(e.Allowed) + "."
	default:
		what := e.Observed
		if strings.HasPrefix(what, "{") || strings.HasPrefix(what, "[") {
			what = "This"
		}
		text = what + " is not allowed here. Allowed: " + allowed + "."
	}
	return bad{widgets.Problem{Pointer: e.Path, Text: text}, e.Rule != sedoc.RuleMissing && e.Rule != sedoc.RuleBroken}
}
