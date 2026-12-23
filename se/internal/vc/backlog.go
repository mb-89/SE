package vc

import (
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/keep"
)

// The mark of the backlog (F53.a): the front matter of an item says state: backlogged, and why in reason.

// Backlogged is the state of an item in the backlog.
const Backlogged = "backlogged"

// Mark reads the mark of the page with the text b: whether it is an item, whether that is in the backlog, and why.
func Mark(b []byte) (item bool, reason string, parked bool) {
	reason, parked = Backlog(b)
	return ItemID(b) != "", reason, parked
}

// Backlog says whether the item with the text b is in the backlog, and why; false for a text that is no item.
func Backlog(b []byte) (reason string, in bool) {
	if ItemID(b) == "" {
		return "", false
	}
	f, _ := keep.Cut(b)
	why := ""
	for l := range strings.Lines(keep.LF(f.Head)) {
		switch k, v, _ := strings.Cut(l, ":"); k {
		case "state":
			in = strings.Trim(strings.TrimSpace(v), `"'`) == Backlogged
		case "reason":
			_ = yaml.Unmarshal([]byte(v), &why)
		}
	}
	if !in {
		return "", false
	}
	return why, true
}
