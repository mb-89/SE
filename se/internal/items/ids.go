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
	FieldUsed  = "used"  // with a prefix: those of the IDs, in their normal form, that the working tree uses or used
	FieldCount = "count" // with a prefix: how many IDs of the prefix the working tree uses or used
)

// anID is the form of the ID of a part of a page (F31, DEC-U81, F31.2).
var anID = regexp.MustCompile(`^[A-Z][A-Za-z]*(?:-[A-Z]*)?\d+(?:\.\d+)*$`)

// aRecord is a word that says that a page speaks about items and defines none: a list of bugs or of removed items.
var aRecord = regexp.MustCompile(`(?i)\b(removed|removals?|dropped|withdrawn|deleted|obsolete|superseded|bugs?|defects?)\b`)

// year is the word after a letter and a digit that are no ID: "Q4 2025".
var year = regexp.MustCompile(`^(19|20)\d\d\b`)

// partsOf gives the IDs of the parts that a page defines, each once, sorted: the rows of a table whose first column
// is headed ID, and the sections whose heading starts with an ID (### DEC-U81 ...). Any other place only mentions the
// ID, and so do a list of bugs and a record of what was removed: an item that is gone is not known because a page
// still names it.
func partsOf(b []byte) []string {
	var out []string
	var under [7]bool // for each level of heading, whether the heading in force says that its text is a record
	code, table, defines := false, false, false
	for l := range strings.Lines(string(b)) {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "```") {
			code, table = !code, false
			continue
		}
		if code {
			continue
		}
		if !strings.HasPrefix(l, "|") {
			table = false
			title := strings.TrimLeft(l, "#")
			level := len(l) - len(title)
			if level < 1 || level > 6 || title != "" && !strings.HasPrefix(title, " ") {
				continue
			}
			title = strings.TrimSpace(title)
			under[level] = aRecord.MatchString(title)
			clear(under[level+1:])
			id, rest, _ := strings.Cut(title, " ")
			if anID.MatchString(id) && !year.MatchString(strings.TrimSpace(rest)) && !slices.Contains(under[:], true) {
				out = append(out, id)
			}
			continue
		}
		first, _, _ := strings.Cut(l[1:], "|")
		first = strings.Trim(first, " \t*`")
		if !table { // the head of a table
			table = true
			defines = strings.EqualFold(first, "id") && !aRecord.MatchString(l) && !slices.Contains(under[:], true)
		} else if defines && anID.MatchString(first) {
			out = append(out, first)
		}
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
	fields := map[string]any{FieldKnown: orNone(known), FieldTwice: twice}
	if prefix != "" {
		used, count := s.x.Used(prefix, asked)
		fields[FieldUsed], fields[FieldCount] = orNone(used), count
	}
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

// AskUsed asks items/ids on the hub h, as the element by, which of ids are in use, and how many IDs of the prefix are.
func AskUsed(h sio.Hub, by, prefix string, ids []string) (used []string, count int, err error) {
	f, err := askIDs(h, by, map[string]any{"prefix": prefix, "ids": ids})
	return f.Used, f.Count, err
}

// idsAnswer is the answer of items/ids.
type idsAnswer struct {
	Known []string            `json:"known"`
	Twice map[string][]string `json:"twice"`
	Used  []string            `json:"used"`
	Count int                 `json:"count"`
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
