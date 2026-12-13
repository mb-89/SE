// Package designinput is the design input check of the Checks element (DI1.1). It finds a design input that misses
// a front matter field, a section of its shape, or a test for one of its goals (prelim/README.md, the design input
// shape). The element reads items/changed and checks each changed design input; it asks items/query for every
// design input to check them all.
package designinput

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	sio "se/internal/io"
	"se/internal/msg"
)

// The rules of the check.
const (
	RuleField    = "design-input.field"
	RuleSection  = "design-input.section"
	RuleGoalTest = "design-input.goal-test"
)

// Template is the template of a design input. Query asks items/query for it.
const Template = "design-input"

// Fields are the front matter fields of every design input (prelim/README.md). A list may be empty.
func Fields() []string { return []string{"id", "title", "status", "element", "serves", "in", "review"} }

// Sections are the sections of a package's design input, in the order of the shape. "Align notes" is optional.
func Sections() []string {
	return []string{"Bottom line", "Decisions to bless", "Open points", "What this package covers",
		"Settled inputs", "Story", "Example", "Goals and non-goals", "How", "Test plan", "Builds on", "Sources"}
}

// SpikeSections are the sections of a spike's design input (the spike shape of step 5.2).
func SpikeSections() []string {
	return []string{"Claim", "Prediction", "What refutes it", "Budget", "Builds on", "Sources"}
}

var spikeID = regexp.MustCompile(`^SP[0-9]+$`)

// Applies tells whether an item is a design input: its template is design-input, or a folder of its path is
// design-input (the preliminary inputs have no template).
func Applies(it *msg.Item) bool {
	if it == nil {
		return false
	}
	if it.Template == Template || strings.HasPrefix(it.Template, Template+"/") {
		return true
	}
	return slices.Contains(strings.Split(path.Dir(it.Path), "/"), "design-input")
}

// Spike tells whether a design input is a spike's: its id is SP and a number.
func Spike(it *msg.Item) bool {
	id, _ := it.Fields["id"].(string)
	return spikeID.MatchString(id)
}

// Check gives the findings of one item. An item that is no design input gives none. An item of the hub has no
// front matter in its body, so a goal's finding has no line (0); CheckFile gives the line in the file.
func Check(it *msg.Item) []msg.Finding { return check(it, -1) }

// CheckFile gives the findings of the Markdown file at p, with the line in the file of each goal's finding.
func CheckFile(p string, data []byte) []msg.Finding {
	it := Parse(p, data)
	offset := 0
	if head, _, ok := fenced(string(data)); ok {
		offset = strings.Count(head, "\n") + 3 // the two rulers and the lines of the front matter
	}
	return check(it, offset)
}

// check gives the findings of an item whose body starts at line offset+1 of its file; offset < 0: not known.
func check(it *msg.Item, offset int) []msg.Finding {
	if !Applies(it) {
		return nil
	}
	var out []msg.Finding
	for _, f := range Fields() {
		if missing(it.Fields, f) {
			out = append(out, finding(it.Path, RuleField, f, 0,
				"the front matter has no field "+f,
				"a design input has the fields "+strings.Join(Fields(), ", ")+" (prelim/README.md)",
				"add the field "+f+" to the front matter"))
		}
	}
	doc := ReadAt(it.Body, max(offset, 0), 2)
	want := Sections()
	if Spike(it) {
		want = SpikeSections()
	}
	for _, s := range want {
		if _, ok := doc.Section(s); !ok {
			out = append(out, finding(it.Path, RuleSection, slug(s), 0,
				"the section \""+s+"\" is missing",
				"a design input has the sections of its shape: "+strings.Join(want, ", ")+" (prelim/README.md)",
				"add the section \"## "+s+"\""))
		}
	}
	if !Spike(it) {
		out = append(out, untested(it.Path, doc, offset >= 0)...)
	}
	return out
}

// missing tells whether a front matter field is absent, or a text field is empty.
func missing(fields map[string]any, f string) bool {
	v, ok := fields[f]
	if !ok || v == nil {
		return true
	}
	if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
		return true
	}
	return false
}

var (
	goalLine = regexp.MustCompile(`^\s*(?:[-*]\s+)?\**(G[0-9]+)\b`)
	goalRef  = regexp.MustCompile(`\bG([0-9]+)(?:\s*(?:to|-|–)\s*G([0-9]+))?\b`)
)

// untested gives a finding for each goal of "Goals and non-goals" that "Test plan" does not name.
func untested(p string, doc Doc, lines bool) []msg.Finding {
	goals, ok := doc.Section("Goals and non-goals")
	if !ok {
		return nil
	}
	plan, _ := doc.Section("Test plan")
	tested := map[string]bool{}
	for _, m := range goalRef.FindAllStringSubmatch(plan.Text(), -1) {
		from, _ := strconv.Atoi(m[1])
		to := from
		if m[2] != "" {
			to, _ = strconv.Atoi(m[2])
		}
		for n := from; n <= to && n-from < 100; n++ {
			tested["G"+strconv.Itoa(n)] = true
		}
	}
	var out []msg.Finding
	for i, l := range goals.Lines {
		m := goalLine.FindStringSubmatch(l)
		if m == nil || tested[m[1]] {
			continue
		}
		line := 0
		if lines {
			line = goals.Start + i
		}
		out = append(out, finding(p, RuleGoalTest, m[1], line,
			"the goal "+m[1]+" has no test in the test plan",
			"each goal has a test in \"Test plan\" (prelim/README.md: per goal, the test that shows it)",
			"name "+m[1]+" in \"Test plan\" with the test that shows it"))
	}
	return out
}

// finding gives a finding in the Q5 shape. Its id is <rule>@<path>#<what is missing> (CK1.1, checks.ID).
func finding(p, rule, what string, line int, cause, expectation, remedy string) msg.Finding {
	return msg.Finding{ID: rule + "@" + p + "#" + strings.ToLower(what), Rule: rule, Severity: "error", Path: p, Line: line,
		Cause: cause, Expectation: expectation, Remedy: remedy, Link: "se help " + rule}
}

// slug gives a section name as a part of a finding id.
func slug(s string) string { return strings.ReplaceAll(strings.ToLower(s), " ", "-") }

// Doc is the body of a design input, cut into its "## " sections.
type Doc struct {
	Sections []Section
}

// Section is one section: its heading, its lines after the heading, and the line number of its first line after
// the heading (1-based, plus the offset of ReadAt).
type Section struct {
	Heading string
	Start   int
	Lines   []string
}

// Text gives the lines of a section as one text.
func (s Section) Text() string { return strings.Join(s.Lines, "\n") }

// ReadAt cuts a body into the sections of a heading level (2 for "## "), with line numbers offset by offset. A
// fenced code block hides its headings.
func ReadAt(body string, offset, level int) Doc {
	var d Doc
	mark := strings.Repeat("#", level) + " "
	fence := false
	for i, l := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if !fence && strings.HasPrefix(l, mark) {
			d.Sections = append(d.Sections, Section{Heading: strings.TrimSpace(l[len(mark):]), Start: offset + i + 2})
			continue
		}
		if !fence && level > 1 && strings.HasPrefix(l, "# ") {
			d.Sections = append(d.Sections, Section{Heading: "", Start: offset + i + 2})
			continue
		}
		if n := len(d.Sections); n > 0 {
			d.Sections[n-1].Lines = append(d.Sections[n-1].Lines, l)
		}
	}
	return d
}

// Section gives the first section whose heading is name, compared without case.
func (d Doc) Section(name string) (Section, bool) {
	for _, s := range d.Sections {
		if strings.EqualFold(s.Heading, name) {
			return s, true
		}
	}
	return Section{}, false
}

// Parse makes an item from the bytes of the Markdown file at p, as the items element reads it: the front matter in
// fields, the rest in the body. Bad front matter gives an item with no fields. The template is the front matter's,
// else design-input for a design input's path, else "none".
func Parse(p string, data []byte) *msg.Item {
	h := sha256.Sum256(data)
	it := &msg.Item{Path: p, Hash: hex.EncodeToString(h[:]), Fields: map[string]any{}}
	head, body, ok := fenced(string(data))
	it.Body = body
	if ok {
		var front map[string]any
		if yaml.Unmarshal([]byte(head), &front) == nil {
			if b, err := json.Marshal(front); err == nil {
				_ = json.Unmarshal(b, &it.Fields)
			}
		}
		if t, ok := it.Fields["template"].(string); ok {
			it.Template = t
		}
	}
	if it.Template == "" && Applies(it) {
		it.Template = Template
	}
	if it.Template == "" {
		it.Template = "none"
	}
	return it
}

// fenced gives the text between the two front matter rulers and the body after them (as the items element does).
func fenced(text string) (head, body string, ok bool) {
	said := strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(said, "---\n") {
		return "", said, false
	}
	end := strings.Index(said[4:], "\n---")
	if end < 0 {
		return "", said, false
	}
	head = said[4 : 4+end]
	body = said[4+end+4:]
	if cut := strings.IndexByte(body, '\n'); cut >= 0 {
		body = body[cut+1:]
	} else {
		body = ""
	}
	return head, body, true
}

// Changed checks each design input of a value of items/changed. The default (no writer, an empty set) gives no
// finding.
func Changed(v sio.Value) ([]msg.Finding, error) {
	var out []msg.Finding
	for _, m := range v.Messages {
		it, ok := m.(*msg.Item)
		if !ok {
			return nil, &msg.Refusal{Cause: "items/changed holds a " + msg.NameOf(m) + ", not an item",
				Expectation: "items/changed holds items (contracts.json)", Remedy: "fix the writer of items/changed"}
		}
		out = append(out, Check(it)...)
	}
	return out, nil
}

// ReadRaw reads one message of items/changed from its bytes and checks it. A newer major version is refused with
// cause, expectation and remedy (msg.Decode).
func ReadRaw(data []byte) ([]msg.Finding, error) {
	m, err := msg.Decode(data)
	if err != nil {
		return nil, err
	}
	return Changed(sio.Value{Name: "items/changed", Messages: []msg.Message{m}, Provided: true})
}

// Query asks items/query for every design input, as the instance checks with actor agent, and checks each item of
// the answer.
func Query(p sio.HubPort, session string) ([]msg.Finding, error) {
	ask := &msg.Request{Kind: "items/query", Args: map[string]any{"template": Template}, Actor: "agent",
		Session: session}
	ms, err := p.Call("items/query", ask)
	if err != nil {
		return nil, err
	}
	var out []msg.Finding
	for _, m := range ms {
		it, ok := m.(*msg.Item)
		if !ok {
			return nil, fmt.Errorf("items/query gave a %s, not an item", msg.NameOf(m))
		}
		out = append(out, Check(it)...)
	}
	return out, nil
}
