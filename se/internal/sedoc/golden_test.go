package sedoc

import (
	"html"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/std"
)

var (
	matrixTable = regexp.MustCompile(`(?s)<table class="pugh-matrix">(.*?)</table>`)
	rowTag      = regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)
	cellTag     = regexp.MustCompile(`(?s)<t[hd][^>]*>(.*?)</t[hd]>`)
	suggestion  = regexp.MustCompile(`(?s)<p class="pugh-suggestion">(.*?)</p>`)
)

// matrixOf gives the parts of a page that the golden test compares (D14): each row of the matrix table, the header
// first, as its cells' texts, and the suggestion line.
func matrixOf(page string) ([]string, string) {
	m := matrixTable.FindStringSubmatch(page)
	if m == nil {
		return nil, ""
	}
	var rows []string
	for _, r := range rowTag.FindAllStringSubmatch(m[1], -1) {
		var cells []string
		for _, c := range cellTag.FindAllStringSubmatch(r[1], -1) {
			cells = append(cells, html.UnescapeString(strings.TrimSpace(c[1])))
		}
		rows = append(rows, strings.Join(cells, " | "))
	}
	s := ""
	if x := suggestion.FindStringSubmatch(page); x != nil {
		s = html.UnescapeString(strings.TrimSpace(x[1]))
	}
	return rows, s
}

// T7 (SET1.1, card): the rendered first example matches the matrix of the stand-in mock: the header, each row's
// cells and the suggestion line (D14).
func TestGoldenPugh(t *testing.T) {
	tp := pugh(t)
	mock, err := fs.ReadFile(std.FS, "pugh/mock.html")
	if err != nil {
		t.Fatal(err)
	}
	page, cov, err := tp.Render(Doc{Template: tp.Ref(), ID: "transport", State: Complete, Instance: tp.Valid["transport.json"]})
	if err != nil {
		t.Fatal(err)
	}
	wantRows, wantS := matrixOf(string(mock))
	gotRows, gotS := matrixOf(string(page))
	if len(wantRows) != 5 || wantS == "" {
		t.Fatalf("the mock has %d rows and the suggestion %q", len(wantRows), wantS)
	}
	if !slices.Equal(gotRows, wantRows) {
		t.Errorf("rows:\n%s\nwant\n%s", strings.Join(gotRows, "\n"), strings.Join(wantRows, "\n"))
	}
	if gotS != wantS {
		t.Errorf("suggestion %q; want %q", gotS, wantS)
	}
	if len(cov) != 0 {
		t.Errorf("the page does not show %v", cov)
	}
}
