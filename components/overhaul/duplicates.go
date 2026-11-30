// se:template se/go-package 1.0.0

package overhaul

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A duplicate block is at least Window lines alike, Meaningful of them with MinChars characters
// or more; a block written more than Common times is an idiom, not a copy. Near-duplicate
// functions have MinTokens tokens or more and share NearAlike percent of their Shingle-token
// shingles, a shingle in more than Common functions being an idiom. Each list of the longest
// shows Top entries.
const (
	Window     = 6
	Meaningful = 4
	MinChars   = 10
	MinTokens  = 40
	Shingle    = 8
	NearAlike  = 75
	Common     = 8
	Top        = 10
)

var (
	// pyImport is a Python import statement; entry, the lines every script ends with
	// (templates/python-script.md): a duplicate block leaves both out (copied).
	pyImport = regexp.MustCompile(`^(?:import|from)\s+[\w.]+`)
	entry    = map[string]bool{`if __name__ == "__main__":`: true, "raise SystemExit(se_script.run(main))": true}
)

// splitLines splits text into lines as Python's str.splitlines does.
func splitLines(text string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		switch r {
		case '\r':
			lines = append(lines, text[start:i])
			if i+1 < len(text) && text[i+1] == '\n' {
				size = 2
			}
			start = i + size
		case '\n', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
			lines = append(lines, text[start:i])
			start = i + size
		}
		i += size
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}
	return lines
}

// meaningful is a line stripped, empty where it is blank or a comment.
func meaningful(line string, golang bool) string {
	stripped := strings.TrimSpace(line)
	if stripped == "" || (!golang && strings.HasPrefix(stripped, "#")) ||
		(golang && (strings.HasPrefix(stripped, "//") || strings.HasPrefix(stripped, "/*"))) {
		return ""
	}
	return stripped
}

// copiedLines are the lines of one file as a copy is compared, numbered from 1: the meaningful
// ones, imports and a script's template entry left out (no helper could share what every file must
// write), and in Go the package clause and the import declarations.
func copiedLines(file, source string, golang goFile) [][2]string {
	isGo := isGo(file)
	var kept [][2]string
	for number, raw := range splitLines(source) {
		text := meaningful(raw, isGo)
		if text == "" {
			continue
		}
		if isGo {
			if golang.imports[number+1] || strings.HasPrefix(text, "package ") {
				continue
			}
		} else if pyImport.MatchString(text) || entry[text] {
			continue
		}
		kept = append(kept, [2]string{strconv.Itoa(number + 1), text})
	}
	return kept
}

// Duplicate is a run of lines written alike in two places.
type Duplicate struct {
	Lines int    `json:"lines"`
	A     string `json:"a"`
	B     string `json:"b"`
}

type place struct {
	file  string
	start int
}

type pair struct {
	a, b place
}

// duplicateBlocks are runs of Window or more lines written alike in two places, blank, comment
// and import lines aside (copiedLines).
func duplicateBlocks(code *codeModel) []Duplicate {
	lines := map[string][][2]string{}
	files := sortedKeys(code.sources)
	for _, file := range files {
		lines[file] = copiedLines(file, code.sources[file], code.golang[file])
	}
	windows := map[string][]place{}
	var order []string
	for _, file := range files {
		kept := lines[file]
		for start := 0; start+Window <= len(kept); start++ {
			texts := make([]string, Window)
			long := 0
			for i := range texts {
				texts[i] = kept[start+i][1]
				if utf8.RuneCountInString(texts[i]) >= MinChars {
					long++
				}
			}
			if long < Meaningful {
				continue
			}
			key := strings.Join(texts, "\x00")
			if _, ok := windows[key]; !ok {
				order = append(order, key)
			}
			windows[key] = append(windows[key], place{file, start})
		}
	}
	pairs := map[pair]bool{}
	for _, key := range order {
		places := windows[key]
		if len(places) < 2 || len(places) > Common {
			continue
		}
		for i, a := range places {
			for _, b := range places[i+1:] {
				if a.file != b.file || b.start-a.start >= Window {
					pairs[pair{a, b}] = true
				}
			}
		}
	}
	sortedPairs := make([]pair, 0, len(pairs))
	for p := range pairs {
		sortedPairs = append(sortedPairs, p)
	}
	sort.Slice(sortedPairs, func(i, j int) bool {
		x, y := sortedPairs[i], sortedPairs[j]
		if x.a != y.a {
			return x.a.file < y.a.file || (x.a.file == y.a.file && x.a.start < y.a.start)
		}
		return x.b.file < y.b.file || (x.b.file == y.b.file && x.b.start < y.b.start)
	})
	var found []Duplicate
	for _, p := range sortedPairs {
		if pairs[pair{place{p.a.file, p.a.start - 1}, place{p.b.file, p.b.start - 1}}] {
			continue // inside a longer run, reported from its start
		}
		length := Window
		for pairs[pair{place{p.a.file, p.a.start + length - Window + 1}, place{p.b.file, p.b.start + length - Window + 1}}] {
			length++
		}
		span := func(at place) string {
			kept := lines[at.file]
			return fmt.Sprintf("%s:%s-%s", at.file, kept[at.start][0], kept[at.start+length-1][0])
		}
		found = append(found, Duplicate{Lines: length, A: span(p.a), B: span(p.b)})
	}
	sort.SliceStable(found, func(i, j int) bool {
		if found[i].Lines != found[j].Lines {
			return found[i].Lines > found[j].Lines
		}
		return found[i].A < found[j].A
	})
	return found
}

// spanLines reads a span `path:first-last`.
func spanLines(span string) (string, int, int) {
	at := strings.LastIndex(span, ":")
	first, last, _ := strings.Cut(span[at+1:], "-")
	a, _ := strconv.Atoi(first)
	b, _ := strconv.Atoi(last)
	return span[:at], a, b
}

// helpers are the helpers the duplicate blocks ask for: each group of places that blocks join, a
// place joining every block whose span overlaps it in the same file, the most places first.
func helpers(blocks []Duplicate) [][]string {
	unique := map[string]bool{}
	for _, block := range blocks {
		unique[block.A], unique[block.B] = true, true
	}
	spans := sortedKeys(unique)
	parent := map[string]string{}
	for _, span := range spans {
		parent[span] = span
	}
	var root func(string) string
	root = func(span string) string {
		for parent[span] != span {
			parent[span] = parent[parent[span]]
			span = parent[span]
		}
		return span
	}
	for _, block := range blocks {
		parent[root(block.A)] = root(block.B)
	}
	for i, one := range spans {
		for _, other := range spans[i+1:] {
			file, start, end := spanLines(one)
			otherFile, otherStart, otherEnd := spanLines(other)
			if file == otherFile && start <= otherEnd && otherStart <= end {
				parent[root(one)] = root(other)
			}
		}
	}
	groups := map[string][]string{}
	var roots []string
	for _, span := range spans {
		r := root(span)
		if _, ok := groups[r]; !ok {
			roots = append(roots, r)
		}
		groups[r] = append(groups[r], span)
	}
	found := make([][]string, 0, len(roots))
	for _, r := range roots {
		found = append(found, groups[r])
	}
	sort.SliceStable(found, func(i, j int) bool {
		if len(found[i]) != len(found[j]) {
			return len(found[i]) > len(found[j])
		}
		return lessStrings(found[i], found[j])
	})
	return found
}

// lessStrings compares two lists of strings as Python compares lists.
func lessStrings(a, b []string) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return len(a) < len(b)
}
