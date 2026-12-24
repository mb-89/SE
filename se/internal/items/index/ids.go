package index

import (
	"slices"

	"se/internal/errid"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/vc/idform"
)

// This file answers items/ids: which IDs the project's items hold.

// IDs says of ids which the project holds, as the ID of an item or of a part of a page, and which two or more items name
// (VC2.5 U5). With a prefix it also says which of them the working tree uses, or used since the index started, in an item
// or in the name of a file; of a branch, the ID service knows (vc.BranchIDs).
func (x *Index) IDs(prefix string, ids []string) items.IDs {
	x.mu.RLock()
	defer x.mu.RUnlock()
	out := items.IDs{Known: []string{}, Twice: map[string][]string{}, Kinds: []string{}, Items: len(x.items), Count: x.counts[prefix]}
	for _, id := range ids {
		if len(x.ids[id]) > 0 {
			out.Known = append(out.Known, id)
		}
		if k := items.Letters(id); len(x.kinds[k]) > 0 { // nobody can tell a wrong ID of a kind that the project does not hold
			out.Kinds = append(out.Kinds, k)
		}
		n := idform.NormalID(id)
		if len(x.items[n]) > 1 {
			out.Twice[n] = slices.Clone(x.items[n])
		}
		if prefix != "" && x.used[n] {
			out.Used = append(out.Used, n)
		}
	}
	slices.Sort(out.Known)
	slices.Sort(out.Kinds)
	out.Known, out.Kinds = slices.Compact(out.Known), slices.Compact(out.Kinds)
	return out
}

// ids answers items/ids: of the IDs asked for, those that the project holds and, with a prefix, those in use.
func (s *Server) ids(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, nil, []string{"prefix"}, "ids"); err != nil {
		return nil, err
	}
	prefix, _ := r.Args["prefix"].(string)
	var asked []string
	switch l := r.Args["ids"].(type) {
	case []string: // an ask inside the process
		asked = l
	case []any:
		asked = []string{} // an empty list asks how many items there are
		for _, v := range l {
			if id, ok := v.(string); ok {
				asked = append(asked, id)
			}
		}
	}
	if prefix == "" && asked == nil {
		return nil, msg.Refuse(errid.ItemsAsk, items.IDsName+" names no IDs and no prefix", "the contract of "+items.IDsName+" takes ids, a list, or prefix",
			"give ids or prefix")
	}
	return items.Record(items.IDsName, s.x.IDs(prefix, asked))
}
