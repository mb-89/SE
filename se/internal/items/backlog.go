package items

import (
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/vc"
)

// The mark of the backlog (F53.a) has two forms. The front matter of an item says state: backlogged, and why in reason. Or the text of a single
// row or line begins with "Backlogged:", and the reason follows.

// IsItem says whether the page with the text b is an item: its front matter names its ID.
func IsItem(b []byte) bool { return vc.ItemID(b) != "" }

// Backlog says whether the item with the text b is in the backlog, and why; false for a text that is no item.
func Backlog(b []byte) (reason string, in bool) {
	id, _, state, _, _ := itemHead(b)
	if id == "" || state != backlogged {
		return "", false
	}
	head, _, _ := fenced(string(b))
	for l := range strings.Lines(head) {
		if k, v, _ := strings.Cut(l, ":"); k == "reason" {
			_ = yaml.Unmarshal([]byte(v), &reason)
		}
	}
	return reason, true
}

// aRow is a row or a line that marks itself: its ID, and the reason. A part that is in the backlog, as in "d. Backlogged: ...", marks nothing: the
// item stays in the work with all its parts.
var aRow = regexp.MustCompile(`(?im)^\s*(?:[-*+]\s+|\|\s*|#+\s+)?[*_` + "`" + `]*(` + IDText + `)[*_` + "`" + `]*\s*[:.|]?[*_]*\s*backlogged\s*:[*_]*\s*([^|\n]*)`)

// Marks gives the ID and the reason of each item that the page with the text b marks itself. It needs no process and no kind of the page, so
// a hook can ask it.
func Marks(b []byte) map[string]string {
	out := map[string]string{}
	if why, in := Backlog(b); in {
		out[vc.ItemID(b)] = why
	}
	for _, m := range aRow.FindAllSubmatch(b, -1) {
		out[string(m[1])] = strings.TrimSpace(strings.ReplaceAll(string(m[2]), "\r", ""))
	}
	return out
}
