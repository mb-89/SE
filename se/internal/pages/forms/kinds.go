package forms

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"cuelang.org/go/cue"

	"se/internal/msg"
	"se/internal/pages/forms/widgets"
	"se/internal/sedoc"
	"se/internal/templates"
)

// kind is the template of a form with its check and its store: a document of se-std, which the write gate keeps, or an item
// of the process, which the items keep.
type kind struct {
	name   string
	schema cue.Value
	// check gives each problem of the answers.
	check func(answers map[string]any) []bad
	// same refuses a form whose file changed since it went out.
	same func(m *Module, home string, d sedoc.Doc) error
	// write keeps the answers now, which were was. open says that an answer is still missing.
	write func(m *Module, home string, d sedoc.Doc, was, now map[string]any, isNew, open bool) error
}

// kind gives the kind of the template ref, or a refusal for one that SE does not have.
func (m *Module) kind(ref string) (kind, error) {
	name := sedoc.TemplateName(ref)
	if strings.HasPrefix(ref, sedoc.Module+"/") {
		if t, err := sedoc.Load(m.Std, name); err == nil {
			if t.Ref() != ref {
				return kind{}, older(ref, t.Ref())
			}
			return document(t), nil
		}
	} else if t := m.Items.Get(templates.NameOf(ref)); t != nil {
		if t.Version != ref {
			return kind{}, older(ref, t.Version)
		}
		return item(t), nil
	}
	return kind{}, refuse("template", "SE has no template "+ref, "a form of a template that SE has", "send a form of a template of SE")
}

func older(form, now string) error {
	return refuse("template", "the form was made from "+form+"; SE has "+now, "a form of the template that SE has now", "send a new form")
}

func stale(home string) error {
	return refuse("changed", home+" changed since the form went out; nothing was written", "a file that is as the form shows it",
		"send a new form of "+home+", and copy the answers over")
}

func document(t *sedoc.Template) kind {
	return kind{name: t.Name[strings.LastIndex(t.Name, "/")+1:], schema: t.Schema(),
		check: func(answers map[string]any) (out []bad) {
			for _, e := range t.Check(answers, sedoc.Complete) {
				out = append(out, problem(e.Path, e.Rule, e.Observed, e.Allowed))
			}
			return out
		},
		same: func(m *Module, home string, d sedoc.Doc) error {
			a, err := m.Call(sedoc.GetName, map[string]any{"path": home})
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
		},
		write: func(m *Module, home string, d sedoc.Doc, was, now map[string]any, isNew, open bool) error {
			state := sedoc.Complete
			if open {
				state = sedoc.Draft
			}
			if isNew {
				_, err := m.Call(sedoc.CreateName, map[string]any{"template": d.Template, "path": home, "state": state, "instance": now})
				return err
			}
			if d.State == sedoc.Draft {
				state = sedoc.Draft // the person says when a draft is done
			}
			ops := []any{map[string]any{"op": "test", "path": sedoc.HashPath, "value": sedoc.Hash(d.Instance)}}
			for _, o := range diff(was, now) {
				ops = append(ops, o)
			}
			_, err := m.Call(sedoc.PatchName, map[string]any{"path": home, "patch": ops, "state": state})
			return err
		},
	}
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

func item(t *templates.Template) kind {
	return kind{name: strings.ToLower(t.Name), schema: t.Value,
		check: func(answers map[string]any) (out []bad) {
			for _, p := range templates.Check(t, answers) {
				rule := map[string]string{templates.KindMissing: sedoc.RuleMissing, templates.KindUnknown: sedoc.RuleUnknown}[p.Kind]
				if rule == "" {
					rule = sedoc.RuleValue
				}
				out = append(out, problem("/"+strings.ReplaceAll(p.Field, ".", "/"), rule, p.Got, p.Allowed))
			}
			return out
		},
		same: func(m *Module, home string, d sedoc.Doc) error {
			it, err := m.item(home)
			if err != nil {
				return err
			}
			if templates.NameOf(it.Template) != templates.NameOf(d.Template) || sedoc.Hash(Answers(it)) != sedoc.Hash(d.Instance) {
				return stale(home)
			}
			return nil
		},
		write: func(m *Module, home string, d sedoc.Doc, was, now map[string]any, _, _ bool) error {
			fields := map[string]any{}
			for _, o := range diff(was, now) {
				k := strings.NewReplacer("~1", "/", "~0", "~").Replace(strings.TrimPrefix(o["path"].(string), "/"))
				fields[k] = o["value"] // none for a cleared answer: null takes the field out
			}
			_, err := m.Call("items/put", map[string]any{"path": home, "template": templates.NameOf(d.Template), "fields": fields})
			return err
		},
	}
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

// problem says in words what is wrong at the pointer p.
func problem(p, rule, observed, allowed string) bad {
	text := observed + " is not allowed here. Allowed: " + allowed + "."
	switch rule {
	case sedoc.RuleMissing:
		text = "This answer is missing. Allowed: " + allowed + "."
	case sedoc.RuleUnknown:
		text = "The template has no such field. It has: " + allowed + "."
	case sedoc.RuleBroken:
		text = "This does not hold yet: " + allowed + "."
	}
	return bad{widgets.Problem{Pointer: p, Text: text}, rule != sedoc.RuleMissing && rule != sedoc.RuleBroken}
}
