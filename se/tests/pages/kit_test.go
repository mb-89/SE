package pages

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	sio "se/internal/io/port"
	"se/internal/io/programs"
)

// clean is the clean fixture page; fault puts text at one of its markers: head, band, main or script.
func clean(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/clean.html")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func fault(t *testing.T, marker, text string) []byte {
	t.Helper()
	page := clean(t)
	m := "<!--" + marker + "-->"
	if !strings.Contains(page, m) {
		t.Fatalf("the fixture has no marker %s", m)
	}
	return []byte(strings.Replace(page, m, text, 1))
}

// avail is the test hub's answer for the fixture: work/start is refused.
func avail(request string) (bool, string) {
	if request == "work/start" {
		return false, "No package is ready."
	}
	return true, ""
}

// one wants exactly one finding of the check, naming want; it prints all findings else.
func one(t *testing.T, fs []Finding, check, want string) {
	t.Helper()
	n := 0
	for _, f := range fs {
		if f.Check == check && strings.Contains(f.Where+" "+f.Msg, want) {
			n++
		}
	}
	if n != 1 || len(fs) != 1 {
		t.Errorf("got %q; want one %s finding naming %q", fs, check, want)
	}
}

func none(t *testing.T, fs []Finding) {
	t.Helper()
	if len(fs) != 0 {
		t.Errorf("a clean page: got %q; want no finding", fs)
	}
}

// cleanView is a planted snapshot view of a clean page at a width.
func cleanView(width int, theme string) View {
	w := float64(width)
	return View{Width: width, Theme: theme, HTML: "", DocWidth: w, WinWidth: w,
		Elements: []Element{
			{Where: "h1", Text: "Cockpit", Box: [4]float64{8, 40, 200, 37}, Scroll: [2]float64{200, 37}, Client: [2]float64{200, 37}, Font: 32},
			{Where: "button#send", Text: "Send", Box: [4]float64{8, 90, 60, 30}, Scroll: [2]float64{60, 30}, Client: [2]float64{60, 30}, Font: 16},
		},
		Page:     "file:///fixture/page.html",
		Requests: []string{"file:///fixture/page.html"},
	}
}

func cleanSnapshot(t *testing.T) Snapshot {
	t.Helper()
	html := clean(t)
	var s Snapshot
	for _, w := range []int{412, 1280} {
		for _, th := range []string{"light", "dark"} {
			v := cleanView(w, th)
			v.HTML = html
			s.Views = append(s.Views, v)
		}
	}
	return s
}

// at changes the first view of a snapshot (412 px light).
func at(s Snapshot, change func(v *View)) Snapshot {
	change(&s.Views[0])
	return s
}

// K-1, the card: a clipped label fails the kit and names the element.
func TestClippedLabelFails(t *testing.T) {
	none(t, Layout(cleanSnapshot(t), avail, nil))
	own := at(cleanSnapshot(t), func(v *View) {
		v.Elements = append(v.Elements, Element{Where: "p.label", Text: "A long label that is cut off",
			Box: [4]float64{8, 130, 80, 20}, Scroll: [2]float64{190, 20}, Client: [2]float64{80, 20}, Hides: [2]bool{true, false}, Font: 16})
	})
	one(t, Layout(own, avail, nil), "clipped", "p.label")
	parent := at(cleanSnapshot(t), func(v *View) {
		v.Elements = append(v.Elements, Element{Where: "span.tag", Text: "Waiting for the person",
			Box: [4]float64{300, 130, 150, 20}, Scroll: [2]float64{150, 20}, Client: [2]float64{150, 20},
			Clip: []float64{0, 120, 360, 40}, Font: 16})
	})
	one(t, Layout(parent, avail, nil), "clipped", "span.tag")
}

// K-2, the card: a page wider than the window fails, at phone and at desktop width.
func TestOverflowFails(t *testing.T) {
	s := at(cleanSnapshot(t), func(v *View) { v.DocWidth = 900 })
	one(t, Layout(s, avail, nil), "overflow", "412px light")
	s = cleanSnapshot(t)
	s.Views[3].DocWidth = 1500
	one(t, Layout(s, avail, nil), "overflow", "1280px dark")
}

// K-3, the card: an action that SE would refuse fails while it is enabled, in the file (stage 1) and in the drawn
// page (stage 2, when a script enabled it).
func TestEnabledUnavailableActionFails(t *testing.T) {
	none(t, Static([]byte(clean(t)), avail))
	enabled := strings.Replace(clean(t), `data-se-action="work/start" disabled`, `data-se-action="work/start"`, 1)
	one(t, Static([]byte(enabled), avail), "unavailable", "work/start")
	noWhy := strings.Replace(clean(t), ` title="No package is ready."`, "", 1)
	one(t, Static([]byte(noWhy), avail), "unavailable", "button#start")
	drawn := at(cleanSnapshot(t), func(v *View) { v.HTML = enabled })
	one(t, Layout(drawn, avail, nil), "unavailable", "work/start")
}

// K-4: after a refusal, the page shows its cause, expectation and remedy; a missing remedy fails.
func TestRefusalMustShow(t *testing.T) {
	r := []Refusal{{Request: "answers/submit", Cause: "The answer is stale.", Expectation: "An answer to the current item.", Remedy: "Reload the page."}}
	s := cleanSnapshot(t)
	s.Refusals = []Shown{{Request: "answers/submit", Clicked: true, Text: "Cockpit The answer is stale. An answer to the current item. Reload the page."}}
	none(t, Layout(s, avail, r))
	s.Refusals[0].Text = "Cockpit The answer is stale. An answer to the current item."
	one(t, Layout(s, avail, r), "refusal", "Reload the page.")
	s.Refusals = []Shown{{Request: "answers/submit", Clicked: false}}
	one(t, Layout(s, avail, r), "refusal", "answers/submit")
	s.Refusals = nil
	one(t, Layout(s, avail, r), "refusal", "answers/submit")
}

// K-5: a load from outside fails, in the markup (stage 1) and in the browser's requests (stage 2).
func TestOutsideRequestFails(t *testing.T) {
	one(t, Static(fault(t, "main", `<img src="https://cdn.example/x.png" alt="x">`), avail), "offline", "https://cdn.example/x.png")
	s := at(cleanSnapshot(t), func(v *View) {
		v.Requests = append(v.Requests, "data:image/png;base64,AA", "https://fonts.example/f.woff2")
	})
	one(t, Layout(s, avail, nil), "requests", "https://fonts.example/f.woff2")
}

// K-6: the band shows Home, the breadcrumbs, the tabs and the menu only. A hidden element is fine.
func TestBandHoldsOnlyItsParts(t *testing.T) {
	one(t, Static(fault(t, "band", `<span class="build">Build 42</span>`), avail), "band", "span.build")
	none(t, Static(fault(t, "band", `<span class="build" hidden>Build 42</span>`), avail))
	none(t, Static(fault(t, "band", `<span class="build" style="display: none">Build 42</span>`), avail))
	none(t, Static(fault(t, "band", `<span class="live-status">Live</span>`), avail)) // hidden by the page's CSS rule
	one(t, Static(fault(t, "band", `<div><button aria-label="Reconnect">R</button></div>`), avail), "band", "Reconnect")
	drawn := at(cleanSnapshot(t), func(v *View) {
		v.HTML = string(fault(t, "band", `<span class="title">SE cockpit</span><span class="note" data-se-kit-hidden>x</span>`))
	})
	one(t, Layout(drawn, avail, nil), "band", "span.title")
}

// K-7: the actions with their request names; a form without one fails.
func TestActionsFound(t *testing.T) {
	got := Actions([]byte(clean(t)))
	want := []Action{
		{Request: "answers/submit", Label: "Send", Where: "button#send"},
		{Request: "work/start", Label: "Start", Where: "button#start", Disabled: true, Why: "No package is ready."},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v; want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("action %d: got %+v; want %+v", i, got[i], want[i])
		}
	}
	form := `<form id="f" data-se-action="answers/submit"><button>Send it</button></form>`
	if a := Actions(fault(t, "main", form)); len(a) != 3 || a[2].Request != "answers/submit" || a[2].Label != "Send it" {
		t.Errorf("a button in a marked form: got %+v", a)
	}
	none(t, Static(fault(t, "main", form), avail))
	one(t, Static(fault(t, "main", `<form id="f"><button>Send it</button></form>`), avail), "actions", "form#f")
	one(t, Static(fault(t, "main", `<button formaction="/x">Go</button>`), avail), "actions", "formaction")
	one(t, Static(fault(t, "main", `<button data-se-action="Submit answers">Go</button>`), avail), "actions", "Submit answers")
}

// K-8: each static fixture gives one finding of its check.
func TestStaticRules(t *testing.T) {
	none(t, Static([]byte(clean(t)), avail))
	none(t, Static(fault(t, "main", `<input type="file" hidden><button hidden></button>`), avail)) // not shown: needs no name
	for _, c := range []struct {
		name, check, want string
		page              []byte
	}{
		{"no label", "labels", "button#x", fault(t, "main", `<button id="x"></button>`)},
		{"no label of an input", "labels", "input#y", fault(t, "main", `<input id="y">`)},
		{"no viewport", "viewport", "width=device-width", []byte(strings.Replace(clean(t), `<meta name="viewport" content="width=device-width, initial-scale=1">`, "", 1))},
		{"locked zoom", "viewport", "user-scalable", []byte(strings.Replace(clean(t), `initial-scale=1"`, `initial-scale=1, user-scalable=no"`, 1))},
		{"small maximum scale", "viewport", "maximum-scale", []byte(strings.Replace(clean(t), `initial-scale=1"`, `initial-scale=1, maximum-scale=1"`, 1))},
		{"iframe", "forbidden", "iframe", fault(t, "main", `<iframe title="x"></iframe>`)},
		{"javascript address", "forbidden", "javascript:", fault(t, "main", `<a href="javascript:go()">Go</a>`)},
		{"handler attribute", "forbidden", "onclick", fault(t, "main", `<p onclick="go()">Go</p>`)},
		{"refresh", "forbidden", "refresh", fault(t, "head", `<meta http-equiv="refresh" content="5">`)},
		{"no lang", "parse", "lang", []byte(strings.Replace(clean(t), `<html lang="en">`, `<html>`, 1))},
		{"no title", "parse", "title", []byte(strings.Replace(clean(t), `<title>Page test kit fixture</title>`, "", 1))},
	} {
		t.Run(c.name, func(t *testing.T) { one(t, Static(c.page, avail), c.check, c.want) })
	}
}

// K-9: stage 2 runs only when stage 1 found nothing; it runs node sealed, once, with the page and the refusals.
func TestStage2OnlyAfterStage1(t *testing.T) {
	f := programs.NewFake()
	var calls []string
	snap := at(cleanSnapshot(t), func(v *View) { v.DocWidth = 700 })
	f.TeachProgram("node", func(args []string, stdin string) sio.Result {
		calls = append(calls, strings.Join(args, " "))
		if !f.InSealed() {
			t.Error("node ran unsealed")
		}
		for _, want := range []string{`"page":"/fixture/page.html"`, `"widths":[412,1280]`, `"themes":["light","dark"]`, `"request":"answers/submit"`, "chromium.launch"} {
			if !strings.Contains(stdin, want) {
				t.Errorf("the script lacks %s", want)
			}
		}
		b, _ := json.Marshal(snap)
		return sio.Result{Stdout: string(b)}
	})
	k := Kit{Programs: f}
	refusals := []Refusal{{Request: "answers/submit", Cause: "c", Expectation: "e", Remedy: "r"}}
	r := k.Check("/fixture/page.html", fault(t, "main", `<button id="x"></button>`), avail, refusals)
	if r.Stage != 1 || len(r.Findings) != 1 || len(calls) != 0 {
		t.Errorf("a stage 1 fault: stage %d, findings %q, node runs %q; want stage 1, one finding, no run", r.Stage, r.Findings, calls)
	}
	r = k.Check("/fixture/page.html", []byte(clean(t)), avail, refusals)
	if r.Stage != 2 || len(calls) != 1 || calls[0] != "-" {
		t.Errorf("a clean page: stage %d, node runs %q; want stage 2 and one run of node -", r.Stage, calls)
	}
	var checks []string
	for _, f := range r.Findings {
		checks = append(checks, f.Check)
	}
	if strings.Join(checks, " ") != "overflow refusal" {
		t.Errorf("stage 2 findings %q; want overflow and refusal (the planted snapshot has no refusal shown)", r.Findings)
	}
	f.TeachProgram("node", func([]string, string) sio.Result {
		return sio.Result{Exit: 1, Stderr: "Cannot find module 'playwright'"}
	})
	r = k.Check("/fixture/page.html", []byte(clean(t)), avail, nil)
	if len(r.Findings) != 1 || r.Findings[0].Check != "browser" || !strings.Contains(r.Findings[0].Msg, "playwright") {
		t.Errorf("a failing browser: %q; want one browser finding with its message", r.Findings)
	}
}

// K-10: the report for a person names the HTML file first and never a screenshot.
func TestReportNamesTheHTML(t *testing.T) {
	f := programs.NewFake()
	f.TeachProgram("node", func([]string, string) sio.Result {
		b, _ := json.Marshal(at(cleanSnapshot(t), func(v *View) { v.DocWidth = 700 }))
		return sio.Result{Stdout: string(b)}
	})
	r := Kit{Programs: f, Shots: "/agent/shots"}.Check("/fixture/page.html", []byte(clean(t)), avail, nil)
	out := r.String()
	first, _, _ := strings.Cut(out, "\n")
	if first != "Review the HTML page: /fixture/page.html" {
		t.Errorf("first line %q; want the HTML page", first)
	}
	if strings.Contains(out, ".png") || strings.Contains(out, "/agent/shots") || !strings.Contains(out, "overflow") {
		t.Errorf("report:\n%s\nwant the findings and no screenshot", out)
	}
}

// K-11: shown text under 14 px fails (DEC-U45).
func TestSmallTextFails(t *testing.T) {
	s := at(cleanSnapshot(t), func(v *View) {
		v.Elements = append(v.Elements, Element{Where: "a.crumb", Text: "Item A", Box: [4]float64{8, 8, 40, 14},
			Scroll: [2]float64{40, 14}, Client: [2]float64{40, 14}, Font: 12.16})
	})
	one(t, Layout(s, avail, nil), "text size", "a.crumb")
}

// K-12: a console error fails.
func TestConsoleErrorFails(t *testing.T) {
	s := at(cleanSnapshot(t), func(v *View) { v.Errors = []string{"TypeError: x is null"} })
	one(t, Layout(s, avail, nil), "console", "x is null")
}
