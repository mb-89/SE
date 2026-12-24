package items

import (
	"se/internal/items/itemkit"
	"se/internal/vc"
)

// Mark reads the mark of the backlog of the page with the text b (F53.a): whether it is an item, whether that is in the
// backlog, and why.
func Mark(b []byte) (item bool, reason string, parked bool) {
	reason, parked = itemkit.Backlog(b)
	return vc.ItemID(b) != "", reason, parked
}
