package items

import (
	"se/internal/vc"
)

// The mark of the backlog (F53.a): the front matter of an item says state: backlogged, and why in reason.

// Mark reads the mark of the page with the text b: whether it is an item, whether that is in the backlog, and why.
func Mark(b []byte) (item bool, reason string, parked bool) {
	reason, parked = Backlog(b)
	return vc.ItemID(b) != "", reason, parked
}

// Backlog says whether the item with the text b is in the backlog, and why; false for a text that is no item.
func Backlog(b []byte) (reason string, in bool) {
	if h := headOf(b); h.id != "" && h.state == Backlogged {
		return h.reason, true
	}
	return "", false
}
