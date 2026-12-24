package items

import (
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/vc/idform"
)

// The mark of the backlog (F53.a): the front matter of an item says state: backlogged, and why in reason.

// IsItem says whether the page with the text b is an item: its front matter names its ID.
func IsItem(b []byte) bool { return idform.ItemID(b) != "" }

// Mark reads the mark of the page with the text b: whether it is an item, whether that is in the backlog, and why.
func Mark(b []byte) (item bool, reason string, parked bool) {
	reason, parked = Backlog(b)
	return IsItem(b), reason, parked
}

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
