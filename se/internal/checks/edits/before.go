// Package edits looks at an edit before it is written.
package edits

import (
	"strings"

	"se/internal/checks"
	"se/internal/checks/store"
	sio "se/internal/io"
	"se/internal/items"
)

// NewIn gives the findings of the rules on the text that an edit will leave in the file p of the project, without those that the file
// has now: the break of somebody else stops no edit. They are the rules that read one file and nothing of another module.
func NewIn(x sio.IO, p, text string, rules []string) (out []store.Finding) {
	if items.Planted(p) {
		return nil
	}
	breaks := checks.Breaks(x)
	var was []store.Finding
	b, err := x.Files.Read(p)
	if err == nil { // a new file has no break yet
		was = breaks(p, b, rules)
	}
	had, more := map[string]int{}, map[string]int{}
	at := func(text string, f store.Finding) string { // the break with its line: one that only moved is no new one
		ls := strings.Split(text, "\n")
		return f.Rule + f.Cause + "\n" + ls[max(0, min(f.Line, len(ls))-1)]
	}
	for _, f := range was {
		had[at(string(b), f)]++
		more[f.Rule+f.Cause]--
	}
	now := breaks(p, []byte(text), rules)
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
