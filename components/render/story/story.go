// Package story checks a story deck (`se render story-check MANIFEST`): one actor, then problem,
// start, one to six steps and result, one claim per slide.
//
// A story deck is an obs vault whose manifest names the actor and links its slides in order. Each
// slide note has a `#` title, a `## Claim` section and a `## Evidence` section; an evidence half that
// is exactly NotYetRun is a claim whose run has not happened yet. The core (Slides, Split, Check,
// Render) is pure: texts in, a report out; only Main reads files. It prints the story, its actor, its
// counts and its problems, and exits 0 whatever it finds; 2 when the manifest cannot be read. The
// story template and its worked example are this package's vaults, template/ and copilot-install/.
package story

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// NotYetRun is the evidence half of a slide whose run has not happened yet, exactly.
const NotYetRun = "> [!todo] Not yet run\n> Added from the record of the run once the run has happened."

// Parts are the parts of a story in the order its slides tell them; Once are those told once.
var (
	Parts = []string{"problem", "start", "step", "result"}
	Once  = []string{"problem", "start", "result"}
)

// MostSteps is how many step slides a story may have.
const MostSteps = 6

var (
	link       = regexp.MustCompile(`\[\[([^\]|]+)(?:\|[^\]]*)?\]\]`)
	listMarker = regexp.MustCompile(`^([-*+]|\d+\.) `)
	comment    = regexp.MustCompile(`(^|\s)#.*$`)
	heading    = regexp.MustCompile(`^(#{1,2}) +(.*?)\s*$`)
	title      = regexp.MustCompile(`^# +\S`)
	item       = regexp.MustCompile(`^\s*- (.*)$`)
)

// Halves are a slide's two halves: each section's text (nil where the section is missing) and
// whether the evidence section comes above the claim.
type Halves struct {
	Claim, Evidence *string
	EvidenceFirst   bool
}

// Report is a story's report.
type Report struct {
	Title, Actor             string
	Slides, Steps, NotYetRun int
	Problems                 []string
}

func lines(text string) []string { return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") }

// split is the frontmatter's lines and the body's lines of a note's text.
func split(text string) ([]string, []string) {
	all := lines(text)
	if len(all) > 0 && strings.TrimSpace(all[0]) == "---" {
		for i := 1; i < len(all); i++ {
			if strings.TrimSpace(all[i]) == "---" {
				return all[1:i], all[i+1:]
			}
		}
	}
	return nil, all
}

// value is a flat frontmatter value without its `#` comment and its quotes.
func value(raw string) string {
	v := strings.TrimSpace(comment.ReplaceAllString(raw, ""))
	if len(v) >= 2 && v[0] == v[len(v)-1] && (v[0] == '"' || v[0] == '\'') {
		v = strings.TrimSpace(v[1 : len(v)-1])
	}
	return v
}

type entry struct {
	value string
	items []string
}

// entries are each top-level `key:` line of front: its value and the `- ` lines below it.
func entries(front []string, key string) []entry {
	own := regexp.MustCompile("^" + regexp.QuoteMeta(key) + ":(.*)$")
	var found []entry
	for i, line := range front {
		m := own.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		var items []string
		for _, below := range front[i+1:] {
			it := item.FindStringSubmatch(below)
			if it == nil {
				break
			}
			items = append(items, value(it[1]))
		}
		found = append(found, entry{value(m[1]), items})
	}
	return found
}

type marked struct {
	line   string
	fenced bool
}

// body is the body's lines, each with whether it is fenced code (a fence line counts as fenced).
func body(all []string) []marked {
	var out []marked
	fenced := false
	for _, line := range all {
		trimmed := strings.TrimLeft(line, " \t\n\r\f\v")
		fence := strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
		out = append(out, marked{line, fenced || fence})
		if fence {
			fenced = !fenced
		}
	}
	return out
}

// Slides are the slide names the manifest body links, `[[name]]` or `[[name|alias]]`, in order; an
// embed (`![[...]]`) is none.
func Slides(manifest string) []string {
	_, all := split(manifest)
	var names []string
	for _, line := range all {
		for _, m := range link.FindAllStringSubmatchIndex(line, -1) {
			if m[0] > 0 && line[m[0]-1] == '!' {
				continue
			}
			names = append(names, strings.TrimSpace(line[m[2]:m[3]]))
		}
	}
	return names
}

// Split finds the `## Claim` and `## Evidence` sections of a note: the one place that finds them.
func Split(note string) Halves {
	_, all := split(note)
	type section struct {
		at    int
		lines []string
	}
	sections := map[string]*section{}
	current := ""
	for index, m := range body(all) {
		if !m.fenced {
			if h := heading.FindStringSubmatch(m.line); h != nil {
				name := ""
				if h[1] == "##" {
					name = strings.ToLower(h[2])
				}
				current = ""
				if (name == "claim" || name == "evidence") && sections[name] == nil {
					current = name
					sections[name] = &section{at: index}
				}
				continue
			}
		}
		if current != "" {
			sections[current].lines = append(sections[current].lines, m.line)
		}
	}
	text := func(name string) *string {
		s := sections[name]
		if s == nil {
			return nil
		}
		t := strings.TrimSpace(strings.Join(s.lines, "\n"))
		return &t
	}
	first := sections["claim"] != nil && sections["evidence"] != nil && sections["evidence"].at < sections["claim"].at
	return Halves{text("claim"), text("evidence"), first}
}

func slideProblems(h Halves, all []string) []string {
	var problems []string
	titled := false
	for _, m := range body(all) {
		if !m.fenced && title.MatchString(m.line) {
			titled = true
		}
	}
	if !titled {
		problems = append(problems, "no title")
	}
	if h.Claim == nil || *h.Claim == "" {
		problems = append(problems, "no claim half")
	}
	if h.Evidence == nil || *h.Evidence == "" {
		problems = append(problems, "no evidence half")
	}
	if h.EvidenceFirst {
		problems = append(problems, "evidence before claim")
	}
	if h.Claim != nil && *h.Claim != "" {
		for _, line := range strings.Split(*h.Claim, "\n") {
			if listMarker.MatchString(strings.TrimLeft(line, " \t\n\r\f\v")) {
				problems = append(problems, "claim holds a list")
				break
			}
		}
	}
	return problems
}

func index(list []string, item string) int {
	for i, x := range list {
		if x == item {
			return i
		}
	}
	return -1
}

// Check is the report of a story: the manifest's name and text and each linked note's text (nil for
// a missing note), keyed by the names Slides returns.
func Check(manifestName, manifest string, notes map[string]*string) Report {
	front, _ := split(manifest)
	titles, actors := entries(front, "title"), entries(front, "actor")
	var manifestProblems []string
	actor := ""
	switch {
	case len(actors) > 1:
		manifestProblems = append(manifestProblems, "more than one actor")
		var values []string
		for _, a := range actors {
			values = append(values, a.value)
		}
		actor = strings.Join(values, ", ")
	case len(actors) == 1:
		a := actors[0]
		switch {
		case strings.HasPrefix(a.value, "[") || (a.value == "" && len(a.items) > 0):
			manifestProblems = append(manifestProblems, "more than one actor")
			actor = a.value
			if actor == "" {
				actor = strings.Join(a.items, ", ")
			}
		case a.value == "":
			manifestProblems = append(manifestProblems, "no actor")
		default:
			actor = a.value
		}
	default:
		manifestProblems = append(manifestProblems, "no actor")
	}
	names := Slides(manifest)
	seen := map[string]bool{}
	last, steps, notYetRun := -1, 0, 0
	var slides []string
	for _, name := range names {
		note := name + ".md"
		text := notes[name]
		if text == nil {
			slides = append(slides, note+": no such note")
			continue
		}
		front, all := split(*text)
		parts := entries(front, "part")
		var problems []string
		part := ""
		if len(parts) > 0 {
			part = parts[0].value
		}
		switch order := index(Parts, part); {
		case part == "":
			problems = append(problems, "no part")
		case order < 0:
			problems = append(problems, "unknown part "+part)
		default:
			if order < last || (index(Once, part) >= 0 && seen[part]) {
				problems = append(problems, part+" out of order")
			} else if part == "step" && steps >= MostSteps {
				problems = append(problems, "more than six steps")
			}
			seen[part] = true
			if order > last {
				last = order
			}
			if part == "step" {
				steps++
			}
		}
		found := Split(*text)
		problems = append(problems, slideProblems(found, all)...)
		if found.Evidence != nil && *found.Evidence == NotYetRun {
			notYetRun++
		}
		for _, p := range problems {
			slides = append(slides, note+": "+p)
		}
	}
	for _, part := range Parts {
		if !seen[part] {
			manifestProblems = append(manifestProblems, "no "+part+" slide")
		}
	}
	report := Report{Actor: actor, Slides: len(names), Steps: steps, NotYetRun: notYetRun}
	if len(titles) > 0 {
		report.Title = titles[0].value
	}
	for _, p := range manifestProblems {
		report.Problems = append(report.Problems, manifestName+": "+p)
	}
	report.Problems = append(report.Problems, slides...)
	return report
}

// Render is the lines Main prints for report.
func Render(r Report) []string {
	out := []string{"story: " + r.Title, "actor: " + r.Actor, fmt.Sprintf("slides: %d, steps: %d", r.Slides, r.Steps),
		fmt.Sprintf("not yet run: %d of %d evidence halves", r.NotYetRun, r.Slides)}
	if len(r.Problems) == 0 {
		return append(out, "problems: none")
	}
	return append(out, r.Problems...)
}

func readText(path string) *string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	text := string(data)
	return &text
}

// Main checks the story whose manifest is at path: 0 whatever it finds, 2 where it cannot be read.
func Main(path string, stdout, stderr io.Writer) int {
	text := readText(path)
	if text == nil {
		fmt.Fprintf(stderr, "render story-check: cannot read %s\n", path)
		return 2
	}
	notes := map[string]*string{}
	for _, name := range Slides(*text) {
		notes[name] = readText(filepath.Join(filepath.Dir(path), name+".md"))
	}
	for _, line := range Render(Check(filepath.Base(path), *text, notes)) {
		fmt.Fprintln(stdout, line)
	}
	return 0
}
