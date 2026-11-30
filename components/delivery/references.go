// se:template se/go-package 1.0.0

package delivery

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// How a pull request's description names its issue: the one parser (the work model's "Integration
// branch"), which CI's issue rule (`se delivery pr-issues`), its field-report step (`--work-issue`),
// deliver's and integrate's issue rule (`se delivery issue-rule`) and the Timeline's read of the
// open pull requests (components/render/timeline) all read.

// Reference is one reference of a pull request's description: its keyword, lower case, and the
// number it names.
type Reference struct {
	Keyword string
	Number  int
}

// keywords are the words a reference starts with.
var keywords = []string{"refs", "closes", "fixes", "lands"}

// The field report sits in a pull request's description between these markers (work_tickets.py
// REPORT_BEGIN and REPORT_END, which write it).
const (
	FieldReportBegin = "<!-- se:field-report -->"
	FieldReportEnd   = "<!-- se:field-report:end -->"
)

// An authorized fix declares itself on the description's first line and in its field report's
// header, beside the report's Branch.
var (
	authorizedFixLine   = regexp.MustCompile(`^(?:\*\*)?Work issue:(?:\*\*)?[ \t]*none, authorized fix$`)
	authorizedFixHeader = regexp.MustCompile(`(?m)^\*\*Work issue:\*\*[ \t]*none, authorized fix[ \t]{2,}\*\*Branch:\*\*`)
)

// References are the references body names in repository on host (github.com where ""), in order,
// without repeats: `Refs`, `Closes`, `Fixes` or `Lands` in any case, whitespace, then `#<n>` or
// `https://<host>/<repository>/issues/<n>` (or `/pull/<n>`), each a word of its own, as Python's
// Unicode `\b` reads a word.
func References(body, repository, host string) []Reference {
	if host == "" {
		host = "github.com"
	}
	runes := []rune(body)
	var found []Reference
	for i := 0; i < len(runes); {
		ref, end, ok := referenceAt(runes, i, repository, host)
		if !ok {
			i++
			continue
		}
		seen := false
		for _, f := range found {
			seen = seen || f == ref
		}
		if !seen {
			found = append(found, ref)
		}
		i = end
	}
	return found
}

// referenceAt reads a reference starting at i of runes: it, where it ends, and whether one starts
// there.
func referenceAt(runes []rune, i int, repository, host string) (Reference, int, bool) {
	if !atWordBoundary(runes, i) {
		return Reference{}, 0, false
	}
	for _, keyword := range keywords {
		j, ok := foldPrefix(runes, i, keyword)
		if !ok {
			continue
		}
		k := j
		for k < len(runes) && isPySpace(runes[k]) {
			k++
		}
		if k == j {
			return Reference{}, 0, false
		}
		start := -1
		if k < len(runes) && runes[k] == '#' {
			start = k + 1
		} else if at, ok := foldPrefix(runes, k, "https://"+host+"/"+repository+"/"); ok {
			if end, ok := foldPrefix(runes, at, "issues/"); ok {
				start = end
			} else if end, ok := foldPrefix(runes, at, "pull/"); ok {
				start = end
			}
		}
		if start < 0 {
			return Reference{}, 0, false
		}
		end := start
		for end < len(runes) && isPyDigit(runes[end]) {
			end++
		}
		if end == start || !atWordBoundary(runes, end) {
			return Reference{}, 0, false
		}
		number, err := strconv.Atoi(asciiDigits(runes[start:end]))
		if err != nil {
			return Reference{}, 0, false
		}
		return Reference{keyword, number}, end, true
	}
	return Reference{}, 0, false
}

// WorkIssueNumber is the number of the issue the first line of body names in repository on
// github.com; ok is false without one.
func WorkIssueNumber(body, repository string) (int, bool) {
	line, _, _ := strings.Cut(body, "\n")
	found := References(line, repository, "")
	if len(found) == 0 {
		return 0, false
	}
	return found[0].Number, true
}

// AuthorizedFix is whether the description's first line and its marked field report both
// authorize no issue: `Work issue: none, authorized fix`, and no reference of repository on host
// (none checked where repository is "").
func AuthorizedFix(body, repository, host string) bool {
	first, _, _ := strings.Cut(body, "\n")
	first = strings.TrimFunc(first, isPySpace)
	start, end := strings.Index(body, FieldReportBegin), strings.Index(body, FieldReportEnd)
	if !authorizedFixLine.MatchString(first) || start < 0 || end <= start {
		return false
	}
	if repository != "" && len(References(body, repository, host)) > 0 {
		return false
	}
	return authorizedFixHeader.MatchString(body[start+len(FieldReportBegin) : end])
}

// The character classes of Python's str and re where Go's differ: Go's regexp reads \s, \w, \d
// and \b as ASCII, Python's as Unicode.

// isPySpace is Python's str.isspace of one character, which re's \s matches too.
func isPySpace(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

// isPyWord is a character re's \w matches: a letter, a number or the underscore.
func isPyWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

// isPyDigit is a character re's \d matches: a decimal digit of any script.
func isPyDigit(r rune) bool { return unicode.Is(unicode.Nd, r) }

// digitValue is the value of a decimal digit, as Python's int reads it: Unicode lays every script's
// digits out in runs of ten from its zero.
func digitValue(r rune) int {
	for _, rg := range unicode.Nd.R16 {
		if r >= rune(rg.Lo) && r <= rune(rg.Hi) {
			return int(r-rune(rg.Lo)) % 10
		}
	}
	for _, rg := range unicode.Nd.R32 {
		if r >= rune(rg.Lo) && r <= rune(rg.Hi) {
			return int(r-rune(rg.Lo)) % 10
		}
	}
	return -1
}

// asciiDigits is a run of decimal digits of any script written in ASCII digits.
func asciiDigits(digits []rune) string {
	var b strings.Builder
	for _, r := range digits {
		b.WriteByte(byte('0' + digitValue(r)))
	}
	return b.String()
}

// atWordBoundary is re's \b at position i of runes: a word character on one side only.
func atWordBoundary(runes []rune, i int) bool {
	before := i > 0 && isPyWord(runes[i-1])
	after := i < len(runes) && isPyWord(runes[i])
	return before != after
}

// foldPrefix is whether runes at i begin with word, case ignored as re.IGNORECASE ignores it; and
// where word ends in runes.
func foldPrefix(runes []rune, i int, word string) (int, bool) {
	for _, w := range word {
		if i >= len(runes) || !equalFold(runes[i], w) {
			return 0, false
		}
		i++
	}
	return i, true
}

func equalFold(a, b rune) bool {
	if a == b {
		return true
	}
	for f := unicode.SimpleFold(a); f != a; f = unicode.SimpleFold(f) {
		if f == b {
			return true
		}
	}
	return false
}
