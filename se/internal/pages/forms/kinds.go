package forms

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"cuelang.org/go/cue"

	"se/internal/errid"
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
	// now gives what the file home holds.
	now func(m *Module, home string) (stored, error)
	// fits says that a form of the template form may change a file of the template file.
	fits func(file, form string) bool
	// write keeps the answers over what was there. open says that an answer is still missing. A file that somebody changed
	// since then is refused.
	write func(m *Module, home, template string, was stored, answers map[string]any, open bool) error
}

// stored is what the project holds for a form.
type stored struct {
	Template, State, Hash string
	Instance              map[string]any
	isNew                 bool // nothing is there yet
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
	return kind{}, msg.Refuse(errid.PagesFormTemplate, "SE has no template "+ref, "a form of a template that SE has", "send a form of a template of SE")
}

func older(form, now string) error {
	return msg.Refuse(errid.PagesFormTemplate, "the form was made from "+form+"; SE has "+now, "a form of the template that SE has now", "send a new form")
}

func stale(home string) error {
	return msg.Refuse(errid.PagesFormChanged, home+" changed since the form went out; nothing was written", "a file that is as the form shows it",
		"send a new form of "+home+", and copy the answers over")
}

func document(t *sedoc.Template) kind {
	return kind{name: t.Name[strings.LastIndex(t.Name, "/")+1:], schema: t.Schema(),
		check: func(answers map[string]any) []bad {
			return problems(t.Schema(), answers, t.Check(answers, sedoc.Complete))
		},
		now: func(m *Module, home string) (stored, error) {
			a, err := m.Call(sedoc.GetName, map[string]any{"path": home})
			if err != nil {
				return stored{}, err
			}
			var now stored
			if x, ok := a.(*msg.Answer); !ok || len(x.Lines) == 0 || json.Unmarshal([]byte(x.Lines[0]), &now) != nil {
				return stored{}, msg.Refuse(errid.PagesFormGone, "no document "+home, "the file of the form", "send a new form")
			}
			return now, nil
		},
		fits: func(file, form string) bool { return file == form },
		write: func(m *Module, home, template string, was stored, answers map[string]any, open bool) error {
			if was.isNew {
				state := sedoc.Complete
				if open {
					state = sedoc.Draft
				}
				_, err := m.Call(sedoc.CreateName, map[string]any{"template": template, "path": home, "state": state, "instance": answers})
				return err
			}
			ops := []any{map[string]any{"op": "test", "path": sedoc.HashPath, "value": was.Hash}}
			for _, o := range diff(was.Instance, answers) {
				ops = append(ops, o)
			}
			args := map[string]any{"path": home, "patch": ops}
			if open { // else the state stays: the person says when a draft is done
				args["state"] = sedoc.Draft
			}
			_, err := m.Call(sedoc.PatchName, args)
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
		check: func(answers map[string]any) []bad {
			var found []sedoc.Error
			for _, p := range templates.Check(t, answers) {
				rule := map[string]string{templates.KindMissing: sedoc.RuleMissing, templates.KindUnknown: sedoc.RuleUnknown}[p.Kind]
				if rule == "" {
					rule = sedoc.RuleValue
				}
				found = append(found, sedoc.Error{Path: "/" + strings.ReplaceAll(p.Field, ".", "/"), Rule: rule, Observed: p.Got})
			}
			return problems(t.Value, answers, found)
		},
		now: func(m *Module, home string) (stored, error) {
			it, err := m.item(home)
			if err != nil {
				return stored{}, err
			}
			now := stored{Template: it.Template, Hash: it.Hash}
			b, err := json.Marshal(Answers(it)) // the values as a page holds them
			if err == nil {
				err = json.Unmarshal(b, &now.Instance)
			}
			return now, err
		},
		fits: func(file, form string) bool { return templates.NameOf(file) == templates.NameOf(form) },
		write: func(m *Module, home, template string, was stored, answers map[string]any, _ bool) error {
			fields := map[string]any{}
			for _, o := range diff(was.Instance, answers) {
				k := strings.NewReplacer("~1", "/", "~0", "~").Replace(strings.TrimPrefix(o["path"].(string), "/"))
				fields[k] = o["value"] // none for a cleared answer: null takes the field out
			}
			_, err := m.Call("items/put", map[string]any{"path": home, "template": templates.NameOf(template), "fields": fields, "was": was.Hash})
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
		return nil, msg.Refuse(errid.PagesFormGone, "no item "+home, "the file of an item", "check the path")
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

// problems gives each error of the answers in words. A person reads no CUE: what is allowed comes from the widgets.
func problems(schema cue.Value, answers map[string]any, found []sedoc.Error) []bad {
	if len(found) == 0 {
		return nil
	}
	var at []string
	for _, e := range found {
		at = append(at, e.Path)
	}
	allowed, _ := widgets.Allowed(schema, answers, at) // it refuses only a template that gives no form
	var out []bad
	for _, e := range found {
		out = append(out, problem(e, allowed[e.Path]))
	}
	return out
}

func problem(e sedoc.Error, allowed string) bad {
	text := ""
	switch {
	case e.Path == "":
		text = "These answers do not go together."
	case e.Rule == sedoc.RuleMissing && allowed == "": // an entry of a list that has none yet
		text = "This answer is missing."
	case e.Rule == sedoc.RuleMissing:
		text = "This answer is missing: " + allowed + "."
	case e.Rule == sedoc.RuleUnknown || allowed == "":
		text = "There is no such field here."
		if e.Rule == sedoc.RuleUnknown && e.Allowed != "" {
			text += " There is: " + strings.ReplaceAll(shown(e.Allowed), "_", " ") + "."
		}
	default:
		what := e.Observed
		if strings.HasPrefix(what, "{") || strings.HasPrefix(what, "[") {
			what = "This"
		}
		text = shown(what) + " is not allowed here. Allowed: " + allowed + "."
	}
	return bad{widgets.Problem{Pointer: e.Path, Text: text}, e.Rule != sedoc.RuleMissing}
}
