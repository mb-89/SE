package filter_test

import (
	"errors"
	"testing"

	"se/internal/filter"
)

// row is a list item for the tests: its text and its fields.
type row struct {
	text   string
	fields map[string]string
}

func (r row) Haystack() string { return r.text }
func (r row) Detail() string   { return "" }
func (r row) Field(name string) (string, bool) {
	v, ok := r.fields[name]
	return v, ok
}

var rows = []row{
	{"S specification issues", map[string]string{"kind": "S", "count": "4"}},
	{"W open findings: warnings", map[string]string{"kind": "W", "count": "1"}},
	{"E open findings: errors", map[string]string{"kind": "E", "count": "0"}},
}

// kinds gives the kinds of the rows that the filter matches.
func kinds(f filter.Filter) string {
	out := ""
	for _, r := range rows {
		if f.Match(r) {
			out += r.fields["kind"]
		}
	}
	return out
}

// short reads the letters S, W and E as kind: <letter>.
func short(w string) (string, string, bool) {
	if w == "S" || w == "W" || w == "E" {
		return "kind", w, true
	}
	return "", "", false
}

// F1: the language of DEC-U5 (ported from quackitect): words, name: value, and, or, not, brackets, wildcards and
// /patterns/; a field the row does not have matches nothing.
func TestLanguage(t *testing.T) {
	for said, want := range map[string]string{
		"":                                  "SWE",
		"findings":                          "WE",
		"kind: W":                           "W",
		"kind: W or kind: E":                "WE",
		"findings and not kind:E":           "W",
		"-kind: S":                          "WE",
		"(kind: S or kind: E) and count: 4": "S",
		"warn*":                             "W",
		"/^S /":                             "S",
		`"open findings"`:                   "WE",
		"colour: red":                       "",
	} {
		f, err := filter.Parse(said)
		if err != nil || kinds(f) != want {
			t.Errorf("%q: %q %v; want %q", said, kinds(f), err, want)
		}
	}
}

// F2: a short form stands for its clause; a quoted word or a word with a field is no short form.
func TestShortForms(t *testing.T) {
	for said, want := range map[string]string{
		"S":              "S",
		"W or E":         "WE",
		"not S":          "WE",
		"kind: S":        "S",
		`"S"`:            "SWE", // a quoted S is a word: every row's text holds an s
		"findings":       "WE",
		"S and count: 4": "S",
	} {
		f, err := filter.ParseShort(said, short)
		if err != nil || kinds(f) != want {
			t.Errorf("%q: %q %v; want %q", said, kinds(f), err, want)
		}
	}
	f, _ := filter.Parse("S")
	if kinds(f) != "SWE" {
		t.Errorf("without short forms, S is a word: %q", kinds(f))
	}
}

// F3: a filter that is not complete gives ErrIncomplete; a pattern that does not compile gives its error.
func TestBadFilters(t *testing.T) {
	for _, said := range []string{"(kind: S", `"open`, "kind:", "/a", "S or"} {
		if _, err := filter.Parse(said); !errors.Is(err, filter.ErrIncomplete) {
			t.Errorf("%q: %v; want ErrIncomplete", said, err)
		}
	}
	if _, err := filter.Parse("/a(/"); err == nil || errors.Is(err, filter.ErrIncomplete) {
		t.Errorf("a bad pattern: %v", err)
	}
	if _, err := filter.Parse("kind: S )"); err == nil {
		t.Error("a bracket that closes nothing is refused")
	}
}
