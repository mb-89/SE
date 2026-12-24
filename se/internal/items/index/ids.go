package index

// This file answers items/ids: which IDs the project's items hold. The rules chk-025 and chk-028 and the ID service
// ask it, so no other element reads the project's files for its IDs.

import (
	"slices"
	"strings"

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
	known, twice = []string{}, map[string][]string{}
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

// IDs gives what the project knows of ids and, with a prefix, of the IDs with it.
func (x *Index) IDs(prefix string, ids []string) (out items.IDs) {
	out.Known, out.Twice = x.Known(ids)
	x.mu.RLock()
	defer x.mu.RUnlock()
	out.Items = len(x.items)
	for _, id := range ids {
		if k := items.Letters(id); len(x.kinds[k]) > 0 {
			out.Kinds = append(out.Kinds, k)
		}
		if id = vc.NormalID(id); prefix != "" && x.used[id] {
			out.Used = append(out.Used, id)
		}
	}
	slices.Sort(out.Kinds)
	out.Kinds = slices.Compact(out.Kinds)
	for id := range x.used {
		if p, _, _ := strings.Cut(id, "-"); prefix != "" && p == prefix {
			out.Count++
		}
	}
	return out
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
		return nil, msg.Refuse(errid.ItemsAsk, items.IDsName+" names no IDs and no prefix", "the contract of "+items.IDsName+" takes ids, a list, or prefix",
			"give ids or prefix")
	}
	return items.Record(items.IDsName, s.x.IDs(prefix, asked))
}
