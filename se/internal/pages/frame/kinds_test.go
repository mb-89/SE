package frame

import (
	"errors"
	"os"
	"strings"
	"testing"

	sio "se/internal/io"
)

// What makes a page load from outside its file, by each way that HTML and CSS have, and what does not (F6).
// serves: F59.a, IF4.c
func TestEachWayOutOfAPage(t *testing.T) {
	for tag, want := range map[string]string{
		`<video poster=" a.png ">`: "a.png", `<object data="a.pdf">`: "a.pdf", `<body background="a.png">`: "a.png", `<svg><use xlink:href="a.svg#x"/></svg>`: "a.svg#x",
		`<svg><image href="a.png"/></svg>`: "a.png", `<style>@import 'a.css'; b{background:url('b.png')}</style>`: "b.png a.css", `<style>b{background:url( c.png )}</style>`: "c.png",
		`<img srcset="a.png, b.png 2x, data:image/png;base64,AA 3x,c.png">`: "a.png b.png c.png", `<img src="FILE:///a"><img src="ws://a"><img src="a b:c.png">`: "FILE:///a ws://a a b:c.png",
		`<a href="a.html" xlink:href="b">x</a><style>b{background:url(#a) url()}</style><p style="color:red" title="url(a.png)">url(a.png)</p><img src=""><img src="#a"><img src="blob:x">`: "",
	} {
		var got []string
		for _, l := range Offline([]byte(tag)) {
			_, u, _ := strings.Cut(l, "> loads ")
			got = append(got, u)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s loads %q; want %q", tag, got, want)
		}
	}
}

var errDoor = errors.New("the door is shut")

// shut is a runner that starts nothing, a files door that writes no manifest, and a value that no front matter can hold.
type shut struct{ sio.Files }

func (shut) Sealed(string, []string, string) (sio.Result, error) { return sio.Result{}, errDoor }

func (shut) MarshalYAML() (any, error) { return nil, errDoor }

func (s shut) Write(p string, b []byte, by string) error {
	if strings.HasSuffix(p, "manifest.md") {
		return errDoor
	}
	return s.Files.Write(p, b, by)
}

// A page that cannot be made whole is refused, and says why: nothing is left out of it in silence, and no page stays, also not that of
// before (F5, F11). Without a style folder, obs-html gets none.
// serves: IF4.c
func TestAPageIsMadeWholeOrNotAtAll(t *testing.T) {
	bad := map[string]any{"f": shut{}}
	obs := func(r *rig, res sio.Result) {
		r.fake.TeachProgram("obs-html", func([]string, string) sio.Result { return res })
	}
	for want, change := range map[string]func(r *rig, p *Page){
		errDoor.Error():                             func(r *rig, _ *Page) { r.f.Files = shut{r.f.Files} },
		errDoor.Error() + " ":                       func(r *rig, _ *Page) { r.f.Programs = func([]string) Runner { return shut{} } },
		"obs-html failed (exit 3): a word":          func(r *rig, _ *Page) { obs(r, sio.Result{Exit: 3, Stdout: " a word\n"}) },
		"obs-html wrote no page at":                 func(r *rig, _ *Page) { _ = os.Remove(r.f.Temp + "/page.html"); obs(r, sio.Result{}) },
		"has no view":                               func(_ *rig, p *Page) { p.Views = nil },
		`the page title "a\nb"`:                     func(_ *rig, p *Page) { p.Title = "a\nb" },
		`the title " " of note cockpit`:             func(_ *rig, p *Page) { p.Views[0].Title = " " },
		"note item-a: front-matter field f: ":       func(_ *rig, p *Page) { p.Views[0].Items[0].Fields = bad },
		"note u: front-matter field f: ":            func(_ *rig, p *Page) { p.Views[0].Unlisted = []Note{{Slug: "u", Title: "U", Fields: bad}} },
		`the file "a/./b" cannot go into the vault`: func(_ *rig, p *Page) { p.Files = map[string]string{"a/./b": "x"} },
	} {
		r, p := newRig(t), page()
		out := r.f.Temp + "/page.html"
		_ = os.WriteFile(out, []byte("old"), 0o600)
		change(r, &p)
		err := r.f.Build(p, out)
		if left, _ := os.ReadDir(r.f.Temp); err == nil || !strings.Contains(err.Error(), strings.TrimSpace(want)) || strings.HasPrefix(want, "obs") && len(left) > 0 {
			t.Errorf("%v; want %q; left %v", err, want, left)
		}
	}
	r := newRig(t)
	r.f.Style = ""
	r.fake.TeachProgram("obs-html", func(args []string, _ string) sio.Result {
		_ = os.WriteFile(args[1], []byte(goodPage), 0o600)
		return sio.Result{Exit: len(args) - 2}
	})
	if _, err := r.build(t); err != nil {
		t.Error(err)
	}
	note := Note{Slug: "n", Title: "Nu", Fields: map[string]any{"b": 1, "a": "x: y", "d": nil, "c": []string{"z"}}, Body: "\nText.\n\n"}
	if got := vault(t, Page{Title: "T", Views: []View{{Note: note}}})["n.md"]; got != "---\ntitle: Nu\na: 'x: y'\nb: 1\nc:\n    - z\nd: null\n---\n\n# Nu\n\nText.\n" {
		t.Errorf("a note, its fields in their order:\n%s", got)
	}
}
