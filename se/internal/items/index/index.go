// Package index is the running part of the Items element (IT1). This file is its warm index (IT1.1, DEC-4a): every Markdown file of the
// project in memory, read at start through the version control element (vc/read) and kept on disk in the state
// folder, so that the next start reconciles instead of rebuilding.
//
// The index holds the working tree. vc/read names the files at a base commit and the paths that differ from it; the
// index reads them from the working tree. The saved index keeps the base and the paths that differed. At the next
// start, the paths that differ from the base now, and the saved ones, are read again; nothing else is.
//
// A change of one file costs that file (put, drop): the lookups change for its own keys only. What needs the whole
// index, such as the links to an item, is made at the first query that asks for it (derived).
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

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/statedir"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/vc"
)

// Entry is one indexed Markdown file.
type Entry = items.Entry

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
	Warning string // a new base, a log/append or a save that failed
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
	kept    keptValues      // the computed derived values and compiled calculations (derive.go)
	gen     uint64          // the number of changes, for the tests
	now     *derived        // what the queries made of the index since its last change
	texts   sync.Map        // *Entry to its lower-case text, which a search reads; it goes with the entry
	journal journal         // what changed since the start (since.go)
}

// derived is what the queries make of the whole index as it is now, each part on its first use: a change of an item that no
// query follows costs nothing here. A change of the index begins a new one, so nothing of an old index is kept (Q21.e).
type derived struct {
	paths    func() []string           // the paths in order
	links    func() links              // who links to whom
	findings func() []msg.Finding      // of the links and the front matter (findings.go)
	mu       sync.Mutex                // guards reached
	reached  map[bool]map[string][]any // se.downstreamOf (true) and se.upstreamOf of each path that was asked for (query.go)
}

// links are the links between the items (IT1.4, Q21.b): for each path those that it links to, and those that link to it, in
// their order. A path stands once for each link; a link to no item is in neither.
type links struct{ to, back map[string][]string }

// changed begins what the queries make of the index anew. The caller holds the write lock.
func (x *Index) changed() {
	x.gen++
	x.now = &derived{findings: sync.OnceValue(x.indexFindings), reached: map[bool]map[string][]any{true: {}, false: {}},
		paths: sync.OnceValue(func() []string { return slices.Sorted(maps.Keys(x.entries)) })}
	paths := x.now.paths
	x.now.links = sync.OnceValue(func() links {
		l := links{map[string][]string{}, map[string][]string{}}
		for _, p := range paths() {
			for _, t := range x.entries[p].Links {
				if to := x.resolve(t); to != "" {
					l.to[p], l.back[to] = append(l.to[p], to), append(l.back[to], p)
				}
			}
		}
		return l
	})
}

// newIndex gives an index of es, as a start would leave it.
func newIndex(es ...Entry) *Index {
	x := &Index{working: map[string]bool{}, entries: map[string]*Entry{}, used: map[string]bool{}, counts: map[string]int{},
		others: map[string]bool{}, valued: map[string]bool{}, journal: newJournal(), byID: lookup{}, byName: lookup{}, ids: lookup{}, kinds: lookup{}, items: lookup{}}
	for i := range es {
		x.put(&es[i])
	}
	x.changed()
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
	c, s := &client{o: o}, Stats{}
	x, err := c.load(&s)
	if x == nil && err == nil {
		s = Stats{Rebuilt: true, Reason: s.Reason}
		x, err = c.build(&s)
	}
	if err != nil {
		return nil, s, err
	}
	x.changed()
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

// Of gives the index of the files ps alone, as they stand in tree: for a checkout that no hub follows. Nothing is saved.
func Of(tree sio.Files, ps []string) (*Index, error) {
	x := newIndex()
	if err := (&client{o: Options{Tree: tree}}).reads(x, &Stats{}, nil, ps); err != nil {
		return nil, err
	}
	x.changed()
	return x, nil
}

// client asks vc/read and reads the working tree for one start.
type client struct{ o Options }

func (c *client) session() string { return cmp.Or(c.o.Session, "se") }

// load gives the reconciled saved index; none, with the reason in s, when a build must happen.
func (c *client) load(s *Stats) (*Index, error) {
	rebuild := func(reason string, a ...any) (*Index, error) {
		s.Reason = fmt.Sprintf(reason, a...)
		return nil, nil
	}
	data, err := c.o.Store.Read(File)
	if errors.Is(err, sio.ErrNotFound) {
		return rebuild("no saved index")
	}
	if err != nil {
		return rebuild("the saved index cannot be read: %v", err)
	}
	var sv saved
	if err := json.Unmarshal(data, &sv); err != nil {
		return rebuild("the saved index is broken: %v", err)
	}
	switch {
	case sv.Version != Version:
		return rebuild("the saved index has format %d, not %d", sv.Version, Version)
	case sv.Root != c.o.Root:
		return rebuild("the saved index is of %s, not %s", sv.Root, c.o.Root)
	case sv.Base == "":
		return rebuild("the saved index names no base commit")
	}
	moved, err := c.list("changed", sv.Base)
	if err != nil {
		return rebuild("the base %s is gone: %v", sv.Base, err)
	}
	x := newIndex(sv.Entries...)
	for _, id := range sv.Names {
		x.name(id)
	}
	x.base = sv.Base
	if err := c.reads(x, s, moved, append(moved, sv.Working...)); err != nil {
		return nil, err
	}
	if n := len(x.working); n > rebaseMin && n > len(x.entries)/rebaseShare {
		// The base moves to the head commit: the working-tree paths become those that differ from the head. No file is read.
		// Without Git the old base stays, which is right too, and the next start moves it.
		base, err := c.head()
		if err == nil {
			moved, err = c.list("changed", base)
		}
		if err != nil {
			s.Warning = "the base did not move: " + err.Error()
			return x, nil
		}
		x.base, x.working = base, markdownOf(moved)
	}
	return x, nil
}

// build reads every Markdown file of the working tree: those at the head commit and those that differ from it.
func (c *client) build(s *Stats) (*Index, error) {
	x := newIndex()
	base, err := c.head()
	var all []string
	if refusedWith(err, errid.VcRefUnknown) { // no commit yet: every file of the working tree is a change, and no index is saved
		s.Reason = join(s.Reason, "no commit to index: "+err.Error())
	} else if err != nil { // Git did not answer: without its files the index would be empty and look right
		return nil, err
	} else if all, err = c.list("files", base); err != nil {
		return nil, err
	}
	moved, err := c.list("changed", at(base))
	if err != nil {
		return nil, err
	}
	x.base = base
	return x, c.reads(x, s, moved, append(all, moved...))
}

// reads puts the Markdown files of ps into x, as the working tree has them; moved are the paths that differ from the base.
func (c *client) reads(x *Index, s *Stats, moved, ps []string) error {
	x.working = markdownOf(moved)
	x.names(ps)
	x.begin(moved)
	for _, p := range slices.Sorted(maps.Keys(markdownOf(ps))) {
		b, err := c.o.Tree.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			x.drop(p)
		} else if err != nil {
			return fmt.Errorf("items: read %s: %w", p, err)
		} else {
			e := items.Parse(p, b)
			x.put(&e)
		}
		s.Read++
	}
	return nil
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
			x.name(vc.NameID(p))
		}
	}
}

// name notes an ID in the name of a file that is no Markdown, "" for none. The caller holds the write lock.
func (x *Index) name(id string) {
	if id != "" {
		x.others[id] = true
		x.use(id)
	}
}

// at gives the ref that names the base; HEAD in a repository with no commit.
func at(base string) string { return cmp.Or(base, "HEAD") }

func (c *client) save(x *Index) error {
	sv := saved{Version: Version, Root: c.o.Root, Base: x.base, Working: slices.Sorted(maps.Keys(x.working)),
		Names: slices.Sorted(maps.Keys(x.others)), Entries: x.All()}
	data, err := json.Marshal(sv)
	if err != nil {
		return err
	}
	return c.o.Store.Write(File, data)
}

// told is what vc/read says, each field for the op of its name.
type told struct {
	Head           struct{ ID string }
	Files, Changed []string
}

// ask asks vc/read for op at ref.
func (c *client) ask(op, ref string) (told, error) {
	return items.AskPort[told](c.o.Port, c.session(), "vc/read", map[string]any{"op": op, "ref": ref})
}

// head gives the id of the head commit (vc/read head, whose cost does not grow with the history).
func (c *client) head() (string, error) {
	t, err := c.ask("head", "HEAD")
	if err == nil && t.Head.ID == "" {
		err = errors.New("vc/read head gave a commit with no id")
	}
	return t.Head.ID, err
}

// list gives the paths of vc/read files or changed at ref.
func (c *client) list(op, ref string) ([]string, error) {
	t, err := c.ask(op, ref)
	ps := t.Files
	if op == "changed" {
		ps = t.Changed
	}
	if err == nil && ps == nil {
		err = fmt.Errorf("vc/read %s gave no list of paths", op)
	}
	return ps, err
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
	for _, id := range defines(e) {
		do(x.ids, id)
		do(x.kinds, items.Letters(id))
	}
	if names(e) {
		do(x.items, vc.NormalID(e.Named))
	}
}

// defines gives the IDs that e defines; an ID in test data is no item of the project.
func defines(e *Entry) []string {
	if items.Planted(e.Path) {
		return nil
	}
	return append(slices.Clone(e.Parts), e.Named)
}

// names says whether e is an item of the project with an ID.
func names(e *Entry) bool { return e.Named != "" && !items.Planted(e.Path) }

// use notes that an ID in its normal form is in use. It stays so: a branch may still hold the item that went.
func (x *Index) use(id string) {
	if id == "" || x.used[id] {
		return
	}
	x.used[id] = true
	prefix, _, _ := strings.Cut(id, "-")
	x.counts[prefix]++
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
	x.texts.Delete(e)
}

// apply puts the entries in the index and takes the gone paths out, as one change. A path from the working tree
// differs from the base until the next re-base. No entry and no path: no change.
func (x *Index) apply(es []Entry, gone []string) {
	if len(es) == 0 && len(gone) == 0 {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.changed()
	var both []*Entry // the entries before the change and after it
	for i := range es {
		both = append(both, x.entries[es[i].Path], &es[i])
	}
	for _, p := range gone {
		both = append(both, x.entries[p])
	}
	defer x.idsMoved(both)()
	for i := range es {
		x.put(&es[i])
		x.working[es[i].Path] = true
	}
	for _, p := range gone {
		x.drop(p)
		x.working[p] = true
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
	for _, p := range x.now.paths() {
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
