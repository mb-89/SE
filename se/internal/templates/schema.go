package templates

import (
	"fmt"
	"strings"

	"cuelang.org/go/cue"
)

// Schema writes the JSON Schema (draft 2020-12) of an evaluated template with SE's own walker, ported from the SP2
// probe. Each doc comment becomes a description. It covers structs, closedness, required and optional fields,
// defaults, enums, string patterns, !="", integer bounds and lists with a minimum length. For a construct outside
// that subset it gives no schema and a reason that names the field and the construct.
func Schema(v cue.Value) (map[string]any, string) {
	w := &walker{}
	m := w.node(v, "")
	if w.why != "" {
		return nil, w.why
	}
	m["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	return m, ""
}

type walker struct{ why string }

func (w *walker) refuse(at, what string) {
	if w.why == "" {
		if at == "" {
			at = "the template"
		}
		w.why = fmt.Sprintf("field %s uses %s, which SE does not write as JSON Schema", at, what)
	}
}

func (w *walker) node(v cue.Value, at string) map[string]any {
	m := map[string]any{}
	if d := docOf(v); d != "" {
		m["description"] = d
	}
	if d, ok := v.Default(); ok && d.IsConcrete() {
		var x any
		if d.Decode(&x) == nil {
			m["default"] = x
		}
	}
	switch k := v.IncompleteKind(); {
	case k == cue.StructKind:
		if op, args := v.Expr(); op == cue.OrOp && len(args) > 1 {
			w.refuse(at, "a disjunction of structs")
			return m
		}
		// An open struct ({...}) allows any field with any value; JSON Schema says the same by default (PS2.6 W10).
		// A pattern with a value of its own ([string]: int) is outside the subset.
		if any := v.LookupPath(cue.MakePath(cue.AnyString)); any.Exists() && !openOnly(any) {
			w.refuse(at, "a pattern constraint on field names")
		}
		m["type"] = "object"
		props, req := map[string]any{}, []any{}
		it, _ := v.Fields(cue.Optional(true))
		for it.Next() {
			name := it.Selector().Unquoted()
			props[name] = w.node(it.Value(), join(at, name))
			// Required as the item check sees it (PS2.2 C2): a required field, and a regular field that is not
			// complete when absent, its default taken. An open struct, or a list with no minimum, is complete.
			ct := it.Selector().ConstraintType()
			incomplete := it.Value().Validate(cue.Concrete(true)) != nil
			if ct == cue.RequiredConstraint || (ct != cue.OptionalConstraint && incomplete) {
				req = append(req, name)
			}
		}
		m["properties"] = props
		if len(req) > 0 {
			m["required"] = req
		}
		if !v.Allows(cue.Str("__no_such_field__")) {
			m["additionalProperties"] = false
		}
	case k == cue.ListKind:
		m["type"] = "array"
		m["items"] = w.node(v.LookupPath(cue.MakePath(cue.AnyIndex)), join(at, "[]"))
		if v.Unify(v.Context().CompileString("[]")).Err() != nil {
			m["minItems"] = 1
		}
	default:
		if k&(cue.StructKind|cue.ListKind) != 0 {
			w.refuse(at, "a disjunction of structs or lists")
			return m
		}
		if enum, ok := w.enum(v, at); ok {
			if enum != nil {
				m["enum"] = enum
			}
			break
		}
		switch k {
		case cue.StringKind:
			m["type"] = "string"
		case cue.IntKind:
			m["type"] = "integer"
		case cue.NumberKind, cue.FloatKind:
			m["type"] = "number"
		case cue.BoolKind:
			m["type"] = "boolean"
		case cue.TopKind:
		default:
			w.refuse(at, "a value of mixed kinds")
		}
		var patterns []string
		constraints(v, m, &patterns)
		if len(patterns) == 1 {
			m["pattern"] = patterns[0]
		} else if len(patterns) > 1 {
			var all []any
			for _, p := range patterns {
				all = append(all, map[string]any{"pattern": p})
			}
			m["allOf"] = all
		}
	}
	return m
}

// enum gives the values of a disjunction of literals, or of one concrete scalar. ok is false when v is neither.
func (w *walker) enum(v cue.Value, at string) ([]any, bool) {
	op, args := v.Expr()
	if op != cue.OrOp {
		if v.IsConcrete() && v.IncompleteKind()&(cue.StringKind|cue.IntKind|cue.BoolKind) != 0 {
			var x any
			if v.Decode(&x) == nil {
				return []any{x}, true
			}
		}
		return nil, false
	}
	var out []any
	for _, a := range args {
		if a.IncompleteKind()&(cue.StructKind|cue.ListKind) != 0 {
			w.refuse(at, "a disjunction of structs or lists")
			return nil, true
		}
		if !a.IsConcrete() {
			w.refuse(at, "a disjunction of constraints that are not literals")
			return nil, true
		}
		var x any
		if a.Decode(&x) == nil {
			out = append(out, x)
		}
	}
	return out, true
}

func constraints(v cue.Value, m map[string]any, patterns *[]string) {
	op, args := v.Expr()
	switch op {
	case cue.AndOp:
		for _, a := range args {
			constraints(a, m, patterns)
		}
	case cue.RegexMatchOp:
		s, _ := args[0].String()
		*patterns = append(*patterns, s)
	case cue.NotEqualOp:
		if s, err := args[0].String(); err == nil && s == "" {
			m["minLength"] = 1
		}
	case cue.GreaterThanEqualOp:
		n, _ := args[0].Int64()
		m["minimum"] = n
	case cue.GreaterThanOp:
		n, _ := args[0].Int64()
		m["exclusiveMinimum"] = n
	case cue.LessThanEqualOp:
		n, _ := args[0].Int64()
		m["maximum"] = n
	case cue.LessThanOp:
		n, _ := args[0].Int64()
		m["exclusiveMaximum"] = n
	}
}

func docOf(v cue.Value) string {
	var s []string
	for _, d := range v.Doc() {
		s = append(s, strings.TrimSpace(d.Text()))
	}
	return strings.Join(s, " ")
}

func join(at, name string) string {
	if at == "" {
		return name
	}
	return at + "." + name
}

// Field gives the JSON Schema of one top-level field of the evaluated template v, as Schema writes it. false: the
// template has no such field, or the field is outside the subset that Schema writes.
func Field(v cue.Value, name string) (map[string]any, bool) {
	it, err := v.Fields(cue.Optional(true))
	if err != nil {
		return nil, false
	}
	for it.Next() {
		if it.Selector().Unquoted() == name {
			m, why := Schema(it.Value())
			return m, why == ""
		}
	}
	return nil, false
}

// openOnly tells whether the value for any field name is top (_), as in an open struct.
func openOnly(any cue.Value) bool {
	if any.IncompleteKind() != cue.TopKind {
		return false
	}
	op, _ := any.Expr()
	return op == cue.NoOp
}
