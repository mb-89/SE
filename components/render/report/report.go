// Package report writes a run's and a researcher's one output, a deck: the retro-deck template
// filled from a retro's or an overhaul's parts (`se render run-deck`), and the research-report
// template filled from a researcher's fields (`se render research-report build`), each checked,
// laid out as obs notes and built by the deck (se/components/render/deck) into one HTML file.
//
// The retro deck. Text fills the template from the run's parts: each step and each decision a
// (heading, body) pair, then the closing decision its run kind asks for (scripts/issue_kinds.py
// KINDS, `anything_else`: a retro's, never an overhaul's), the body written as a chapter note's (its
// own headings `##` and deeper), shifted two levels down under the template's `### <heading>`. It
// refuses what breaks the template, and every decision that is no note of the decision template
// (templates/decision.md), naming it: the deck's shape comes from the templates, never from the
// judge. A subtitle is optional: a retro has none, as its cover's second line is its kind's
// document type, and Vault leaves out one that repeats the title or the document type; an
// overhaul's adds its counts. DecisionNote writes a decision chapter's body as the decision template
// lays it out, FindingNote a judged finding's, and AnythingElse is the last decision of a kind whose
// anything_else is set, "Nothing else" its single selectable option.
//
// Vault reads that text back through the template and writes it as obs notes: the manifest, whose
// front matter makes the title page (obs's cover: the title, the subtitle and the kind's document
// type, `obsHtml.pages` with the cover), one note per step in order, then one note per decision,
// last, each asking the person for a bless (`obs: {bless: pending}`). The build machine's home folder
// in the quoted text is written as `~`, as obs-html refuses to publish it (Homeless), and each ISO
// time of day as the template states it, `22 Nov 20:16` in UTC (Times), as obs-html's provenance
// check refuses an ISO timestamp. Build builds that vault with the deck into the run's one report
// file: nothing else is written beside it. The deck quotes the draft's facts and the judge's
// findings as they stand, so it is built quoted (obs.Quoted refuses nothing in it).
//
// The engine has no title page, no table field and no data inside a fence
// (docs/what-should-be-templates.md, C2, C6 and C10); the deck needs none of them from it.
package report

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"se/components/render/deck"
	"se/components/render/pyjson"
	"se/components/template"
)

// TemplateName is the template a run's deck is a document of.
const TemplateName = "retro-deck"

// chapterLevel is the chapter notes' level under the template: a step's or a decision's `### <heading>`.
const chapterLevel = 3

// None is what the template's decisions hold where the run brings no finding.
const None = "None."

// DecisionTemplate is the template every decision chapter is a note of.
const DecisionTemplate = "decision"

var (
	fenceLine = regexp.MustCompile("^[ \t]*(`{3,}|~{3,})")
	comment   = regexp.MustCompile(`(?s)<!--.*?-->[ \t]*\n?`)
	// isoTime is an ISO time of day after a date (`2026-11-22T20:16:05Z`, `2026-11-22 20:16`), which
	// obs-html's provenance check refuses in a page.
	isoTime = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})[T ](\d{2}:\d{2})(:\d{2}(?:\.\d+)?)?(Z|[+-]\d{2}:?\d{2})?`)
	label   = regexp.MustCompile(`[|\[\]]`)
)

// Kind is a run's kind as scripts/issue_kinds.py KINDS states it, which its caller passes on: its
// noun, its deck's cover (DocumentType, "" for a kind with no deck) and whether its deck closes with
// "Anything else?".
type Kind struct {
	Noun         string `json:"noun"`
	DocumentType string `json:"document_type"`
	AnythingElse bool   `json:"anything_else"`
}

// Part is one chapter: its heading and its body.
type Part struct{ Heading, Body string }

// Engine is the template engine of SE's checkout, its own templates as its working tree holds them.
type Engine struct{ catalog template.Catalog }

// NewEngine reads the templates of SE's checkout se.
func NewEngine(se string) (*Engine, error) {
	catalog, err := template.LoadFolder(filepath.Join(se, template.TemplatesFolder), template.SERepository)
	if err != nil {
		return nil, err
	}
	return &Engine{catalog}, nil
}

func (e *Engine) named(name string) (*template.Template, error) {
	t, ok := e.catalog[name]
	if !ok {
		return nil, fmt.Errorf("templates: no template %s", name)
	}
	return t, nil
}

// Fill is the document the engine fills the template name with from fields; an error naming every
// finding where it refuses.
func (e *Engine) Fill(name string, fields template.Object) (string, error) {
	t, err := e.named(name)
	if err != nil {
		return "", err
	}
	filled, err := template.Fill(t, fields, "", nil, "")
	if err != nil {
		return "", err
	}
	return filled.Document(), nil
}

// Parse is the fields the engine reads from body with the template name.
func (e *Engine) Parse(name, body string) (template.Object, error) {
	t, err := e.named(name)
	if err != nil {
		return nil, err
	}
	doc := template.Parse(t, body, nil)
	if err := doc.Err(); err != nil {
		return nil, err
	}
	return doc.Fields, nil
}

// DecisionProblems are what the decision template refuses in a decision chapter's body: each
// refusing finding's fix.
func (e *Engine) DecisionProblems(body string) ([]string, error) {
	t, err := e.named(DecisionTemplate)
	if err != nil {
		return nil, err
	}
	found, err := template.CheckText(t, template.Parse(t, body, nil), nil)
	if err != nil {
		return nil, err
	}
	var fixes []string
	for _, f := range found {
		if f.Severity == template.Refuse {
			fixes = append(fixes, f.Fix)
		}
	}
	return fixes, nil
}

// field is a parsed field's text.
func field(fields template.Object, name string) string {
	if v, ok := fields.Value(name).(string); ok {
		return v
	}
	if v := fields.Value(name); v != nil {
		return fmt.Sprint(v)
	}
	return ""
}

func words(text string) string { return strings.Join(strings.Fields(text), " ") }

// Demoted is text's Markdown headings levels deeper (at most six; negative levels higher, at least
// one), outside code fences (scripts/review.py `demoted`).
func Demoted(text string, levels int) string {
	heading := regexp.MustCompile(`^(#{1,6})(\s.*|)$`)
	opening := regexp.MustCompile("^\\s*(`{3,}|~{3,})")
	var lines []string
	fence := ""
	for _, line := range splitLines(text) {
		m := opening.FindStringSubmatch(line)
		if m != nil && (fence == "" || strings.HasPrefix(m[1], fence)) {
			if fence == "" {
				fence = m[1]
			} else {
				fence = ""
			}
		}
		if fence == "" && m == nil {
			if h := heading.FindStringSubmatch(line); h != nil {
				level := len(h[1]) + levels
				if level < 1 {
					level = 1
				}
				if level > 6 {
					level = 6
				}
				lines = append(lines, strings.Repeat("#", level)+h[2])
				continue
			}
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// splitLines is Python's str.splitlines for the line ends a note holds.
func splitLines(text string) []string {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// DecisionNote is a decision chapter's body as the decision template lays it out: its sections in
// the template's order, then the options as obs's `pugh` fence, each criterion and option one JSON
// line (valid YAML).
func (e *Engine) DecisionNote(situation, problem, others string, criteria, candidates []any, datum string) (string, error) {
	t, err := e.named(DecisionTemplate)
	if err != nil {
		return "", err
	}
	texts := map[string]string{"situation": situation, "problem": problem, "others": others}
	var sections []string
	for _, f := range template.Show(t, 2).Fields {
		if text, ok := texts[f.Name]; ok {
			sections = append(sections, strings.TrimRight("## "+f.Heading+"\n\n"+words(text), " \t\n"))
		}
	}
	lines := func(items []any) string {
		var out []string
		for _, item := range items {
			out = append(out, "  - "+pyjson.Compact(item))
		}
		return strings.Join(out, "\n")
	}
	fence := "```pugh\ncriteria:\n" + lines(criteria) + "\ncandidates:\n" + lines(candidates) + "\ndatum: " +
		pyjson.Compact(pyjson.Object{{Key: "prefer", Value: []any{datum}}}) + "\n```"
	return strings.Join(append(sections, fence), "\n\n"), nil
}

func obj(pairs ...any) pyjson.Object {
	var o pyjson.Object
	for i := 0; i+1 < len(pairs); i += 2 {
		o = append(o, pyjson.Pair{Key: pairs[i].(string), Value: pairs[i+1]})
	}
	return o
}

// findingCriteria is the one criterion of a finding's decision: the change against keeping what we have.
func findingCriteria() []any {
	return []any{obj("key", "cause", "label", "Removes the cause the finding shows", "weight", 1, "better", "higher", "kind", "judged")}
}

// Finding is a judged finding as its run's draft holds it: its number, title, body and what others do.
type Finding struct {
	Finding any    `json:"finding"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	Others  string `json:"others"`
}

// FindingNote is a judged finding's decision chapter body, a decision note: the finding is its
// current situation, problem its cause, the judge's others what others do, and the options the
// change (what, at the cost losses) against keeping what we have, the datum. A finding without
// others is refused.
func (e *Engine) FindingNote(item Finding, problem, what, losses string) (string, error) {
	others := words(item.Others)
	if others == "" {
		number := fmt.Sprint(item.Finding)
		if item.Finding == nil {
			number = "None"
		}
		return "", fmt.Errorf("finding %s (\"%s\") has no `others`: write in its block how at least two outside tools, products or "+
			"conventions solve the same problem, as the decision template's What others do asks", number, words(item.Title))
	}
	change := obj("key", "a", "label", words(item.Title), "what", what, "wins", "The cause is gone where it starts.", "losses", losses,
		"success", "The next retro finds this cause no more.", "marks", obj("cause", obj("mark", 1, "because", "the change removes the cause")))
	keep := obj("key", "b", "label", "Keep what we have", "what", "Nothing changes.", "wins", "No work.",
		"losses", "The cause stays and comes back.", "success", "Nothing to check.", "marks", obj("cause", 0))
	return e.DecisionNote(item.Body, problem, others, findingCriteria(), []any{change, keep}, "b")
}

// AnythingElse is a retro's last decision, its heading and body, as the decision template lays it
// out: "Nothing else" is its single selectable option and the default; the other does not fit, so
// what the person adds goes in the chapter's comment.
func (e *Engine) AnythingElse() (Part, error) {
	body, err := e.DecisionNote(
		"The findings on the pages before this one come from the collected record, the field reports and the top-level SE session's input.",
		"Something the person saw may be in none of them, and a retro that does not ask leaves it out.",
		"A Start, Stop, Continue retrospective ends with an open round for what nobody has said yet; a GitHub pull request review ends with a general comment beside its line comments.",
		[]any{obj("key", "said", "label", "Everything the person saw is in the retro", "weight", 1, "better", "higher", "kind", "judged")},
		[]any{obj("key", "a", "label", "Nothing else", "what", "The retro holds everything the person saw.",
			"wins", "The retro closes as it stands.", "losses", "None.",
			"success", "No later report names something this retro missed.", "marks", obj("said", 0)),
			obj("key", "b", "label", "Something else", "what", "The person names it in this chapter's comment.",
				"fits", false, "whyNot", "Write it in the comment: the comment is the answer.",
				"wins", "It reaches SE.", "losses", "None.", "success", "SE answers the comment.",
				"marks", obj("said", obj("mark", 1, "because", "the comment adds what was missing")))},
		"a")
	return Part{"Anything else?", body}, err
}

// Chapters are the `### <heading>` chapters of a template field's text, outside fences, each with
// its body as a chapter note's (its headings two levels higher).
func Chapters(text string) []Part {
	type found struct {
		heading string
		body    []string
	}
	var parts []found
	fence := ""
	for _, line := range splitLines(text) {
		opened := fenceLine.FindStringSubmatch(line)
		switch {
		case fence != "":
			if opened != nil && opened[1][0] == fence[0] && len(opened[1]) >= len(fence) {
				fence = ""
			}
		case opened != nil:
			fence = opened[1]
		case strings.HasPrefix(line, strings.Repeat("#", chapterLevel)+" "):
			parts = append(parts, found{strings.TrimSpace(line[chapterLevel+1:]), nil})
			continue
		}
		if len(parts) > 0 {
			parts[len(parts)-1].body = append(parts[len(parts)-1].body, line)
		}
	}
	out := make([]Part, len(parts))
	for i, p := range parts {
		out[i] = Part{p.heading, strings.TrimSpace(Demoted(strings.Join(p.body, "\n"), 1-chapterLevel))}
	}
	return out
}

func part(p Part) (string, error) {
	heading := words(p.Heading)
	if heading == "" {
		return "", fmt.Errorf("a chapter of the deck has no heading")
	}
	body := strings.TrimSpace(comment.ReplaceAllString(p.Body, ""))
	if body == "" {
		body = None
	}
	return strings.Repeat("#", chapterLevel) + " " + heading + "\n\n" + Demoted(body, chapterLevel-1), nil
}

// Text is the deck of a run of kind as the retro-deck template writes it: the title page's lines,
// every step, then the decisions and the closing one kind asks for ("None." where there are none),
// filled by the engine; an error names what breaks the template.
func (e *Engine) Text(kind Kind, title, subtitle string, steps, decisions []Part) (string, error) {
	if kind.DocumentType == "" {
		return "", fmt.Errorf("%s has no deck: only a run (a retro, an overhaul) writes one", kind.Noun)
	}
	if kind.AnythingElse {
		last, err := e.AnythingElse()
		if err != nil {
			return "", err
		}
		decisions = append(append([]Part{}, decisions...), last)
	}
	if len(steps) == 0 {
		return "", fmt.Errorf("the deck has no step: write each step the run ran as a chapter")
	}
	for _, d := range decisions {
		problems, err := e.DecisionProblems(d.Body)
		if err != nil {
			return "", err
		}
		if len(problems) > 0 {
			return "", fmt.Errorf("decision \"%s\" is no note of the decision template (templates/%s.md): %s", words(d.Heading), DecisionTemplate, strings.Join(problems, "; "))
		}
	}
	join := func(parts []Part) (string, error) {
		var out []string
		for _, p := range parts {
			text, err := part(p)
			if err != nil {
				return "", err
			}
			out = append(out, text)
		}
		return strings.Join(out, "\n\n"), nil
	}
	stepText, err := join(steps)
	if err != nil {
		return "", err
	}
	decisionText, err := join(decisions)
	if err != nil {
		return "", err
	}
	if decisionText == "" {
		decisionText = None
	}
	fields := template.Object{{Key: "title", Value: words(title)}, {Key: "subtitle", Value: words(subtitle)},
		{Key: "steps", Value: stepText}, {Key: "decisions", Value: decisionText}}
	document, err := e.Fill(TemplateName, fields)
	if err != nil {
		return "", fmt.Errorf("the deck breaks the retro-deck template (templates/retro-deck.md): %v", err)
	}
	return document, nil
}

// Yaml is value as a double-quoted YAML (and JSON) string.
func Yaml(value string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), `"`, `\"`) + `"`
}

// Label is a chapter's heading as a wikilink label: no `|`, `[` or `]`, which would end the link.
func Label(heading string) string { return strings.TrimSpace(label.ReplaceAllString(heading, " ")) }

// Times is text with each ISO time of day written as `22 Nov 20:16`, the day without a leading zero,
// in UTC where it names an offset; a calendar date alone stays as it is.
func Times(text string) string {
	var out strings.Builder
	at := 0
	for _, m := range isoTime.FindAllStringSubmatchIndex(text, -1) {
		end := m[1]
		if end < len(text) && (text[end] >= '0' && text[end] <= '9' || text[end] == ':') {
			continue // the time goes on: no time of day this reader writes
		}
		sub := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return text[m[2*i]:m[2*i+1]]
		}
		zone := sub(4)
		if zone == "" || zone == "Z" {
			zone = "+00:00"
		} else if !strings.Contains(zone, ":") {
			zone = zone[:3] + ":" + zone[3:]
		}
		seconds := sub(3)
		if seconds == "" {
			seconds = ":00"
		}
		moment, err := time.Parse("2006-01-02T15:04:05.999999999-07:00", sub(1)+"T"+sub(2)+seconds+zone)
		if err != nil {
			continue
		}
		moment = moment.UTC()
		out.WriteString(text[at:m[0]])
		out.WriteString(fmt.Sprintf("%d %s", moment.Day(), moment.Format("Jan 15:04")))
		at = end
	}
	out.WriteString(text[at:])
	return out.String()
}

// Homeless is text with the build machine's home folder home written as `~`, as obs-html asks of a
// path it would otherwise refuse to publish (a field report that quotes a cloud container's `/root/...`):
// home where no word character, slash, backslash, dot or hyphen stands before it, and a slash, a
// backslash or no word character, dot or hyphen after it.
func Homeless(text, home string) string {
	home = strings.TrimRight(home, `/\`)
	if utf8.RuneCountInString(home) < 2 {
		return text
	}
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }
	var out strings.Builder
	at := 0
	for i := 0; i+len(home) <= len(text); {
		end := i + len(home)
		if text[i:end] == home {
			prev, _ := utf8.DecodeLastRuneInString(text[:i])
			next, _ := utf8.DecodeRuneInString(text[end:])
			before := i == 0 || !(word(prev) || strings.ContainsRune(`/\.-`, prev))
			after := end == len(text) || next == '/' || next == '\\' || !(word(next) || next == '.' || next == '-')
			if before && after {
				out.WriteString(text[at:i])
				out.WriteString("~")
				at, i = end, end
				continue
			}
		}
		i++
	}
	out.WriteString(text[at:])
	return out.String()
}

// Vault writes the deck written (Text) of a run of kind into folder as obs notes, its cover's
// document type the kind's: the manifest with the title page, a note per step, then a note per
// decision asking for a bless; the names of the decisions' notes. The build machine's home folder
// home is written as `~` (Homeless).
func (e *Engine) Vault(kind Kind, written, folder, home string) ([]string, error) {
	written = Times(Homeless(written, home))
	fields, err := e.Parse(TemplateName, written)
	if err != nil {
		return nil, err
	}
	steps := Chapters(field(fields, "steps"))
	var decisions []Part
	if strings.TrimSpace(field(fields, "decisions")) != None {
		decisions = Chapters(field(fields, "decisions"))
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	var links, asked []string
	for _, group := range []struct {
		name  string
		parts []Part
	}{{"step", steps}, {"decision", decisions}} {
		for index, p := range group.parts {
			name := fmt.Sprintf("%s-%02d", group.name, index+1)
			front := ""
			if group.name == "decision" {
				front = "---\nobs: {bless: pending}\n---\n"
				asked = append(asked, name)
			}
			if err := os.WriteFile(filepath.Join(folder, name+".md"), []byte(front+"# "+p.Heading+"\n\n"+p.Body+"\n"), 0o644); err != nil {
				return nil, err
			}
			links = append(links, "- [["+name+"|"+Label(p.Heading)+"]]")
		}
	}
	title, subtitle := field(fields, "title"), words(field(fields, "subtitle"))
	if strings.EqualFold(subtitle, words(title)) || strings.EqualFold(subtitle, kind.DocumentType) {
		subtitle = "" // a subtitle that repeats the title or the document type says nothing
	}
	manifest := []string{"---", "title: " + Yaml(title)}
	if subtitle != "" {
		manifest = append(manifest, "subtitle: "+Yaml(subtitle))
	}
	manifest = append(manifest, "document type: "+Yaml(kind.DocumentType), "obsHtml: {layout: paged, pages: [{page: cover}]}", "---", "")
	manifest = append(append(manifest, links...), "")
	return asked, os.WriteFile(filepath.Join(folder, "manifest.md"), []byte(strings.Join(manifest, "\n")), 0o644)
}

// BuiltVault builds the vault write writes into a scratch folder, answering whether a chapter asks,
// into destination, its one HTML file, quoted, with the answers bundle for host; with answers, the
// record. A refused build leaves no destination. Exit code as the deck build's.
func BuiltVault(ctx context.Context, b *deck.Builder, write func(folder string) (bool, error), destination, host, answers string) int {
	scratch, err := os.MkdirTemp("", "run-deck-")
	if err != nil {
		fmt.Fprintf(b.Stderr, "render: %v\n", err)
		return 2
	}
	defer os.RemoveAll(scratch)
	notes := filepath.Join(scratch, "deck")
	asks, err := write(notes)
	if err != nil {
		fmt.Fprintf(b.Stderr, "render: %v\n", err)
		return 1
	}
	built := filepath.Join(scratch, "built", filepath.Base(destination))
	if err := os.MkdirAll(filepath.Dir(built), 0o755); err != nil {
		fmt.Fprintf(b.Stderr, "render: %v\n", err)
		return 2
	}
	quiet := *b
	quiet.Stdout = discard{} // its line names the scratch copy
	if code := quiet.Build(ctx, deck.Options{Folder: notes, Destination: built, Answers: answers, Host: host, Asks: asks, Quoted: true}); code != 0 {
		os.Remove(destination)
		return code
	}
	data, err := os.ReadFile(built)
	if err == nil {
		if err = os.MkdirAll(filepath.Dir(destination), 0o755); err == nil {
			err = os.WriteFile(destination, data, 0o644)
		}
	}
	if err != nil {
		fmt.Fprintf(b.Stderr, "render: %v\n", err)
		return 2
	}
	return 0
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

// Build builds the deck written of a run of kind into destination, its one HTML file, with the
// answers bundle for host; with answers, the record. Exit code as the deck build's.
func (e *Engine) Build(ctx context.Context, b *deck.Builder, kind Kind, written, destination, host, answers, home string) int {
	return BuiltVault(ctx, b, func(folder string) (bool, error) {
		asked, err := e.Vault(kind, written, folder, home)
		return len(asked) > 0, err
	}, destination, host, answers)
}
