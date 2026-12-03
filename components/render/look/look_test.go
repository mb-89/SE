package look

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	goruntime "runtime"
	"sort"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/runtime"
)

// element is a measured element of 100 by 20 px at the top left, with text of its own, which
// each case changes where it needs.
func element(name string, parent int, change func(*Element)) Element {
	e := Element{Name: name, Parent: parent, Right: 100, Bottom: 20, Text: true,
		ScrollWidth: 100, ScrollHeight: 20, ClientWidth: 100, ClientHeight: 20}
	if change != nil {
		change(&e)
	}
	return e
}

// chapter is a measured chapter with one fine paragraph, text and no media, as wide as a phone.
func chapter(name string, change func(*Chapter)) Chapter {
	c := Chapter{Name: name, Text: 10, Height: 100, ScrollWidth: 390,
		Elements: []Element{element(`p "Fine"`, -1, nil)}}
	if change != nil {
		change(&c)
	}
	return c
}

func view(chapters []Chapter, name string, width int) View {
	return View{Name: name, Width: width, Height: 844, Theme: "light", Chapters: chapters}
}

func phone(chapters ...Chapter) View { return view(chapters, "phone-light", 390) }

func withElements(elements ...Element) func(*Chapter) {
	return func(c *Chapter) { c.Elements = elements }
}

func expect(t *testing.T, got []string, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got == nil {
		got = []string{}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestACleanPageHasNoFindings(t *testing.T) {
	expect(t, Judge([]View{phone(chapter("one", nil))}, nil))
}

func TestAnElementPastTheViewportIsOneFindingForItsOutermostBox(t *testing.T) {
	elements := withElements(element("section", -1, nil),
		element("div.wide", 0, func(e *Element) { e.Right = 900 }),
		element("span", 1, func(e *Element) { e.Right = 890 }))
	expect(t, Judge([]View{phone(chapter("one", elements))}, nil),
		"look: one (phone-light): div.wide: overflow: reaches past the viewport")
}

func TestOverflowInsideAContainerThatScrollsSidewaysIsNone(t *testing.T) {
	elements := withElements(element("div.table", -1, func(e *Element) { e.Right = 390 }),
		element("table", 0, func(e *Element) { e.Right = 900; e.Scroller = true }))
	expect(t, Judge([]View{phone(chapter("one", elements))}, nil))
}

func TestAPageWiderThanItsViewportWithoutAnElementToBlameScrollsSideways(t *testing.T) {
	wide := chapter("one", func(c *Chapter) { c.ScrollWidth = 500 })
	expect(t, Judge([]View{phone(wide, chapter("two", nil))}, nil),
		"look: page (phone-light): page: overflow: the page scrolls sideways")
}

func TestTextABoxClipsIsCutOffButAVisuallyHiddenLabelIsNot(t *testing.T) {
	elements := withElements(
		element("p.title", -1, func(e *Element) { e.ClipX = true; e.ScrollWidth = 180 }),
		element("div.box", -1, func(e *Element) { e.ClipY = true; e.Text = false; e.ScrollHeight = 60 }),
		element("span", 1, func(e *Element) { e.Top, e.Bottom = 40, 60 }),
		element("span.sr-only", -1, func(e *Element) {
			e.Top, e.Bottom, e.ClipX, e.ClipY = 70, 71, true, true
			e.ScrollWidth, e.ScrollHeight, e.ClientWidth, e.ClientHeight = 80, 20, 1, 1
		}))
	expect(t, Judge([]View{phone(chapter("one", elements))}, nil),
		"look: one (phone-light): p.title: cut off: part of its text is hidden sideways",
		"look: one (phone-light): div.box: cut off: part of its text is hidden below")
}

func TestTextBoxesThatCoverEachOtherOverlapButNestedOnesDoNot(t *testing.T) {
	elements := withElements(element("p.a", -1, nil),
		element("strong", 0, func(e *Element) { e.Right, e.Bottom = 40, 8 }),
		element("p.b", -1, func(e *Element) { e.Top, e.Bottom = 10, 30 }),
		element("p.c", -1, func(e *Element) { e.Top, e.Bottom = 29, 40 }))
	expect(t, Judge([]View{phone(chapter("one", elements))}, nil),
		"look: one (phone-light): p.a: overlap: covers p.b")
}

func TestAnEmptyChapterAndEmptyFiguresAreNamed(t *testing.T) {
	blank := chapter("blank", func(c *Chapter) { c.Elements, c.Text = []Element{}, 0 })
	figures := chapter("one", func(c *Chapter) {
		c.Figures = []Figure{
			{Name: "figure#flat", Width: 300, Height: 0},
			{Name: "figure#bare", Width: 300, Height: 50},
			{Name: "img", Width: 300, Height: 50, Media: 1, Broken: true},
			{Name: "figure#chart", Width: 300, Height: 50, Media: 1},
		}
	})
	expect(t, Judge([]View{phone(blank, figures)}, nil),
		"look: blank (phone-light): chapter: empty: no text and no media",
		"look: one (phone-light): figure#flat: empty: the figure has no size",
		"look: one (phone-light): figure#bare: empty: nothing in the figure",
		"look: one (phone-light): img: empty: an image did not load")
}

func TestScriptErrorsAndUndeclaredCapabilitiesNameTheirChapter(t *testing.T) {
	v := phone(chapter("one", nil))
	v.Errors = []Error{{Message: "Error: planted", Chapter: "page"}}
	v.Requests = []Asked{{Capability: "downloads", Chapter: "page"}, {Capability: "artifact", Chapter: "one"}}
	expect(t, Judge([]View{v}, []string{"artifact"}),
		"look: page (phone-light): script: script error: Error: planted",
		"look: page (phone-light): claude.use: capability: asks for `downloads`, which the page does not "+
			"declare (--capabilities)")
}

func TestAFindingInSeveralViewsIsOneLineNamingThem(t *testing.T) {
	wide := func() Chapter {
		return chapter("one", withElements(element("div.wide", -1, func(e *Element) { e.Right = 900 })))
	}
	views := []View{view([]Chapter{wide()}, "phone-light", 390), view([]Chapter{wide()}, "phone-dark", 390),
		view([]Chapter{wide()}, "desktop-light", 1280)}
	expect(t, Judge(views, nil), "look: one (phone-light, phone-dark): div.wide: overflow: reaches past the viewport")
	expect(t, Judge(views[:2], nil), "look: one (every view): div.wide: overflow: reaches past the viewport")
}

func TestTheViewsAreAPhoneAndADesktopEachLightThenDark(t *testing.T) {
	want := []ViewSpec{{"phone-light", 390, 844, "light"}, {"phone-dark", 390, 844, "dark"},
		{"desktop-light", 1280, 800, "light"}, {"desktop-dark", 1280, 800, "dark"}}
	if !reflect.DeepEqual(Views, want) {
		t.Fatalf("Views = %v, want %v", Views, want)
	}
}

func builtPage(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "page.html")
	if err := os.WriteFile(path, []byte("<p>Hi</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, entry := range entries {
		out = append(out, entry.Name())
	}
	sort.Strings(out)
	return out
}

// nowhere makes every place findChromium looks empty for the test.
func nowhere(t *testing.T) {
	t.Helper()
	t.Setenv(Executable, "")
	t.Setenv("PLAYWRIGHT_BROWSERS_PATH", "")
	t.Setenv("PATH", t.TempDir())
	roots := playwrightRoots
	playwrightRoots = func() []string { return nil }
	t.Cleanup(func() { playwrightRoots = roots })
}

func TestWithoutChromiumLookSaysSoInOneLineAndPasses(t *testing.T) {
	_, path := builtPage(t)
	nowhere(t)
	var out, errs bytes.Buffer
	code := Look(context.Background(), path, nil, "", Chromium, &out, &errs)
	if code != 0 || out.String() != "look: skipped, no Chromium browser is installed (set SE_CHROMIUM to one)\n" ||
		errs.String() != "" {
		t.Fatalf("Look = %d, %q, %q", code, out.String(), errs.String())
	}
}

func TestAChromiumNamedThatIsNoFileIsASkip(t *testing.T) {
	nowhere(t)
	missing := filepath.Join(t.TempDir(), "chrome")
	t.Setenv(Executable, missing)
	if exe, skip := findChromium(); exe != "" || skip != "SE_CHROMIUM names "+missing+", which is no file" {
		t.Fatalf("findChromium = %q, %q", exe, skip)
	}
}

// Of Playwright's installs, the newest full Chromium comes first, ahead of a headless shell; and a
// Chromium on PATH serves where Playwright has none.
func TestChromiumIsFoundInPlaywrightsInstallsThenOnPath(t *testing.T) {
	nowhere(t)
	root := t.TempDir()
	t.Setenv("PLAYWRIGHT_BROWSERS_PATH", root)
	plant := func(parts ...string) string {
		path := filepath.Join(append([]string{root}, parts...)...)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	shell := plant("chromium_headless_shell-1200", "chrome-headless-shell-linux64", "chrome-headless-shell")
	if exe, _ := findChromium(); exe != shell {
		t.Fatalf("findChromium = %q, want the headless shell %q", exe, shell)
	}
	plant("chromium-1100", "chrome-linux", "chrome")
	newest := plant("chromium-1200", "chrome-linux64", "chrome")
	if exe, _ := findChromium(); exe != newest {
		t.Fatalf("findChromium = %q, want %q", exe, newest)
	}
	t.Setenv("PLAYWRIGHT_BROWSERS_PATH", "")
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	onPath := filepath.Join(bin, "chromium")
	if goruntime.GOOS == "windows" {
		onPath += ".exe" // a search of PATH on Windows finds only a name with an executable extension
	}
	if err := os.WriteFile(onPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if exe, _ := findChromium(); exe != onPath {
		t.Fatalf("findChromium = %q, want %q", exe, onPath)
	}
}

func TestASkippedLookWritesNoShots(t *testing.T) {
	dir, path := builtPage(t)
	browser := func(context.Context, Request) (Measured, error) {
		return Measured{Skip: "no Chromium browser is installed"}, nil
	}
	var out, errs bytes.Buffer
	code := Look(context.Background(), path, nil, "", browser, &out, &errs)
	if code != 0 || out.String() != "look: skipped, no Chromium browser is installed\n" {
		t.Fatalf("Look = %d, %q, %q", code, out.String(), errs.String())
	}
	if got := names(t, dir); !reflect.DeepEqual(got, []string{"page.html"}) {
		t.Fatalf("the folder holds %v", got)
	}
}

func TestAMissingPageIsASetupError(t *testing.T) {
	browser := func(context.Context, Request) (Measured, error) {
		t.Fatal("the browser runs for a missing page")
		return Measured{}, nil
	}
	var out, errs bytes.Buffer
	if code := Look(context.Background(), filepath.Join(t.TempDir(), "none.html"), nil, "", browser, &out,
		&errs); code != 2 {
		t.Fatalf("Look = %d", code)
	}
	if !strings.Contains(errs.String(), "is no built page") {
		t.Fatalf("stderr %q", errs.String())
	}
}

func TestAFailingBrowserIsASetupError(t *testing.T) {
	_, path := builtPage(t)
	browser := func(context.Context, Request) (Measured, error) {
		return Measured{}, os.ErrDeadlineExceeded
	}
	var out, errs bytes.Buffer
	if code := Look(context.Background(), path, nil, "", browser, &out, &errs); code != 2 ||
		errs.String() != "look: the browser failed: "+os.ErrDeadlineExceeded.Error()+"\n" {
		t.Fatalf("Look = %d, %q", code, errs.String())
	}
}

// The request names the page by its file URL, every view, the declared capabilities and the shots
// folder, which Look makes before the browser runs.
func TestTheRequestNamesThePageTheViewsAndTheShots(t *testing.T) {
	dir, path := builtPage(t)
	shots := filepath.Join(dir, "shots")
	var got Request
	browser := func(_ context.Context, r Request) (Measured, error) {
		got = r
		if _, err := os.Stat(r.Shots); err != nil {
			t.Fatalf("the shots folder is not there: %v", err)
		}
		return Measured{Views: []View{phone(chapter("one", nil))}}, nil
	}
	var out, errs bytes.Buffer
	if code := Look(context.Background(), path, []string{"artifact"}, shots, browser, &out, &errs); code != 0 {
		t.Fatalf("Look = %d, %q", code, errs.String())
	}
	want := Request{URL: fileURL(path), Views: Views, Declared: []string{"artifact"}, Shots: shots}
	if !reflect.DeepEqual(got, want) || !strings.HasPrefix(got.URL, "file:///") {
		t.Fatalf("request %+v, want %+v", got, want)
	}
	if out.String() != "look: no findings in page.html, 1 chapter(s) at phone-light\n" {
		t.Fatalf("stdout %q", out.String())
	}
}

func exception(description, value string) *runtime.ExceptionDetails {
	e := &runtime.RemoteObject{Type: "object", Description: description}
	if value != "" {
		e = &runtime.RemoteObject{Type: "string", Value: []byte(value)}
	}
	return &runtime.ExceptionDetails{Text: "Uncaught", Exception: e}
}

func TestAnExceptionsMessageIsPlaywrightsPageError(t *testing.T) {
	for _, c := range []struct{ description, value, want string }{
		{"Error: planted\n    at file:///page.html:7:15", "", "planted"},
		{"TypeError: x is not a function\n    at f (a.js:1:1)", "", "x is not a function"},
		{"", `"thrown text"`, "thrown text"},
		{"", "42", "42"},
	} {
		got := exceptionMessage(exception(c.description, c.value))
		if got != c.want {
			t.Errorf("exceptionMessage(%q, %q) = %q, want %q", c.description, c.value, got, c.want)
		}
	}
}
