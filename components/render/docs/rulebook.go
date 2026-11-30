package docs

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"se/components/render/pyjson"
)

// The rule book's shapes the documentation reads: a section `## <prefix>: <title>`, a rule
// `### <id> <name>` and a field `- **<name>:** <value>`, as scripts/rule_book.py's check reads them.
var (
	sectionLine = regexp.MustCompile(`^## (?P<prefix>[a-z0-9-]+): (?P<title>.+?)\s*$`)
	ruleLine    = regexp.MustCompile(`^### (\S+) (.+?)\s*$`)
	fieldLine   = regexp.MustCompile(`^- \*\*([^*]+?):\*\*\s*(.*)$`)
	subItem     = regexp.MustCompile(`^\s{2,}- (.+)$`)
	notAnchor   = regexp.MustCompile(`[^\p{L}\p{N}_\- ]`)
)

// rule is one rule of the book as the documentation shows it: its id, its name, the line of its
// heading (1-based) and its Why.
type rule struct {
	id, name, why string
	line          int
}

// rules are the book's rules, each with its Why, as rule_book.py `parse` reads them.
func rules(text string) map[int]rule {
	found := map[int]rule{}
	inSection, current, field := false, -1, ""
	for number, line := range strings.Split(text, "\n") {
		number++
		if strings.HasPrefix(line, "## ") {
			inSection, current, field = sectionLine.MatchString(line), -1, ""
			continue
		}
		if strings.HasPrefix(line, "### ") && inSection {
			if m := ruleLine.FindStringSubmatch(line); m != nil {
				found[number] = rule{id: m[1], name: m[2], line: number}
				current, field = number, ""
			} else {
				current = -1
			}
			continue
		}
		if !inSection || current < 0 {
			continue
		}
		r := found[current]
		if m := fieldLine.FindStringSubmatch(line); m != nil {
			field = m[1]
			if field == "Why" {
				r.why = strings.TrimSpace(m[2])
				found[current] = r
			}
			continue
		}
		if (subItem.MatchString(line) && field == "Implementations") || strings.TrimSpace(line) == "" {
			continue
		}
		if field == "Why" && strings.HasPrefix(line, " ") {
			r.why = strings.TrimSpace(r.why + " " + strings.TrimSpace(line))
			found[current] = r
		}
	}
	return found
}

// Anchor is the anchor GitHub gives a heading's text: lowercase, every character but letters,
// digits, hyphens, underscores and spaces dropped, each space a hyphen.
func Anchor(heading string) string {
	return strings.ReplaceAll(notAnchor.ReplaceAllString(strings.ToLower(strings.TrimSpace(heading)), ""), " ", "-")
}

// Documentation is the documentation's page of the book, its note per rule (`<id>.md` to its text)
// and, for each rule, the anchor GitHub gives its heading (anchor to id).
type Documentation struct {
	Page    string
	Notes   map[string]string
	Order   []string
	Anchors map[string]string
}

func quoted(value string) string { return pyjson.Compact(value) }

func trimmed(lines []string) []string {
	start, end := 0, len(lines)
	for start < end && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return lines[start:end]
}

// table is the `base` fence of the rule notes, grouped by section in book order.
func table(sections []string) []string {
	var order []string
	for _, s := range sections {
		order = append(order, quoted(s))
	}
	return []string{
		"```base",
		`filters: 'kind == "rule"'`,
		"properties:",
		"  file.name: {displayName: Rule}",
		"  name: {displayName: Name}",
		"  why: {displayName: Why}",
		`  section: {displayName: ""}`,
		"views:",
		"  - type: table",
		"    name: Rules",
		"    order: [file.name, name]",
		"    groupBy: {property: section, direction: ASC}",
		"    sort:",
		"      - {property: file.name, direction: ASC}",
		"    obsHtml:",
		"      groupOrder: [" + strings.Join(order, ", ") + "]",
		"      pagination: false",
		"      detailFields: []",
		"```",
	}
}

// RuleBook is the book text as the documentation shows it (rule_book.py's `documentation`). The page
// keeps what stands before the first section and after the last as written; between them it holds a
// heading `Rules` with one table of the rules, and a heading `Sections` with the prose a section has
// before its first rule, under that section's heading one level lower. Each rule becomes a note
// whose frontmatter holds its name, section and Why, and whose body is the rule's sentence and
// fields as the book has them.
func RuleBook(text string) Documentation {
	byLine := rules(text)
	lines := strings.Split(text, "\n")
	var headings, sections []int
	for n, line := range lines {
		if strings.HasPrefix(line, "## ") {
			headings = append(headings, n)
			if sectionLine.MatchString(line) {
				sections = append(sections, n)
			}
		}
	}
	if len(sections) == 0 {
		return Documentation{Page: text, Notes: map[string]string{}, Anchors: map[string]string{}}
	}
	after := len(lines)
	for _, n := range headings {
		if n > sections[len(sections)-1] && !containsInt(sections, n) {
			after = n
			break
		}
	}
	doc := Documentation{Notes: map[string]string{}, Anchors: map[string]string{}}
	var names, prose []string
	for index, start := range sections {
		stop := after
		if index+1 < len(sections) {
			stop = sections[index+1]
		}
		title := strings.TrimSpace(lines[start][3:])
		names = append(names, title)
		body := lines[start+1 : stop]
		first := len(body)
		var marks []int
		for n, line := range body {
			if strings.HasPrefix(line, "### ") {
				if first == len(body) {
					first = n
				}
				marks = append(marks, n)
			}
		}
		if intro := trimmed(body[:first]); len(intro) > 0 {
			prose = append(append(append(prose, "### "+title, ""), intro...), "")
		}
		marks = append(marks, len(body))
		for i := 0; i+1 < len(marks); i++ {
			here, there := marks[i], marks[i+1]
			r, ok := byLine[start+2+here]
			if !ok {
				continue
			}
			doc.Anchors[Anchor(r.id+" "+r.name)] = r.id
			note := append([]string{"---", "title: " + quoted(r.id+" "+r.name), "kind: rule", "name: " + quoted(r.name),
				"section: " + quoted(title), "why: " + quoted(r.why), "---", ""}, trimmed(body[here+1:there])...)
			doc.Notes[r.id+".md"] = strings.Join(append(note, ""), "\n")
			doc.Order = append(doc.Order, r.id+".md")
		}
	}
	page := append(append([]string{}, lines[:sections[0]]...), "## Rules", "")
	page = append(append(page, table(names)...), "")
	if len(prose) > 0 {
		page = append(append(page, "## Sections", ""), prose...)
	}
	page = append(page, lines[after:]...)
	doc.Page = strings.Join(page, "\n")
	return doc
}

func containsInt(list []int, item int) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}
	return false
}

// areas are the rule book's cross-cutting sections in their order; a project's section, `p-<name>`,
// follows them by name (scripts/rule_book.py AREAS).
var areas = []string{"gen", "des", "tst", "doc", "wrk", "dec", "pub"}

// noteBody is a note's body lines after its frontmatter, the blank lines around it dropped.
func noteBody(text string) []string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	start := 0
	if len(lines) > 0 && lines[0] == "---" {
		for n := 1; n < len(lines); n++ {
			if lines[n] == "---" {
				start = n + 1
				break
			}
		}
	}
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	end := len(lines)
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return lines[start:end]
}

// AssembleRules is the book the rules' notes under tree make, as scripts/rule_book.py `assemble`
// makes it: the note RuleHead first, then each section folder's note `rules-<prefix>.md`, its
// heading `# ` one level down, and its rules in id order, each heading `# ` two levels down.
func AssembleRules(tree string) (string, error) {
	var out []string
	add := func(lines []string) { out = append(append(out, lines...), "") }
	read := func(path string) ([]string, error) {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return noteBody(string(data)), nil
	}
	head, err := read(filepath.Join(tree, RuleHead))
	if err != nil {
		return "", err
	}
	add(head)
	entries, err := os.ReadDir(tree)
	if err != nil {
		return "", err
	}
	var folders []string
	for _, entry := range entries {
		if entry.IsDir() {
			folders = append(folders, entry.Name())
		}
	}
	rank := func(prefix string) int {
		for n, area := range areas {
			if area == prefix {
				return n
			}
		}
		return len(areas)
	}
	sort.SliceStable(folders, func(a, b int) bool {
		if rank(folders[a]) != rank(folders[b]) {
			return rank(folders[a]) < rank(folders[b])
		}
		return folders[a] < folders[b]
	})
	for _, prefix := range folders {
		folder := filepath.Join(tree, prefix)
		section := "rules-" + prefix + ".md"
		lines, err := read(filepath.Join(folder, section))
		if err != nil {
			return "", err
		}
		if len(lines) > 0 && strings.HasPrefix(lines[0], "# ") {
			lines = append([]string{"#" + lines[0]}, lines[1:]...)
		}
		add(lines)
		names, err := filepath.Glob(filepath.Join(folder, "*.md"))
		if err != nil {
			return "", err
		}
		sort.Strings(names)
		for _, name := range names {
			if filepath.Base(name) == section {
				continue
			}
			lines, err := read(name)
			if err != nil {
				return "", err
			}
			if len(lines) > 0 && strings.HasPrefix(lines[0], "# ") {
				lines = append([]string{"##" + lines[0]}, lines[1:]...)
			}
			add(lines)
		}
	}
	return strings.Join(out, "\n"), nil
}
