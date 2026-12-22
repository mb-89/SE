package items

// This file answers items/ids: which IDs the project's items hold. The rules ids-001 and trc-001 and the ID service
// ask it, so no other element reads the project's files for its IDs.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/vc"
)

// IDsName is the request that says which IDs the project holds.
const IDsName = "items/ids"

// The fields of the answer of items/ids.
const (
	FieldKnown = "known" // the IDs that the project holds, sorted
	FieldTwice = "twice" // an ID in its normal form -> the paths of the items that name it, when they are two or more
)

// partID is an item that is a part of a page: a row of a table (| F31 | ...) or a section (### DEC-U81 ...).
var partID = regexp.MustCompile(`(?m)^(?:\|\s*|#+ )([A-Z][A-Za-z]*(?:-[A-Z]*)?\d+(?:\.\d+)*)(?:\s*\||[ \t]|$)`)

// partsOf gives the IDs of the parts of a page, each once, sorted.
func partsOf(b []byte) []string {
	var out []string
	for _, m := range partID.FindAllSubmatch(b, -1) {
		out = append(out, string(m[1]))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Planted says whether p is test data (a testdata/ folder): its text and its faults are planted for a test, so no
// rule of the project's own files reads it, and an ID in it is no item.
func Planted(p string) bool { return slices.Contains(strings.Split(path.Dir(p), "/"), "testdata") }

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

// Prefixed gives the IDs of the prefix that items name, in their normal form, sorted.
func (x *Index) Prefixed(prefix string) []string {
	x.mu.RLock()
	defer x.mu.RUnlock()
	var out []string
	for id := range x.items {
		if strings.HasPrefix(id, prefix+"-") {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// ids answers items/ids: of the IDs asked for, those that the project holds, or every ID of a prefix.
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
		for _, v := range l {
			if id, ok := v.(string); ok {
				asked = append(asked, id)
			}
		}
	}
	if prefix == "" && asked == nil {
		return nil, refuse(IDsName+" names no IDs and no prefix", "the contract of "+IDsName+" takes ids, a list, or prefix",
			"give ids or prefix")
	}
	known, twice := s.x.Known(asked)
	if prefix != "" {
		known = append(known, s.x.Prefixed(prefix)...)
	}
	fields := map[string]any{FieldKnown: orNone(known), FieldTwice: twice}
	b, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	h := sha256.Sum256(b)
	return []msg.Message{&msg.Item{Path: IDsName, Hash: hex.EncodeToString(h[:]), Fields: fields}}, nil
}

func orNone(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// AskIDs asks items/ids on the hub h, as the element by, which of ids the project holds and which two items name.
func AskIDs(h sio.Hub, by string, ids []string) (known []string, twice map[string][]string, err error) {
	f, err := askIDs(h, by, map[string]any{"ids": ids})
	return f.Known, f.Twice, err
}

// AskPrefix asks items/ids on the hub h, as the element by, for the IDs of the prefix that the project's items name.
func AskPrefix(h sio.Hub, by, prefix string) ([]string, error) {
	f, err := askIDs(h, by, map[string]any{"prefix": prefix})
	return f.Known, err
}

// idsAnswer is the answer of items/ids.
type idsAnswer struct {
	Known []string            `json:"known"`
	Twice map[string][]string `json:"twice"`
}

func askIDs(h sio.Hub, by string, args map[string]any) (f idsAnswer, err error) {
	if h == nil {
		return f, refuse("this run has no hub", "the item index answers on the hub", "run the command with the se binary, which starts the hub")
	}
	p, err := h.Port(by)
	if err != nil {
		return f, err
	}
	ms, err := p.Call(IDsName, &msg.Request{Kind: IDsName, Args: args, Actor: "agent", Session: "se"})
	if err != nil {
		return f, err
	}
	if len(ms) != 1 {
		return f, refuse(IDsName+" gave no answer", "one item", "run the command again")
	}
	it, ok := ms[0].(*msg.Item)
	if !ok {
		return f, refuse(IDsName+" gave a "+msg.NameOf(ms[0]), "an item", "run the command again")
	}
	b, err := json.Marshal(it.Fields)
	if err == nil {
		err = json.Unmarshal(b, &f)
	}
	return f, err
}
