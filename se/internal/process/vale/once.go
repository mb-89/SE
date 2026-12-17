package vale

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"se/internal/msg"
)

// minOnce is the fewest words of a sentence that the repeat check compares (F32.b: each fact once).
const minOnce = 12

var (
	fence    = regexp.MustCompile("^\\s*(```|~~~)")
	codeSpan = regexp.MustCompile("`[^`]*`")
	word     = regexp.MustCompile(`[\p{L}\p{N}'’-]+`)
	stop     = regexp.MustCompile(`[.!?]+(\s|$)|\|`)
	block    = regexp.MustCompile(`^\s*(#{1,6}\s|[-*+]\s|\d+[.)]\s|\|)`)
)

// place is where a sentence starts.
type place struct {
	path string
	line int
}

// sentencesOf gives each sentence of the prose of a Markdown text with the line it starts on, as its words in
// lower case joined by one space. Front matter, fenced code and code spans are no prose. A sentence ends at ".",
// "!" or "?" before a space, at a table cell, and at the end of its block (a blank line, a heading, a list item).
func sentencesOf(text []byte) []struct {
	words string
	line  int
} {
	var out []struct {
		words string
		line  int
	}
	var cur []string
	start := 0
	end := func() {
		if len(cur) > 0 {
			out = append(out, struct {
				words string
				line  int
			}{strings.Join(cur, " "), start})
		}
		cur = nil
	}
	lines := strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n")
	inFence, inFront := false, len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"
	for i, l := range lines {
		switch {
		case inFront:
			inFront = i == 0 || strings.TrimSpace(l) != "---"
			continue
		case fence.MatchString(l):
			inFence = !inFence
			end()
			continue
		case inFence:
			continue
		}
		if strings.TrimSpace(l) == "" || block.MatchString(l) {
			end()
		}
		l = codeSpan.ReplaceAllString(l, " ")
		ends := stop.FindAllStringIndex(l, -1)
		at := 0
		for _, piece := range append(ends, []int{len(l), len(l)}) {
			for _, w := range word.FindAllString(l[at:piece[0]], -1) {
				if len(cur) == 0 {
					start = i + 1
				}
				cur = append(cur, strings.ToLower(w))
			}
			if piece[0] < len(l) {
				end()
			}
			at = piece[1]
		}
	}
	end()
	return out
}

// Repeats finds each sentence of 12 or more words that appears in two items (F32.b). The first item in path order
// keeps it; each other item with it gets one finding at the sentence's line. Case and spaces do not count.
func Repeats(texts map[string][]byte, levels Levels) []msg.Finding {
	sev := levels.severity(OnceRule, "warning")
	if sev == "" {
		return nil
	}
	paths := make([]string, 0, len(texts))
	for p := range texts {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	first := map[string]place{}
	var out []msg.Finding
	seen := map[string]bool{}
	for _, p := range paths {
		for _, s := range sentencesOf(texts[p]) {
			if strings.Count(s.words, " ")+1 < minOnce {
				continue
			}
			f, ok := first[s.words]
			if !ok {
				first[s.words] = place{p, s.line}
				continue
			}
			if f.path == p {
				continue
			}
			id := fmt.Sprintf("%s:%d", p, s.line)
			if seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, finding(OnceRule, sev, p, s.line, "",
				fmt.Sprintf("the sentence %q is also in %s:%d", clip(s.words), f.path, f.line),
				"each fact is written once: a sentence of 12 or more words stands in one item only",
				fmt.Sprintf("keep the sentence in %s and link to it here, or say what differs", f.path)))
		}
	}
	sortByID(out)
	return out
}

// clip shortens a sentence for a cause: its first eight words.
func clip(s string) string {
	ws := strings.Fields(s)
	if len(ws) <= 8 {
		return s
	}
	return strings.Join(ws[:8], " ") + " ..."
}
