package state

import (
	"io/fs"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"se/internal/keep"
)

// se: reads ../../../*.md ../../../stories ../../../use-cases ../../../requirements ../../../board-export ../../../prelim ../../../docs ../../../ch?

// Every page of this repository, taken as the list of the documents: a step run three times gives the file of one run, no line of the page
// goes but SE's own for a document that is gone, and the front matter reads the same with the line ends of Windows and a mark of the byte order.
func TestEveryPageOutlivesAStep(t *testing.T) {
	x, tree, _ := project(t, "work")
	for _, p := range []string{"docs/need.md", "docs/other.md"} {
		_ = tree.Seed(p, []byte("x"))
	}
	step := Step{ID: "need", Name: "Need and checks", Owns: []string{"docs/need.md"}}
	n := 0
	err := fs.WalkDir(os.DirFS("../../.."), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && slices.Contains([]string{".git", ".se", "node_modules"}, d.Name()) {
			return fs.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		b, err := os.ReadFile("../../../" + p)
		if err != nil {
			return err
		}
		n++
		page := keep.LF(string(b))
		keys, body := FrontMatter([]byte(page))
		for form, text := range map[string]string{"LF": page, "CRLF": strings.ReplaceAll(page, "\n", "\r\n"), "BOM": keep.BOM + page} {
			if k, b := FrontMatter([]byte(text)); !reflect.DeepEqual(k, keys) || len(keys) > 0 && b != body {
				t.Errorf("%s, %s: the front matter is %v; want %v", p, form, k, keys)
			}
			_ = tree.Seed(manifestPath, []byte(text))
			var runs []string
			for range 3 {
				if _, err := list(x, []Step{step}, step, nil); err != nil {
					t.Fatal(err)
				}
				b, _ := tree.Read(manifestPath)
				runs = append(runs, string(b))
			}
			if runs[2] != runs[0] || strings.Count(runs[0], "[[need|") != 1 && !strings.Contains(page, "[[need") {
				t.Errorf("%s, %s: three steps give another file than one", p, form)
			}
			var want, got []string
			for _, l := range strings.SplitAfter(text, "\n") {
				if s := strings.TrimSpace(l); s != "" && !bare.MatchString(strings.TrimRight(l, "\r\n")) {
					want = append(want, strings.TrimRight(l, "\r\n"))
				}
			}
			for _, l := range strings.SplitAfter(runs[0], "\n") {
				if s := strings.TrimSpace(l); s != "" && !bare.MatchString(strings.TrimRight(l, "\r\n")) {
					got = append(got, strings.TrimRight(l, "\r\n"))
				}
			}
			if !slices.Equal(want, got) {
				t.Errorf("%s, %s: a line of the page is gone or new", p, form)
			}
		}
		return nil
	})
	if err != nil || n < 100 {
		t.Fatalf("%d pages, %v", n, err)
	}
}
