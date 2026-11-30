package delegation

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// How the commands read an issue's body: its sections, its requirements and its owner steps, as
// work_tickets.py's one parser of them reads them (markdown_sections, requirement_items).

// RoutingSection is the section `route` appends to an outside issue.
const RoutingSection = "Routing"

var (
	htmlComment         = regexp.MustCompile(`(?s)<!--.*?-->`)
	requirementPattern  = regexp.MustCompile(`^(\d+)\.\s+(.*\S)\s*$`)
	ownerStepItem       = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+(?:\[[ xX]\]\s+)?(.*\S)\s*$`)
	requirementSections = []string{"Requirements", "Changes after filing"}
)

func isSpace(r rune) bool { return unicode.IsSpace(r) }

// splitLines is Python's str.splitlines: the lines without their ends, every line boundary Python
// knows counted.
func splitLines(text string) []string {
	var lines []string
	start := 0
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '\n', '\x0b', '\x0c', '\x1c', '\x1d', '\x1e', '\u0085', '\u2028', '\u2029':
			lines = append(lines, string(runes[start:i]))
			start = i + 1
		case '\r':
			lines = append(lines, string(runes[start:i]))
			if i+1 < len(runes) && runes[i+1] == '\n' {
				i++
			}
			start = i + 1
		}
	}
	if start < len(runes) {
		lines = append(lines, string(runes[start:]))
	}
	return lines
}

// Sections are a body's sections at one heading level, in their order, by lower-case heading.
type Sections struct {
	names []string
	text  map[string]string
}

// Get is the text of the section named exactly, "" without one.
func (s Sections) Get(name string) string { return s.text[name] }

// markdownSections are the body's sections at the heading level, heading -> text.
func markdownSections(body string, level ...int) Sections {
	depth := 2
	if len(level) > 0 {
		depth = level[0]
	}
	pattern := regexp.MustCompile(`^` + strings.Repeat("#", depth) + `\s+(.+?)\s*$`)
	collected := map[string][]string{}
	var names []string
	var current string
	inSection := false
	fenced := false
	for _, line := range splitLines(body) {
		if strings.HasPrefix(strings.TrimLeftFunc(line, isSpace), "```") {
			fenced = !fenced
		}
		var heading []string
		if !fenced {
			heading = pattern.FindStringSubmatch(line)
		}
		if heading != nil {
			current = strings.ToLower(strings.TrimSpace(heading[1]))
			if _, ok := collected[current]; !ok {
				names = append(names, current)
				collected[current] = []string{}
			}
			inSection = true
		} else if inSection {
			collected[current] = append(collected[current], line)
		}
	}
	s := Sections{names: names, text: map[string]string{}}
	for _, name := range names {
		s.text[name] = strings.TrimSpace(htmlComment.ReplaceAllString(strings.Join(collected[name], "\n"), ""))
	}
	return s
}

// section is the text of the first section whose heading starts with name, "" without one.
func section(s Sections, name string) string {
	name = strings.ToLower(name)
	for _, heading := range s.names {
		if strings.HasPrefix(heading, name) {
			return s.text[heading]
		}
	}
	return ""
}

// routedSections are the sections under the body's routing heading, one level down.
func routedSections(body string) Sections {
	return markdownSections(section(markdownSections(body), RoutingSection), 3)
}

// issueSections are an issue's sections as its readers see them: the body's own, then the routed.
func issueSections(body string) Sections {
	s := markdownSections(body)
	routed := routedSections(body)
	for _, name := range routed.names {
		var parts []string
		for _, part := range []string{s.text[name], routed.text[name]} {
			if part != "" {
				parts = append(parts, part)
			}
		}
		if _, ok := s.text[name]; !ok {
			s.names = append(s.names, name)
		}
		s.text[name] = strings.Join(parts, "\n\n")
	}
	return s
}

// requirement is one numbered requirement: the section that first lists it and its text.
type requirement struct {
	section string
	text    string
}

// requirementItems is the one parser of an issue's requirements: number -> requirement, the
// numbered items of Requirements, Changes after filing and the routing section's requirements.
func requirementItems(body string) map[int]requirement {
	_, items := orderedRequirements(body)
	return items
}

// orderedRequirements is requirementItems with the numbers in the order the body first lists them.
func orderedRequirements(body string) ([]int, map[int]requirement) {
	s := markdownSections(body)
	type source struct{ name, text string }
	var sources []source
	for _, name := range requirementSections {
		sources = append(sources, source{name, section(s, name)})
	}
	sources = append(sources, source{RoutingSection, section(routedSections(body), "requirements")})
	type collecting struct {
		section string
		lines   []string
	}
	items := map[int]*collecting{}
	var order []int
	for _, src := range sources {
		var current *collecting
		for _, line := range splitLines(src.text) {
			if m := requirementPattern.FindStringSubmatch(line); m != nil {
				n, _ := strconv.Atoi(m[1])
				item, ok := items[n]
				if !ok {
					item = &collecting{section: src.name}
					items[n] = item
					order = append(order, n)
				}
				current = item
				current.lines = append(current.lines, m[2])
			} else if current != nil {
				current.lines = append(current.lines, line)
			}
		}
	}
	out := map[int]requirement{}
	for n, item := range items {
		out[n] = requirement{item.section, strings.TrimSpace(strings.Join(item.lines, "\n"))}
	}
	return order, out
}

// ownerSteps are the steps of a body's "## Owner step" section, one per list item (or per line,
// outside a list); none without the section.
func ownerSteps(body string) []string {
	text := htmlComment.ReplaceAllString(section(markdownSections(body), "owner step"), "")
	var lines []string
	for _, line := range splitLines(text) {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	var items []string
	for _, line := range lines {
		if m := ownerStepItem.FindStringSubmatch(line); m != nil {
			items = append(items, m[1])
		}
	}
	if len(items) > 0 {
		return items
	}
	var out []string
	for _, line := range lines {
		out = append(out, strings.TrimSpace(line))
	}
	return out
}

var wordPattern = regexp.MustCompile(`[a-z0-9]+`)

// slug is text's lower-case words joined by dashes, at most limit characters; "item" for none.
func slug(text string, limit int) string {
	result := ""
	for _, word := range wordPattern.FindAllString(strings.ToLower(text), -1) {
		candidate := word
		if result != "" {
			candidate = result + "-" + word
		}
		if len(candidate) > limit {
			break
		}
		result = candidate
	}
	if result == "" {
		return "item"
	}
	return result
}

// OneLine is text on one line without bold markers, cut at a word to limit characters
// (work_tickets.py `one_line`).
func OneLine(text string, limit int) string { return oneLine(text, limit) }

// oneLine is text on one line without bold markers, cut at a word to limit characters.
func oneLine(text string, limit int) string {
	line := strings.ReplaceAll(strings.Join(strings.Fields(text), " "), "**", "")
	runes := []rune(line)
	if len(runes) <= limit {
		return line
	}
	cut := string(runes[:limit-3])
	if i := strings.LastIndex(cut, " "); i >= 0 {
		cut = cut[:i]
	}
	return cut + "..."
}

// IssueSection is the section of an issue's body whose heading starts with name, the routed
// sections' text joined in (work_tickets.py `section(issue_sections(body), name)`), "" where none.
func IssueSection(body, name string) string { return section(issueSections(body), name) }

// BodySection is the section of a body's own `##` sections whose heading starts with name, its
// comments removed, "" where none (work_tickets.py `section(markdown_sections(body), name)`).
func BodySection(body, name string) string { return section(markdownSections(body), name) }

// Requirement is one of an issue's numbered requirements: its number and the section that first
// lists it.
type Requirement struct {
	Number  int
	Section string
}

// Requirements are an issue's numbered requirements in the order its body first lists them
// (work_tickets.py `requirement_items`, without their texts).
func Requirements(body string) []Requirement {
	order, items := orderedRequirements(body)
	out := make([]Requirement, len(order))
	for i, n := range order {
		out[i] = Requirement{n, items[n].section}
	}
	return out
}

// OwnerSteps are the steps of a work issue's or field report's "## Owner step" section
// (work_tickets.py `owner_steps`).
func OwnerSteps(body string) []string { return ownerSteps(body) }

// IssueBodyText is the work issue's body in the file path: the body itself, or the issue as a
// GitHub tool, the REST API or gh answers it, saved as JSON (work_tickets.py `issue_body_text`).
func IssueBodyText(path string) (string, error) { return issueBodyText(path) }
