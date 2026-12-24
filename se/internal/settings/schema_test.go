package settings

import (
	"strings"
	"testing"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/resolve"
)

// builtinParams gives the parameters of the built-in manifests.
func builtinParams(t *testing.T) []Param {
	t.Helper()
	ms := (&harness{}).manifests(t)
	ps, err := Params(ms, sio.Value{})
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

func (*harness) manifests(t *testing.T) sio.Value {
	t.Helper()
	fsys, root := resolve.Builtin()
	items, err := resolve.Value(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	v := sio.Value{Name: "registry/manifests", Provided: true}
	for _, it := range items {
		v.Messages = append(v.Messages, it)
	}
	return v
}

// refusedKey gives the one refusal of project (se.yaml text) against the built-in parameters.
func refusedKey(t *testing.T, yaml string) *msg.Refusal {
	t.Helper()
	_, probs := Resolve(builtinParams(t), nil, project(t, yaml), nil)
	if len(probs) != 1 {
		t.Fatalf("%d problems for %q, want 1: %v", len(probs), yaml, probs)
	}
	return probs[0]
}

const quiet = "components:\n  se:\n    config:\n      sentinel:\n        tests:\n          %s\n"

// T2 (card): the range of an int is in its schema: tests.quiet: 500 is refused and names 1 to 120.
func TestRangeFromCUE(t *testing.T) {
	for _, v := range []string{"500", "0", "-3", "2.5", "many"} {
		r := refusedKey(t, strings.Replace(quiet, "%s", "quiet: "+v, 1))
		if !strings.Contains(r.Expectation, "1 to 120") || !strings.Contains(r.Remedy, "1 to 120") {
			t.Errorf("quiet: %s is refused with %q / %q; want 1 to 120 named", v, r.Expectation, r.Remedy)
		}
		t.Logf("quiet: %s -> %s | %s | %s", v, r.Cause, r.Expectation, r.Remedy)
		if !strings.Contains(r.Cause, v) {
			t.Errorf("the cause %q does not name the value %s", r.Cause, v)
		}
	}
	ss, probs := Resolve(builtinParams(t), nil, project(t, strings.Replace(quiet, "%s", "quiet: 120", 1)), nil)
	if s := find(t, ss, "tests.quiet"); len(probs) > 0 || s.Value != 120 {
		t.Errorf("quiet: 120 gives %v with %v; want 120", s.Value, probs)
	}
}

// T3 (card): the allowed values are in the schema: tests.background: maybe names off, on.
func TestAllowedValuesFromCUE(t *testing.T) {
	r := refusedKey(t, strings.Replace(quiet, "%s", "background: maybe", 1))
	if !strings.Contains(r.Expectation, "off, on") || !strings.Contains(r.Remedy, "off, on") {
		t.Errorf("refusal %q / %q; want off, on named", r.Expectation, r.Remedy)
	}
}

// T4 (card): a schema with no * default, or one that does not compile, is refused at load with the key.
func TestSchemaWithoutDefaultRefused(t *testing.T) {
	_, err := Params(oneParam(`int & >=1`), sio.Value{})
	r, ok := err.(*msg.Refusal)
	if !ok || r.ID != errid.SettingsParamNoDefault || !strings.Contains(r.Cause, "a.b") {
		t.Errorf("Params: %v; want %s that names a.b", err, errid.SettingsParamNoDefault)
	}
}

func TestSchemaThatDoesNotCompile(t *testing.T) {
	_, err := Params(oneParam(`int & >= | *1`), sio.Value{})
	r, ok := err.(*msg.Refusal)
	if !ok || r.ID != errid.SettingsParamSchema || !strings.Contains(r.Cause, "a.b") {
		t.Errorf("Params: %v; want %s that names a.b", err, errid.SettingsParamSchema)
	}
}

func oneParam(schema string) sio.Value {
	return sio.Value{Name: "registry/manifests", Provided: true, Messages: []msg.Message{&msg.Item{
		Path: "m/x.yaml", Template: "manifest/1", Hash: "1",
		Fields: map[string]any{"element": "x", "parameters": []any{map[string]any{"key": "a.b", "schema": schema}}}}}}
}

// T5 (card): the level of every rule that refuses takes each level of the scale, with block as its default.
func TestTheSchemaOfALevelIsFromTheRule(t *testing.T) {
	n := 0
	for _, p := range builtinParams(t) {
		if !p.Rule {
			continue
		}
		n++
		if d := p.Default(); d != "block" {
			t.Errorf("%s default %v; want block", p.Key, d)
		}
		if _, r := p.take("loud", "", "se.yaml"); r == nil || !strings.Contains(r.Expectation, "one of off, info, warning, error, critical, block") {
			t.Errorf("%s takes loud: %v; want the levels named", p.Key, r)
		}
	}
	if n == 0 {
		t.Error("no rule parameter")
	}
}
