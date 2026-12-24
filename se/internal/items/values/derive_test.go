package values

import (
	"errors"
	"strings"
	"testing"
)

func num(f float64, unit string) Value { return Value{Kind: Number, Value: f, Unit: unit} }

// eval compiles calc and computes it over in, with the declared unit.
func eval(t *testing.T, calc string, in map[string]Value, unit string) (Value, error) {
	t.Helper()
	d, err := New().Compile(calc)
	if err != nil {
		return Value{}, err
	}
	return d.Eval(in, unit)
}

// D-2, the pure part (the card, C11.c): each construct beyond calculation is refused and named.
func TestConditionIsRefused(t *testing.T) {
	for calc, construct := range map[string]string{
		`{if [[#a]] > 1 {x: 1}}.x`: "a condition (if)",
		`[for x in [1, 2] {x}][0]`: "a loop (for)",
		`[[#a]] | 3`:               "a choice (|)",
		`[[#a]] && [[#b]]`:         "a condition (&&)",
		`[[#a]] < [[#b]]`:          "a comparison (<)",
		`"high"`:                   "a text",
		`[[#a]] + max`:             "a reference to max",
		`len([[#a]])`:              "the function len",
		`math.Log([[#a]])`:         "the function math.Log",
		`"\([[#a]])"`:              "a text",
		`[[#a]] & 3`:               "a unification (&)",
		`x__0 + 1`:                 "a reference to x__0",
	} {
		_, err := New().Compile(calc)
		var flow *FlowError
		if !errors.As(err, &flow) {
			t.Errorf("%s: %v; want a refusal of flow", calc, err)
			continue
		}
		if flow.Construct != construct {
			t.Errorf("%s: construct %q, want %q", calc, flow.Construct, construct)
		}
	}
	for _, calc := range []string{`[[#a]] * 2`, `-([[#a]] + [[F12#b]]) / 4`, `math.Sqrt([[#a]])`,
		`math.Pow([[#a]], 2) * math.Pi`, `math.Abs([[#a]])`} {
		if _, err := New().Compile(calc); err != nil {
			t.Errorf("%s: %v; want it allowed", calc, err)
		}
	}
	if _, err := New().Compile(`[[#a]] +`); err == nil || errors.As(err, new(*FlowError)) {
		t.Errorf("a calculation that does not parse: %v; want a plain error", err)
	}
}

// The inputs of a derivation are its value links as written, each once, in order.
func TestInputs(t *testing.T) {
	d, err := New().Compile(`[[#a]] * [[ F12#b ]] + [[#a]]`)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(d.Inputs(), ","); got != "#a,F12#b" {
		t.Errorf("inputs %s", got)
	}
}

// D-1, the pure part: CUE computes the result; the unit and the guess come along.
func TestEvalComputes(t *testing.T) {
	v, err := eval(t, `[[#max-load]] * [[#safety-factor]]`,
		map[string]Value{"#max-load": num(1200, "kg"), "#safety-factor": num(1.5, "")}, "")
	if err != nil {
		t.Fatal(err)
	}
	if v.Kind != Number || v.Value != 1800.0 || v.Unit != "kg" || v.Shown() != "1800 kg" || v.Guess {
		t.Errorf("result %+v", v)
	}
}

// D-7: CUE's decimals; division by zero and a text input are faults, not refusals of flow.
func TestDecimalArithmetic(t *testing.T) {
	v, err := eval(t, `[[#a]] + [[#b]]`, map[string]Value{"#a": num(0.1, ""), "#b": num(0.2, "")}, "")
	if err != nil || v.Shown() != "0.3" {
		t.Errorf("0.1 + 0.2 = %q, %v", v.Shown(), err)
	}
	if v, err := eval(t, `[[#a]] / 3`, map[string]Value{"#a": num(1, "")}, ""); err != nil ||
		!strings.HasPrefix(v.Shown(), "0.333") {
		t.Errorf("1 / 3 = %q, %v", v.Shown(), err)
	}
	for calc, in := range map[string]map[string]Value{
		`[[#a]] / 0`:      {"#a": num(1, "")},
		`[[#a]] * 2`:      {"#a": {Kind: Text, Value: "steel"}},
		`[[#a]] + 1`:      {"#a": {Kind: Date, Value: "2026-03-01"}},
		`[[#a]] * [[#b]]`: {"#a": num(1, "")},
	} {
		_, err := eval(t, calc, in, "")
		if err == nil || errors.As(err, new(*FlowError)) {
			t.Errorf("%s over %v: %v; want a fault", calc, in, err)
		}
	}
}

// D-4, the pure part (the card): units are products of symbols; + and - need equal units; no conversion.
func TestUnitsAreChecked(t *testing.T) {
	for _, c := range []struct{ a, b string }{{"N/m^2", "m^-2 N"}, {"kg m/s^2", "kg*m*s^-2"}, {"m·m", "m^2"},
		{"1/s", "s^-1"}, {"m²", "m^2"}} {
		ua, ea := ParseUnit(c.a)
		ub, eb := ParseUnit(c.b)
		if ea != nil || eb != nil || !ua.Equal(ub) {
			t.Errorf("%s and %s: %v %v %v %v", c.a, c.b, ua, ub, ea, eb)
		}
	}
	if u, _ := ParseUnit("m^-2 N"); u.String() != "N/m^2" {
		t.Errorf("canonical %q", u.String())
	}
	if _, err := ParseUnit("m^x"); err == nil {
		t.Error("m^x parsed")
	}
	in := map[string]Value{"#m": num(2, "kg"), "#l": num(3, "m"), "#a": num(4, "m"), "#k": num(100000, "Pa/bar"),
		"#p": num(3, "bar")}
	for _, c := range []struct{ calc, unit, shown string }{
		{`[[#l]] * [[#a]]`, "m^2", "12 m^2"},
		{`[[#l]] * [[#a]]`, "", "12 m^2"},
		{`[[#l]] + [[#a]]`, "", "7 m"},
		{`[[#p]] * [[#k]]`, "Pa", "300000 Pa"},
		{`[[#m]] / [[#l]]`, "", "0.6666666666666666 kg/m"},
		{`math.Sqrt([[#l]] * [[#a]])`, "m", "3.4641016151377544 m"},
		{`math.Pow([[#l]], 2)`, "m^2", "9 m^2"},
	} {
		v, err := eval(t, c.calc, in, c.unit)
		if err != nil || v.Shown() != c.shown {
			t.Errorf("%s [%s]: %q, %v; want %q", c.calc, c.unit, v.Shown(), err, c.shown)
		}
	}
	for _, c := range []struct{ calc, unit string }{
		{`[[#m]] + [[#l]]`, ""},
		{`[[#l]] * [[#a]]`, "m"},
		{`math.Sqrt([[#l]])`, ""},
		{`math.Pow([[#l]], [[#a]])`, ""},
		{`[[#l]] + 1`, ""},
	} {
		if _, err := eval(t, c.calc, in, c.unit); err == nil || errors.As(err, new(*FlowError)) {
			t.Errorf("%s [%s]: %v; want a unit fault", c.calc, c.unit, err)
		}
	}
}

// D-5, the pure part: a result from a guess is a guess.
func TestGuessInputMakesGuessResult(t *testing.T) {
	g := num(3, "")
	g.Guess = true
	v, err := eval(t, `[[#a]] * [[#b]]`, map[string]Value{"#a": num(2, ""), "#b": g}, "")
	if err != nil || !v.Guess {
		t.Errorf("result %+v, %v; want a guess", v, err)
	}
}

// D-3, the pure part (the card, C11.d): a kept result names its derivation and its inputs; a changed input makes
// it out of date.
func TestChangedInputMarksCacheOutOfDate(t *testing.T) {
	in := map[string]Value{"#max-load": num(1200, "kg"), "#safety-factor": num(1.5, "")}
	r, _ := eval(t, `[[#max-load]] * [[#safety-factor]]`, in, "")
	c := Cached{Derive: `[[#max-load]] * [[#safety-factor]]`, Inputs: in, Result: r}
	if s := c.Stale(in); len(s) != 0 {
		t.Errorf("same inputs: stale %v", s)
	}
	now := map[string]Value{"#max-load": num(1300, "kg"), "#safety-factor": num(1.5, "")}
	if s := c.Stale(now); strings.Join(s, ",") != "#max-load" {
		t.Errorf("changed max-load: stale %v", s)
	}
	g := num(1.5, "")
	g.Guess = true
	if s := c.Stale(map[string]Value{"#max-load": num(1200, "kg"), "#safety-factor": g}); len(s) != 1 {
		t.Errorf("a new guess mark: stale %v", s)
	}
	if s := c.Stale(map[string]Value{"#max-load": num(1200, "kg")}); len(s) != 1 {
		t.Errorf("a gone input: stale %v", s)
	}
}
