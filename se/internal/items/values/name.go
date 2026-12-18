// Package values is the named values of items (IT2.1, F63.a, F63.b, F63.e). An item names a value once, in its
// front matter under `values`; another item uses it through a wiki link [[<item>#<name>]]. Where a use is shown,
// the reader sees the value (the number with its unit) as the link text, and the link goes to the named value.
// The name is only the title of the link. The value is never copied into the using file (C11).
//
// This package parses the definitions and renders the uses. It knows no index: the Items element resolves the
// links (items/values.go) and gives the uses to Show.
package values

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
)

// Key is the front matter key that holds the named values of an item.
const Key = "values"

// The kinds of a value.
const (
	Number = "number"
	Text   = "text"
	Date   = "date"
)

// Value is one named value. Value holds a float64 for a number, a text for a text, and the text YYYY-MM-DD for a
// date. A derived value (kind Derived) holds its calculation in Derive until the items module computes it; the
// result is a number that keeps Derive.
type Value struct {
	Name   string
	Kind   string
	Value  any
	Unit   string
	Guess  bool   // a guess, or a result from a guess
	Derive string // the calculation as written, for a derived value
}

// Fault is a bad definition: the name as written, why it is bad, and what to do.
type Fault struct{ Name, Cause, Remedy string }

//go:embed values.cue
var shape string

// Shape gives the CUE source of the value shape: #Name, #Value and its forms.
func Shape() string { return shape }

// Checker holds the compiled shape and the CUE context that checks values and computes derivations. A CUE context
// is not safe for parallel use, so mu guards every use of it. The owner (the items index) makes one with New.
type Checker struct {
	mu   sync.Mutex
	ctx  *cue.Context
	root cue.Value
}

// New compiles the shape. The shape is embedded and fixed, so it always compiles.
func New() *Checker {
	c := &Checker{ctx: cuecontext.New()}
	c.root = c.ctx.CompileString(shape, cue.Filename("values.cue"))
	if err := c.root.Err(); err != nil {
		panic("values.cue: " + err.Error())
	}
	return c
}

// fits gives the first error of x against the definition name, or "" when x fits. The caller holds c.mu.
func (c *Checker) fits(name string, x any) string {
	v := c.root.LookupPath(cue.MakePath(cue.Def(name))).Unify(c.ctx.Encode(x))
	err := v.Validate(cue.Concrete(true))
	if err == nil {
		return ""
	}
	for _, e := range errors.Errors(err) {
		msg := e.Error()
		if strings.HasSuffix(msg, ":") { // the head line of a disjunction
			continue
		}
		if _, rest, ok := strings.Cut(msg, "#"+name); ok {
			msg = strings.TrimPrefix(strings.TrimPrefix(rest, "."), ": ")
		}
		return msg
	}
	return err.Error()
}

// Parse gives the named values of an item's front matter (after the JSON round trip of the index) and a fault
// for each bad definition. CUE checks each value against #Value; a bad definition does not hide the good ones.
func (c *Checker) Parse(fields map[string]any) (map[string]Value, []Fault) {
	raw, ok := fields[Key]
	if !ok || raw == nil {
		return nil, nil
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, []Fault{{Name: Key, Cause: "the property values is a " + kindOf(raw) + ", not a map",
			Remedy: "write values as a map from name to value, for example values: {max-pressure: 300 bar}"}}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]Value{}
	var faults []Fault
	for _, n := range slices.Sorted(maps.Keys(m)) {
		if why := c.fits("Name", n); why != "" {
			faults = append(faults, Fault{Name: n, Cause: "the value name " + strconv.Quote(n) +
				" has characters other than lower-case letters, digits and -",
				Remedy: "rename it to " + suggest(n)})
			continue
		}
		v, f := c.one(n, m[n])
		if f != nil {
			faults = append(faults, *f)
			continue
		}
		out[n] = v
	}
	return out, faults
}

// one reads one definition that CUE checked: a scalar, a map with value, unit and guess, or a derivation. The
// caller holds c.mu.
func (c *Checker) one(n string, raw any) (Value, *Fault) {
	bad := func(why, remedy string) (Value, *Fault) {
		return Value{}, &Fault{Name: n, Cause: "the value " + n + " does not fit: " + why, Remedy: remedy}
	}
	m, isMap := raw.(map[string]any)
	switch {
	case isMap && m["derive"] != nil:
		if why := c.fits("Derived", m); why != "" {
			return bad(why, "write "+n+" as {derive: <calculation>, unit: <unit>}, for example "+
				"{derive: \"[[#max-load]] * [[#safety-factor]]\"}")
		}
		u, _ := m["unit"].(string)
		return Value{Name: n, Kind: Derived, Derive: strings.TrimSpace(m["derive"].(string)),
			Unit: strings.TrimSpace(u)}, nil
	case isMap:
		mapForm := "write " + n + " as a map with value, unit and guess, for example {value: 300, unit: bar, guess: true}"
		if why := c.fits("Measured", m); why != "" {
			return bad(why, mapForm)
		}
		v := c.scalar(n, m["value"])
		if u, has := m["unit"]; has {
			if why := c.fits("WithUnit", m); why != "" || v.Unit != "" {
				if why == "" {
					why = "value: a number with its own unit and a unit"
				}
				return bad(why, "give value a number, or leave out the unit")
			}
			v.Unit = strings.TrimSpace(u.(string))
		}
		v.Guess, _ = m["guess"].(bool)
		return v, nil
	}
	if why := c.fits("Scalar", raw); why != "" {
		return bad(why, "write "+n+" as a number, a text, a date, a map with value, unit and guess, or a map "+
			"with derive")
	}
	return c.scalar(n, raw), nil
}

// scalar reads a checked scalar: a number, a date, a number with a unit, or a text. The caller holds c.mu.
func (c *Checker) scalar(n string, raw any) Value {
	switch x := raw.(type) {
	case float64:
		return Value{Name: n, Kind: Number, Value: x}
	case bool:
		return Value{Name: n, Kind: Text, Value: strconv.FormatBool(x)}
	}
	s := strings.TrimSpace(raw.(string))
	switch {
	case c.fits("Date", s) == "":
		return Value{Name: n, Kind: Date, Value: s[:len("2006-01-02")]}
	case c.fits("NumText", s) == "":
		f, _ := strconv.ParseFloat(s, 64)
		return Value{Name: n, Kind: Number, Value: f}
	case c.fits("Quantity", s) == "":
		num, unit, _ := strings.Cut(s, " ")
		f, _ := strconv.ParseFloat(num, 64)
		return Value{Name: n, Kind: Number, Value: f, Unit: strings.TrimSpace(unit)}
	}
	return Value{Name: n, Kind: Text, Value: s}
}

func kindOf(raw any) string {
	switch raw.(type) {
	case []any:
		return "list"
	case map[string]any:
		return "map"
	case nil:
		return "empty value"
	}
	return fmt.Sprintf("%T", raw)
}

// suggest gives a name that meets the rule: lower case, the other characters as -.
func suggest(n string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(n)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "a name such as max-pressure"
	}
	return s
}

// Shown gives the text the reader sees for the value: the number, the text or the date, then the unit.
func (v Value) Shown() string {
	var s string
	switch x := v.Value.(type) {
	case float64:
		s = strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		s = x
	default:
		s = fmt.Sprint(x)
	}
	if v.Unit != "" {
		s += " " + v.Unit
	}
	return s
}

// Use is one value link of an item: the target as written, and the value it reaches in the item at Item.
type Use struct {
	Link  string // the target inside [[ ]], trimmed, as the index keeps it
	Item  string // the path of the defining item
	ID    string // the id of the defining item
	Name  string // the value name
	Value Value
}

// Href gives where the use links to: the named value in its item.
func (u Use) Href() string { return u.Item + "#" + u.Name }

// Title gives the name of the value, as the title of the link: <item id>#<name>.
func (u Use) Title() string { return u.ID + "#" + u.Name }

// Markdown gives the Markdown link the reader sees: the value as the text (with the guess mark, IT2.2), the named value as the target, the name as
// the title.
func (u Use) Markdown() string {
	href := u.Href()
	if strings.ContainsAny(href, " ()<>") {
		href = "<" + href + ">"
	}
	return "[" + escape(u.Value.Marked()) + "](" + href + " " + strconv.Quote(u.Title()) + ")"
}

// Fields gives the use as the derived field se.values holds it (JSON values only).
func (u Use) Fields() map[string]any {
	m := map[string]any{"link": u.Link, "item": u.Item, "name": u.Name, "value": u.Value.Value,
		"unit": u.Value.Unit, "guess": u.Value.Guess, "shown": u.Value.Marked(), "href": u.Href(),
		"title": u.Title()}
	if u.Value.Derive != "" {
		m["derive"] = u.Value.Derive
	}
	return m
}

func escape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`).Replace(s)
}

// Show gives the body with each value link of uses rendered as Use.Markdown. Every other text, other links
// included, stays as written. An alias of a value link gives way to the value: the number is the link text.
func Show(body string, uses []Use) string {
	if len(uses) == 0 {
		return body
	}
	by := make(map[string]Use, len(uses))
	for _, u := range uses {
		by[u.Link] = u
	}
	return replaceLinks(body, func(inner string) (string, bool) {
		if u, ok := by[strings.TrimSpace(inner)]; ok && !strings.Contains(inner, "\n") {
			return u.Markdown(), true
		}
		return "", false
	})
}

// replaceLinks gives s with each [[inner]] replaced by what f gives for inner; f gives false to keep the link as
// written. An [[ with no ]] after it ends the links.
func replaceLinks(s string, f func(inner string) (string, bool)) string {
	var b strings.Builder
	rest := s
	for {
		open := strings.Index(rest, "[[")
		if open < 0 {
			break
		}
		shut := strings.Index(rest[open+2:], "]]")
		if shut < 0 {
			break
		}
		end := open + 2 + shut + 2
		if text, ok := f(rest[open+2 : open+2+shut]); ok {
			b.WriteString(rest[:open] + text)
		} else {
			b.WriteString(rest[:end])
		}
		rest = rest[end:]
	}
	b.WriteString(rest)
	return b.String()
}
