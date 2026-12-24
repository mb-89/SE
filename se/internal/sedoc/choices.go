package sedoc

import (
	"slices"

	"cuelang.org/go/cue"

	"se/internal/sedoc/within"
)

// Choices are the values that a template lists for one field, for an editor that offers them (CK6.2).
type Choices struct {
	Values []string // in the order of the template
	Bool   bool     // the field is true or false
	List   bool     // the field is a list, and each of its elements has one of the values
	Doc    string   // what the template says of the field
}

// Choices gives the values that t lists for the field at the path; ok is false when it lists none.
func (t *Template) Choices(path ...string) (c Choices, ok bool) { return choicesOf(t.schema, path) }

// choicesOf gives the choices of the field at the path below the template value v. ok is false for a field that the
// template does not have, or whose values it does not list, such as a free text.
func choicesOf(v cue.Value, path []string) (c Choices, ok bool) {
	if len(path) == 0 {
		return c, false
	}
	for _, name := range path {
		if v = within.At(v, []any{name}); !v.Exists() {
			return c, false
		}
	}
	c.Doc = textOf(v.Doc())
	if v = v.Eval(); v.IncompleteKind() == cue.ListKind {
		c.List = true
		v = v.LookupPath(cue.MakePath(cue.AnyIndex)).Eval()
	}
	if v.IncompleteKind() == cue.BoolKind && !v.IsConcrete() {
		c.Values, c.Bool = []string{"true", "false"}, true
		return c, true
	}
	each := []cue.Value{v}
	if op, args := v.Expr(); op == cue.OrOp {
		each = args
	}
	for _, a := range each {
		if s, err := a.String(); err == nil && !slices.Contains(c.Values, s) { // a default stands there twice
			c.Values = append(c.Values, s)
		}
	}
	return c, len(c.Values) > 0
}

// Choices gives the values that the template ref of an item lists for the field at the path (CK6.2); ok is false when it
// lists none, or when there is no such template.
func (s *Service) Choices(ref string, path []string) (Choices, bool) {
	t, err := s.ItemTemplate(ref)
	if err != nil {
		return Choices{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock() // CUE's context is not safe for use by several goroutines
	return t.Choices(path...)
}
