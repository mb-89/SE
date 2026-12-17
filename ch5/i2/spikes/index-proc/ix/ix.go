// Package ix is a copy of the pure part of se/internal/items (index.go, links.go, watch.go apply): parse, derive,
// the lookups and the queries. It has no ports, so that the same code runs natively, in wasm and in a process.
package ix

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

type Entry struct {
	Path     string         `json:"path"`
	ID       string         `json:"id"`
	Template string         `json:"template,omitempty"`
	Hash     string         `json:"hash"`
	Fields   map[string]any `json:"fields,omitempty"`
	Body     string         `json:"body"`
	Links    []string       `json:"links,omitempty"`
	Problem  string         `json:"problem,omitempty"`
}

type Link struct{ From, Target, To string }

type File struct {
	Path string
	Data []byte
}

type Index struct {
	mu      sync.RWMutex
	entries map[string]*Entry
	byID    map[string]string
	byName  map[string]string
	byKind  map[string][]string // added for the spike: the real index scans for a kind
	lower   map[string]string
	back    map[string][]Link
}

func New() *Index { return &Index{entries: map[string]*Entry{}} }

// Build parses the files with workers goroutines and derives the lookups. workers 1 is the code of today.
func Build(fs []File, workers int) *Index {
	es := make([]Entry, len(fs))
	if workers <= 1 {
		for i := range fs {
			es[i] = Parse(fs[i].Path, fs[i].Data)
		}
	} else {
		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				for i := w; i < len(fs); i += workers {
					es[i] = Parse(fs[i].Path, fs[i].Data)
				}
			}(w)
		}
		wg.Wait()
	}
	x := New()
	for i := range es {
		x.entries[es[i].Path] = &es[i]
	}
	x.derive(workers)
	return x
}

// FromEntries gives an index of saved entries (the restart path of the real index).
func FromEntries(es []Entry, workers int) *Index {
	x := New()
	for i := range es {
		x.entries[es[i].Path] = &es[i]
	}
	x.derive(workers)
	return x
}

func Parse(p string, data []byte) Entry {
	h := sha256.Sum256(data)
	e := Entry{Path: p, ID: strings.TrimSuffix(path.Base(p), ".md"), Hash: hex.EncodeToString(h[:])}
	head, body, ok := fenced(string(data))
	e.Body = body
	if ok {
		var front map[string]any
		if err := yaml.Unmarshal([]byte(head), &front); err != nil {
			e.Problem = "the front matter is no YAML map"
		} else if b, err := json.Marshal(front); err != nil {
			e.Problem = "the front matter has a value JSON cannot hold"
		} else {
			_ = json.Unmarshal(b, &e.Fields)
		}
		if id, ok := e.Fields["id"].(string); ok && id != "" {
			e.ID = id
		}
		if t, ok := e.Fields["template"].(string); ok {
			e.Template = t
		}
	}
	e.Links = append(bracketed(head), bracketed(body)...)
	if len(e.Links) == 0 {
		e.Links = nil
	}
	return e
}

func fenced(text string) (head, body string, ok bool) {
	said := strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(said, "---\n") {
		return "", said, false
	}
	start := 4
	end := strings.Index(said[start:], "\n---")
	if end < 0 {
		return "", said, false
	}
	head = said[start : start+end]
	body = said[start+end+4:]
	if cut := strings.IndexByte(body, '\n'); cut >= 0 {
		body = body[cut+1:]
	} else {
		body = ""
	}
	return head, body, true
}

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
		t := strings.TrimSpace(rest[:shut])
		if t != "" && !strings.ContainsAny(t, "<>\n") {
			out = append(out, t)
		}
		rest = rest[shut+2:]
	}
}

func lowerOf(e *Entry) string {
	f, _ := json.Marshal(e.Fields)
	return strings.ToLower(e.ID + "\n" + string(f) + "\n" + e.Body)
}

// derive is the derive of today (one pass under the write lock). workers > 1 computes the search text in parallel.
func (x *Index) derive(workers int) {
	x.mu.Lock()
	defer x.mu.Unlock()
	paths := slices.Sorted(keys(x.entries))
	x.byID = make(map[string]string, len(paths))
	x.byName = make(map[string]string, len(paths))
	x.byKind = map[string][]string{}
	x.lower = make(map[string]string, len(paths))
	lows := make([]string, len(paths))
	if workers <= 1 {
		for i, p := range paths {
			lows[i] = lowerOf(x.entries[p])
		}
	} else {
		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				for i := w; i < len(paths); i += workers {
					lows[i] = lowerOf(x.entries[paths[i]])
				}
			}(w)
		}
		wg.Wait()
	}
	for i, p := range paths {
		e := x.entries[p]
		if _, ok := x.byID[e.ID]; !ok {
			x.byID[e.ID] = p
		}
		n := strings.TrimSuffix(path.Base(p), ".md")
		if _, ok := x.byName[n]; ok {
			x.byName[n] = ""
		} else {
			x.byName[n] = p
		}
		if k, ok := e.Fields["kind"].(string); ok {
			x.byKind[k] = append(x.byKind[k], p)
		}
		x.lower[p] = lows[i]
	}
	x.back = make(map[string][]Link, len(paths))
	for _, p := range paths {
		for _, t := range x.entries[p].Links {
			if to := x.resolve(t); to != "" {
				x.back[to] = append(x.back[to], Link{From: p, Target: t, To: to})
			}
		}
	}
}

// Apply is the update of today (watch.go apply): put the entries, then a full derive.
func (x *Index) Apply(es []Entry, workers int) {
	x.mu.Lock()
	for i := range es {
		x.entries[es[i].Path] = &es[i]
	}
	x.mu.Unlock()
	x.derive(workers)
}

// Patch is a cheaper update for the spike: it changes only the lookups of one changed entry whose id and file name
// stay. A new id or a new file name needs Apply, because other links may resolve again.
func (x *Index) Patch(e Entry) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	old, ok := x.entries[e.Path]
	if !ok || old.ID != e.ID {
		return false
	}
	for _, t := range old.Links {
		if to := x.resolve(t); to != "" {
			x.back[to] = slices.DeleteFunc(x.back[to], func(l Link) bool { return l.From == e.Path })
		}
	}
	ok1, _ := old.Fields["kind"].(string)
	ok2, _ := e.Fields["kind"].(string)
	if ok1 != ok2 {
		x.byKind[ok1] = slices.DeleteFunc(x.byKind[ok1], func(p string) bool { return p == e.Path })
		x.byKind[ok2] = append(x.byKind[ok2], e.Path)
	}
	x.entries[e.Path] = &e
	x.lower[e.Path] = lowerOf(&e)
	for _, t := range e.Links {
		if to := x.resolve(t); to != "" {
			x.back[to] = append(x.back[to], Link{From: e.Path, Target: t, To: to})
		}
	}
	return true
}

func (x *Index) resolve(target string) string {
	name := target
	if i := strings.IndexAny(name, "#|"); i >= 0 {
		name = name[:i]
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	for _, p := range []string{name, name + ".md"} {
		if _, ok := x.entries[p]; ok {
			return p
		}
	}
	if p, ok := x.byID[name]; ok {
		return p
	}
	return x.byName[strings.TrimSuffix(name, ".md")]
}

func (x *Index) Len() int { x.mu.RLock(); defer x.mu.RUnlock(); return len(x.entries) }

func (x *Index) ByID(id string) (Entry, bool) {
	x.mu.RLock()
	defer x.mu.RUnlock()
	p, ok := x.byID[id]
	if !ok {
		return Entry{}, false
	}
	return *x.entries[p], true
}

func (x *Index) ByKind(k string) []string {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return slices.Clone(x.byKind[k])
}

func (x *Index) PathOf(id string) string { x.mu.RLock(); defer x.mu.RUnlock(); return x.byID[id] }

func (x *Index) Backlinks(p string) []Link {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return slices.Clone(x.back[p])
}

func (x *Index) Search(text string) []string {
	want := strings.ToLower(text)
	x.mu.RLock()
	defer x.mu.RUnlock()
	var out []string
	for p, l := range x.lower {
		if strings.Contains(l, want) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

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

func keys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}
