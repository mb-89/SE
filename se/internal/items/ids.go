package items

// This file reads the IDs that a page defines, and asks items/ids which IDs the project's items hold. The rules chk-025 and
// chk-028 and the ID service ask it, so no other element reads the project's files for its IDs.

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// IDsName is the request that says which IDs the project holds.
const IDsName = "items/ids"

// IDs is the answer of items/ids. The last two answer an ask with a prefix.
type IDs struct {
	Known []string            `json:"known"`           // the IDs that the project holds, sorted
	Twice map[string][]string `json:"twice"`           // an ID in its normal form -> the paths of the items that name it, when they are two or more
	Kinds []string            `json:"kinds"`           // the letters of the IDs asked for (Letters) that an ID of the project has too, sorted
	Items int                 `json:"all"`             // how many items the project holds
	Used  []string            `json:"used,omitzero"`   // those of the IDs, in their normal form, that the working tree uses or used
	Count int                 `json:"count,omitempty"` // how many IDs of the prefix the working tree uses or used
}

var (
	// rowID is the ID of a row (F31, F31a, DEC-U81), and sectionID the ID of two parts that a section starts with
	// (### DEC-U81 ...): "## Q4 results" and "### F31 crashes at start" define nothing.
	rowID     = regexp.MustCompile(`^[A-Z][A-Za-z]*(?:-[A-Z]*)?\d+(?:\.\d+)*[a-z]?$`)
	sectionID = regexp.MustCompile(`^([A-Z]+-[A-Z]*\d+(?:\.\d+)*[a-z]?)(?:[ \t:]|$)`)
	heading   = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	fence     = regexp.MustCompile("^(?:```|~~~)")
	codeSpan  = regexp.MustCompile("``[^`](?:.*?[^`])?``|`[^`]*`")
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

// Parts gives the IDs that the page of the item id ("" for none) defines beside id, each once, sorted: the rows of a
// table whose first column is headed ID, the sections that start with an ID of two parts, and the facets that the
// text of an item names (F31.a for "a. Merge: ...") or its front matter lists (facets.go), and the requirements of the page p (Requirements: also a line
// "- R1: ..."). Any other place only mentions an ID, and so do a list of bugs, a
// record of what was removed and a code fence: an item that is gone is not known because a page still names it.
func Parts(p, id string, b []byte) []string {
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
	head, body, _ := Fenced(string(b))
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

// Letters gives the letters that an ID starts with, which it shares with the IDs of its kind: F of F31.a, DEC of DEC-U81.
func Letters(id string) string {
	if i := strings.IndexAny(id, "-0123456789"); i >= 0 {
		id = id[:i]
	}
	return strings.TrimSpace(id)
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

// Hash gives the hash of the bytes of a file.
func Hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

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
	return []msg.Message{&msg.Item{Path: name, Hash: Hash(b), Fields: fields}}, nil
}

// AskRecord asks the request name on the hub h, as the element by in the session, and gives the answer that a Record made.
func AskRecord[T any](h sio.Hub, by, session, name string, args map[string]any) (v T, err error) {
	if h == nil {
		return v, msg.Refuse(errid.HubNone, "this run has no hub", name+" is answered on the hub", "run the command with the se binary, which starts the hub")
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
		return v, msg.Refuse(errid.HubUnanswered, name+" gave no answer", "one item", "run the command again")
	}
	it, ok := ms[0].(*msg.Item)
	if !ok {
		return v, msg.Refuse(errid.MsgType, name+" gave a "+msg.NameOf(ms[0]), "an item", "run the command again")
	}
	b, err := json.Marshal(it.Fields)
	if err == nil {
		err = json.Unmarshal(b, &v)
	}
	return v, err
}
