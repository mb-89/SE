package resolve

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

// A parameter declares its type, allowed values, range and default as one CUE expression (ST1.8, DEC-U57), such
// as `int & >=1 & <=120 | *5` or `"off" | "warn" | *"block"`. The default is CUE's * mark. The registry compiles each
// expression once; the settings element checks every value against it.

// Compiler compiles schemas with one CUE context and keeps each result, so that an expression compiles once. A
// Compiler and its schemas are safe for use by several goroutines; SE holds no compiler at package level, so the
// code that needs schemas makes its own.
type Compiler struct {
	mu    sync.Mutex
	ctx   *cue.Context
	cache map[string]*Schema
	fails map[string]error
}

// NewCompiler gives an empty compiler.
func NewCompiler() *Compiler {
	return &Compiler{ctx: cuecontext.New(), cache: map[string]*Schema{}, fails: map[string]error{}}
}

// Schema is a compiled parameter schema.
type Schema struct {
	c   *Compiler
	src string
	v   cue.Value
	def any
}

// CompileSchema compiles one schema expression with a compiler of its own.
func CompileSchema(expr string) (*Schema, error) { return NewCompiler().Compile(expr) }

// Compile compiles one schema expression. It refuses an expression that does not compile, and one with no default
// (no * mark). The same expression compiles once.
func (c *Compiler) Compile(expr string) (*Schema, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.cache[expr]; ok {
		return s, nil
	}
	if err, ok := c.fails[expr]; ok {
		return nil, err
	}
	s, err := c.compile(expr)
	if err != nil {
		c.fails[expr] = err
		return nil, err
	}
	c.cache[expr] = s
	return s, nil
}

func (c *Compiler) compile(expr string) (*Schema, error) {
	if strings.TrimSpace(expr) == "" {
		return nil, &SchemaError{ID: IDParamNoDefault, Msg: "the schema is empty"}
	}
	v := c.ctx.CompileString(expr)
	if err := v.Err(); err != nil {
		return nil, &SchemaError{ID: IDParamSchema, Msg: fmt.Sprintf("the schema %q does not compile: %s", expr, firstLine(err))}
	}
	d, ok := v.Default()
	if !ok || d.Validate(cue.Concrete(true)) != nil {
		return nil, &SchemaError{ID: IDParamNoDefault, Msg: fmt.Sprintf("the schema %q has no default", expr)}
	}
	var def any
	if err := d.Decode(&def); err != nil {
		return nil, &SchemaError{ID: IDParamSchema, Msg: fmt.Sprintf("the default of the schema %q cannot be read: %s", expr, firstLine(err))}
	}
	return &Schema{c: c, src: expr, v: v, def: def}, nil
}

func firstLine(err error) string {
	s, _, _ := strings.Cut(err.Error(), "\n")
	return s
}

// The IDs of the refusals of a parameter schema.
const (
	IDParamNoDefault = "settings.param.no-default" // a schema with no * default
	IDParamSchema    = "settings.param.schema"     // a schema that does not compile
)

// SchemaError is the refusal of a schema that is not usable. ID is one of the IDs above.
type SchemaError struct {
	ID  string
	Msg string
}

func (e *SchemaError) Error() string { return e.Msg }

// Default gives the default value of the schema: the value that carries the * mark.
func (s *Schema) Default() any { return s.def }

// Source gives the expression as it was written.
func (s *Schema) Source() string { return s.src }

// ErrNotAllowed is what Check gives for a value that the schema does not take.
var ErrNotAllowed = errors.New("the value is not allowed by the schema")

// Check unifies v with the schema and checks that the result is concrete. It gives the value as Go (a whole number
// as int, a list as []any), or ErrNotAllowed.
func (s *Schema) Check(v any) (any, error) {
	s.c.mu.Lock()
	defer s.c.mu.Unlock()
	u := s.v.Unify(s.c.ctx.Encode(plain(v)))
	if u.Validate(cue.Concrete(true)) != nil {
		return nil, ErrNotAllowed
	}
	var out any
	if err := u.Decode(&out); err != nil {
		return nil, ErrNotAllowed
	}
	return native(out), nil
}

// native gives a decoded CUE value in the Go types SE uses: a whole number as int, a list as []any.
func native(v any) any {
	switch x := v.(type) {
	case int64:
		return int(x)
	case []any:
		for i, e := range x {
			x[i] = native(e)
		}
	}
	return v
}

// plain gives a YAML or JSON value in the form CUE takes: a date as text, a whole number as an int.
func plain(v any) any {
	switch x := v.(type) {
	case time.Time:
		if x.Equal(x.Truncate(24 * time.Hour)) {
			return x.Format(time.DateOnly)
		}
		return x.Format(time.RFC3339)
	case float64:
		if x == float64(int64(x)) {
			return int64(x)
		}
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = plain(e)
		}
		return out
	}
	return v
}

var bound = regexp.MustCompile(`(>=|<=|>|<)\s*(-?[0-9.]+)`)

// Allowed says what the schema takes, for a refusal: the values of a choice ("off, on"), a range ("1 to 120") or the
// kind ("a whole number"). It reads the schema without its default.
func (s *Schema) Allowed() string {
	s.c.mu.Lock()
	defer s.c.mu.Unlock()
	var concrete, open []cue.Value
	op, args := s.v.Expr()
	if op != cue.OrOp {
		args = []cue.Value{s.v}
	}
	for _, a := range args {
		if a.IsConcrete() {
			concrete = append(concrete, a)
		} else {
			open = append(open, a)
		}
	}
	var out []string
	for _, c := range concrete {
		covered := false // a concrete value that a kind already covers (the default inside its range) is no choice of its own
		for _, o := range open {
			covered = covered || o.Unify(c).Validate(cue.Concrete(true)) == nil
		}
		if !covered {
			out = append(out, strings.Trim(fmt.Sprint(c), `"`))
		}
	}
	if len(open) == 0 {
		if len(out) > 1 {
			return "one of " + strings.Join(out, ", ")
		}
		return strings.Join(out, ", ")
	}
	for _, o := range open {
		out = append(out, describe(o))
	}
	return strings.Join(out, " or ")
}

// describe says one non-concrete alternative in words.
func describe(v cue.Value) string {
	src := strings.Join(strings.Fields(fmt.Sprint(v)), " ")
	lo, hi := "", ""
	for _, m := range bound.FindAllStringSubmatch(src, -1) {
		switch m[1] {
		case ">=":
			lo = m[2]
		case "<=":
			hi = m[2]
		}
	}
	switch {
	case lo != "" && hi != "":
		return lo + " to " + hi
	case lo != "":
		return lo + " or more"
	case hi != "":
		return hi + " or less"
	}
	switch v.IncompleteKind() {
	case cue.IntKind:
		return "a whole number"
	case cue.NumberKind, cue.FloatKind:
		return "a number"
	case cue.BoolKind:
		return "true or false"
	case cue.StringKind:
		return "a text"
	case cue.ListKind:
		return "a list"
	}
	return src
}
