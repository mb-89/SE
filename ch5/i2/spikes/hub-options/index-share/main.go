// Command index-share measures one index process for several work trees of the
// same repository against one index per work tree. The shared index parses each
// file content (blob) once, keyed by its SHA-256, and keeps per tree only the
// paths and the lookups. It also checks the folder rule: a workspace declares a
// folder (a claim), may query only declared folders, and a folder drops out
// when its last claim is released. Throw-away code; reuses the spike C parser.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"path"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"indexproc/gen"
	"indexproc/ix"
)

type blob struct {
	e     ix.Entry
	lower string
	refs  int
}

type tree struct {
	paths  map[string]*blob
	byID   map[string]string
	byName map[string]string
	byKind map[string][]string
	back   map[string][]ix.Link
}

type shared struct {
	mu     sync.RWMutex
	blobs  map[string]*blob
	trees  map[string]*tree
	claims map[string]map[string]int // folder -> claimer -> count
}

func newShared() *shared {
	return &shared{blobs: map[string]*blob{}, trees: map[string]*tree{}, claims: map[string]map[string]int{}}
}

func lowerOf(e *ix.Entry) string {
	f, _ := json.Marshal(e.Fields)
	return strings.ToLower(e.ID + "\n" + string(f) + "\n" + e.Body)
}

// register adds a work tree: hash every file, parse only new contents.
func (s *shared) register(name string, fs []ix.File, workers int) (parsed int) {
	hs := make([]string, len(fs))
	par(len(fs), workers, func(i int) { h := sha256.Sum256(fs[i].Data); hs[i] = hex.EncodeToString(h[:]) })
	s.mu.Lock()
	var miss []int
	seen := map[string]bool{}
	for i, h := range hs {
		if s.blobs[h] == nil && !seen[h] {
			miss = append(miss, i)
			seen[h] = true
		}
	}
	s.mu.Unlock()
	nb := make([]*blob, len(miss))
	par(len(miss), workers, func(j int) {
		f := fs[miss[j]]
		e := ix.Parse("", f.Data)
		e.ID = idOf(f.Path, e)
		nb[j] = &blob{e: e, lower: lowerOf(&e)}
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	for j, i := range miss {
		s.blobs[hs[i]] = nb[j]
	}
	t := &tree{paths: make(map[string]*blob, len(fs))}
	for i, f := range fs {
		b := s.blobs[hs[i]]
		b.refs++
		t.paths[f.Path] = b
	}
	t.derive()
	s.trees[name] = t
	return len(miss)
}

// idOf: the id from the front matter, else the file name (as ix.Parse does with a path).
func idOf(p string, e ix.Entry) string {
	if id, ok := e.Fields["id"].(string); ok && id != "" {
		return id
	}
	return strings.TrimSuffix(path.Base(p), ".md")
}

func (t *tree) derive() {
	ps := make([]string, 0, len(t.paths))
	for p := range t.paths {
		ps = append(ps, p)
	}
	sort.Strings(ps)
	t.byID, t.byName, t.byKind, t.back = map[string]string{}, map[string]string{}, map[string][]string{}, map[string][]ix.Link{}
	for _, p := range ps {
		e := &t.paths[p].e
		if _, ok := t.byID[e.ID]; !ok {
			t.byID[e.ID] = p
		}
		n := strings.TrimSuffix(path.Base(p), ".md")
		if _, ok := t.byName[n]; ok {
			t.byName[n] = ""
		} else {
			t.byName[n] = p
		}
		if k, ok := e.Fields["kind"].(string); ok {
			t.byKind[k] = append(t.byKind[k], p)
		}
	}
	for _, p := range ps {
		for _, l := range t.paths[p].e.Links {
			tg := strings.TrimSpace(strings.SplitN(l, "|", 2)[0])
			to := t.byID[tg]
			if to == "" {
				to = t.byName[tg]
			}
			if to != "" {
				t.back[to] = append(t.back[to], ix.Link{From: p, Target: l, To: to})
			}
		}
	}
}

func (s *shared) unregister(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.trees[name]
	for _, b := range t.paths {
		b.refs--
		if b.refs == 0 {
			h := b.e.Hash
			delete(s.blobs, h)
		}
	}
	delete(s.trees, name)
}

func (s *shared) search(name, text string) int {
	want := strings.ToLower(text)
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, b := range s.trees[name].paths {
		if strings.Contains(b.lower, want) {
			n++
		}
	}
	return n
}

// The folder rule. A claimer (a workspace) declares a folder; a query needs a declaration.
func (s *shared) declare(folder, claimer string, fs func() []ix.File) {
	s.mu.Lock()
	c := s.claims[folder]
	first := c == nil
	if first {
		c = map[string]int{}
		s.claims[folder] = c
	}
	c[claimer]++
	s.mu.Unlock()
	if first {
		s.register(folder, fs(), 4)
	}
}

func (s *shared) release(folder, claimer string) bool {
	s.mu.Lock()
	c := s.claims[folder]
	if c[claimer] > 0 {
		c[claimer]--
		if c[claimer] == 0 {
			delete(c, claimer)
		}
	}
	last := len(c) == 0
	if last {
		delete(s.claims, folder)
	}
	s.mu.Unlock()
	if last {
		s.unregister(folder)
	}
	return last
}

func (s *shared) query(folder, claimer, text string) (int, error) {
	s.mu.RLock()
	ok := s.claims[folder][claimer] > 0
	s.mu.RUnlock()
	if !ok {
		return 0, fmt.Errorf("refused: %s has not declared the folder %s. Remedy: declare the folder first", claimer, folder)
	}
	return s.search(folder, text), nil
}

func par(n, workers int, f func(int)) {
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w; i < n; i += workers {
				f(i)
			}
		}(w)
	}
	wg.Wait()
}

func heap() float64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / (1 << 20)
}

func lat(f func()) string {
	var d []time.Duration
	for i := 0; i < 20; i++ {
		t := time.Now()
		f()
		d = append(d, time.Since(t))
	}
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return fmt.Sprintf("p50 %.2f ms, max %.2f ms", float64(d[10].Microseconds())/1000, float64(d[19].Microseconds())/1000)
}

func main() {
	dir := flag.String("dir", "", "scratch folder for the generated repository")
	n := flag.Int("n", 50000, "items")
	flag.Parse()
	root := *dir + "/repo"
	must(gen.Write(root, *n))
	read := func() []ix.File { fs, err := ix.ReadTree(root); must(err); return fs }
	trees := []string{"wt1", "wt2", "wt3"}
	h0 := heap()

	fmt.Printf("## %d items, 3 work trees of the same commit (the files read from the page cache each time)\n", *n)
	fmt.Println("### Separate: one index per work tree (ix.Build, 4 workers)")
	var sep []*ix.Index
	for _, t := range trees {
		t0 := time.Now()
		fs := read()
		rd := time.Since(t0)
		t0 = time.Now()
		x := ix.Build(fs, 4)
		fs = nil
		fmt.Printf("%s: read %.2f s, parse and derive %.2f s; heap %.0f MB\n", t, rd.Seconds(), time.Since(t0).Seconds(), heap()-h0)
		sep = append(sep, x)
	}
	fmt.Printf("query on wt2: text common %s; text rare %s; by id %s\n",
		lat(func() { sep[1].Search("the") }), lat(func() { sep[1].Search("zephyr") }), lat(func() { sep[1].ByID(gen.ID(4242)) }))
	t0 := time.Now()
	sep[2] = nil
	fmt.Printf("drop wt3: %.2f ms; heap after GC %.0f MB\n", float64(time.Since(t0).Microseconds())/1000, heap()-h0)
	runtime.KeepAlive(sep)
	sep = nil
	runtime.GC()
	h0 = heap()

	fmt.Println("### Shared: one index, blobs parsed once by content hash")
	s := newShared()
	for _, t := range trees {
		t0 := time.Now()
		fs := read()
		rd := time.Since(t0)
		t0 = time.Now()
		p := s.register(t, fs, 4)
		fs = nil
		fmt.Printf("%s: read %.2f s, hash, parse %d new blobs and derive %.2f s; heap %.0f MB\n", t, rd.Seconds(), p, time.Since(t0).Seconds(), heap()-h0)
	}
	fmt.Printf("query on wt2: text common %s; text rare %s; by id %s\n",
		lat(func() { s.search("wt2", "the") }), lat(func() { s.search("wt2", "zephyr") }),
		lat(func() { s.mu.RLock(); _ = s.trees["wt2"].byID[gen.ID(4242)]; s.mu.RUnlock() }))
	t0 = time.Now()
	s.unregister("wt3")
	fmt.Printf("unregister wt3: %.2f ms; heap after GC %.0f MB\n", float64(time.Since(t0).Microseconds())/1000, heap()-h0)
	t0 = time.Now()
	s.unregister("wt2")
	s.unregister("wt1")
	fmt.Printf("unregister wt2 and wt1 (the blobs go): %.2f ms; heap after GC %.0f MB\n", float64(time.Since(t0).Microseconds())/1000, heap()-h0)

	fmt.Println("### The folder rule (declare, query, refuse, share, release)")
	f := newShared()
	f.declare("repo", "ws1", read)
	_, err := f.query("repo", "ws1", "zephyr")
	fmt.Println("ws1 declares repo and queries it:", err == nil)
	_, err = f.query("repo", "ws2", "zephyr")
	fmt.Println("ws2 queries repo, not declared:", err)
	t0 = time.Now()
	f.declare("repo", "ws2", read)
	fmt.Printf("ws2 declares the same folder: no second build (%.3f ms); ws2 queries: ", float64(time.Since(t0).Microseconds())/1000)
	_, err = f.query("repo", "ws2", "zephyr")
	fmt.Println(err == nil)
	last := f.release("repo", "ws1")
	_, err = f.query("repo", "ws2", "zephyr")
	fmt.Println("ws1 releases: folder dropped:", last, "; ws2 still queries:", err == nil)
	_, err = f.query("repo", "ws1", "zephyr")
	fmt.Println("ws1 queries after its release:", err)
	last = f.release("repo", "ws2")
	f.mu.RLock()
	_, still := f.trees["repo"]
	f.mu.RUnlock()
	fmt.Println("ws2 releases (the last claim): folder dropped:", last, "; tree still in the index:", still)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
