package data

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/pages/frame"
)

var errDoor = errors.New("the door is shut")

// shut is a rule and a Git that fail.
type shut struct{ HoldsAll }

func (shut) Holds(frame.Page, map[string]string) (frame.Page, error) { return frame.Page{}, errDoor }
func (shut) Exclude(string) error                                    { return errDoor }

// Whatever fails on the way to a snapshot is said, and no file is written; a page that cannot be made is not in the list (D11).
//
// serves: F59.a, IF4.c
func TestASnapshotThatFailsIsSaid(t *testing.T) {
	draw := func(p *Page, b string, err error) {
		p.Kind, p.Bytes = Ready, func(Ask, map[string]string) ([]byte, error) { return []byte(b), err }
	}
	good := Page{Name: "p", Kind: Vault, Content: threeNotes, Rule: HoldsAll{}}
	for name, change := range map[string]func(p *Page, d *Doors){
		"the content": func(p *Page, _ *Doors) { p.Content = func(Ask) (frame.Page, error) { return frame.Page{}, errDoor } },
		"the rule":    func(p *Page, _ *Doors) { p.Rule = shut{} },
		"the drawing": func(p *Page, _ *Doors) { draw(p, "", errDoor) },
		"the build":   func(_ *Page, d *Doors) { d.Build = func(frame.Page) ([]byte, error) { return nil, errDoor } },
		"Git":         func(_ *Page, d *Doors) { d.VCS = shut{} },
		"the write":   func(_ *Page, d *Doors) { d.Write = func(string, []byte) error { return errDoor } },
		"p loads from outside its file: <img src> loads a.png; <img src> loads b.png": func(p *Page, _ *Doors) { draw(p, `<img src="a.png"><img src="b.png">`, nil) },
	} {
		w := newWorld(t)
		p, d := good, w.doors()
		change(&p, &d)
		must(t, w.list.Register(p))
		ms, err := (&Module{List: w.list, Snap: d}).Snapshot(&msg.Request{Kind: SnapshotName, Args: map[string]any{"page": "p"}})
		if err == nil || !errors.Is(err, errDoor) && !strings.Contains(err.Error(), name) || ms != nil || len(w.files) != 0 {
			t.Errorf("%s fails: %v %v, files %v", name, ms, err, w.reviewFiles())
		}
	}
	l := &List{}
	must(t, l.Register(good))
	for _, p := range []Page{{Kind: Vault, Content: threeNotes}, good, {Name: "q", Kind: Vault}, {Name: "q", Kind: Ready}, {Name: "q", Content: threeNotes}} {
		if err := l.Register(p); err == nil || !slices.Equal(l.Names(), []string{"p"}) {
			t.Errorf("%+v is in the list: %v", p, err)
		}
	}
}

// The file of a page is the page as it was drawn, whole, with the marker in its head, its line at the end of what is read, and the
// dictation. Two pages of one time have two files, and each is drawn for the workspace and the choices of the ask.
//
// serves: F59.a, IF4.g
func TestAFileIsThePageWithItsMarker(t *testing.T) {
	const meta = `<meta name="se-snapshot" content="page=docs/a.md; rule=holds-all; id=ID; made=2026-12-14T09:00:00Z">`
	const line, script = "<p class=\"marker\">Static snapshot of docs/a.md, 2026-12-14 09:00 UTC</p>\n", "<script id=\"se-dictate\">\n</script>\n"
	for page, want := range map[string]string{
		"<!doctype html><HEAD lang=en><b></HEAD><body><main>x</main></body>": "<!doctype html><HEAD lang=en>" + meta + "<b></HEAD><body><main>x" + line + "</main>" + script + "</body>",
		"x": meta + "x" + line + script,
	} {
		w := newWorld(t)
		must(t, w.list.Register(Page{Name: "docs/a.md", Kind: Ready, Rule: HoldsAll{}, Bytes: func(a Ask, c map[string]string) ([]byte, error) {
			return []byte(a.Workspace[len("ws"):] + page + c["more"]), nil
		}}))
		m := &Module{List: w.list, Workspace: "ws", Snap: w.doors()}
		link := func(choices string) string {
			ms, err := m.Snapshot(&msg.Request{Kind: SnapshotName, Args: map[string]any{"page": "docs/a.md", "choices": choices}})
			return answer(t, ms, err).Link
		}
		first := link("")
		id := strings.TrimSuffix(strings.TrimPrefix(first, "review/docs-a-"), ".html")
		if file := strings.Replace(string(w.files[first]), dictation, "", 1); file != strings.Replace(want, "id=ID", "id="+id, 1) || !strings.HasPrefix(id, "20261214T090000Z-") {
			t.Errorf("%s: %s\n%s\nwant %s", page, first, file, want)
		}
		if link(" more = y ,") == first || len(w.files) != 2 {
			t.Errorf("another page of the same time: %v", w.reviewFiles())
		}
	}
	for _, choices := range []string{"more", "=y"} {
		if _, err := Choices(choices); err == nil {
			t.Errorf("the choice %q is taken", choices)
		}
	}
}
