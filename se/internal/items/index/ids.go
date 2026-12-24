package index

// This file answers items/ids: which IDs the project's items hold. The rules chk-025 and chk-028 and the ID service
// ask it, so no other element reads the project's files for its IDs.

import (
	"maps"
	"slices"

	"se/internal/errid"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/vc"
)

// Known gives those of ids that the project holds: the ID of an item, or of a part of a page. twice gives, for each
// of ids that two or more items name, the paths of these items by the ID in its normal form (VC2.5 U5).
func (x *Index) Known(ids []string) (known []string, twice map[string][]string) {
	x.mu.RLock()
	defer x.mu.RUnlock()
	twice = map[string][]string{}
	for _, id := range ids {
		if len(x.ids[id]) > 0 {
			known = append(known, id)
		}
		if n := vc.NormalID(id); len(x.items[n]) > 1 {
			twice[n] = slices.Clone(x.items[n])
		}
	}
	slices.Sort(known)
	return slices.Compact(known), twice
}

// Kinds gives the letters of ids that an ID of the project has too: nobody can tell a wrong ID of a kind that the project
// does not hold.
func (x *Index) Kinds(ids []string) []string {
	x.mu.RLock()
	defer x.mu.RUnlock()
	held := map[string]bool{}
	for _, id := range ids {
		if k := items.Letters(id); len(x.kinds[k]) > 0 {
			held[k] = true
		}
	}
	return slices.Sorted(maps.Keys(held))
}

// Items gives how many IDs name an item of the project.
func (x *Index) Items() int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return len(x.items)
}

// Used gives those of ids, in their normal form, that the working tree uses or used since the index started, in an item
// or in the name of a file, and how many IDs of the prefix there are. Of a branch, the ID service knows (vc.BranchIDs).
func (x *Index) Used(prefix string, ids []string) (used []string, count int) {
	x.mu.RLock()
	defer x.mu.RUnlock()
	for _, id := range ids {
		if id = vc.NormalID(id); x.used[id] {
			used = append(used, id)
		}
	}
	return used, x.counts[prefix]
}

// ids answers items/ids: of the IDs asked for, those that the project holds and, with a prefix, those in use.
func (s *Server) ids(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, nil, []string{"ids", "prefix"}); err != nil {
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
		return nil, msg.Refuse(errid.ItemsAsk, items.IDsName+" names no items.IDs and no prefix", "the contract of "+items.IDsName+" takes ids, a list, or prefix",
			"give ids or prefix")
	}
	known, twice := s.x.Known(asked)
	fields := map[string]any{items.FieldKnown: orNone(known), items.FieldTwice: twice, items.FieldKinds: orNone(s.x.Kinds(asked)), items.FieldAll: s.x.Items()}
	if prefix != "" {
		used, count := s.x.Used(prefix, asked)
		fields[items.FieldUsed], fields[items.FieldCount] = orNone(used), count
	}
	return items.Record(items.IDsName, fields)
}

func orNone(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}
