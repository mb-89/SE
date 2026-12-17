package pages

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed browser.js
var script string

// Install is what stage 2 needs on the machine.
const Install = "Node 18 or later with Playwright and its Chromium: npm install -g playwright && npx playwright install chromium"

// Widths and Themes are the views stage 2 opens: a phone (DEC-U45) and a desktop, light and dark.
var (
	Widths = []int{412, 1280}
	Themes = []string{"light", "dark"}
)

// Check runs stage 1 on the page and, only when it found nothing, stage 2 in the browser (K13). path is the page's
// file: the browser opens it, and a person reviews it.
func (k Kit) Check(path string, page []byte, avail Availability, refusals []Refusal) Report {
	r := Report{Page: path, Stage: 1, Findings: Static(page, avail)}
	if len(r.Findings) > 0 {
		return r
	}
	r.Stage = 2
	s, err := k.snapshot(path, refusals)
	if err != nil {
		r.Findings = []Finding{{Check: "browser", Where: "node", Msg: err.Error() + "; stage 2 needs " + Install, Stage: 2}}
		return r
	}
	r.Findings = Layout(s, avail, refusals)
	return r
}

type input struct {
	Page     string    `json:"page"`
	Widths   []int     `json:"widths"`
	Themes   []string  `json:"themes"`
	Refusals []refusal `json:"refusals"`
	Shots    string    `json:"shots,omitempty"`
}

type refusal struct {
	Request     string `json:"request"`
	Cause       string `json:"cause"`
	Expectation string `json:"expectation"`
	Remedy      string `json:"remedy"`
}

// snapshot runs the browser script with node, sealed, through the programs module (K2).
func (k Kit) snapshot(path string, refusals []Refusal) (Snapshot, error) {
	in := input{Page: path, Widths: Widths, Themes: Themes, Refusals: []refusal{}, Shots: k.Shots}
	for _, r := range refusals {
		in.Refusals = append(in.Refusals, refusal(r))
	}
	b, err := json.Marshal(in)
	if err != nil {
		return Snapshot{}, err
	}
	res, err := k.Programs.Sealed("node", []string{"-"}, "const input = "+string(b)+";\n"+script)
	if err != nil {
		return Snapshot{}, err
	}
	if res.Exit != 0 {
		return Snapshot{}, &browserError{strings.TrimSpace(res.Stderr)}
	}
	var s Snapshot
	if err := json.Unmarshal([]byte(res.Stdout), &s); err != nil {
		return Snapshot{}, &browserError{"the browser script gave no snapshot: " + err.Error()}
	}
	return s, nil
}

type browserError struct{ msg string }

func (e *browserError) Error() string {
	lines := strings.Split(e.msg, "\n")
	if len(lines) > 6 {
		lines = lines[:6]
	}
	return "the browser failed: " + strings.Join(lines, "\n")
}
