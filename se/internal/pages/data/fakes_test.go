package data

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/pages/frame"
)

// now is the fake clock's time in every test.
var now = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

// fakeGit is .git/info/exclude in memory.
type fakeGit struct{ lines []string }

func (g *fakeGit) Exclude(p string) error {
	if !slices.Contains(g.lines, p) {
		g.lines = append(g.lines, p)
	}
	return nil
}

// world is one workspace's doors in memory.
type world struct {
	list  *List
	files map[string][]byte // the files door: written outputs and readable files
	git   *fakeGit
	clock *clock.Fake
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{list: &List{}, files: map[string][]byte{}, git: &fakeGit{}, clock: clock.NewFake(now)}
	must(t, w.list.Register(Page{Name: "status", Kind: Vault, Content: threeNotes, Rule: HoldsAll{}}))
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// threeNotes is a page with one view and two items, each with a field.
func threeNotes(Ask) (frame.Page, error) {
	return frame.Page{Title: "Status", Views: []frame.View{{
		Note: frame.Note{Slug: "work", Title: "Work", Fields: map[string]any{"open": 2}, Body: "The work."},
		Items: []frame.Note{
			{Slug: "wp-12", Title: "WP-12", Fields: map[string]any{"state": "blessed"}, Body: "Twelve."},
			{Slug: "wp-14", Title: "WP-14", Fields: map[string]any{"state": "open"}, Body: "Fourteen."},
		}}}}, nil
}

func (w *world) doors() Doors {
	return Doors{Build: fakeBuild,
		Write: func(p string, b []byte) error { w.files[p] = b; return nil },
		VCS:   w.git, Clock: w.clock}
}

// fakeBuild stands for frame.Build: the vault's files, sorted, in one HTML file.
func fakeBuild(p frame.Page) ([]byte, error) {
	files, err := frame.Vault(p)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html><head><title>" + p.Title + "</title></head>\n<body>\n")
	for _, k := range slices.Sorted(maps.Keys(files)) {
		b.WriteString("<pre data-file=\"" + k + "\">" + files[k] + "</pre>\n")
	}
	b.WriteString("</body></html>\n")
	return []byte(b.String()), nil
}

// reviewFiles gives the paths written into review/.
func (w *world) reviewFiles() []string {
	var out []string
	for k := range w.files {
		if strings.HasPrefix(k, ReviewDir) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// errorsAs is errors.As, kept short for the table tests.
func errorsAs(err error, target any) bool { return errors.As(err, target) }
