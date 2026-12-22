package retro

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// The hotspots of the repository (LN2.8, F22.g): files that many cards change, copies and old names, all by
// measurement. Everything here is a pure function of a Tree that the caller read once.

// Limits are the settings of the measure.
type Limits struct {
	Cards    int      // the distinct cards from which a file is central
	Days     int      // the days back whose commits count as churn
	CopyPct  int      // the share in percent from which two files are a copy
	OldWords []string // the words of an old name
	Ignore   []string // path globs that no measure reads
}

// DefaultLimits are the limits of a project that sets none.
func DefaultLimits() Limits {
	return Limits{Cards: 5, Days: 30, CopyPct: 80, OldWords: []string{"old", "legacy", "v1"}}
}

// Bulk is the number of files from which a commit is a bulk change: it says nothing about one file. The oldest
// commit of a shallow clone is one, as Git shows every file in it.
const Bulk = 200

// Change is one commit: its subject and the files it changed.
type Change struct {
	ID, Subject string
	Files       []string
}

// Tree is what the measure reads.
type Tree struct {
	Files   map[string][]byte // the repository: each path, with its text when it is code
	Changes []Change          // the commits of the time window
}

// Hotspot is one row: a file with what was found.
type Hotspot struct {
	Kind    string // Central, Copy or Old
	File    string
	Commits int
	Cards   int
	Finding string
}

// The kinds of a hotspot.
const (
	Central = "central"
	Copy    = "copy"
	Old     = "old name"
)

// Hotspots gives the central files, the most cards first, then the copies, then the old names.
func Hotspots(t Tree, l Limits) []Hotspot {
	files := map[string][]byte{}
	for p, b := range t.Files {
		if !skipped(p, l.Ignore) && !generated.Match(b) && !bytes.Contains(b, []byte{0}) && len(b) <= 1<<20 {
			files[p] = b
		}
	}
	commits, cards := churn(t.Changes)
	row := func(kind, file, finding string) Hotspot {
		return Hotspot{Kind: kind, File: file, Commits: commits[file], Cards: len(cards[file]), Finding: finding}
	}
	order := slices.Sorted(maps.Keys(files))
	var out []Hotspot
	for _, p := range order {
		if len(cards[p]) >= l.Cards && len(files[p]) > 0 {
			out = append(out, row(Central, p, count(bytes.Count(files[p], []byte("\n")), "line", "lines")))
		}
	}
	slices.SortStableFunc(out, func(a, b Hotspot) int { return cmp.Compare(b.Cards, a.Cards) })
	for _, c := range copies(files, order, l.CopyPct) {
		out = append(out, row(Copy, c[0], c[1]))
	}
	for _, p := range order {
		if slices.ContainsFunc(words(p), func(w string) bool { return slices.Contains(l.OldWords, w) }) {
			out = append(out, row(Old, p, "the path has an old name"))
		}
	}
	return out
}

// skipped says whether no measure reads the path: test data, foreign code, and the person's globs.
func skipped(p string, ignore []string) bool {
	for _, d := range strings.Split(path.Dir(p), "/") {
		if d == "testdata" || d == "vendor" || d == "node_modules" {
			return true
		}
	}
	return slices.ContainsFunc(ignore, func(g string) bool {
		ok, _ := path.Match(g, p)
		return ok || strings.HasPrefix(p, strings.TrimSuffix(g, "*")) && strings.HasSuffix(g, "/*")
	})
}

var generated = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`)

var (
	cardID    = regexp.MustCompile(`^[A-Z]+[0-9]+(\.[0-9]+)*\b`)
	workMerge = regexp.MustCompile(`work/([A-Z]+[0-9]+(?:\.[0-9]+)*)`)
	pullID    = regexp.MustCompile(`\(#([0-9]+)\)$`)
)

// CardOf gives the card of a commit: the ID at the start of its subject, the branch work/<ID> of a merge, the
// number of its pull request, else the commit itself.
func CardOf(c Change) string {
	if id := cardID.FindString(c.Subject); id != "" {
		return id
	}
	if m := workMerge.FindStringSubmatch(c.Subject); m != nil {
		return m[1]
	}
	if m := pullID.FindStringSubmatch(c.Subject); m != nil {
		return "#" + m[1]
	}
	return c.ID
}

// churn gives the commits and the distinct cards of each file. A bulk change counts for no file.
func churn(cs []Change) (commits map[string]int, cards map[string]map[string]bool) {
	commits, cards = map[string]int{}, map[string]map[string]bool{}
	for _, c := range cs {
		if len(c.Files) >= Bulk {
			continue
		}
		for _, f := range c.Files {
			commits[f]++
			if cards[f] == nil {
				cards[f] = map[string]bool{}
			}
			cards[f][CardOf(c)] = true
		}
	}
	return commits, cards
}

// The number of lines from which a file can be judged as a copy, and the files from which a line is too common to count.
const (
	copyLines  = 20
	commonFrom = 6
)

// copies gives each file whose lines are those of a file before it, with that file and the share: a pair is a copy when
// the smaller file has pct percent of its lines in the other. Empty lines and lines that many files have do not count.
func copies(files map[string][]byte, order []string, pct int) [][2]string {
	lines, in := map[string][]string{}, map[string][]string{} // file -> its lines; line -> its files
	for _, p := range order {
		seen := map[string]bool{}
		for _, l := range strings.Split(string(files[p]), "\n") {
			if l = strings.TrimSpace(l); l != "" && !seen[l] {
				seen[l] = true
				in[l], lines[p] = append(in[l], p), append(lines[p], l)
			}
		}
	}
	for p := range lines {
		lines[p] = slices.DeleteFunc(lines[p], func(l string) bool { return len(in[l]) >= commonFrom })
	}
	var out [][2]string
	for _, p := range order {
		if len(lines[p]) < copyLines {
			continue
		}
		both := map[string]int{}
		for _, l := range lines[p] {
			for _, q := range in[l] {
				if q < p && len(lines[q]) >= copyLines {
					both[q]++
				}
			}
		}
		best, share := "", 0
		for _, q := range slices.Sorted(maps.Keys(both)) {
			if s := both[q] * 100 / min(len(lines[p]), len(lines[q])); s >= pct && s > share {
				best, share = q, s
			}
		}
		if best != "" {
			out = append(out, [2]string{p, fmt.Sprintf("same as `%s` (%d %% of the lines)", best, share)})
		}
	}
	return out
}

// words splits a name into words: at a sign that is no letter or digit, and at each change from a lower to an
// upper case letter.
func words(s string) []string {
	var out []string
	cur, last := "", rune(0)
	for _, r := range s {
		letter := unicode.IsLetter(r) || unicode.IsDigit(r)
		if cur != "" && (!letter || unicode.IsUpper(r) && !unicode.IsUpper(last)) {
			out = append(out, strings.ToLower(cur))
			cur = ""
		}
		if letter {
			cur += string(r)
		}
		last = r
	}
	if cur != "" {
		out = append(out, strings.ToLower(cur))
	}
	return out
}
