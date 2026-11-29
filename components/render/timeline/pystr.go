package timeline

import (
	"strings"
	"unicode"
)

// This file holds the character classes of Python's str and re as timeline.py reads text with
// them, where Go's differ: Go's regexp reads \s, \w, \d and \b as ASCII, Python's as Unicode.

// isSpace is Python's str.isspace of one character, which re's \s matches too: Go's
// unicode.IsSpace and the four separators U+001C to U+001F.
func isSpace(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

// isWord is a character re's \w matches: a letter, a number or the underscore.
func isWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

// isDigit is a character re's \d matches: a decimal digit of any script.
func isDigit(r rune) bool { return unicode.Is(unicode.Nd, r) }

// digitValue is the value of a decimal digit, as Python's int reads it: Unicode lays every script's
// digits out in runs of ten from its zero, so the value is the distance from the run's start.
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

// strip is Python's str.strip(): s without the whitespace at either end.
func strip(s string) string { return strings.TrimFunc(s, isSpace) }

// fields is Python's str.split(): the runs of s between whitespace.
func fields(s string) []string { return strings.FieldsFunc(s, isSpace) }

// splitLines is Python's str.splitlines(): s cut at every line boundary Python knows, \r\n as one.
func splitLines(s string) []string {
	var lines []string
	start := 0
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
			lines = append(lines, string(runes[start:i]))
			if runes[i] == '\r' && i+1 < len(runes) && runes[i+1] == '\n' {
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

// atWordBoundary is re's \b at position i of runes: a word character on one side only.
func atWordBoundary(runes []rune, i int) bool {
	before := i > 0 && isWord(runes[i-1])
	after := i < len(runes) && isWord(runes[i])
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
