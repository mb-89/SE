package items

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/keep"
	"se/internal/sedoc"
	"se/internal/vc"
)

// This file reads the requirements of the pages, with their texts. What defines an ID is one rule: partsOf (ids.go) takes
// the requirements from here, and both take the head of a table and the record from isIDColumn and aRecord.

// Requirement is one requirement: its ID, where it is, and its text on one line. Listed says that its place names it a
// requirement: the page, the heading above it or the kind of the item. Any other item of a page (a decision, a risk) is
// one only for the test that names it.
type Requirement struct {
	ID, Path string
	Line     int
	Text     string
	Listed   bool
	Kind     string   // KindStory, KindUseCase, KindRequirement or KindDesign by its place, else the kind of the item; "" for a row of any other table
	Title    string   // what a person calls it: the title of the item or the heading, "" for a line
	On       []string // the IDs that it names as what it rests on: serves, traces, use case, story, from
	Under    string   // the ID of the section that it stands in
	Own      bool     // the item of the page itself, not a part of it
	Facets   []Facet  // of a requirement item: its lettered facets, as the front matter has them
	Later    bool     // it is in the backlog, known and out of the work: its page has state: backlogged, or its text begins with "Backlogged:"
	End      int      // its last line
}

// The kinds of the chain, from what a person wants to what SE is built of. Any other kind of an item is one of design.
const (
	KindStory       = "story"
	KindUseCase     = "use-case"
	KindRequirement = "requirement"
	KindDesign      = "design"
)

// Backlogged is the state of an item that a person took out of the work.
const Backlogged = "backlogged"

// IDText is the form of the ID of a requirement.
const IDText = vc.IDText

// marksText is an ID with the signs of Markdown around it: **R1**, [R1], `R1`
const marksText = "[*_`\\[(]*(" + IDText + ")[*_`\\])]*"

var (
	reqRow     = regexp.MustCompile(`^\s*\|\s*` + marksText + `\s*\|(.*)$`)
	reqHeading = regexp.MustCompile(`^(#+)\s+` + marksText + `(?:\s*[:.)|–—-])?(?:[*_]*\s+(.*))?$`)
	reqLine    = regexp.MustCompile(`^(\s*)((?:>\s*)?(?:[-*+]\s+|\d+[.)]\s+)?(?:\[[ xX]\]\s+)?)` + marksText + `(\s*[:.)–—]|\s+-)?[*_]*(?:\s+(.*))?$`)
	reqPage    = regexp.MustCompile(`(?i)requirement|(?:^|[/_.-])(?:reqs?|srs|specs?|specification)(?:[/_.-]|$)`)
	usePage    = regexp.MustCompile(`(?i)use[ _-]?cases?(?:[/_.-]|$)`)
	storyPage  = regexp.MustCompile(`(?i)(?:^|[/_.-])(?:user[ _-]?)?stor(?:y|ies)(?:[/_.-]|$)`)
	designPage = regexp.MustCompile(`(?i)(?:^|[/_.-])(?:design|architecture)(?:[/_.-]|$)`)
	// restName are the names of a column, or of a line below an item, that hold what the item rests on.
	restName = regexp.MustCompile(`(?i)^(?:serves|traces(?: to)?|use cases?|stor(?:y|ies)|from|source)$`)
	restLine = regexp.MustCompile(`(?i)^\s*(?:[-*+]\s+)?[*_]*(serves|traces(?: to)?|use cases?|stor(?:y|ies)|from|source)[*_]*\s*:[*_]*\s*(.+)$`)
	restIn   = regexp.MustCompile(`(?i)\s*[(\[](?:serves|traces(?: to)?|from|for)[: ]\s*([^)\]]*)[)\]]`)
	anID     = regexp.MustCompile(`\b` + IDText + `\b`)
	listAt   = regexp.MustCompile(`^(\s*)(?:[-*+]|\d+[.)])\s+`)
	ruleRow  = regexp.MustCompile(`^\s*\|?[\s:|-]*-[\s:|-]*$`)
	// asideName are the names of a column, or of a line below a requirement, that is about it and not its text.
	asideName = regexp.MustCompile(`(?i)^(?:status|state|tests?|tested by|verified by|verification|priority|prio|owner|source|traces?|serves)$`)
	asideLine = regexp.MustCompile(`(?i)^\s*(?:[-*+]\s+)?[*_]*(?:status|state|tests?|tested by|verified by|priority|prio|owner|source|traces?|serves)[*_]*\s*:`)
	// reqColumn is the head of the IDs of a table of requirements; isIDColumn is the one of any table.
	reqColumn = regexp.MustCompile(`(?i)^(?:req(?:uirement)?(?: ?id)?|nr|no\.?|#|key)$`)
	// later begins the text of a requirement that is in the backlog, where it has no front matter for state: backlogged.
	later = regexp.MustCompile(`(?i)^backlogged\s*:`)
	// matrix is the fence of a decision matrix. Its page restates what its options are judged by, with IDs of its own.
	matrix = regexp.MustCompile("(?m)^```pugh\\s*$")
	// noID are the names of standards that look like an ID.
	noID = regexp.MustCompile(`^(?:UTF|ISO|SHA|RFC|MD|IPv|IP|HTTP|AES|X|WCAG|IEEE|EN|DIN)[-_]?\d`)
)

// Requirements gives the requirements of the Markdown page p, in their order, and each other thing with an ID that the page
// defines and that is no item of its own.
func Requirements(p string, b []byte) []Requirement {
	h := itemHead(b)
	if h.state == Backlogged {
		return nil
	}
	return slices.DeleteFunc(definitions(p, b, h), func(r Requirement) bool { return r.Own && r.Kind != KindRequirement })
}

// inNeeds says whether the kind is one of what a person wants, not of what SE is built of.
func inNeeds(kind string) bool {
	return kind == KindRequirement || kind == KindUseCase || kind == KindStory
}

// pageKind gives the kind of what a page or a section with the name lists; "" for none.
func pageKind(name string) string {
	switch {
	case reqPage.MatchString(name):
		return KindRequirement
	case usePage.MatchString(name):
		return KindUseCase
	case storyPage.MatchString(name):
		return KindStory
	case designPage.MatchString(name):
		return KindDesign
	}
	return ""
}

// restsOn gives the IDs that a text of a serves line names: each part between commas, and each ID in it.
func restsOn(s string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(",;[]", r) }) {
		if f = strings.Trim(f, " \t\"'`*_."); f != "" {
			out = append(out, f)
			for _, id := range anID.FindAllString(f, -1) {
				if id != f {
					out = append(out, id)
				}
			}
		}
	}
	return out
}

// Definitions gives everything with an ID that the Markdown page p defines: the item that it is, and the lines, rows and
// sections of it. A row of any table headed ID and a section with an ID of two parts are in it too, with no kind. needs are
// the places where the process of the project keeps the requirements: a page there lists them, whatever its name.
func Definitions(p string, b []byte, needs ...string) []Requirement {
	return definitions(p, b, itemHead(b), needs...)
}

// definitions is Definitions of the page whose front matter is h.
func definitions(p string, b []byte, h head, needs ...string) (out []Requirement) {
	lines := strings.Split(keep.Plain(string(b)), "\n")
	first := 0 // the first line below the front matter
	page := pageKind(p)
	if slices.ContainsFunc(needs, func(n string) bool { return p == n || strings.HasSuffix(n, "/") && strings.HasPrefix(p, n) }) {
		page = KindRequirement
	}
	judges := page != KindRequirement && matrix.Match(b) // a page of requirements stays one, whatever else it shows
	if h.id != "" {
		for first = 1; first < len(lines) && !strings.HasPrefix(lines[first], "---"); first++ {
		}
		first++
		if h.kind != "" {
			page = ""
		}
	}
	open := -1                      // the requirement whose text goes on, an index of out
	level, indent := 0, 0           // of the open one: its heading level (0: a line), and the indent of its line
	gap := false                    // a blank line came after the open one's text
	var above sections              // the headings in force
	own := 0                        // how many IDs the front matter names
	fence, item := keep.Fence{}, -1 // the blocks of code; the item itself, an index of out
	var asides map[int]bool         // the columns of the table that are no text
	var rests map[int]bool          // those of them that hold what a row rests on
	defines := false                // the head of the table says that its first column holds the IDs of its rows
	place := func() string {        // the kind of what stands here
		if judges {
			return ""
		}
		k := page
		for _, s := range above {
			k = cmp.Or(s.kind, k)
		}
		if k == "" && inNeeds(h.kind) {
			k = h.kind
		}
		return k
	}
	add := func(id string, line int, text string) {
		q := Requirement{ID: id, Path: p, Line: line + 1, End: line + 1, Text: text, Kind: place()}
		q.Listed = q.Kind != ""
		for _, s := range above {
			if s.id != "" && s.id != id {
				q.Under = s.id
			}
		}
		out = append(out, q)
	}
	if h.id != "" {
		at := first
		for at+1 < len(lines) && strings.TrimSpace(lines[at]) == "" {
			at++
		}
		if h.said != "" {
			at = 1 // its text is in the front matter
		}
		add(h.id, at, h.said)
		item = 0
		q := &out[0]
		q.Kind, q.Title, q.Own, q.Listed, q.On = h.kind, h.title, true, inNeeds(h.kind), slices.Clone(h.on)
		for _, f := range h.Facets {
			q.On = append(q.On, f.Traces...)
			if f.Letter != "" {
				q.Facets = append(q.Facets, Facet{f.Letter, plain(f.Letter + ". " + f.Name + ":"), f.Traces})
			}
		}
		own = len(q.On)
	}
	for i := first; i < len(lines); i++ {
		l := lines[i]
		if fence.In(l) {
			continue
		}
		blank := strings.TrimSpace(l) == ""
		listed := place() != ""
		if g := headingAt.FindStringSubmatch(l); g != nil {
			n := len(g[1])
			for _, s := range above.enter(n, g[2]) {
				if s.item > 0 {
					out[s.item-1].End = i
				}
			}
			here := &above[len(above)-1]
			if !sectionID.MatchString(g[2]) { // a title with an ID is about that item, and names no list: "### DEC-1 Time in the requirements"
				here.kind = headKind(g[2])
			}
			if open >= 0 && (level == 0 || n <= level) {
				open = -1
			}
			listed = place() != ""
			if m := reqHeading.FindStringSubmatch(l); m != nil && !noID.MatchString(m[2]) && !above.record() && (listed || sectionID.MatchString(g[2])) {
				if m[2] == h.id { // the title of the page itself: what stands below it is the text of the item
					out[item].Title = cmp.Or(out[item].Title, plain(m[3]))
				} else {
					add(m[2], i, m[3])
					open, level, gap = len(out)-1, n, false
					out[open].Title, out[open].End, here.item = plain(m[3]), len(lines), len(out)
				}
				here.id = m[2]
				continue
			}
		}
		may := strings.ContainsAny(l, "0123456789") // an ID has a digit
		if !strings.HasPrefix(strings.TrimSpace(l), "|") {
			asides, rests = nil, nil
			defines = listed && !above.record() // a table with no head
		} else if i+1 < len(lines) && ruleRow.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "|") {
			asides, rests = map[int]bool{}, map[int]bool{}
			first := strings.Trim(cells(l)[0], "*_` ")
			defines = isIDColumn(first, l) || listed && reqColumn.MatchString(first) && !aRecord.MatchString(l)
			defines = defines && !above.record()
			for n, c := range cells(l) {
				c = strings.Trim(c, "*_ ")
				rests[n] = restName.MatchString(c)
				asides[n] = rests[n] || asideName.MatchString(c)
			}
			continue
		} else if m := readBy(reqRow, l, may && defines); m != nil {
			var text, on []string
			for n, c := range cells(l) {
				if rests[n] {
					on = append(on, restsOn(c)...)
				}
				if n > 0 && !asides[n] {
					text = append(text, c)
				}
			}
			add(m[1], i, strings.Join(text, " "))
			out[len(out)-1].On = on
			if level == 0 {
				open = -1
			}
			continue
		}
		if m := readBy(reqLine, l, may && listed && !above.record()); m != nil && !noID.MatchString(m[3]) {
			fresh := i == first || strings.TrimSpace(lines[i-1]) == "" || headingAt.MatchString(lines[i-1]) || open >= 0 && level == 0 && !gap
			if m[2] != "" || m[4] != "" && fresh {
				add(m[3], i, m[5])
				open, level, indent, gap = len(out)-1, 0, len(m[1]), false
				continue
			}
		}
		switch {
		case blank:
			gap = true
			continue
		case open >= 0 && level == 0:
			deep := len(l)-len(strings.TrimLeft(l, " \t")) > indent
			if gap && !deep || !deep && listAt.MatchString(l) {
				open = -1
			}
		}
		at := max(open, item)
		if at < 0 {
			continue
		}
		if at == open && level == 0 {
			out[at].End = i + 1
		}
		if m := restLine.FindStringSubmatch(l); m != nil {
			out[at].On = append(out[at].On, restsOn(m[2])...)
		} else if !asideLine.MatchString(l) {
			out[at].Text += " " + l
		}
	}
	if item == 0 { // what the requirement itself rests on holds for each facet that names nothing of its own
		whole := slices.Concat(h.on, out[0].On[own:])
		for i := range out[0].Facets {
			if f := &out[0].Facets[i]; len(f.On) == 0 {
				f.On = whole
			}
		}
	}
	for i := range out {
		for _, m := range restIn.FindAllStringSubmatch(out[i].Text, -1) { // "... (serves UC1)"
			if on := restsOn(m[1]); slices.ContainsFunc(on, anID.MatchString) {
				out[i].On = append(out[i].On, on...)
				out[i].Text = strings.Replace(out[i].Text, m[0], "", 1)
			}
		}
		out[i].Text = plain(out[i].Text)
		out[i].Later = h.state == Backlogged || later.MatchString(out[i].Text)
		if out[i].Own { // with no text below its front matter, its line is behind the last one
			out[i].End = len(lines)
		}
	}
	return out
}

// Without gives the file p as the reviewer of a gate reads it: without what is in the backlog (F53.b). clipped are the IDs of
// what is out of the work, as trace/current has them. keep is false for a file that is one of them itself. A thing that
// stands inside one of them and goes on stays. needs are those of Definitions.
func Without(p string, b []byte, clipped []string, needs ...string) (out []byte, keep bool) {
	if slices.Contains(clipped, p) {
		return nil, false
	}
	if !strings.HasSuffix(p, ".md") || len(clipped) == 0 {
		return b, true
	}
	lines := strings.SplitAfter(string(b), "\n")
	cut := make([]bool, len(lines)+1)
	for _, d := range Definitions(p, b, needs...) { // in the order of the page: what stands inside comes later
		gone := slices.Contains(clipped, d.ID)
		if d.Own && gone {
			return nil, false
		}
		for i := d.Line - 1; !d.Own && i < min(d.End, len(lines)); i++ {
			cut[i] = gone
		}
	}
	var kept strings.Builder
	for i, l := range lines {
		if !cut[i] {
			kept.WriteString(l)
		}
	}
	return []byte(kept.String()), true
}

// readBy gives the parts of the line that r reads, when it may: most lines of a page have no ID, and need no reading.
func readBy(r *regexp.Regexp, l string, may bool) []string {
	if !may {
		return nil
	}
	return r.FindStringSubmatch(l)
}

// cells gives the cells of a table row.
func cells(l string) []string {
	cs := strings.Split(strings.Trim(strings.TrimSpace(l), "|"), "|")
	for i := range cs {
		cs[i] = strings.TrimSpace(cs[i])
	}
	return cs
}

// plain gives a text on one line without the signs of Markdown for bold and code: a new wrap is no change of it.
func plain(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("*", "", "`", "").Replace(s)), " ")
}

// headKind gives the kind that the title of a section names: "Requirements", "Use cases", "User stories".
func headKind(title string) string {
	if t := strings.ToLower(title); strings.Contains(t, "requirement") {
		return KindRequirement
	} else if t = strings.Trim(t, "#*_ :"); t == "use cases" {
		return KindUseCase
	} else if t == "stories" || t == "user stories" {
		return KindStory
	}
	return ""
}

// OfTemplate says whether the reference of an item to its template names the template name, also by its full name, as se doc
// create writes it: se-std/item/requirement@1.0.0 is a requirement.
func OfTemplate(ref, name string) bool { n, ok := sedoc.ItemName(ref); return ok && n == name }

// IsRaid says whether the reference of an item to its template names the one of an entry of a RAID register.
func IsRaid(ref string) bool { return OfTemplate(ref, "raid") }

// head is what the front matter of an item says of it.
type head struct {
	id, kind, state, title string   // the kind is that of the template when the item names none
	reason                 string   // why it is in the backlog
	on                     []string // the IDs that it serves or traces to
	said                   string   // the text of a requirement: its statement, then "a. Name: text" for each facet, as a table has it
	Template               string   `yaml:"template"`
	Statement              string   `yaml:"statement"`
	Facets                 []facet  `yaml:"facets"` // of a requirement
}

// itemHead reads the front matter of a page, line by line: a text that somebody writes now seldom reads as a whole.
func itemHead(b []byte) (h head) {
	text, _, _ := fenced(string(b))
	h.id = vc.ItemID(b)
	template, entry, from, raid := "", "", "", false
	for l := range strings.Lines(text) {
		k, raw, _ := strings.Cut(l, ":")
		switch v := strings.Trim(strings.TrimSpace(raw), `"'`); k {
		case "kind":
			h.kind = v
		case "state":
			h.state = v
		case "reason":
			_ = yaml.Unmarshal([]byte(raw), &h.reason)
		case "title":
			h.title = v
		case "type":
			entry = v
		case "template":
			raid = IsRaid(v)
			template, _, _ = strings.Cut(v, "/")
			if OfTemplate(template, KindRequirement) {
				template = KindRequirement
			}
		case "from":
			from = v
		case "serves", "traces":
			h.on = append(h.on, restsOn(v)...)
		}
	}
	if raid { // its type says what it is, and from where it comes
		h.kind, h.on = entry, append(h.on, restsOn(from)...)
	}
	if template == KindRequirement { // its field kind says which kind of requirement it is
		h.kind = ""
	}
	h.kind = cmp.Or(h.kind, template)
	if !strings.Contains(text, "facets:") {
		return h
	}
	if yaml.Unmarshal([]byte(text), &h) != nil || !OfTemplate(h.Template, KindRequirement) {
		h.Facets = nil // the check of the template names it
		return h
	}
	h.said = h.Statement
	for _, f := range h.Facets {
		if f.Letter != "" {
			h.said = strings.TrimSpace(h.said + " " + f.Letter + ". " + f.Name + ": " + f.Text)
		}
	}
	return h
}

// Mark reads the mark of the backlog of the page with the text b: whether it is an item, whether that is in the backlog, and
// why.
func Mark(b []byte) (item bool, reason string, parked bool) {
	reason, parked = Backlog(b)
	return vc.ItemID(b) != "", reason, parked
}

// Backlog says whether the item with the text b is in the backlog, and why; false for a text that is no item (F53.a).
func Backlog(b []byte) (reason string, in bool) {
	h := itemHead(b)
	if h.id == "" || h.state != Backlogged {
		return "", false
	}
	return h.reason, true
}

// Waiting is one thing in the backlog: an item, a facet of one ("F64.b"), or a line of a list.
type Waiting struct{ ID, Title, Reason string }

// Waits gives what the page p with the text b holds of the backlog: the item that it is, with all that stands in it, else its facets
// and its lines that wait.
func Waits(p string, b []byte) (out []Waiting) {
	if Planted(p) || !anyBacklog.Match(b) {
		return nil
	}
	h := itemHead(b)
	if reason, in := Backlog(b); in {
		return []Waiting{{h.id, h.title, reason}}
	}
	for _, f := range h.Facets {
		if f.State == Backlogged {
			out = append(out, Waiting{h.id + "." + f.Letter, f.Name, ""})
		}
	}
	for _, d := range Definitions(p, b) {
		if d.Later && !d.Own {
			out = append(out, Waiting{d.ID, d.Title, strings.TrimSpace(later.ReplaceAllString(d.Text, ""))})
		}
	}
	return out
}

// anyBacklog is a quick look for a page that holds none of the backlog, as most do.
var anyBacklog = regexp.MustCompile(`(?i)backlogged`)
