package state

import (
	"slices"
	"strings"

	sio "se/internal/io"
)

// Item is one node of the trace (C30): its id, kind, gate (a decision only), file and the ids it rests on, a part of an item
// as it names it (F1.a). A code file and a test are items too.
type Item struct {
	ID, Kind, Gate, Path string
	Title, State, Reason string // State is "backlogged" for an item in the backlog, with its Reason
	Traces               []string
}

// Items gives the trace of the project (E6, C30).
type Items func(x sio.IO) ([]Item, error)

// Definition is a thing with an ID that a page defines. Own is of the page itself, not of a part of it.
type Definition struct {
	ID, Kind, Text string
	Own            bool
}

// Definitions gives what the text of the page p defines.
type Definitions func(p, text string) []Definition

// partOf gives the item and the letter of a part of it: F1 and a for F1.a, "" for any other ID.
func partOf(id string) (whole, letter string) {
	if len(id) < 3 || id[len(id)-1] < 'a' || id[len(id)-1] > 'z' {
		return "", ""
	}
	whole, letter = id[:len(id)-1], id[len(id)-1:]
	whole = strings.TrimSuffix(whole, ".")
	if last := whole[len(whole)-1]; last < '0' || last > '9' {
		return "", ""
	}
	return whole, letter
}

// suspects gives the items to rework, those that rest on a changed item, and the items to check, all that rest on these, to
// the end of the trace. A changed item is in neither. A change of a part of an item (F1.a) reaches what rests on that part
// or on the whole.
func suspects(changed []string, all []Item) (rework, check map[string]bool) {
	rework, check = map[string]bool{}, map[string]bool{}
	is := map[string]bool{}
	below := map[string][]string{} // an ID as the items name it -> the items that rest on it
	for _, it := range all {
		is[it.ID] = true
	}
	for _, it := range all {
		for _, on := range it.Traces {
			below[on] = append(below[on], it.ID)
			if w, _ := partOf(on); w != "" && !is[on] {
				below[w+".*"] = append(below[w+".*"], it.ID)
			}
		}
	}
	from := func(id string) []string { return slices.Concat(below[id], below[id+".*"]) }
	done := map[string]bool{}
	for _, id := range changed {
		done[id] = true
	}
	var next []string
	for _, id := range changed {
		direct := from(id)
		if w, letter := partOf(id); w != "" && !is[id] {
			direct = slices.Concat(below[w], below[w+"."+letter])
		}
		for _, on := range direct {
			if !done[on] {
				done[on], rework[on], next = true, true, append(next, on)
			}
		}
	}
	for ; len(next) > 0; next = next[1:] {
		for _, on := range from(next[0]) {
			if !done[on] {
				done[on], check[on], next = true, true, append(next, on)
			}
		}
	}
	return rework, check
}
