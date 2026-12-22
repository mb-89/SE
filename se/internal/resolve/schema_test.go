package resolve

import (
	"fmt"
	"strings"
	"testing"
)

// ST1.8: a parameter's type, allowed values, range and default are one CUE expression.
func TestSchemaDefaultAndValues(t *testing.T) {
	cases := []struct {
		schema string
		def    any
		good   any
		bad    any
	}{
		{`int & >=1 & <=120 | *5`, 5, 60, 500},
		{`"off" | "warn" | *"block"`, "block", "warn", "maybe"},
		{`string | *""`, "", "x", 3},
		{`bool | *false`, false, true, "yes"},
		{`number | *1.5`, 1.5, 2, "x"},
		{`[...string] | *[]`, []any{}, []any{"a"}, []any{1}},
	}
	for _, c := range cases {
		s, err := CompileSchema(c.schema)
		if err != nil {
			t.Errorf("%s: %v", c.schema, err)
			continue
		}
		if got := s.Default(); !same(got, c.def) {
			t.Errorf("%s: default %#v; want %#v", c.schema, got, c.def)
		}
		if got, err := s.Check(c.good); err != nil || !same(got, c.good) {
			t.Errorf("%s: %#v gives %#v, %v; want it taken", c.schema, c.good, got, err)
		}
		if _, err := s.Check(c.bad); err == nil {
			t.Errorf("%s: %#v is taken; want a refusal", c.schema, c.bad)
		}
	}
}

func same(a, b any) bool { return fmt.Sprint(a) == fmt.Sprint(b) }

// A wrong value names what the schema allows, as the template check does.
func TestSchemaAllowed(t *testing.T) {
	s, err := CompileSchema(`int & >=1 & <=120 | *5`)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Allowed(); got != "1 to 120" {
		t.Errorf("Allowed %q; want %q", got, "1 to 120")
	}
	e, _ := CompileSchema(`"off" | "on" | *"off"`)
	if got := e.Allowed(); got != "one of off, on" {
		t.Errorf("Allowed %q; want %q", got, "one of off, on")
	}
	b, _ := CompileSchema(`bool | *true`)
	if got := b.Allowed(); got != "true or false" {
		t.Errorf("Allowed %q; want %q", got, "true or false")
	}
	w, _ := CompileSchema(`int | *3`)
	if got := w.Allowed(); got != "a whole number" {
		t.Errorf("Allowed %q; want %q", got, "a whole number")
	}
}

func TestSchemaWithoutDefaultRefused(t *testing.T) {
	_, err := CompileSchema(`int & >=1`)
	if err == nil || !strings.Contains(err.Error(), "default") {
		t.Errorf("a schema with no * default: %v; want a refusal that names the default", err)
	}
	if _, err := CompileSchema(`"a" | "b"`); err == nil {
		t.Errorf("a disjunction with no * default is taken")
	}
}

func TestSchemaThatDoesNotCompile(t *testing.T) {
	_, err := CompileSchema(`int & >= | *5`)
	if err == nil {
		t.Fatal("a broken schema is taken")
	}
	if !strings.Contains(err.Error(), "schema") {
		t.Errorf("the refusal names no schema: %v", err)
	}
}

func TestSchemaAllowedKeepsChoicesOutsideTheRange(t *testing.T) {
	s, err := CompileSchema(`"auto" | int & >=1 & <=8 | *"auto"`)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Allowed(); got != "auto or 1 to 8" {
		t.Errorf("Allowed %q; want %q", got, "auto or 1 to 8")
	}
}

// CompileSchema compiles one schema expression with a compiler of its own.
func CompileSchema(expr string) (*Schema, error) { return NewCompiler().Compile(expr) }
