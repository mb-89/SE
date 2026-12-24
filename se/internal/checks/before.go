package checks

import (
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/items"
)

// NewIn gives the findings of the rules on the text that an edit will leave in the file p of the project, without those that the file
// has now: the break of somebody else stops no edit. They are the rules that read one file and nothing of another module.
func NewIn(x sio.IO, p, text string, rules []string) (out []Finding) {
	if items.Planted(p) || !slices.ContainsFunc(Before(), func(id string) bool { return slices.Contains(rules, id) }) {
		return nil
	}
	b, _ := x.Files.Read(p) // none: a new file
	t := newRun(x)
	was, had, more := t.breaks(p, b, rules), map[string]int{}, map[string]int{}
	at := func(text string, f Finding) string { // the break with its line: one that only moved is no new one
		ls := strings.Split(text, "\n")
		return f.Rule + f.Cause + "\n" + ls[max(0, min(f.Line, len(ls))-1)]
	}
	for _, f := range was {
		had[at(string(b), f)]++
		more[f.Rule+f.Cause]--
	}
	now := t.breaks(p, []byte(text), rules)
	for _, f := range now {
		more[f.Rule+f.Cause]++
	}
	for _, f := range now {
		if k := at(text, f); had[k] > 0 {
			had[k]--
		} else if more[f.Rule+f.Cause] > 0 { // a line that broke the rule before may still do so
			more[f.Rule+f.Cause]--
			out = append(out, f)
		}
	}
	return out
}

// Before gives the rules that can look at a text before it is written: their doors in the manifest hold write.
func Before() []string {
	ids := proseRules()
	for _, r := range fileRules(nil) {
		if r.before() {
			ids = append(ids, r.id)
		}
	}
	return ids
}

// breaks runs these rules on the bytes b of the file p, and keeps nothing.
func (t *checkRun) breaks(p string, b []byte, rules []string) (out []Finding) {
	if isProse(t.x, p) {
		out = slices.DeleteFunc(Prose(b), func(f Finding) bool { return !slices.Contains(rules, f.Rule) })
	}
	for _, r := range fileRules(t.formats) {
		if !r.before() || !slices.Contains(rules, r.id) || !r.reads(p) {
			continue
		}
		for _, f := range r.find(t.x, t, p, b) {
			f.Rule = r.id
			out = append(out, f)
		}
	}
	return out
}
