package checks

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
)

var (
	facetOf   = regexp.MustCompile(`^(.*\d)\.?([a-z])$`) // a facet of an item: F31.a
	commentAt = regexp.MustCompile(`(?m)^\s*(?://|#|--|/?\*)\s*((?i:traces|serves)):\s*(.+?)\s*(?:\*/)?\s*$`)
)

// ids splits a list of ids: "R1, R2" or "R1 R2", quotes taken off.
func ids(s string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		out = append(out, strings.Trim(f, `"'`))
	}
	return out
}

// wholeIDs gives for each of to that is a part of an item (R1.b) the ID of the item, and of its first part, which says
// whether the item has parts.
func wholeIDs(to []string) []string {
	var out []string
	for _, id := range to {
		if m := facetOf.FindStringSubmatch(id); m != nil {
			out = append(out, m[1], m[1]+".a")
		}
	}
	return out
}

// traceIDs gives the IDs that make a trace to one of to good: each itself, and a facet in its form with a dot, as the
// text of its item gives it (F31a is F31.a).
func traceIDs(to []string) []string {
	out := slices.Clone(to)
	for _, id := range to {
		if m := facetOf.FindStringSubmatch(id); m != nil {
			out = append(out, m[1]+"."+m[2])
		}
	}
	return out
}

// comments gives the values of the comment lines `<key>: ...` of a code file, in any letter case. The word that SE's
// messages use is serves; traces counts as well.
func comments(b []byte, keys ...string) []string {
	low := bytes.ToLower(b) // most files name none, and the pattern below is slow
	if !slices.ContainsFunc(keys, func(k string) bool { return bytes.Contains(low, []byte(k+":")) }) {
		return nil
	}
	var out []string
	for _, m := range commentAt.FindAllSubmatch(b, -1) {
		if slices.Contains(keys, strings.ToLower(string(m[1]))) {
			out = append(out, string(m[2]))
		}
	}
	return out
}
