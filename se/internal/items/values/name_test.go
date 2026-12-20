package values

import (
	"encoding/json"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// front gives the front matter of a YAML text as the index keeps it: after the JSON round trip of IT1.1.
func front(t *testing.T, text string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := yaml.Unmarshal([]byte(text), &m); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}

// V-3: a number, a text, a text with a unit, a date and a map with guess.
func TestValueForms(t *testing.T) {
	vs, faults := New().Parse(front(t, `values:
  count: 3
  ratio: "0.5"
  material: steel
  max-pressure: 300 bar
  start: 2026-03-01
  quoted-day: "2026-04-02"
  flow: {value: 12.5, unit: l/min, guess: true}
`))
	if len(faults) != 0 {
		t.Fatalf("faults: %+v", faults)
	}
	for _, c := range []struct {
		name, kind, unit, shown string
		value                   any
		guess                   bool
	}{
		{"count", "number", "", "3", 3.0, false},
		{"ratio", "number", "", "0.5", 0.5, false},
		{"material", "text", "", "steel", "steel", false},
		{"max-pressure", "number", "bar", "300 bar", 300.0, false},
		{"start", "date", "", "2026-03-01", "2026-03-01", false},
		{"quoted-day", "date", "", "2026-04-02", "2026-04-02", false},
		{"flow", "number", "l/min", "12.5 l/min", 12.5, true},
	} {
		v, ok := vs[c.name]
		if !ok {
			t.Errorf("%s: not parsed", c.name)
			continue
		}
		if v.Name != c.name || v.Kind != c.kind || v.Unit != c.unit || v.Value != c.value || v.Guess != c.guess {
			t.Errorf("%s: %+v; want kind %s value %v unit %q guess %v", c.name, v, c.kind, c.value, c.unit, c.guess)
		}
		if s := v.Shown(); s != c.shown {
			t.Errorf("%s: shown %q, want %q", c.name, s, c.shown)
		}
	}
	if vs, faults := New().Parse(front(t, "id: F1\n")); len(vs) != 0 || len(faults) != 0 {
		t.Errorf("no values key: %+v %+v", vs, faults)
	}
}

// V-5, the parse: each bad definition is a fault with its name; the good values still count.
func TestBadDefinitionKeepsOthers(t *testing.T) {
	vs, faults := New().Parse(front(t, `values:
  Max Pressure: 3
  odd-key: {value: 1, colour: red}
  no-number: {value: high, unit: bar}
  bad-guess: {value: 1, guess: maybe}
  a-list: [1, 2]
  good: 7 kg
`))
	if len(vs) != 1 || vs["good"].Shown() != "7 kg" {
		t.Errorf("values %+v; want only good", vs)
	}
	got := map[string]Fault{}
	for _, f := range faults {
		got[f.Name] = f
		if f.Cause == "" || f.Remedy == "" {
			t.Errorf("%s: a fault without cause or remedy: %+v", f.Name, f)
		}
	}
	for _, n := range []string{"Max Pressure", "odd-key", "no-number", "bad-guess", "a-list"} {
		if _, ok := got[n]; !ok {
			t.Errorf("no fault for %s; faults %+v", n, faults)
		}
	}
	if _, faults := New().Parse(front(t, "values: 300 bar\n")); len(faults) != 1 {
		t.Errorf("values as a text: faults %+v; want one", faults)
	}
}

// V-8 (bless): a rendered use shows the number with its unit as the link text. The link goes to the named value;
// the name is only the title.
func TestShownUseIsTheNumberAsLink(t *testing.T) {
	u := Use{Link: "F12#max-pressure", Item: "docs/F12.md", ID: "F12", Name: "max-pressure",
		Value: Value{Name: "max-pressure", Kind: "number", Value: 300.0, Unit: "bar"}}
	if u.Href() != "docs/F12.md#max-pressure" || u.Title() != "F12#max-pressure" {
		t.Errorf("href %q title %q", u.Href(), u.Title())
	}
	body := "The pump holds [[F12#max-pressure]]. See [[F12#Context]] and [[ F12#max-pressure | the limit ]].\n"
	got := Show(body, []Use{u, {Link: "F12#max-pressure | the limit", Item: u.Item, ID: u.ID, Name: u.Name,
		Value: u.Value}})
	want := "The pump holds [300 bar](docs/F12.md#max-pressure \"F12#max-pressure\"). See [[F12#Context]] and " +
		"[300 bar](docs/F12.md#max-pressure \"F12#max-pressure\").\n"
	if got != want {
		t.Errorf("shown:\n%s\nwant:\n%s", got, want)
	}
	if strings.Contains(got, "[max-pressure]") || strings.Contains(got, "[F12#max-pressure]") {
		t.Errorf("the name is the link text: %s", got)
	}
	spaced := Use{Link: "My Item#v", Item: "docs/My Item.md", ID: "My Item", Name: "v",
		Value: Value{Name: "v", Kind: "text", Value: "on"}}
	if got := Show("[[My Item#v]]", []Use{spaced}); got != "[on](<docs/My Item.md#v> \"My Item#v\")" {
		t.Errorf("a path with a space: %s", got)
	}
}

// D-8: the shape of a value is the CUE definition #Value. A derivation is a form of it; each fault names its cause.
func TestShapeIsCUE(t *testing.T) {
	vs, faults := New().Parse(front(t, `values:
  design-load: {derive: "[[#max-load]] * [[#safety-factor]]", unit: kg}
  plain: {derive: "[[#a]] + 1"}
  odd-key: {value: 1, colour: red}
  odd-derive: {derive: "[[#a]]", guess: true}
  empty-derive: {derive: ""}
  no-number: {value: high, unit: bar}
`))
	d, ok := vs["design-load"]
	if !ok || d.Kind != Derived || d.Derive != "[[#max-load]] * [[#safety-factor]]" || d.Unit != "kg" {
		t.Errorf("design-load %+v", d)
	}
	if p := vs["plain"]; p.Kind != Derived || p.Unit != "" {
		t.Errorf("plain %+v", p)
	}
	got := map[string]Fault{}
	for _, f := range faults {
		got[f.Name] = f
	}
	for n, cause := range map[string]string{"odd-key": "colour", "odd-derive": "guess", "empty-derive": "derive",
		"no-number": "value"} {
		f, ok := got[n]
		if !ok || !strings.Contains(f.Cause, cause) || f.Remedy == "" {
			t.Errorf("%s: fault %+v; want a cause with %q", n, f, cause)
		}
	}
	if len(vs) != 2 {
		t.Errorf("values %v; want design-load and plain", vs)
	}
	if !strings.Contains(Shape(), "#Value") {
		t.Error("the shape is not the CUE definition #Value")
	}
}
