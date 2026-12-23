// Package items is the Items element (IT1). This file is its warm index (IT1.1, DEC-4a): every Markdown file of the
// project in memory, read at start through the version control element (vc/read) and kept on disk in the state
// folder, so that the next start reconciles instead of rebuilding.
//
// The index holds the working tree. vc/read names the files at a base commit and the paths that differ from it; the
// index reads them from the working tree. The saved index keeps the base and the paths that differed. At the next
// start, the paths that differ from the base now, and the saved ones, are read again; nothing else is.
//
// A change of one file costs that file (put, drop): the lookups change for its own keys only. What needs the whole
// index, the links to an item and the text of a search, is made at the first query that asks for it (lazy.go).
package items

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/io/statedir"
	"se/internal/msg"
	"se/internal/vc"
)

// File is the name of the saved index in its state folder.
const File = "index.json"

// Version is the format version of the saved index. A saved index of another version is rebuilt.
const Version = 9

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
	Parts    []string       `json:"parts,omitempty"`     // the IDs that the page defines beside its own: rows, sections, facets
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
	Names   []string `json:"names"`   // the IDs in the names of files that are no Markdown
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
	kinds   lookup          // the letters of an ID (Letters) to the paths that hold one with them
	items   lookup          // an item's ID in its normal form to the paths that name it (ids.go)
	used    map[string]bool // each ID in its normal form that an item or a file name uses, or used since the start (ids.go)
	counts  map[string]int  // the number of used by prefix
	others  map[string]bool // the IDs in the names of files that are no Markdown
	valued  map[string]bool // the paths with a link to a value (values.go)
	gen     uint64          // the number of changes: a kept state of another generation is old (watch.go)
	states  map[string]kept // the kept derived states, by key (watch.go)
	kept    keptValues      // the computed derived values and compiled calculations (derive.go)
	lazy    lazy            // what a query makes on first use (lazy.go)
	journal journal         // what changed since the start (since.go)
}

func newIndex() *Index {
	x := &Index{working: map[string]bool{}, entries: map[string]*Entry{}, used: map[string]bool{}, counts: map[string]int{},
		others: map[string]bool{}, journal: newJournal()}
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

// Start loads the saved index and reconciles it, or builds the index when it must. It logs the start with
// log/append. A failed log/append or save does not fail the start: Stats.Warning names it.
func Start(o Options) (*Index, Stats, error) {
	if o.Session == "" {
		o.Session = "se"
	}
	c := &client{o: o}
	x, s, err := c.load()
	if err != nil {
		return nil, s, err
	}
	if s.Rebuilt {
		if x, err = c.build(&s); err != nil {
			return nil, s, err
		}
	}
	x.derive()
	s.Items = len(x.entries)
	if x.base != "" && (s.Rebuilt || s.Read > 0) {
		if err := c.save(x); err != nil {
			s.Warning = join(s.Warning, "the index was not saved: "+err.Error())
		}
	}
	text := fmt.Sprintf("items: reconciled %d items (%d reread)", s.Items, s.Read)
	if s.Rebuilt {
		text = fmt.Sprintf("items: built %d items (%d read): %s", s.Items, s.Read, s.Reason)
	}
	if _, err := o.Port.Call("log/append", &msg.Log{Session: o.Session, Kind: "operation", Text: text}); err != nil {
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

// client asks vc/read and reads the working tree for one start.
type client struct{ o Options }

// load gives the reconciled saved index, or s.Rebuilt with its reason when a build must happen.
func (c *client) load() (*Index, Stats, error) {
	rebuild := func(reason string) (*Index, Stats, error) {
		return nil, Stats{Rebuilt: true, Reason: reason}, nil
	}
	data, err := c.o.Store.Read(File)
	if errors.Is(err, sio.ErrNotFound) {
		return rebuild("no saved index")
	}
	if err != nil {
		return rebuild("the saved index cannot be read: " + err.Error())
	}
	var sv saved
	if err := json.Unmarshal(data, &sv); err != nil {
		return rebuild("the saved index is broken: " + err.Error())
	}
	switch {
	case sv.Version != Version:
		return rebuild(fmt.Sprintf("the saved index has format %d, not %d", sv.Version, Version))
	case sv.Root != c.o.Root:
		return rebuild("the saved index is of " + sv.Root + ", not " + c.o.Root)
	case sv.Base == "":
		return rebuild("the saved index names no base commit")
	}
	moved, err := c.list("changed", sv.Base)
	if err != nil {
		return rebuild("the base " + sv.Base + " is gone: " + err.Error())
	}
	x := fromEntries(sv.Entries)
	for _, id := range sv.Names {
		x.others[id] = true
		x.use(id)
	}
	x.names(moved)
	x.begin(moved)
	x.base = sv.Base
	again := markdownOf(append(moved, sv.Working...))
	var s Stats
	for _, p := range slices.Sorted(maps.Keys(again)) {
		if err := c.fromTree(x, p); err != nil {
			return nil, s, err
		}
		s.Read++
	}
	x.working = markdownOf(moved)
	if n := len(x.working); n > rebaseMin && n > len(x.entries)/rebaseShare {
		if err := c.rebase(x); err != nil {
			return rebuild("the new base failed: " + err.Error())
		}
	}
	return x, s, nil
}

// rebase moves the base of x, which holds the working tree, to the head commit: the working-tree paths become those
// that differ from the head. No file is read.
func (c *client) rebase(x *Index) error {
	base, err := c.head()
	if err != nil {
		return err
	}
	moved, err := c.list("changed", base)
	if err != nil {
		return err
	}
	x.base, x.working = base, markdownOf(moved)
	return nil
}

// build reads every Markdown file of the working tree: those at the head commit and those that differ from it.
func (c *client) build(s *Stats) (*Index, error) {
	x := newIndex()
	base, err := c.head()
	var all []string
	if err != nil { // no commit yet: every file of the working tree is a change, and no index is saved
		s.Reason = join(s.Reason, "no commit to index: "+err.Error())
	} else if all, err = c.list("files", base); err != nil {
		return nil, err
	}
	moved, err := c.list("changed", at(base))
	if err != nil {
		return nil, err
	}
	x.base, x.working = base, markdownOf(moved)
	x.names(slices.Concat(all, moved))
	x.begin(moved)
	for _, p := range slices.Sorted(maps.Keys(markdownOf(append(all, moved...)))) {
		if err := c.fromTree(x, p); err != nil {
			return nil, err
		}
		s.Read++
	}
	return x, nil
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
	e := parse(p, b)
	x.entries[p] = &e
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
	ms, err := c.o.Port.Call("vc/read", &msg.Request{Kind: "vc/read", Args: args, Actor: "agent", Session: c.o.Session})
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

// hashOf gives the hash of the bytes of a file, and "" for no file.
func hashOf(b []byte) string {
	if b == nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// parse reads the bytes of the Markdown file at p into an entry. Bad front matter gives an entry with its
// problem, so that a check can report it (IT1.5).
func parse(p string, data []byte) Entry {
	e := Entry{Path: p, ID: strings.TrimSuffix(path.Base(p), ".md"), Hash: hashOf(data)}
	head, body, ok := fenced(string(data))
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
	e.Parts = partsOf(p, e.Named, data)
	e.Links = append(bracketed(head), bracketed(uncoded(body))...)
	if len(e.Links) == 0 {
		e.Links = nil
	}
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

const openFence = "---\n"

// fenced gives the text between the two front matter rulers and the body after them. A text with no front matter
// gives its whole text as the body. Ported from quackitect (src/index/front.go).
func fenced(text string) (head, body string, ok bool) {
	said := strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(said, openFence) {
		return "", said, false
	}
	start := len(openFence)
	end := strings.Index(said[start:], "\n---")
	if end < 0 {
		return "", said, false
	}
	head = said[start : start+end]
	body = said[start+end+len("\n---"):]
	if cut := strings.IndexByte(body, '\n'); cut >= 0 {
		body = body[cut+1:]
	} else {
		body = ""
	}
	return head, body, true
}

// uncoded gives a Markdown text without its fenced code, and with a space for each code span.
func uncoded(body string) string {
	var out strings.Builder
	marks := "" // those that began the block of code
	for l := range strings.Lines(body) {
		t := strings.Trim(l, "> \t\r\n")
		if marks != "" {
			if strings.HasPrefix(t, marks) && strings.Trim(t, marks[:1]) == "" {
				marks = ""
			}
			continue
		}
		if m := fenceMarks.FindStringSubmatch(t); m != nil {
			marks = m[1] + m[2]
			continue
		}
		out.WriteString(codeSpan.ReplaceAllString(l, " "))
	}
	return out.String()
}

// bracketed gives what stands inside every [[ ]] of a text. A link that names a placeholder in angle brackets,
// like [[<name>]], is no link. Ported from quackitect (src/index/front.go).
func bracketed(said string) []string {
	var out []string
	rest := said
	for {
		open := strings.Index(rest, "[[")
		if open < 0 {
			return out
		}
		rest = rest[open+2:]
		shut := strings.Index(rest, "]]")
		if shut < 0 {
			return out
		}
		target := strings.TrimSpace(rest[:shut])
		if target != "" && !strings.ContainsAny(target, "<>\n") {
			out = append(out, target)
		}
		rest = rest[shut+2:]
	}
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
		do(x.kinds, Letters(id))
	}
	if e.names() {
		do(x.items, vc.NormalID(e.Named))
	}
}

// defines gives the IDs that e defines; an ID in test data is no item of the project.
func (e *Entry) defines() []string {
	if Planted(e.Path) {
		return nil
	}
	return append(slices.Clone(e.Parts), e.Named)
}

// names says whether e is an item of the project with an ID.
func (e *Entry) names() bool { return e.Named != "" && !Planted(e.Path) }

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
	if slices.ContainsFunc(e.Links, func(t string) bool { return valueName(anchor(t)) != "" }) {
		x.valued[e.Path] = true
	}
}

// drop takes the entry of p out of the index and its lookups. The caller holds the write lock.
func (x *Index) drop(p string) {
	e, ok := x.entries[p]
	if !ok {
		return
	}
	x.keys(e, func(l lookup, key string) { l.drop(key, p) })
	delete(x.valued, p)
	delete(x.entries, p)
}

// derive makes the lookups of every entry again.
func (x *Index) derive() {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.gen++
	x.byID, x.byName, x.ids, x.kinds, x.items, x.valued = lookup{}, lookup{}, lookup{}, lookup{}, lookup{}, map[string]bool{}
	es := x.entries
	x.entries = make(map[string]*Entry, len(es))
	for _, p := range slices.Sorted(maps.Keys(es)) {
		x.put(es[p])
	}
}

// Len gives the number of items.
func (x *Index) Len() int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return len(x.entries)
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

// ByID gives the item with the id.
func (x *Index) ByID(id string) (Entry, bool) {
	x.mu.RLock()
	ps := x.byID[id]
	x.mu.RUnlock()
	if len(ps) == 0 {
		return Entry{}, false
	}
	return x.Get(ps[0])
}

// All gives every item, sorted by path.
func (x *Index) All() []Entry {
	x.mu.RLock()
	defer x.mu.RUnlock()
	out := make([]Entry, 0, len(x.entries))
	for _, e := range x.entries {
		out = append(out, *e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// Hash gives the hash of the bytes of the item at path: the input of a step state (WQ1).
func (x *Index) Hash(p string) (string, bool) {
	e, ok := x.Get(p)
	return e.Hash, ok
}

// Links gives the wiki links of the item at path, each with the path it reaches.
func (x *Index) Links(p string) []Link {
	x.mu.RLock()
	defer x.mu.RUnlock()
	e, ok := x.entries[p]
	if !ok {
		return nil
	}
	out := make([]Link, 0, len(e.Links))
	for _, t := range e.Links {
		out = append(out, Link{From: p, Target: t, To: x.resolve(t)})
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

// Broken gives every link that reaches no item, sorted by item.
func (x *Index) Broken() []Link {
	var out []Link
	for _, e := range x.All() {
		for _, l := range x.Links(e.Path) {
			if l.To == "" {
				out = append(out, l)
			}
		}
	}
	return out
}

// Search gives the paths of the items whose id, fields or body hold text, case ignored, sorted.
func (x *Index) Search(text string) []string {
	want := strings.ToLower(text)
	x.mu.RLock()
	defer x.mu.RUnlock()
	var out []string
	for p, e := range x.entries {
		if strings.Contains(x.lower(e), want) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}
