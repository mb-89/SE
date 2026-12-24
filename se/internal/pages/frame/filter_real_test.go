package frame

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/testkit/filtertable"
	"se/internal/testkit/real"
)

// filterPage is a page with one table of the items: a base fence, and a note for each row.
func filterPage(its []filtertable.Item) Page {
	var rows []string
	var notes []Note
	for _, it := range its {
		n := Note{Slug: strings.ToLower(it.ID), Title: fmt.Sprint(it.Fields["title"]), Fields: maps.Clone(it.Fields)}
		delete(n.Fields, "title")
		first, rest, _ := strings.Cut(it.Text, "\n\n")
		var b strings.Builder
		b.WriteString("> [!bluf]\n> " + first + "\n\n^lead\n\n## Fields\n\n")
		for _, k := range slices.Sorted(maps.Keys(n.Fields)) {
			fmt.Fprintf(&b, "- **%s:** %v\n", k, n.Fields[k])
		}
		n.Body = b.String() + "\n## Text\n\n" + rest + "\n"
		rows, notes = append(rows, fmt.Sprintf("file.name == %q", n.Slug)), append(notes, n)
	}
	table, _ := json.Marshal(map[string]any{ // JSON is YAML too; texts and lists always have one
		"filters":    map[string]any{"or": rows},
		"properties": map[string]any{"title": map[string]any{"displayName": "Title"}},
		"views": []any{map[string]any{"type": "table", "name": "Work", "order": []string{"title", "state", "owner"},
			"obsHtml": map[string]any{"detailFields": []string{}}}},
	})
	return Page{Title: "Work", Views: []View{{Unlisted: notes,
		Note: Note{Slug: "queue", Title: "Queue", Body: "```base\n" + string(table) + "\n```\n"}}}}
}

// The frame takes the page of the filters; the real test below opens it.
func TestTheFrameTakesTheFilterPage(t *testing.T) {
	its := filtertable.Read(t).Items
	p := filterPage(its)
	if len(its) == 0 || len(p.Views[0].Unlisted) != len(its) {
		t.Fatalf("%d notes for %d items", len(p.Views[0].Unlisted), len(its))
	}
	vault(t, p)
}

// PG5 (IF4.e): each filter of the one table leaves the same items on a page as in the shell and in a session.
// TestOneFilterLanguage of internal/items/filter gives the table to SE's own filter.
func TestRealOneFilterLanguage(t *testing.T) {
	real.Obs(t, "node")
	f, table := realFrame(t), filtertable.Read(t)
	page := filepath.Join(t.TempDir(), "page.html")
	if err := f.Build(filterPage(table.Items), page); err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, x := range table.Cases {
		texts = append(texts, x.Filter)
	}
	b, err := json.Marshal(texts)
	if err != nil {
		t.Fatal(err)
	}
	typed := filepath.Join(t.TempDir(), "filters.json")
	if err := os.WriteFile(typed, b, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", filepath.Join("testdata", "filter.cjs"), page, typed)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err = cmd.Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	var got struct {
		Out []struct {
			Refused bool
			Rows    []string
		}
		Errors []string
	}
	if err := json.Unmarshal(b, &got); err != nil || len(got.Out) != len(texts) || len(got.Errors) > 0 {
		t.Fatalf("%v, %d answers, %v", err, len(got.Out), got.Errors)
	}
	for i, x := range table.Cases {
		var want []string
		for _, id := range x.Finds {
			want = append(want, strings.ToLower(id))
		}
		switch g := got.Out[i]; {
		case g.Refused != x.Refused:
			t.Errorf("%q: refused %v; want %v", x.Filter, g.Refused, x.Refused)
		case !g.Refused && !slices.Equal(g.Rows, want):
			t.Errorf("%q leaves %v; want %v", x.Filter, g.Rows, want)
		}
	}
}
