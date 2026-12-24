package index

import (
	"encoding/json"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"se/internal/items"
	"se/internal/keep"
)

// Each page of this repository gives the same items, fields and headings with the line ends of Windows and with a mark of the byte order.
func TestEveryPageReadsTheSameOnWindows(t *testing.T) {
	n := 0
	err := fs.WalkDir(os.DirFS("../../../.."), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && slices.Contains([]string{".git", ".se", "node_modules"}, d.Name()) {
			return fs.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		b, err := os.ReadFile("../../../../" + p)
		if err != nil {
			return err
		}
		n++
		said := func(text string) string {
			e := items.Parse(p, []byte(text))
			j, _ := json.Marshal([]any{e.Fields, e.Body, items.Uncoded(e.Body), items.Definitions(p, []byte(text))})
			return string(j)
		}
		page := keep.LF(string(b))
		want := said(page)
		if said(strings.ReplaceAll(page, "\n", "\r\n")) != want || said(keep.BOM+page) != want {
			t.Errorf("%s reads as another page", p)
		}
		return nil
	})
	if err != nil || n < 100 {
		t.Fatalf("%d pages, %v", n, err)
	}
}
