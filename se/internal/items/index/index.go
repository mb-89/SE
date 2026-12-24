// Package index is the running part of the Items element (IT1). This file is its warm index (IT1.1, DEC-4a): every Markdown file of the
// project in memory, read at start through the version control element (vc/read) and kept on disk in the state
// folder, so that the next start reconciles instead of rebuilding.
//
// The index holds the working tree. vc/read names the files at a base commit and the paths that differ from it; the
// index reads them from the working tree. The saved index keeps the base and the paths that differed. At the next
// start, the paths that differ from the base now, and the saved ones, are read again; nothing else is.
//
// A change of one file costs that file (put, drop): the lookups change for its own keys only. What needs the whole
// index, the links to an item and the text of a search, is made at the first query that asks for it (derived.go).
package index

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/statedir"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/vc"
)

// File is the name of the saved index in its state folder.
const File = "index.json"

// Version is the format version of the saved index. A saved index of another version is rebuilt.
const Version = 10

// Store is the door of the saved index: whole files in the state folder (statedir.Real, statedir.Fake).
type Store interface {
	Read(name string) ([]byte, error)
	Write(name string, data []byte) error
}

// Folder gives the state folder of the index of a workspace: <state>/se/<workspace>/items.
func Folder(o sio.OS, workspace string) (string, error) {
	root, err := statedir.Root(o, workspace)
	if err != nil {
		return "", err
	}
	return o.Join(root, "items")
}

// Entry is one indexed Markdown file. An item stores inputs only (C11): what is derived is computed on read.
type Entry struct {
	Path     string         `json:"path"`
	ID       string         `json:"id"`                  // the front matter id, else the file name without .md
	Template string         `json:"template,omitempty"`  // the front matter template
	Hash     string         `json:"hash"`                // the SHA-256 of the file's bytes, in hex
	Fields   map[string]any `json:"fields,omitempty"`    // the front matter; none for a file without one
	Body     string         `json:"body"`                // the text after the front matter
	BodyLine int            `json:"body_line,omitempty"` // the line of the file where the body starts
	Lines    map[string]int `json:"lines,omitempty"`     // the line of the file of each top-level front matter key
	Links    []string       `json:"links,omitempty"`     // the [[...]] targets of the front matter and the body
	Parts    []string       `json:"parts,omitempty"`     // the items.IDs that the page defines beside its own: rows, sections, facets
	Problem  string         `json:"problem,omitempty"`   // why the front matter could not be read
	Named    string         `json:"named,omitempty"`     // the ID that the front matter names, also when it cannot be read
}

// Link is one wiki link of an item: its target as written, and the path it reaches ("" for none).
type Link struct {
	From, Target, To string
}

// Options are what the index needs.
type Options struct {
	Port    sio.HubPort // the port of the instance items: vc/read and log/append
	Tree    sio.Files   // the working tree, read only
	Store   Store       // the saved index
	Root    string      // the repository's path, kept in the saved index
	Session string      // the session of the asks; "" gives "se"
}

// Stats tell what a start did.
type Stats struct {
	Items   int    // items in the index
	Read    int    // files read in this start
	Rebuilt bool   // true: a full build; false: a reconcile
	Reason  string // why a full build happened, or why the index is empty
	Warning string // a log/append or a save that failed
}

// saved is the index on disk.
type saved struct {
	Version int      `json:"version"`
	Root    string   `json:"root"`
	Base    string   `json:"base"`    // the commit the files were read at
	Working []string `json:"working"` // the paths read from the working tree
	Names   []string `json:"names"`   // the items.IDs in the names of files that are no Markdown
	Entries []Entry  `json:"entries"`
}

// Index is the warm index. Its reads are safe at the same time.
type Index struct {
	mu      sync.RWMutex
	base    string
	working map[string]bool
	entries map[string]*Entry
	byID    lookup          // id to the paths that have it
	byName  lookup          // file name without .md to the paths that have it
	ids     lookup          // an ID as written, of an item or of a part of a page, to the paths that hold it
	kinds   lookup          // the letters of an ID (items.Letters) to the paths that hold one with them
	items   lookup          // an item's ID in its normal form to the paths that name it (ids.go)
	used    map[string]bool // each ID in its normal form that an item or a file name uses, or used since the start (ids.go)
	counts  map[string]int  // the number of used by prefix
	others  map[string]bool // the items.IDs in the names of files that are no Markdown
	gen     uint64          // the number of changes: a kept state of another generation is old
	making  sync.Mutex      // guards states
	states  map[string]kept // what a query made on first use, by key (derived.go)
	texts   sync.Map        // the lower-case text of each *Entry that a search read (derived.go)
	journal journal         // what changed since the start (since.go)
}

func newIndex() *Index {
	x := &Index{working: map[string]bool{}, entries: map[string]*Entry{}, used: map[string]bool{}, counts: map[string]int{},
		others: map[string]bool{}, states: map[string]kept{}, journal: newJournal()}
	x.derive()
	return x
}

// fromEntries gives an index of es, as a start would leave it.
func fromEntries(es []Entry) *Index {
	x := newIndex()
	for i := range es {
		x.entries[es[i].Path] = &es[i]
	}
	x.derive()
	return x
}

// rebaseShare: a reconcile that leaves more working-tree paths than this share of the index (and more than
// rebaseMin) moves the base to the head commit, so that the next start reads less.
const (
	rebaseShare = 4
	rebaseMin   = 50
)

// Start loads the saved index and reads what changed since it was saved, or reads every file when it must. It logs the start
// with log/append. A failed log/append or save does not fail the start: Stats.Warning names it.
func Start(o Options) (*Index, Stats, error) {
	c := &client{o: o}
	x, reason := c.saved()
	var s Stats
	var all, moved []string // the files at the base commit, and those that differ from it
	var err error
	if reason == "" {
		if moved, err = c.list("changed", x.base); err != nil {
			x, reason = newIndex(), "the base "+x.base+" is gone: "+err.Error()
		}
	}
	if reason != "" {
		s.Rebuilt, s.Reason = true, reason
		x.base, err = c.head()
		if refusedWith(err, errid.VcRefUnknown) { // no commit yet: every file of the working tree is a change, and no index is saved
			s.Reason = join(s.Reason, "no commit to index: "+err.Error())
		} else if err != nil { // Git did not answer: without its files the index would be empty and look right
			return nil, s, err
		} else if all, err = c.list("files", x.base); err != nil {
			return nil, s, err
		}
		if moved, err = c.list("changed", at(x.base)); err != nil {
			return nil, s, err
		}
	}
	x.names(slices.Concat(all, moved))
	x.begin(moved)
	for _, p := range slices.Sorted(maps.Keys(markdownOf(slices.Concat(all, moved, slices.Collect(maps.Keys(x.working)))))) {
		if err := c.fromTree(x, p); err != nil {
			return nil, s, err
		}
		s.Read++
	}
	x.working = markdownOf(moved)
	if n := len(x.working); !s.Rebuilt && n > rebaseMin && n > len(x.entries)/rebaseShare {
		// No file is read: the working-tree paths become those that differ from the head. A failure leaves the old base, which is right too.
		if base, err := c.head(); err == nil {
			if moved, err := c.list("changed", base); err == nil {
				x.base, x.working = base, markdownOf(moved)
			}
		}
	}
	x.derive()
	s.Items = len(x.entries)
	if x.base != "" && (s.Rebuilt || s.Read > 0) {
		if err := c.save(x); err != nil {
			s.Warning = "the index was not saved: " + err.Error()
		}
	}
	text := fmt.Sprintf("items: reconciled %d items (%d reread)", s.Items, s.Read)
	if s.Rebuilt {
		text = fmt.Sprintf("items: built %d items (%d read): %s", s.Items, s.Read, s.Reason)
	}
	if _, err := o.Port.Call("log/append", &msg.Log{Session: c.session(), Kind: "operation", Text: text}); err != nil {
		s.Warning = join(s.Warning, "the start was not logged: "+err.Error())
	}
	return x, s, nil
}

func join(a, b string) string {
	if a == "" {
		return b
	}
	return a + "; " + b
}

// client asks vc/read and reads the working tree.
type client struct{ o Options }

func (c *client) session() string { return cmp.Or(c.o.Session, "se") }

// saved gives the saved index, or an empty one and why it cannot be used.
func (c *client) saved() (x *Index, reason string) {
	data, err := c.o.Store.Read(File)
	var sv saved
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return newIndex(), "no saved index"
	case err != nil:
		return newIndex(), "the saved index cannot be read: " + err.Error()
	}
	if err := json.Unmarshal(data, &sv); err != nil {
		return newIndex(), "the saved index is broken: " + err.Error()
	}
	switch {
	case sv.Version != Version:
		return newIndex(), fmt.Sprintf("the saved index has format %d, not %d", sv.Version, Version)
	case sv.Root != c.o.Root:
		return newIndex(), "the saved index is of " + sv.Root + ", not " + c.o.Root
	case sv.Base == "":
		return newIndex(), "the saved index names no base commit"
	}
	x = fromEntries(sv.Entries)
	for _, id := range sv.Names {
		x.others[id] = true
		x.use(id)
	}
	x.base, x.working = sv.Base, markdownOf(sv.Working)
	return x, ""
}

// refusedWith says whether err is the refusal id.
func refusedWith(err error, id errid.ID) bool {
	var no *msg.Refusal
	return errors.As(err, &no) && no.ID == id
}

// names notes the IDs in the names of those of ps that are no Markdown.
func (x *Index) names(ps []string) {
	for _, p := range ps {
		if !markdown(p) {
			x.name(p)
		}
	}
}

// at gives the ref that names the base; HEAD in a repository with no commit.
func at(base string) string { return cmp.Or(base, "HEAD") }

// fromTree reads p from the working tree into x; a file that is gone leaves x.
func (c *client) fromTree(x *Index, p string) error {
	b, err := c.o.Tree.Read(p)
	if errors.Is(err, sio.ErrNotFound) {
		delete(x.entries, p)
		return nil
	}
	if err != nil {
		return fmt.Errorf("items: read %s: %w", p, err)
	}
	x.entries[p] = new(parse(p, b))
	return nil
}

func (c *client) save(x *Index) error {
	sv := saved{Version: Version, Root: c.o.Root, Base: x.base, Working: slices.Sorted(maps.Keys(x.working)),
		Names: slices.Sorted(maps.Keys(x.others)), Entries: x.All()}
	data, err := json.Marshal(sv)
	if err != nil {
		return err
	}
	return c.o.Store.Write(File, data)
}

// read asks vc/read and gives its item.
func (c *client) read(args map[string]any) (*msg.Item, error) {
	ms, err := c.o.Port.Call("vc/read", &msg.Request{Kind: "vc/read", Args: args, Actor: "agent", Session: c.session()})
	if err != nil {
		return nil, err
	}
	if len(ms) != 1 {
		return nil, fmt.Errorf("vc/read %v gave %d messages, not one item", args["op"], len(ms))
	}
	it, ok := ms[0].(*msg.Item)
	if !ok {
		return nil, fmt.Errorf("vc/read %v gave a %s, not an item", args["op"], msg.NameOf(ms[0]))
	}
	return it, nil
}

// head gives the id of the head commit (vc/read head, whose cost does not grow with the history).
func (c *client) head() (string, error) {
	it, err := c.read(map[string]any{"op": "head", "ref": "HEAD"})
	if err != nil {
		return "", err
	}
	head, _ := it.Fields["head"].(map[string]any)
	id, _ := head["id"].(string)
	if id == "" {
		return "", errors.New("vc/read head gave a commit with no id")
	}
	return id, nil
}

// list gives the paths of vc/read files or changed at ref.
func (c *client) list(op, ref string) ([]string, error) {
	it, err := c.read(map[string]any{"op": op, "ref": ref})
	if err != nil {
		return nil, err
	}
	raw, ok := it.Fields[op].([]any)
	if !ok {
		return nil, fmt.Errorf("vc/read %s gave no list of paths", op)
	}
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		if p, ok := r.(string); ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func markdown(p string) bool { return strings.HasSuffix(p, ".md") }

// markdownOf gives the Markdown paths of ps as a set.
func markdownOf(ps []string) map[string]bool {
	out := map[string]bool{}
	for _, p := range ps {
		if markdown(p) {
			out[p] = true
		}
	}
	return out
}

// parse reads the bytes of the Markdown file at p into an entry. Bad front matter gives an entry with its
// problem, so that a check can report it (IT1.5).
func parse(p string, data []byte) Entry {
	e := Entry{Path: p, ID: strings.TrimSuffix(path.Base(p), ".md"), Hash: items.Hash(data)}
	head, body, ok := items.Fenced(string(data))
	e.Body = body
	e.BodyLine = 1
	if ok {
		e.BodyLine = strings.Count(head, "\n") + 4 // the two rulers and the lines of the head
		var front map[string]any
		if err := yaml.Unmarshal([]byte(head), &front); err != nil {
			e.Problem = "the front matter is no YAML map: " + firstLine(err.Error())
		} else if b, err := json.Marshal(front); err != nil {
			e.Problem = "the front matter has a value JSON cannot hold: " + firstLine(err.Error())
		} else {
			// The JSON round trip gives the values the saved index gives back (numbers, times), so a loaded entry
			// equals a parsed one.
			_ = json.Unmarshal(b, &e.Fields)
			e.Lines = keyLines(head)
		}
		if id, ok := e.Fields["id"].(string); ok && id != "" {
			e.ID = id
		}
		if t, ok := e.Fields["template"].(string); ok {
			e.Template = t
		}
	}
	e.Named = vc.ItemID(data)
	e.Parts, e.Links = items.Parts(p, e.Named, data), items.Links(head, body)
	return e
}

// keyLines gives the line in the file of each top-level key of a front matter: the head starts at line 2, after
// the first ruler. A finding of a field points there (PS2.2 C9).
func keyLines(head string) map[string]int {
	var n yaml.Node
	if yaml.Unmarshal([]byte(head), &n) != nil || len(n.Content) == 0 || n.Content[0].Kind != yaml.MappingNode {
		return nil
	}
	m := n.Content[0]
	out := map[string]int{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		out[m.Content[i].Value] = m.Content[i].Line + 1
	}
	return out
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}

// lookup is a key to the paths that have it, sorted.
type lookup map[string][]string

func (l lookup) add(key, p string) {
	if key == "" {
		return
	}
	if i, found := slices.BinarySearch(l[key], p); !found {
		l[key] = slices.Insert(l[key], i, p)
	}
}

func (l lookup) drop(key, p string) {
	i, found := slices.BinarySearch(l[key], p)
	switch {
	case !found:
	case len(l[key]) == 1:
		delete(l, key)
	default:
		l[key] = slices.Delete(l[key], i, i+1)
	}
}

// keys calls do for each key of e in each lookup.
func (x *Index) keys(e *Entry, do func(l lookup, key string)) {
	do(x.byID, e.ID)
	do(x.byName, strings.TrimSuffix(path.Base(e.Path), ".md"))
	for _, id := range e.defines() {
		do(x.ids, id)
		do(x.kinds, items.Letters(id))
	}
	if e.names() {
		do(x.items, vc.NormalID(e.Named))
	}
}

// defines gives the IDs that e defines; an ID in test data is no item of the project.
func (e *Entry) defines() []string {
	if items.Planted(e.Path) {
		return nil
	}
	return append(slices.Clone(e.Parts), e.Named)
}

// names says whether e is an item of the project with an ID.
func (e *Entry) names() bool { return e.Named != "" && !items.Planted(e.Path) }

// use notes that an ID in its normal form is in use. It stays so: a branch may still hold the item that went.
func (x *Index) use(id string) {
	if id == "" || x.used[id] {
		return
	}
	x.used[id] = true
	prefix, _, _ := strings.Cut(id, "-")
	x.counts[prefix]++
}

// name notes the ID in the name of the file at p, which is no Markdown. The caller holds the write lock.
func (x *Index) name(p string) {
	if id := vc.NameID(p); id != "" {
		x.others[id] = true
		x.use(id)
	}
}

// put makes e the entry of its path, and changes the lookups for it. The caller holds the write lock.
func (x *Index) put(e *Entry) {
	x.drop(e.Path)
	x.entries[e.Path] = e
	x.keys(e, func(l lookup, key string) { l.add(key, e.Path) })
	if e.Named != "" {
		x.use(vc.NormalID(e.Named))
	}
	x.use(vc.NameID(e.Path))
}

// drop takes the entry of p out of the index and its lookups. The caller holds the write lock.
func (x *Index) drop(p string) {
	e, ok := x.entries[p]
	if !ok {
		return
	}
	x.keys(e, func(l lookup, key string) { l.drop(key, p) })
	x.texts.Delete(e)
	delete(x.entries, p)
}

// derive makes the lookups of every entry again.
func (x *Index) derive() {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.gen++
	x.byID, x.byName, x.ids, x.kinds, x.items = lookup{}, lookup{}, lookup{}, lookup{}, lookup{}
	es := x.entries
	x.entries = make(map[string]*Entry, len(es))
	for _, p := range slices.Sorted(maps.Keys(es)) {
		x.put(es[p])
	}
}

// Get gives the item at path.
func (x *Index) Get(p string) (Entry, bool) {
	x.mu.RLock()
	defer x.mu.RUnlock()
	e, ok := x.entries[p]
	if !ok {
		return Entry{}, false
	}
	return *e, true
}

// All gives every item, sorted by path.
func (x *Index) All() []Entry {
	x.mu.RLock()
	defer x.mu.RUnlock()
	out := make([]Entry, 0, len(x.entries))
	for _, p := range x.sorted() {
		out = append(out, *x.entries[p])
	}
	return out
}

// resolve gives the path a link target reaches: the path as written, the path with .md, an id, then a file name
// that only one file has, as Obsidian does. An anchor (#) and an alias (|) are left out.
func (x *Index) resolve(target string) string {
	name := linkName(target)
	if name == "" {
		return ""
	}
	for _, p := range []string{name, name + ".md"} {
		if _, ok := x.entries[p]; ok {
			return p
		}
	}
	if ps := x.byID[name]; len(ps) > 0 {
		return ps[0]
	}
	if ps := x.byName[strings.TrimSuffix(name, ".md")]; len(ps) == 1 {
		return ps[0]
	}
	return ""
}
