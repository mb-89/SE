// Package filtertable holds the filter language as one table of cases (PG5, IF4.e), for the tests of each program that
// reads a filter: the shell and a session use SE's, a page uses that of obs-html.
package filtertable

import (
	_ "embed"
	"testing"

	"go.yaml.in/yaml/v3"
)

//go:embed language.yaml
var source string

// Template is the template of the items: internal/pages/view/testdata has it.
const Template = "work-package"

// Item is an item of the table.
type Item struct {
	ID     string
	Fields map[string]any
	Text   string
}

// Case is one filter with the IDs of the items that it finds, or Refused.
type Case struct {
	Filter  string
	Finds   []string
	Refused bool
}

// Table is the items and the cases.
type Table struct {
	Items []Item
	Cases []Case
}

// Read gives the table. Each item has its template and its ID among the fields, as its file has them.
func Read(t testing.TB) Table {
	t.Helper()
	var out Table
	if err := yaml.Unmarshal([]byte(source), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Items) == 0 || len(out.Cases) == 0 {
		t.Fatal("the table of the filter language is empty")
	}
	for _, it := range out.Items {
		it.Fields["id"], it.Fields["template"] = it.ID, Template
	}
	return out
}
