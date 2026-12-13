// Package private is the private check (PC1, F54.d, Q8, DEC-10c): it removes private data from a text before the
// text leaves a session, and refuses a raw note. Each match becomes <label>; a hit names the line, the column and the
// label, never the matched text.
//
// Two lists decide what is private. The public list (public.go) holds the patterns of private data, ported from the
// public check of old SE (components/public-check/terms.toml). The person's private list holds their own terms, one
// regular expression per line; it lives outside every repository, at the path of the setting private.list.
package private

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// The kinds of text the check takes. A note is refused; the others are scrubbed.
const (
	KindFieldReport = "field-report"
	KindIssue       = "issue"
	KindCommit      = "commit-message"
	KindFinding     = "finding"
	KindNote        = "note"
)

// LabelPrivate is the label of a term of the private list.
const LabelPrivate = "private-term"

// KeyList is the setting that holds the path of the private list; DefaultList is its default.
const (
	KeyList     = "private.list"
	DefaultList = "~/.se/private.local"
)

// Hit is one place the check removed something: line and column (1-based, in runes) and the label. It never holds
// the matched text.
type Hit struct {
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Label  string `json:"label"`
}

// pattern is one entry of a list: its label, its expression and the filter that accepts a match.
type pattern struct {
	label  string
	re     *regexp.Regexp
	before string                     // a match is dropped where the rune before it is one of these (the old lookbehinds)
	accept func(groups []string) bool // nil: every match
}

// List is the public list, with the private list's terms and the public labels it switches off.
type List struct {
	patterns []pattern
	terms    int
}

// Public gives the public list alone.
func Public() *List { return &List{patterns: publicPatterns()} }

// Terms gives the number of terms of the private list.
func (l *List) Terms() int { return l.terms }

// ParseList reads the text of a private list: one regular expression (RE2, matched without case) per line, `#` for a
// comment line, and `off:<label>` to switch a public label off. A bad line is refused, by its number only.
func ParseList(text string) (*List, error) {
	pub := publicPatterns()
	off := map[string]bool{}
	var terms []pattern
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
			continue
		case strings.HasPrefix(line, "off:"):
			label := strings.Fields(strings.TrimPrefix(line, "off:"))
			if len(label) == 0 || !hasLabel(pub, label[0]) {
				return nil, listRefusal(i+1, "switches off no label of the public list")
			}
			off[label[0]] = true
			continue
		}
		re, err := regexp.Compile("(?i)" + line)
		if err != nil {
			return nil, listRefusal(i+1, "is no regular expression (RE2)")
		}
		if re.MatchString("") {
			return nil, listRefusal(i+1, "matches the empty text")
		}
		terms = append(terms, pattern{label: LabelPrivate, re: re})
	}
	l := &List{terms: len(terms)}
	for _, p := range pub {
		if !off[p.label] {
			l.patterns = append(l.patterns, p)
		}
	}
	l.patterns = append(l.patterns, terms...)
	return l, nil
}

func hasLabel(ps []pattern, label string) bool {
	for _, p := range ps {
		if p.label == label {
			return true
		}
	}
	return false
}

// listRefusal refuses a line of the private list. It names the line, never its text.
func listRefusal(line int, what string) error {
	return &msg.Refusal{Cause: fmt.Sprintf("the private list, line %d, %s", line, what),
		Expectation: "one regular expression (RE2) per line, # for a comment, off:<label> for a public label",
		Remedy:      fmt.Sprintf("fix line %d of the private list (setting %s)", line, KeyList)}
}

// span is one match the scrub keeps.
type span struct {
	start, end int // in bytes
	label      string
}

// Scrub replaces every accepted match of the list by <label> and gives the clean text and the hits.
func (l *List) Scrub(text string) (string, []Hit) {
	var spans []span
	for _, p := range l.patterns {
		for _, m := range p.re.FindAllStringSubmatchIndex(text, -1) {
			if m[1] == m[0] || p.before != "" && m[0] > 0 && strings.ContainsRune(p.before, lastRune(text[:m[0]])) {
				continue
			}
			if p.accept != nil && !p.accept(groups(text, m)) {
				continue
			}
			spans = append(spans, span{m[0], m[1], p.label})
		}
	}
	if len(spans) == 0 {
		return text, nil
	}
	sort.Slice(spans, func(i, j int) bool {
		a, b := spans[i], spans[j]
		if a.start != b.start {
			return a.start < b.start
		}
		return a.end > b.end
	})
	var out strings.Builder
	var hits []Hit
	at := 0
	for _, s := range spans {
		if s.start < at {
			at = max(at, s.end) // overlaps a removed match
			continue
		}
		out.WriteString(text[at:s.start])
		out.WriteString("<" + s.label + ">")
		line := strings.Count(text[:s.start], "\n") + 1
		col := len([]rune(text[strings.LastIndex(text[:s.start], "\n")+1:s.start])) + 1
		hits = append(hits, Hit{Line: line, Column: col, Label: s.label})
		at = s.end
	}
	out.WriteString(text[at:])
	return out.String(), hits
}

func lastRune(s string) rune {
	r := []rune(s)
	return r[len(r)-1]
}

// groups gives the submatches of m in text; "" for a group that took no part.
func groups(text string, m []int) []string {
	out := make([]string, len(m)/2)
	for i := range out {
		if m[2*i] >= 0 {
			out[i] = text[m[2*i]:m[2*i+1]]
		}
	}
	return out
}

// Check gives a text of kind clean for the way out of the session. A raw note is refused (Q5), and so is a kind the
// check does not know.
func (l *List) Check(kind, text string) (string, []Hit, error) {
	switch kind {
	case KindFieldReport, KindIssue, KindCommit, KindFinding:
		out, hits := l.Scrub(text)
		return out, hits, nil
	case KindNote:
		return "", nil, noteRefusal()
	}
	return "", nil, &msg.Refusal{Cause: "the private check knows no kind " + kind,
		Expectation: "a text that leaves a session is a field report, an issue, a commit message or a finding",
		Remedy:      "name one of field-report, issue, commit-message, finding"}
}

// noteRefusal is the refusal of a raw note. It holds nothing of the note.
func noteRefusal() error {
	return &msg.Refusal{Cause: "a raw note is about to leave the session",
		Expectation: "raw notes stay in the session's private store; only the field report and its findings leave, " +
			"after the private check (F54.d)",
		Remedy: "map the note to a finding or close it in the field report (LN1.3), then send the field report"}
}

// Config is what the check reads from the settings.
type Config struct {
	// List is the path of the private list; `~/` is the person's home folder.
	List string
}

// FromSettings reads a value of settings/effective: the setting private.list. The default, and a set without the
// key, give DefaultList.
func FromSettings(v sio.Value) (Config, error) {
	c := Config{List: DefaultList}
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok {
			return c, &msg.Refusal{Cause: "settings/effective holds a " + msg.NameOf(m) + ", not a setting",
				Expectation: "settings/effective holds settings (contracts.json)",
				Remedy:      "fix the writer of settings/effective"}
		}
		if p, ok := s.Value.(string); s.Key == KeyList && ok && strings.TrimSpace(p) != "" {
			c.List = strings.TrimSpace(p)
		}
	}
	return c, nil
}

// ReadSettingsRaw reads one message of settings/effective from its bytes. A newer major version is refused with Q5.
func ReadSettingsRaw(data []byte) (Config, error) {
	m, err := msg.Decode(data)
	if err != nil {
		return Config{List: DefaultList}, err
	}
	return FromSettings(sio.Value{Name: "settings/effective", Messages: []msg.Message{m}, Provided: true})
}

// Load reads the private list at the path of c through read. `~/` becomes home. A missing list gives the public list
// alone: the patterns still hold.
func Load(c Config, home string, read func(string) ([]byte, error)) (*List, error) {
	p := c.List
	if p == "" {
		p = DefaultList
	}
	if strings.HasPrefix(p, "~/") {
		p = path.Join(home, p[2:])
	}
	b, err := read(p)
	if errors.Is(err, fs.ErrNotExist) {
		return Public(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("the private list: %w", err)
	}
	return ParseList(string(b))
}
