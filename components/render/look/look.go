// Package look looks at a built page as its reader will: each chapter at phone and desktop width,
// light and dark.
//
// Reader: the agent that built a decision deck (`se render deck build`) or any other page for the person,
// before handing it over, and whoever changes this command. Nothing runs it by itself: it is
// opt-in, and a deck's build does not call it.
//
// `se render look PAGE [--capabilities NAME,...] [--shots DIR]` opens the built HTML PAGE in a
// headless Chromium, driven through chromedp (Chromium, the browser half), at each of Views,
// visits each chapter and prints one line per finding, then one summary line. A finding names the
// chapter, the views it showed in and the element:
//   - `overflow`: an element reaches past the viewport, so the page scrolls sideways (content in a
//     container that scrolls sideways on purpose is not one);
//   - `cut off`: an element hides part of its text (it clips its overflow, an ellipsis among them);
//   - `overlap`: two text elements cover each other;
//   - `empty`: a chapter with no text and no media, or a figure with no size, nothing in it or a
//     broken image;
//   - `script error`: an uncaught error on the page;
//   - `capability`: the page asked the Claude app's runtime (`claude.use`) for a capability that
//     --capabilities does not name, the ones the page is to be published with. The page runs
//     beside a stand-in runtime that grants only those, so it behaves as in the app; a request
//     only a click would make (a Send button) is not seen.
//
// --shots DIR saves one screenshot per chapter and width, in the light theme, as
// `<chapter>-<view>.png`; without it nothing is written. Where no Chromium is installed, it prints
// one line saying so and exits 0.
//
// The judging is pure: Judge takes the measurements the browser half answers (one View per view:
// its chapters with their elements and figures, its script errors and capability requests, each
// field named where Judge's helpers read it) and returns the findings; Look is the wiring around
// it. The browser half runs the page code embedded beside it (runtime.js, the stand-in runtime;
// chapters.js, which finds the chapters; measure.js, which opens and measures one; shot.js, the box
// of a chapter's screenshot) and judges nothing. Exit code 0: no findings, or no browser; 1:
// findings; 2: setup error (no such page, or the browser failed).
package look

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Request is what the browser half is asked: the page's file URL, the views, the declared
// capabilities, the shots folder ("" none).
type Request struct {
	URL      string
	Views    []ViewSpec
	Declared []string
	Shots    string
}

// ViewSpec is one place the page is looked at: its name, its viewport and its colour scheme.
type ViewSpec struct {
	Name          string
	Width, Height int
	Theme         string
}

// Measured is the browser half's answer: Views, or Skip (a reason) where no browser can run.
type Measured struct {
	Views []View
	Skip  string
}

// Browser is the browser half: it opens the page at each view of the request and answers what it
// measured.
type Browser func(ctx context.Context, r Request) (Measured, error)

// View is what the browser half measured at one view: its chapters, the page's uncaught errors and
// its requests of the stand-in runtime.
type View struct {
	Name     string    `json:"name"`
	Width    int       `json:"width"`
	Height   int       `json:"height"`
	Theme    string    `json:"theme"`
	Chapters []Chapter `json:"chapters"`
	Errors   []Error   `json:"errors"`
	Requests []Asked   `json:"requests"`
}

// Chapter is one chapter's measurements: the length of its text, its visible media, its elements
// as the walk saw them, its outermost figures and the document's width while it was open.
type Chapter struct {
	Name        string    `json:"name"`
	Text        int       `json:"text"`
	Media       int       `json:"media"`
	Height      float64   `json:"height"`
	Elements    []Element `json:"elements"`
	Figures     []Figure  `json:"figures"`
	ScrollWidth float64   `json:"scroll_width"`
}

// Element is one element the reader can see: its label, the index of its parent among the
// chapter's elements (-1 none), its box cut to the ancestors that clip it, whether it holds text of
// its own, whether an ancestor scrolls or clips sideways, whether it clips its own overflow and
// its scroll and client sizes.
type Element struct {
	Name         string  `json:"name"`
	Parent       int     `json:"parent"`
	Left         float64 `json:"left"`
	Right        float64 `json:"right"`
	Top          float64 `json:"top"`
	Bottom       float64 `json:"bottom"`
	Text         bool    `json:"text"`
	Scroller     bool    `json:"scroller"`
	ClipX        bool    `json:"clip_x"`
	ClipY        bool    `json:"clip_y"`
	ScrollWidth  float64 `json:"scroll_width"`
	ClientWidth  float64 `json:"client_width"`
	ScrollHeight float64 `json:"scroll_height"`
	ClientHeight float64 `json:"client_height"`
}

// Figure is one outermost figure: its label, its size, the length of its text, its visible media
// and whether an image in it did not load.
type Figure struct {
	Name   string  `json:"name"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Text   int     `json:"text"`
	Media  int     `json:"media"`
	Broken bool    `json:"broken"`
}

// Error is one uncaught error on the page, with the chapter open when it was thrown.
type Error struct {
	Message string `json:"message"`
	Chapter string `json:"chapter"`
}

// Asked is one request of the stand-in runtime, with the chapter open when it was made.
type Asked struct {
	Capability string `json:"capability"`
	Chapter    string `json:"chapter"`
}

// Views is where the page is looked at: a phone and a desktop, each in both themes.
var Views = []ViewSpec{
	{Name: "phone-light", Width: 390, Height: 844, Theme: "light"},
	{Name: "phone-dark", Width: 390, Height: 844, Theme: "dark"},
	{Name: "desktop-light", Width: 1280, Height: 800, Theme: "light"},
	{Name: "desktop-dark", Width: 1280, Height: 800, Theme: "dark"},
}

// tolerance is subpixel layout, which is no finding.
const tolerance = 1

// overlapping is how much text boxes share in each direction before they cover each other.
const overlapping = 2

// found is one finding of a chapter: the element it names and what is wrong.
type found struct{ element, what string }

func ancestors(elements []Element, index int) map[int]bool {
	out := map[int]bool{}
	for parent := elements[index].Parent; parent >= 0; parent = elements[parent].Parent {
		out[parent] = true
	}
	return out
}

// overflows are the elements that reach past the viewport outside a sideways scroller: the
// outermost of each run. A page that scrolls sideways with no such element in any chapter is one
// finding of its own (Judge).
func overflows(chapter Chapter, width int) []found {
	elements := chapter.Elements
	past := map[int]bool{}
	for index, element := range elements {
		if !element.Scroller && (element.Right > float64(width+tolerance) || element.Left < -tolerance) {
			past[index] = true
		}
	}
	var out []found
	for index, element := range elements {
		if past[index] && !past[element.Parent] {
			out = append(out, found{element.Name, "overflow: reaches past the viewport"})
		}
	}
	return out
}

// cutOff are the elements that clip text: they hide their overflow (or end it in an ellipsis) and
// it is there.
func cutOff(chapter Chapter) []found {
	elements := chapter.Elements
	holding := map[int]bool{}
	for index, element := range elements {
		if element.Text {
			holding[index] = true
			for ancestor := range ancestors(elements, index) {
				holding[ancestor] = true
			}
		}
	}
	var out []found
	for index, element := range elements {
		if !holding[index] || element.ClientWidth <= 2 || element.ClientHeight <= 2 {
			continue // A visually hidden label (1 px, clipped) is meant for screen readers only.
		}
		wide := element.ScrollWidth > element.ClientWidth+tolerance
		tall := element.ScrollHeight > element.ClientHeight+tolerance
		if element.ClipX && wide {
			out = append(out, found{element.Name, "cut off: part of its text is hidden sideways"})
		} else if element.ClipY && tall {
			out = append(out, found{element.Name, "cut off: part of its text is hidden below"})
		}
	}
	return out
}

// overlaps are the pairs of text elements, neither inside the other, whose boxes cover each other.
func overlaps(chapter Chapter) []found {
	elements := chapter.Elements
	var texts []int
	for index, element := range elements {
		if element.Text {
			texts = append(texts, index)
		}
	}
	var out []found
	for position, first := range texts {
		a := elements[first]
		for _, second := range texts[position+1:] {
			b := elements[second]
			across := min(a.Right, b.Right) - max(a.Left, b.Left)
			down := min(a.Bottom, b.Bottom) - max(a.Top, b.Top)
			if across > overlapping && down > overlapping && !ancestors(elements, second)[first] &&
				!ancestors(elements, first)[second] {
				out = append(out, found{a.Name, "overlap: covers " + b.Name})
			}
		}
	}
	return out
}

func empties(chapter Chapter) []found {
	var out []found
	if chapter.Text == 0 && chapter.Media == 0 {
		out = append(out, found{"chapter", "empty: no text and no media"})
	}
	for _, figure := range chapter.Figures {
		switch {
		case figure.Width < 2 || figure.Height < 2:
			out = append(out, found{figure.Name, "empty: the figure has no size"})
		case figure.Broken:
			out = append(out, found{figure.Name, "empty: an image did not load"})
		case figure.Text == 0 && figure.Media == 0:
			out = append(out, found{figure.Name, "empty: nothing in the figure"})
		}
	}
	return out
}

// Judge answers the findings of one page's measurements: one line per chapter, element and kind,
// naming its views. views is what the browser half measured, declared the capabilities the page
// is to be published with. A finding seen in several views is one line listing them, in the order
// of the views.
func Judge(views []View, declared []string) []string {
	type key struct{ chapter, element, what string }
	var order []key
	seen := map[key][]string{}
	add := func(chapter, element, what, view string) {
		k := key{chapter, element, what}
		names, ok := seen[k]
		if !ok {
			order = append(order, k)
		}
		for _, name := range names {
			if name == view {
				return
			}
		}
		seen[k] = append(names, view)
	}
	for _, view := range views {
		blamed := false
		widest := 0.0
		for _, chapter := range view.Chapters {
			over := overflows(chapter, view.Width)
			blamed = blamed || len(over) > 0
			all := append(append(append(over, cutOff(chapter)...), overlaps(chapter)...), empties(chapter)...)
			for _, f := range all {
				add(chapter.Name, f.element, f.what, view.Name)
			}
			widest = max(widest, chapter.ScrollWidth)
		}
		if !blamed && widest > float64(view.Width+tolerance) {
			add("page", "page", "overflow: the page scrolls sideways", view.Name)
		}
		for _, e := range view.Errors {
			add(e.Chapter, "script", "script error: "+e.Message, view.Name)
		}
		for _, asked := range view.Requests {
			if !contains(declared, asked.Capability) {
				add(asked.Chapter, "claude.use", fmt.Sprintf("capability: asks for `%s`, which the page "+
					"does not declare (--capabilities)", asked.Capability), view.Name)
			}
		}
	}
	every := make([]string, len(views))
	for i, view := range views {
		every[i] = view.Name
	}
	out := make([]string, 0, len(order))
	for _, k := range order {
		names := seen[k]
		shown := strings.Join(names, ", ")
		if len(every) > 1 && strings.Join(names, "\x00") == strings.Join(every, "\x00") {
			shown = "every view"
		}
		out = append(out, fmt.Sprintf("look: %s (%s): %s: %s", k.chapter, shown, k.element, k.what))
	}
	return out
}

func contains(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

// Summary is the last line Look prints: how many findings, in which page, over how many chapters
// and at which views.
func Summary(findings []string, views []View, page string) string {
	chapters := 0
	if len(views) > 0 {
		chapters = len(views[0].Chapters)
	}
	shown := make([]string, len(views))
	for i, view := range views {
		shown[i] = view.Name
	}
	count := "no findings"
	if len(findings) > 0 {
		count = fmt.Sprintf("%d finding(s)", len(findings))
	}
	return fmt.Sprintf("look: %s in %s, %d chapter(s) at %s", count, filepath.Base(page), chapters,
		strings.Join(shown, ", "))
}

// Look is `se render look`: it asks browser to measure page at each of Views, prints the findings
// and the summary to stdout and errors to stderr, and answers the exit code: 0 no findings or
// skipped, 1 findings, 2 setup error.
func Look(ctx context.Context, page string, declared []string, shots string, browser Browser,
	stdout, stderr io.Writer) int {
	if info, err := os.Stat(page); err != nil || !info.Mode().IsRegular() {
		fmt.Fprintf(stderr, "look: %s is no built page\n", page)
		return 2
	}
	abs, err := filepath.Abs(page)
	if err != nil {
		fmt.Fprintf(stderr, "look: %s is no built page\n", page)
		return 2
	}
	request := Request{URL: fileURL(abs), Views: Views, Declared: append([]string{}, declared...)}
	if shots != "" {
		if request.Shots, err = filepath.Abs(shots); err == nil {
			err = os.MkdirAll(request.Shots, 0o755)
		}
		if err != nil {
			fmt.Fprintf(stderr, "look: the shots folder %s: %v\n", shots, err)
			return 2
		}
	}
	measured, err := browser(ctx, request)
	if err != nil {
		fmt.Fprintf(stderr, "look: the browser failed: %v\n", err)
		return 2
	}
	if measured.Skip != "" {
		fmt.Fprintf(stdout, "look: skipped, %s\n", measured.Skip)
		return 0
	}
	findings := Judge(measured.Views, declared)
	for _, line := range findings {
		fmt.Fprintln(stdout, line)
	}
	fmt.Fprintln(stdout, Summary(findings, measured.Views, page))
	if len(findings) > 0 {
		return 1
	}
	return 0
}

// fileURL is the file URL of the absolute path abs, on Windows too (file:///C:/...).
func fileURL(abs string) string {
	path := filepath.ToSlash(abs)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}
