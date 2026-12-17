package filter_test

import (
	"errors"
	"strings"
	"testing"

	"se/internal/items/filter"
)

// rec is a record for the tests: its path, front matter, se.text, tags and links (paths).
type rec struct {
	path  string
	props map[string]any
	text  string
	tags  []string
	links []string
}

func (r rec) Property(name string) (any, bool) { v, ok := r.props[name]; return v, ok }
func (r rec) File(name string) (any, bool) {
	switch name {
	case "path":
		return r.path, true
	case "tags":
		out := []any{}
		for _, t := range r.tags {
			out = append(out, t)
		}
		return out, true
	case "links":
		out := []any{}
		for _, l := range r.links {
			out = append(out, filter.Link{Path: l})
		}
		return out, true
	}
	return nil, false
}
func (r rec) SE(name string) (any, bool) {
	if name == "text" {
		return r.text, true
	}
	return nil, false
}
func (r rec) Resolve(target string) string {
	if strings.HasSuffix(target, ".md") {
		return target
	}
	return target + ".md"
}
func (r rec) LinksOf(string) []string { return nil }

var records = []rec{
	{path: "a.md", props: map[string]any{"status": "Done", "priority": 3, "tags": []any{"x"}}, text: "a doors open",
		tags: []string{"x", "x/y"}, links: []string{"b.md"}},
	{path: "b.md", props: map[string]any{"status": "open", "priority": "high"}, text: "b windows",
		links: []string{"c.md"}},
	{path: "c.md", props: map[string]any{"kind": "Interface", "priority": 1.5}, text: "c doors interface"},
}

// matches runs a box text over the records and gives the paths it matches, joined with a space.
func matches(t *testing.T, text string) string {
	t.Helper()
	n, err := filter.Box(text)
	if err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	if err := filter.Check(n); err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	var out []string
	for _, r := range records {
		if ok, _ := filter.Run(n, r); ok {
			out = append(out, r.path)
		}
	}
	return strings.Join(out, " ")
}

// R1: each short form runs; case is ignored; name: value needs the property.
func TestShortFormRuns(t *testing.T) {
	for text, want := range map[string]string{
		"":                      "a.md b.md c.md",
		"doors":                 "a.md c.md",
		"DOORS":                 "a.md c.md",
		"status: done":          "a.md",
		"status: o*":            "a.md b.md",
		"not status: done":      "b.md c.md",
		"-doors":                "b.md",
		"doors and interface":   "c.md",
		"doors interface":       "c.md",
		"windows or interface":  "b.md c.md",
		"(windows or doors) -c": "a.md b.md",
		"/wind.ws/":             "b.md",
		"status: /^do/":         "a.md",
		`"doors open"`:          "a.md",
		"kind: inter":           "c.md",
		"file.path: b":          "b.md",
		"colour: red":           "",
	} {
		if got := matches(t, text); got != want {
			t.Errorf("%q matches %q; want %q", text, got, want)
		}
	}
}

// R2: the Bases values: comparison, arithmetic, == with no type change, null, lists, if, filter, map, reduce, text
// and list methods.
func TestBasesValues(t *testing.T) {
	for text, want := range map[string]string{
		"priority >= 2":                 "a.md",
		"priority * 2 == 3":             "c.md",
		"priority == \"3\"":             "",
		"priority + 1 == 4":             "a.md",
		"priority + \"x\" == \"highx\"": "b.md",
		"kind == null":                  "a.md b.md",
		"kind.isEmpty()":                "a.md b.md",
		"status.lower() == \"done\"":    "a.md",
		"kind == \"Interface\" || status.startsWith(\"o\")": "b.md c.md",
		"tags.contains(\"x\")":                              "a.md",
		"[1, 2, 3].filter(value > 1).length == 2":           "a.md b.md c.md",
		"[1, 2].map(value * 10).contains(20)":               "a.md b.md c.md",
		"[1, 2, 3].reduce(acc + value, 0) == 6":             "a.md b.md c.md",
		"if(priority > 2, \"big\", \"small\") == \"big\"":   "a.md",
		"list(\"x\").length == 1":                           "a.md b.md c.md",
		"number(\"2.5\") == 2.5":                            "a.md b.md c.md",
		"[\"b\", \"a\"].sort().join(\",\") == \"a,b\"":      "a.md b.md c.md",
		"file.hasTag(\"x\")":                                "a.md",
		"file.hasTag(\"y\")":                                "",
		"file.hasLink(\"c\")":                               "b.md",
		"file.hasProperty(\"kind\")":                        "c.md",
		"file.inFolder(\"\")":                               "a.md b.md c.md",
		"note[\"status\"] == \"open\"":                      "b.md",
		"status.containsAny(\"x\", \"pe\")":                 "b.md",
		"max(1, priority) == 3":                             "a.md",
	} {
		if got := matches(t, text); got != want {
			t.Errorf("%s matches %q; want %q", text, got, want)
		}
	}
}

// R3: a run error on one record makes it not match; the others still run.
func TestRunErrorDoesNotMatch(t *testing.T) {
	n, err := filter.Parse(`priority.lower() == "high"`)
	if err != nil {
		t.Fatal(err)
	}
	if err := filter.Check(n); err != nil {
		t.Fatal(err)
	}
	ok, err := filter.Run(n, records[0]) // priority is a number: no lower()
	if ok || err == nil {
		t.Errorf("a method on the wrong type: %v %v; want no match and a run error", ok, err)
	}
	if ok, err := filter.Run(n, records[1]); !ok || err != nil {
		t.Errorf("the other record runs: %v %v", ok, err)
	}
	if got := matches(t, "priority > 2"); got != "a.md" {
		t.Errorf("a comparison of a text with a number: %q", got)
	}
}

// R4: a function or field that SE does not run is refused with its place.
func TestUnrunFunctionRefused(t *testing.T) {
	for text, col := range map[string]int{
		`file.mtime > now()`:    6,
		`priority > 1 && now()`: 17,
		`html("x") == ""`:       1,
		`file.size > 1`:         6,
		`status.date() == ""`:   8,
		`file.ctime == ""`:      6,
	} {
		n, err := filter.Parse(text)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		var fe *filter.Error
		if err := filter.Check(n); !errors.As(err, &fe) || fe.Column != col || fe.Remedy == "" {
			t.Errorf("%q: %v; want a refusal at column %d", text, err, col)
		}
	}
}

// R5: BoxWith turns a bare word into name: value; a word it declines stays a word.
func TestBoxWithShortWords(t *testing.T) {
	short := func(w string) (string, string, bool) {
		if w == "S" || w == "s" {
			return "kind", "S", true
		}
		return "", "", false
	}
	for text, want := range map[string]string{
		"S":            `file.hasProperty("kind") && kind.toString().lower().contains("s")`,
		"S or doors":   `file.hasProperty("kind") && kind.toString().lower().contains("s") || se.text.contains("doors")`,
		`"S"`:          `se.text.contains("s")`,
		"doors":        `se.text.contains("doors")`,
		"kind: S":      `file.hasProperty("kind") && kind.toString().lower().contains("s")`,
		"priority > 1": `priority > 1`,
	} {
		n, err := filter.BoxWith(text, short)
		if err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}
		if got := filter.String(n); got != want {
			t.Errorf("%q prints %s; want %s", text, got, want)
		}
	}
}
