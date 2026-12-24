package checks

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"se/internal/api"
	"se/internal/items"
	"se/internal/vc"
	wstate "se/internal/work/state"
	"slices"
	"strconv"
	"strings"
)

// isCode: a source file of a language (the trace and block-list rules read it).
func isCode(p string) bool {
	return slices.Contains([]string{".go", ".py", ".js", ".jsx", ".ts", ".tsx", ".rs", ".java", ".kt", ".c", ".h",
		".cpp", ".cs", ".rb", ".swift", ".php"}, path.Ext(p))
}

var (
	facetOf   = regexp.MustCompile(`^(.*\d)\.?([a-z])$`) // a facet of an item: F31.a
	commentAt = regexp.MustCompile(`(?m)^\s*(?://|#|--|/?\*)\s*((?i:traces|serves)):\s*(.+?)\s*(?:\*/)?\s*$`)
)

// item is the front matter of a Markdown item (C30): id, kind, state, template, and what it traces to (`traces` or `serves`, D2).
type item struct {
	id, kind, state, template string
	traces                    []string
}

// itemOf reads the front matter of a Markdown file; false when it is no item (vc.ItemID).
func itemOf(b []byte) (item, bool) {
	var it item
	for k, v := range vc.FrontKeys(b) {
		switch k {
		case "id":
			it.id = v
		case "kind":
			it.kind = v
		case "state":
			it.state = v
		case "template":
			it.template = v
		case "traces", "serves":
			it.traces = append(it.traces, wstate.List(v)...)
		}
	}
	return it, vc.ItemID(b) != ""
}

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

// tracesOf gives the name of the item or the code file p and what it traces to; a name of "" when p needs no trace. A
// code file with no serves line has none (nil).
func tracesOf(p string, b []byte) (name string, to []string) {
	if path.Ext(p) == ".md" {
		it, ok := itemOf(b)
		if !ok || it.kind == "story" || it.state == "backlogged" || items.IsRaid(it.template) { // a risk serves nothing
			return "", nil
		}
		return it.id, it.traces
	}
	lines := comments(b, "serves", "traces")
	if len(lines) == 0 {
		return p, nil
	}
	to = []string{}
	for _, l := range lines {
		to = append(to, ids(l)...)
	}
	return p, to
}

// comments gives the values of the comment lines `<key>: ...` of a code file, in any letter case. The word that SE's
// messages use is serves; traces counts as well.
func comments(b []byte, keys ...string) []string {
	low := bytes.ToLower(b) // most files name none, and the pattern below is slow
	if !slices.ContainsFunc(keys, func(k string) bool { return bytes.Contains(low, []byte(k)) }) {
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

// lineOf is the line of the first s in b, or 0.
func lineOf(b []byte, s string) int {
	i := strings.Index(string(b), s)
	if i < 0 {
		return 0
	}
	return strings.Count(string(b[:i]), "\n") + 1
}

func itoa(n int) string { return strconv.Itoa(n) }

// few names the first three of the ids and counts the rest.
func few(ids []string) string {
	if len(ids) <= 3 {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(ids[:3], ", "), len(ids)-3)
}

// once gives each of ids once, in their order.
func once(ids []string) []string {
	var out []string
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func place(f api.Finding) string {
	if f.Line > 0 {
		return f.Path + ":" + itoa(f.Line)
	}
	return f.Path
}

// noItemHas is in the cause of chk-028 for a file that serves something, and names what nobody has beside it.
const noItemHas = ", and no item has the ID"

// shownReqs is the number of requirements of one state up to which se check --trace names each.
const shownReqs = 30
