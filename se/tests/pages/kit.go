// Package pages is the page test kit (PG1.5). It tests an SE page in two stages. Stage 1 (Static) reads the HTML
// file in Go, with no browser. Stage 2 (Layout) decides on a snapshot that a real browser gives, and runs only
// when stage 1 found nothing. Kit.Check runs both; a person reviews the HTML page the report names, never a
// screenshot.
package pages

import (
	"fmt"
	"strings"

	sio "se/internal/io/port"
)

// Finding is one fault of a page: the check that found it, where it is, and what is wrong.
type Finding struct {
	Check string // parse, viewport, offline, forbidden, labels, actions, unavailable, band; clipped, overflow, text size, requests, console, refusal
	Where string // the element, as tag#id.class, or the view, as 412px light
	Msg   string
	Stage int
}

func (f Finding) String() string {
	return fmt.Sprintf("stage %d %s: %s: %s", f.Stage, f.Check, f.Where, f.Msg)
}

// Availability says whether SE would accept a request now, and if not, why. A page package gives the test hub's
// answer for the page's state (K6).
type Availability func(request string) (ok bool, why string)

// Action is one page action: a control that sends a request to SE (K10).
type Action struct {
	Request  string // the request name, area/verb
	Label    string
	Where    string
	Disabled bool
	Why      string // the reason a disabled action gives: its title or the text its aria-describedby names
}

// Refusal is a refusal from SE that the browser gives the page when the action sends its request (K7).
type Refusal struct{ Request, Cause, Expectation, Remedy string }

// Report is the kit's answer for one page. Page is the HTML file a person opens to review the page.
type Report struct {
	Page     string
	Stage    int // the last stage that ran
	Findings []Finding
}

// String is the report for a person: the HTML page first, then the findings. It never names a screenshot (K11).
func (r Report) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Review the HTML page: %s\n", r.Page)
	if len(r.Findings) == 0 {
		fmt.Fprintf(&b, "The page test kit passed (stages 1 and 2).\n")
		return b.String()
	}
	fmt.Fprintf(&b, "The page test kit found %d faults in stage %d:\n", len(r.Findings), r.Stage)
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "- %s\n", f)
	}
	return b.String()
}

// Kit runs both stages. Programs runs the browser script (node, sealed). Shots, if set, is a folder for an agent's
// screenshots; a person never gets them.
type Kit struct {
	Programs sio.Programs
	Shots    string
}
