// Package publiccheck is SE's public-safety check (guidance/project/public-safety.md, the rule book's pub
// section): it refuses content that identifies an employer, a work project, a person, a machine,
// an account or an internal host, in tracked file names and contents (binary files as bytes),
// commit messages and author and committer identities, against the public list (terms.toml, here)
// and the source's local list (.public-check.local at its root, never checked in).
//
// The command line is `se public-check` (cli.go), which the hooks, CI's check job and SE's
// scripts run; SE's Python asks its text verbs through scripts/public_check_door.py
// (`se public-check text`, text.go). Output names the location and the pattern label only, never
// the matched text. Exit codes: 0 passed, 1 hits, 2 usage or setup error.
package publiccheck

import (
	_ "embed"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/dlclark/regexp2"
	"github.com/pelletier/go-toml/v2"
)

// The public term list: the generic terms every source is checked against.
//
//go:embed terms.toml
var termsFile string

// Pattern is one term: the label a hit names, its regex and the filter that accepts a match.
type Pattern struct {
	Label  string
	Regex  *regexp2.Regexp
	Accept func(m *regexp2.Match) bool
	// Hint matches wherever Regex does, fast; a text it does not match is not searched. nil
	// searches every text.
	Hint *regexp.Regexp
}

// worth is whether the pattern may match text.
func (p Pattern) worth(text string) bool { return p.Hint == nil || p.Hint.MatchString(text) }

func always(*regexp2.Match) bool { return true }

type termsData struct {
	Placeholder struct {
		Start []string `toml:"start"`
	} `toml:"placeholder"`
	Generic map[string][]string `toml:"generic"`
	Service struct {
		Emails []string `toml:"emails"`
	} `toml:"service"`
	Term []struct {
		Label   string `toml:"label"`
		Regex   string `toml:"regex"`
		Accept  string `toml:"accept"`
		Generic string `toml:"generic"`
		Group   int    `toml:"group"`
		Hint    string `toml:"hint"`
	} `toml:"term"`
}

var exampleDomain = regexp.MustCompile(`^(?:[\w-]+\.)*example\.[a-z]+$`)

// compile compiles a pattern of the lists, written in Python's regex syntax, which regexp2 reads
// alike for every construct the lists use (lookbehind, conditionals, scoped flags).
func compile(text string, options regexp2.RegexOptions) (*regexp2.Regexp, error) {
	return regexp2.Compile(text, options)
}

func loadPublic(text string) ([]Pattern, error) {
	var data termsData
	if err := toml.Unmarshal([]byte(text), &data); err != nil {
		return nil, fmt.Errorf("the public list: %w", err)
	}
	var patterns []Pattern
	for _, term := range data.Term {
		regex, err := compile(term.Regex, 0)
		if err != nil {
			return nil, fmt.Errorf("the public list's %s: %w", term.Label, err)
		}
		hint, err := regexp.Compile(term.Hint)
		if err != nil || term.Hint == "" {
			return nil, fmt.Errorf("the public list's %s: its hint is no RE2 regex (%v)", term.Label, err)
		}
		pattern := Pattern{Label: term.Label, Regex: regex, Accept: always, Hint: hint}
		switch term.Accept {
		case "always":
		case "not-placeholder":
			generic := map[string]bool{}
			for _, name := range data.Generic[term.Generic] {
				generic[name] = true
			}
			group := term.Group
			if group == 0 {
				group = 1
			}
			starts := data.Placeholder.Start
			pattern.Accept = func(m *regexp2.Match) bool {
				name := m.GroupByNumber(group).String()
				for _, start := range starts {
					if strings.HasPrefix(name, start) {
						return false
					}
				}
				return !generic[strings.ToLower(name)]
			}
		case "personal-email":
			services := map[string]bool{}
			for _, address := range data.Service.Emails {
				services[address] = true
			}
			pattern.Accept = func(m *regexp2.Match) bool {
				local := strings.ToLower(m.GroupByNumber(1).String())
				domain := strings.ToLower(m.GroupByNumber(2).String())
				if local == "git" { // an SSH remote such as git@host:owner/repo; the host has its own pattern
					return false
				}
				if domain == "users.noreply.github.com" || services[local+"@"+domain] {
					return false
				}
				return !exampleDomain.MatchString(domain)
			}
		default:
			return nil, fmt.Errorf("the public list's %s: no accept filter %q", term.Label, term.Accept)
		}
		patterns = append(patterns, pattern)
	}
	return patterns, nil
}

// Generic is the public list's patterns, in its order.
var Generic = mustPublic()

func mustPublic() []Pattern {
	patterns, err := loadPublic(termsFile)
	if err != nil {
		panic(err)
	}
	return patterns
}

// PublicLabels is the public list's labels, sorted, each once.
func PublicLabels() []string {
	seen := map[string]bool{}
	var labels []string
	for _, pattern := range Generic {
		if !seen[pattern.Label] {
			seen[pattern.Label] = true
			labels = append(labels, pattern.Label)
		}
	}
	sort.Strings(labels)
	return labels
}

// Found is one accepted match: its line and column (1-based, in code points), label and text.
type Found struct {
	Line, Column int
	Label, Text  string
}

// each calls f for every match of regex in runes, as Python's finditer walks them.
func each(regex *regexp2.Regexp, runes []rune, f func(m *regexp2.Match)) {
	m, err := regex.FindRunesMatch(runes)
	for err == nil && m != nil {
		f(m)
		m, err = regex.FindNextMatch(m)
	}
}

// Matches is every accepted match in text, one per place and label, sorted by line, column and
// label.
func Matches(text string, patterns []Pattern) []Found {
	var runes []rune
	var starts []int
	type place struct {
		line, column int
		label        string
	}
	found := map[place]string{}
	var order []place
	for _, pattern := range patterns {
		if !pattern.worth(text) {
			continue
		}
		if runes == nil {
			runes = []rune(text)
			starts = []int{0}
			for i, r := range runes {
				if r == '\n' {
					starts = append(starts, i+1)
				}
			}
		}
		each(pattern.Regex, runes, func(m *regexp2.Match) {
			if !pattern.Accept(m) {
				return
			}
			line := sort.Search(len(starts), func(i int) bool { return starts[i] > m.Index })
			p := place{line, m.Index - starts[line-1] + 1, pattern.Label}
			if _, ok := found[p]; !ok {
				found[p] = m.String()
				order = append(order, p)
			}
		})
	}
	result := make([]Found, 0, len(order))
	for _, p := range order {
		result = append(result, Found{p.line, p.column, p.label, found[p]})
	}
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		if a.Label != b.Label {
			return a.Label < b.Label
		}
		return a.Text < b.Text
	})
	return result
}

// Labels is the sorted labels of every accepted match in text, each once.
func Labels(text string, patterns []Pattern) []string {
	seen := map[string]bool{}
	var labels []string
	for _, f := range Matches(text, patterns) {
		if !seen[f.Label] {
			seen[f.Label] = true
			labels = append(labels, f.Label)
		}
	}
	sort.Strings(labels)
	return labels
}

// Redact replaces every accepted match by <label>, so a printed path never shows what matched.
func Redact(text string, patterns []Pattern) string {
	runes := []rune(text)
	worth := false
	for _, pattern := range patterns {
		worth = worth || pattern.worth(text)
	}
	if !worth {
		return text
	}
	type span struct {
		start, end int
		label      string
	}
	var spans []span
	for _, pattern := range patterns {
		if !pattern.worth(text) {
			continue
		}
		each(pattern.Regex, runes, func(m *regexp2.Match) {
			if m.Length > 0 && pattern.Accept(m) {
				spans = append(spans, span{m.Index, m.Index + m.Length, pattern.Label})
			}
		})
	}
	sort.Slice(spans, func(i, j int) bool {
		a, b := spans[i], spans[j]
		if a.start != b.start {
			return a.start < b.start
		}
		if a.end != b.end {
			return a.end < b.end
		}
		return a.label < b.label
	})
	var out strings.Builder
	position := 0
	for _, s := range spans {
		if s.start >= position {
			out.WriteString(string(runes[position:s.start]))
			out.WriteString("<" + s.label + ">")
			position = s.end
		} else if s.end > position {
			position = s.end
		}
	}
	out.WriteString(string(runes[position:]))
	return out.String()
}
