package checks

import (
	"slices"
	"strings"

	"se/internal/checks/finds"
	"se/internal/checks/wording"
	sio "se/internal/io"
	"se/internal/items"
)

// NewIn gives the findings of the rules on the text that an edit will leave in the file p of the project, without those that the file
// has now: the break of somebody else stops no edit. They are the rules that read one file and nothing of another module.
func NewIn(x sio.IO, p, text string, rules []string) (out []finds.Finding) {
	if items.Planted(p) {
		return nil
	}
	t := newRun(x)
	var was []finds.Finding
	b, err := x.Files.Read(p)
	if err == nil { // a new file has no break yet
		was = t.breaks(p, b, rules)
	}
	had, more := map[string]int{}, map[string]int{}
	at := func(text string, f finds.Finding) string { // the break with its line: one that only moved is no new one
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

// breaks runs those of the rules that can look before a write (rule.before) on the bytes b of the file p, and keeps nothing.
func (t *checkRun) breaks(p string, b []byte, rules []string) (out []finds.Finding) {
	if isProse(t.X, p) {
		out = slices.DeleteFunc(wording.Check(b), func(f finds.Finding) bool { return !slices.Contains(rules, f.Rule) })
	}
	for _, r := range fileRules(t.formats) {
		if !r.before() || !slices.Contains(rules, r.id) || !r.reads(p) {
			continue
		}
		for _, f := range r.find(t.X, t, p, b) {
			f.Rule = r.id
			out = append(out, f)
		}
	}
	return out
}
