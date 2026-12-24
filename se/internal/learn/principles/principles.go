// Package principles holds the code to the person's standing design principles (LN2.10, F22.g). It is pure: it gets
// the text of PRINCIPLES.md and of the Go files in memory and gives one table per principle. What the syntax does not
// show is counted as unchecked, never guessed.
package principles

import (
	"cmp"
	"fmt"
	"go/token"
	"regexp"
	"slices"
	"strings"
)

// File is one file of the repository: its path and its text.
type File struct {
	Path string
	Text []byte
}

// Source is what the measures read, read once by the caller.
type Source struct {
	Principles string            // the text of PRINCIPLES.md; "" when there is none
	Files      []File            // the Go files, without tests and mains
	Modules    map[string]string // the folder of each Go module -> its module path ("se" -> "se")
	Doors      []string          // the folders of door code (the module.yaml files with door:)
	Locality   []Row             // the rows of LN2.8, as it gives them
}

// Row is one place that does not keep a principle. Reason is what the design wrote at the place, or "".
type Row struct {
	Place, Finding, Reason string
	Weight                 int // the order in the table: the largest first
}

// Table is the check of one principle.
type Table struct {
	Name      string
	Rows      []Row
	Share     string // a sentence on the share of the code, for the principle that asks for one
	Unchecked string // what the measure cannot see
}

// Open counts the rows with no written reason.
func (t Table) Open() int {
	n := 0
	for _, r := range t.Rows {
		if r.Reason == "" {
			n++
		}
	}
	return n
}

var item = regexp.MustCompile(`(?m)^- \*\*([^*]+?)\.?\*\*`)

// Names gives the principles of PRINCIPLES.md in their order: each item "- **<Name>.**".
func Names(text string) []string {
	var out []string
	for _, m := range item.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	return out
}

// Own are the principles by which SE itself is built, those that have a measure, in the order of its PRINCIPLES.md. They hold in each
// project that names none of its own.
const Own = "- **Many by default.**\n- **Batch by default.**\n- **Read once, share the answer.**\n- **Pure functions.**\n- **Locality.**\n"

// measure is the check of one principle on the model.
type measure func(m *model, s Source) Table

func measures() map[string]measure {
	return map[string]measure{
		"many by default":             many,
		"batch by default":            batch,
		"read once, share the answer": readOnce,
		"pure functions":              pure,
		"locality":                    locality,
	}
}

// Check gives one table per principle of PRINCIPLES.md, in its order, and the files that do not parse. A principle
// that no measure knows gets a table that says so.
func Check(s Source) (tables []Table, broken []string) {
	names := Names(s.Principles)
	if len(names) == 0 {
		return nil, nil
	}
	m := build(s)
	for _, n := range names {
		f, ok := measures()[strings.ToLower(n)]
		if !ok {
			tables = append(tables, Table{Name: n, Unchecked: "no measurement for this principle"})
			continue
		}
		t := f(m, s)
		t.Name = n
		slices.SortStableFunc(t.Rows, func(a, b Row) int {
			return cmp.Or(cmp.Compare(b.Weight, a.Weight), cmp.Compare(a.Place, b.Place), cmp.Compare(a.Finding, b.Finding))
		})
		tables = append(tables, t)
	}
	return tables, m.broken
}

func locality(_ *model, s Source) Table {
	return Table{Rows: slices.Clone(s.Locality)}
}

// noDoors is the unchecked line of the Go tables in a project with no door manifest.
const noDoors = "no doors: no module.yaml of this project declares one"

// place gives path:line of pos in f.
func (f *file) place(pos token.Pos) string {
	return fmt.Sprintf("%s:%d", f.path, f.line(pos))
}
