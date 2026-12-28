// Package private is the private check (PC1, F54.d, Q8, DEC-10c): it removes private data from a text before the
// text leaves a session, and refuses a raw note. Each match becomes <label>; a hit names the line, the column and the
// label, never the matched text.
//
// Two lists decide what is private. The public list (public.go) holds the patterns of private data, ported from the
// public check of old SE (components/public-check/terms.toml). The person's private list holds their own terms, one
// regular expression per line; it lives outside every repository, at the path of the setting private.list.
package private

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"se/internal/errid"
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

// LabelSecret is the label of a password, a token or a key.
const LabelSecret = "secret"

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
	group  int                        // the group of the match that goes; 0: the whole match
	accept func(groups []string) bool // nil: every match
	real   judge                      // whether a match stops a send; nil: every match
	user   int                        // the group with the name of a person's folder; 0: none
}

// List is the public list, with the private list's terms, the hosts that it calls not public, and the public labels it
// switches off.
type List struct {
	patterns []pattern
	hosts    []*regexp.Regexp
	user     string // the name of the home folder of the person; "": not known
}

// Public gives the public list alone.
func Public() *List { return &List{patterns: publicPatterns()} }

// ParseList reads the text of a private list: one regular expression (RE2, matched without case) per line, `#` for a
// comment line, `off:<label>` to switch a public label off, and `host:<expression>` for a host that is not public (Public).
// A bad line is refused, by its number only.
func ParseList(text string) (*List, error) {
	pub := publicPatterns()
	off := map[string]bool{}
	var terms []pattern
	var hosts []*regexp.Regexp
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
			continue
		case strings.HasPrefix(line, "off:"):
			label := strings.Fields(strings.TrimPrefix(line, "off:"))
			if len(label) == 0 || !slices.ContainsFunc(pub, func(p pattern) bool { return p.label == label[0] }) {
				return nil, listRefusal(i+1, "switches off no label of the public list")
			}
			off[label[0]] = true
			continue
		}
		host, isHost := strings.CutPrefix(line, "host:")
		if isHost {
			line = "^(?:" + strings.TrimSpace(host) + ")$" // the whole host: a part of it is another one
		}
		re, err := regexp.Compile("(?i)" + line)
		if err != nil {
			return nil, listRefusal(i+1, "is no regular expression (RE2)")
		}
		if re.MatchString("") {
			return nil, listRefusal(i+1, "matches the empty text")
		}
		if isHost {
			hosts = append(hosts, re)
			continue
		}
		terms = append(terms, pattern{label: LabelPrivate, re: re})
	}
	l := &List{hosts: hosts}
	for _, p := range pub {
		if !off[p.label] {
			l.patterns = append(l.patterns, p)
		}
	}
	l.patterns = append(l.patterns, terms...)
	return l, nil
}

// listRefusal refuses a line of the private list. It names the line, never its text.
func listRefusal(line int, what string) error {
	return msg.Refuse(errid.PrivateList, fmt.Sprintf("the private list, line %d, %s", line, what),
		"one regular expression (RE2) per line, # for a comment, off:<label> for a public label, host:<expression> for a host that is not public",
		fmt.Sprintf("fix line %d of the private list (setting %s)", line, KeyList))
}

// span is one match the scrub keeps.
type span struct {
	start, end int // in bytes
	label      string
}

// Scrub replaces every accepted match of the list by <label> and gives the clean text and the hits.
func (l *List) Scrub(text string) (string, []Hit) {
	return l.scrub(text, func(pattern, []string) bool { return true })
}

// scrub is Scrub of the matches that count.
func (l *List) scrub(text string, counts func(pattern, []string) bool) (string, []Hit) {
	var spans []span
	for _, p := range l.patterns {
		for _, m := range p.re.FindAllStringSubmatchIndex(text, -1) {
			before, _ := utf8.DecodeLastRuneInString(text[:m[0]])
			if m[1] == m[0] || p.before != "" && m[0] > 0 && strings.ContainsRune(p.before, before) {
				continue
			}
			if g := groups(text, m); p.accept != nil && !p.accept(g) || !counts(p, g) {
				continue
			}
			spans = append(spans, span{m[2*p.group], m[2*p.group+1], p.label})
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
	line, from, runes, seen := 1, 0, 0, 0 // the line that holds the byte seen, its start, and the signs from there to seen
	for _, s := range spans {
		if s.start < at {
			at = max(at, s.end) // overlaps a removed match
			continue
		}
		out.WriteString(text[at:s.start])
		out.WriteString("<" + s.label + ">")
		between := text[seen:s.start] // each sign is read once: a line can be long and full of hits
		if n := strings.Count(between, "\n"); n > 0 {
			line, from, runes = line+n, seen+strings.LastIndex(between, "\n")+1, 0
			between = text[from:s.start]
		}
		runes, seen = runes+utf8.RuneCountInString(between), s.start
		hits = append(hits, Hit{Line: line, Column: runes + 1, Label: s.label})
		at = s.end
	}
	out.WriteString(text[at:])
	return out.String(), hits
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
	return "", nil, msg.Refuse(errid.PrivateKind, "the private check knows no kind "+kind,
		"a text that leaves a session is a field report, an issue, a commit message or a finding",
		"name one of field-report, issue, commit-message, finding")
}

// noteRefusal is the refusal of a raw note. It holds nothing of the note.
func noteRefusal() error {
	return msg.Refuse(errid.PrivateNote, "a raw note is about to leave the session",
		"raw notes stay in the session's private store; only the field report and its findings leave, "+
			"after the private check (F54.d)",
		"map the note to a finding or close it in the field report (LN1.3), then send the field report")
}

// Config is what the check reads from the settings.
type Config struct {
	// List is the path of the private list; `~/` is the person's home folder.
	List string
}

// Load reads the private list at the path of c through read. `~/` becomes home. A missing list gives the public list
// alone: the patterns still hold.
func Load(c Config, home string, read func(string) ([]byte, error)) (*List, error) {
	b, err := read(c.Where(home))
	if errors.Is(err, fs.ErrNotExist) {
		return Public(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("the private list: %w", err)
	}
	return ParseList(string(b))
}

// LoadFrom is Load with the I/O parts x. The daemon knows the home folder of the person by the environment only.
func LoadFrom(x sio.IO, c Config) (*List, error) {
	home := cmp.Or(x.Home, sio.Home(x.Env))
	l, err := Load(c, home, func(p string) ([]byte, error) {
		b, err := x.Files.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			return nil, fs.ErrNotExist
		}
		return b, err
	})
	if err != nil {
		return nil, err
	}
	l.user = path.Base(filepath.ToSlash(home))
	return l, nil
}
