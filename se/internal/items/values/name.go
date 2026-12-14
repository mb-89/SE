// Package values is the named values of items (IT2.1, F63.a, F63.b, F63.e). An item names a value once, in its
// front matter under `values`; another item uses it through a wiki link [[<item>#<name>]]. Where a use is shown,
// the reader sees the value (the number with its unit) as the link text, and the link goes to the named value.
// The name is only the title of the link. The value is never copied into the using file (C11).
//
// This package parses the definitions and renders the uses. It knows no index: the Items element resolves the
// links (items/values.go) and gives the uses to Show.
package values

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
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
// date.
type Value struct {
	Name  string
	Kind  string
	Value any
	Unit  string
	Guess bool // read here; IT2.2 marks it at the uses
}

// Fault is a bad definition: the name as written, why it is bad, and what to do.
type Fault struct{ Name, Cause, Remedy string }

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Parse gives the named values of an item's front matter (after the JSON round trip of the index) and a fault
// for each bad definition. A bad definition does not hide the good ones (N7).
func Parse(fields map[string]any) (map[string]Value, []Fault) {
	raw, ok := fields[Key]
	if !ok || raw == nil {
		return nil, nil
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, []Fault{{Name: Key, Cause: "the property values is a " + kindOf(raw) + ", not a map",
			Remedy: "write values as a map from name to value, for example values: {max-pressure: 300 bar}"}}
	}
	out := map[string]Value{}
	var faults []Fault
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if !nameRE.MatchString(n) {
			faults = append(faults, Fault{Name: n, Cause: "the value name " + strconv.Quote(n) +
				" has characters other than lower-case letters, digits and -",
				Remedy: "rename it to " + suggest(n)})
			continue
		}
		v, f := one(n, m[n])
		if f != nil {
			faults = append(faults, *f)
			continue
		}
		out[n] = v
	}
	return out, faults
}

// one parses one definition: a scalar, a text with a unit, a date, or a map with value, unit and guess.
func one(n string, raw any) (Value, *Fault) {
	bad := func(cause, remedy string) (Value, *Fault) {
		return Value{}, &Fault{Name: n, Cause: "the value " + n + " " + cause, Remedy: remedy}
	}
	mapForm := "write " + n + " as a number, a text, a date, or a map with value, unit and guess"
	if m, ok := raw.(map[string]any); ok {
		for k := range m {
			if k != "value" && k != "unit" && k != "guess" {
				return bad("has the unknown key "+k, "leave out "+k+"; a value map has value, unit and guess")
			}
		}
		v, ok := scalar(n, m["value"])
		if !ok {
			return bad("has no number, text or date under value", mapForm)
		}
		if u, has := m["unit"]; has {
			us, ok := u.(string)
			if !ok || strings.TrimSpace(us) == "" {
				return bad("has a unit that is no text", "write the unit as a text, for example unit: bar")
			}
			if v.Kind != Number || v.Unit != "" {
				return bad("has a unit but no number", "give value a number, or leave out the unit")
			}
			v.Unit = strings.TrimSpace(us)
		}
		if g, has := m["guess"]; has {
			b, ok := g.(bool)
			if !ok {
				return bad("has a guess that is not true or false", "write guess: true or guess: false")
			}
			v.Guess = b
		}
		return v, nil
	}
	v, ok := scalar(n, raw)
	if !ok {
		return bad("is a "+kindOf(raw), mapForm)
	}
	return v, nil
}

// scalar parses a number, a text with a unit, a date or a text.
func scalar(n string, raw any) (Value, bool) {
	switch x := raw.(type) {
	case float64:
		return Value{Name: n, Kind: Number, Value: x}, true
	case bool:
		return Value{Name: n, Kind: Text, Value: strconv.FormatBool(x)}, true
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return Value{}, false
		}
		if d, ok := date(s); ok {
			return Value{Name: n, Kind: Date, Value: d}, true
		}
		num, unit, _ := strings.Cut(s, " ")
		if f, err := strconv.ParseFloat(num, 64); err == nil && !math.IsInf(f, 0) && !math.IsNaN(f) {
			return Value{Name: n, Kind: Number, Value: f, Unit: strings.TrimSpace(unit)}, true
		}
		return Value{Name: n, Kind: Text, Value: s}, true
	}
	return Value{}, false
}

// date gives YYYY-MM-DD for a date as written, or as the index keeps a YAML date (midnight UTC, RFC 3339).
func date(s string) (string, bool) {
	if t, err := time.Parse(time.DateOnly, s); err == nil {
		return t.Format(time.DateOnly), true
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil && t.Equal(t.Truncate(24*time.Hour)) && t.Location() == time.UTC {
		return t.Format(time.DateOnly), true
	}
	return "", false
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

// Markdown gives the Markdown link the reader sees: the value as the text, the named value as the target, the name as
// the title.
func (u Use) Markdown() string {
	href := u.Href()
	if strings.ContainsAny(href, " ()<>") {
		href = "<" + href + ">"
	}
	return "[" + escape(u.Value.Shown()) + "](" + href + " " + strconv.Quote(u.Title()) + ")"
}

// Fields gives the use as the derived field se.values holds it (JSON values only).
func (u Use) Fields() map[string]any {
	return map[string]any{"link": u.Link, "item": u.Item, "name": u.Name, "value": u.Value.Value,
		"unit": u.Value.Unit, "guess": u.Value.Guess, "shown": u.Value.Shown(), "href": u.Href(),
		"title": u.Title()}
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
	var b strings.Builder
	rest := body
	for {
		open := strings.Index(rest, "[[")
		if open < 0 {
			break
		}
		shut := strings.Index(rest[open+2:], "]]")
		if shut < 0 {
			break
		}
		inner := rest[open+2 : open+2+shut]
		end := open + 2 + shut + 2
		if u, ok := by[strings.TrimSpace(inner)]; ok && !strings.Contains(inner, "\n") {
			b.WriteString(rest[:open])
			b.WriteString(u.Markdown())
		} else {
			b.WriteString(rest[:end])
		}
		rest = rest[end:]
	}
	b.WriteString(rest)
	return b.String()
}
