package items

// This file answers items/ids: which IDs the project's items hold. The rules chk-025 and chk-028 and the ID service
// ask it, so no other element reads the project's files for its IDs.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/errid"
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
	FieldKinds = "kinds" // the letters of the IDs asked for (Letters) that an ID of the project has too, sorted
	FieldAll   = "all"   // how many items the project holds
	FieldCount = "count" // with a prefix: how many IDs of the prefix the working tree uses or used
)

var (
	// rowID is the ID of a row (F31, F31a, DEC-U81), and sectionID the ID of two parts that a section starts with
	// (### DEC-U81 ...): "## Q4 results" and "### F31 crashes at start" define nothing.
	rowID     = regexp.MustCompile(`^[A-Z][A-Za-z]*(?:-[A-Z]*)?\d+(?:\.\d+)*[a-z]?$`)
	sectionID = regexp.MustCompile(`^([A-Z]+-[A-Z]*\d+(?:\.\d+)*[a-z]?)(?:[ \t:]|$)`)
	heading   = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	fence     = regexp.MustCompile("^(?:```|~~~)")
	codeSpan  = regexp.MustCompile("``[^`](?:.*?[^`])?``|`[^`]*`")
	// fenceMarks are the marks that begin a block of code. Marks of the same kind, as many or more, end it.
	fenceMarks = regexp.MustCompile("^(?:(`{3,})[^`]*|(~{3,}).*)$")
	// facetText is the place where the text of an item names a facet: "a. Merge: ...".
	facetText = regexp.MustCompile(`(?:^|[^\w'’])([a-z])[.:)]\s`)
	// aRecord is a word that says that a page speaks about items and defines none: a list of bugs or of removed items.
	aRecord = regexp.MustCompile(`(?i)\b(removed|removals?|dropped|withdrawn|deleted|obsolete|superseded|bugs?|defects?)\b`)
)

// isIDColumn says whether the head of a table, its line l with the first cell first, says that each row defines the ID
// in it.
func isIDColumn(first, l string) bool {
	return strings.EqualFold(first, "id") && !aRecord.MatchString(l)
}

// partsOf gives the IDs that the page of the item id ("" for none) defines beside id, each once, sorted: the rows of a
// table whose first column is headed ID, the sections that start with an ID of two parts, and the facets that the
// text of an item names (F31.a for "a. Merge: ...") or its front matter lists (facets.go), and the requirements of the page p (Requirements: also a line
// "- R1: ..."). Any other place only mentions an ID, and so do a list of bugs, a
// record of what was removed and a code fence: an item that is gone is not known because a page still names it.
func partsOf(p, id string, b []byte) []string {
	var out []string
	for _, r := range Requirements(p, b) {
		if r.Listed && r.ID != id {
			out = append(out, r.ID)
		}
	}
	facets := func(id, text string) {
		if id == "" {
			return
		}
		for _, m := range facetText.FindAllStringSubmatch(text, -1) {
			out = append(out, id+"."+m[1])
		}
	}
	head, body, _ := fenced(string(b))
	if _, fs := unitsOf(head); id != "" {
		for _, f := range fs {
			if f.Letter != "" {
				out = append(out, id+"."+f.Letter)
			}
		}
	}
	var under [7]bool // for each level of heading, whether the heading in force says that its text is a record
	section, code, table, defines := "", false, false, false
	for l := range strings.Lines(body) {
		l = strings.TrimSpace(l)
		if fence.MatchString(l) {
			code, table = !code, false
			continue
		}
		if code {
			continue
		}
		text := codeSpan.ReplaceAllString(l, " ")
		facets(id, text)
		if strings.HasPrefix(l, "|") {
			first, _, _ := strings.Cut(l[1:], "|")
			first = strings.Trim(first, " \t*`")
			row := section
			if !table { // the head of a table
				table = true
				defines = isIDColumn(first, l) && !slices.Contains(under[:], true)
			} else if defines && rowID.MatchString(first) {
				row = first
				out = append(out, row)
			}
			facets(row, text)
			continue
		}
		table = false
		if m := heading.FindStringSubmatch(l); m != nil {
			section = ""
			under[len(m[1])] = aRecord.MatchString(m[2])
			clear(under[len(m[1])+1:])
			if d := sectionID.FindStringSubmatch(m[2]); d != nil && !slices.Contains(under[:], true) {
				section = d[1]
				out = append(out, section)
			}
		}
		facets(section, text)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Planted says whether p is test data (a testdata/ folder): its text and its faults are planted for a test, so no
// rule of the project's own files reads it, and an ID in it is no item. A one-off script that SE keeps in docs/scripts/
// (F54.e) is the same: it stays as it ran.
func Planted(p string) bool {
	return strings.HasPrefix(p, sio.ScriptsDir) || slices.Contains(strings.Split(path.Dir(p), "/"), "testdata")
}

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

// Letters gives the letters that an ID starts with, which it shares with the IDs of its kind: F of F31.a, DEC of DEC-U81.
func Letters(id string) string {
	if i := strings.IndexAny(id, "-0123456789"); i >= 0 {
		id = id[:i]
	}
	return strings.TrimSpace(id)
}

// Kinds gives the letters of ids that an ID of the project has too: nobody can tell a wrong ID of a kind that the project
// does not hold.
func (x *Index) Kinds(ids []string) []string {
	x.mu.RLock()
	defer x.mu.RUnlock()
	held := map[string]bool{}
	for _, id := range ids {
		if k := Letters(id); len(x.kinds[k]) > 0 {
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
		return nil, refuse(errid.ItemsAsk, IDsName+" names no IDs and no prefix", "the contract of "+IDsName+" takes ids, a list, or prefix",
			"give ids or prefix")
	}
	known, twice := s.x.Known(asked)
	fields := map[string]any{FieldKnown: orNone(known), FieldTwice: twice, FieldKinds: orNone(s.x.Kinds(asked)), FieldAll: s.x.Items()}
	if prefix != "" {
		used, count := s.x.Used(prefix, asked)
		fields[FieldUsed], fields[FieldCount] = orNone(used), count
	}
	return Record(IDsName, fields)
}

func orNone(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// AskIDs asks items/ids on the hub h, as the element by, which of ids the project holds and which two items name.
func AskIDs(h sio.Hub, by string, ids []string) (IDs, error) {
	return AskRecord[IDs](h, by, "se", IDsName, map[string]any{"ids": ids})
}

// AskItems asks items/ids on the hub h, as the element by, how many items the project holds.
func AskItems(h sio.Hub, by string) (int, error) {
	f, err := AskRecord[IDs](h, by, "se", IDsName, map[string]any{"ids": []string{}})
	return f.Items, err
}

// AskUsed asks items/ids on the hub h, as the element by, which of ids are in use, and how many IDs of the prefix are.
func AskUsed(h sio.Hub, by, prefix string, ids []string) (used []string, count int, err error) {
	f, err := AskRecord[IDs](h, by, "se", IDsName, map[string]any{"prefix": prefix, "ids": ids})
	return f.Used, f.Count, err
}

// IDs is the answer of items/ids.
type IDs struct {
	Known []string            `json:"known"`
	Twice map[string][]string `json:"twice"`
	Kinds []string            `json:"kinds"`
	Used  []string            `json:"used"`
	Items int                 `json:"all"`
	Count int                 `json:"count"`
}

// Record gives v as the answer of the request name: an item whose fields are those of v.
func Record(name string, v any) ([]msg.Message, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	fields := map[string]any{}
	if err := json.Unmarshal(b, &fields); err != nil {
		return nil, err
	}
	h := sha256.Sum256(b)
	return []msg.Message{&msg.Item{Path: name, Hash: hex.EncodeToString(h[:]), Fields: fields}}, nil
}

// AskRecord asks the request name on the hub h, as the element by in the session, and gives the answer that a Record made.
func AskRecord[T any](h sio.Hub, by, session, name string, args map[string]any) (v T, err error) {
	if h == nil {
		return v, refuse(errid.HubNone, "this run has no hub", name+" is answered on the hub", "run the command with the se binary, which starts the hub")
	}
	p, err := h.Port(by)
	if err != nil {
		return v, err
	}
	ms, err := p.Call(name, &msg.Request{Kind: name, Args: args, Actor: "agent", Session: session})
	if err != nil {
		return v, err
	}
	if len(ms) != 1 {
		return v, refuse(errid.HubUnanswered, name+" gave no answer", "one item", "run the command again")
	}
	it, ok := ms[0].(*msg.Item)
	if !ok {
		return v, refuse(errid.MsgType, name+" gave a "+msg.NameOf(ms[0]), "an item", "run the command again")
	}
	b, err := json.Marshal(it.Fields)
	if err == nil {
		err = json.Unmarshal(b, &v)
	}
	return v, err
}
