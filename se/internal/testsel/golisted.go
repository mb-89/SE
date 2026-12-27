package testsel

import (
	"bytes"
	"errors"
	"go/parser"
	"go/token"
	"path"
	"se/internal/sentinel/sentinelname"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/items"
	"se/internal/module/host"
	"se/internal/state"
)

// This file keeps the last answer of go list for the hook after an edit. An edit inside a function changes nothing that
// go list says, and a start of go is slow on some machines. The index says which files changed since the answer; an
// answer holds as long as none of them has another package, import, build line or embedded file. The answer stays on this
// machine when SE stops: then Git says which files changed since. A run of the tests asks go each time.

// Kept keeps the listing of each module of one project between two edits.
type Kept struct {
	turn host.Turn          // go starts for one edit at a time
	mu   sync.Mutex         // held for a moment only
	by   map[string]listing // by the folder of the module
	look sync.Mutex         // held by view
	seen sio.Files          // the files as the last edit saw them (view)
	mark string             // of the index, before seen

	sets map[string]heldSet // the settings of go, by the folder of the module; held by mu

	saving sync.WaitGroup // the listings on their way to the disk
}

// heldSet is what go said of its settings, and the state of all that they come from.
type heldSet struct {
	set   goSet
	state string
}

// settings gives the settings of go in the module in the folder m, with the state of all that they come from. It starts go only where that
// state is another one than when go was asked last: SE holds one answer for all edits. The proof of a list needs them twice.
func (k *Kept) settings(x sio.IO, m string) (goSet, string, error) {
	k.mu.Lock()
	h, ok := k.sets[m]
	k.mu.Unlock()
	if ok {
		if now, err := h.set.state(x, m, time.Time{}); err == nil && now == h.state {
			return h.set, h.state, nil
		}
	}
	began := x.Clock.Now()
	set, err := goSettings(x, m)
	if err != nil {
		return goSet{}, "", err
	}
	state, err := set.state(x, m, began)
	if err != nil {
		return set, "", nil // nobody knows of which state it is: go is asked again
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.sets == nil {
		k.sets = map[string]heldSet{}
	}
	k.sets[m] = heldSet{set, state}
	return set, state, nil
}

// aheadMost is the most modules whose settings Ahead asks for: each is a start of go. An edit in another one asks by itself, once.
const aheadMost = 4

// Ahead asks go for its settings in the background, at the start of a session, so that the first edit of a Go file does not. An edit
// that comes meanwhile waits for this answer, ListTurn at most, and asks nothing twice. It looks for the modules at the top and one folder
// below, and asks Git nothing: at that moment the other parts ask it. Where SE holds an answer already, there is nothing to do.
func (k *Kept) Ahead(x sio.IO) {
	k.mu.Lock()
	held := k.sets != nil
	k.mu.Unlock()
	if held || state.Mode(x) != "SE" {
		return
	}
	k.saving.Add(1)
	go func() {
		defer k.saving.Done()
		defer k.turn.Take(x.Clock, ListTurn)()
		names, _ := x.Files.List(".") // the first edit says what is wrong with the files, or with go
		asked := 0
		for _, m := range append([]string{"."}, names...) {
			if asked == aheadMost || m != "." && (path.Ext(m) != "" || m == "vendor" || m == "testdata") {
				continue
			}
			if _, err := x.Files.Read(path.Join(m, "go.mod")); err == nil {
				asked++
				_, _, _ = k.settings(x, m)
			}
		}
	}()
}

// view gives the files of x after the edit of the file p, for one look at the tests that it affects. The packages build from
// most of the code, and each look would ask the disk for each file of it. The index names what changed since the last
// look: only these are asked for again. Without an index each file is.
func (k *Kept) view(x sio.IO, p string) sio.Files {
	k.look.Lock()
	defer k.look.Unlock()
	c, err := since(x, k.mark)
	if err != nil {
		k.seen, k.mark = nil, ""
		return sio.Still(x.Files)
	}
	if k.seen == nil || c.New || c.All {
		k.seen = sio.Still(x.Files)
	} else {
		sio.Forget(k.seen, append(c.Paths, p)...)
	}
	k.mark = c.Mark
	return k.seen
}

// ListTurn is how long an edit waits for the go list of the one before: longer than the first list takes on a slow machine,
// so that the edits after it start no second one. No agent waits for it (Soon).
const ListTurn = 2 * time.Minute

// listing is an answer of go list, and the mark of the index before it.
type listing struct {
	mark         string
	plain, mains map[string]goPackage
	dirs         map[string]string
	kept         bool              // a run took it from an earlier one, and asked go nothing
	env          map[string]string // the settings of go that it holds for, as go said them in this run; nil: nobody asked
}

// packages is goPackages for the hook after the edit of the files edited: it starts go only when the listing that k
// keeps does not hold.
func (k *Kept) packages(x sio.IO, m string, edited []string) (plain, mains map[string]goPackage, dirs map[string]string, err error) {
	defer k.turn.Take(x.Clock, ListTurn)()
	k.mu.Lock()
	l, ok := k.by[m]
	k.mu.Unlock()
	c, err := since(x, l.mark)
	if err != nil { // no index tells what changed
		return goPackages(x, m)
	}
	if !ok || c.New { // SE started since
		var changed []string
		l, changed, ok = remembered(x, m, x.VCS.Changed)
		ok = ok && l.holds(x, slices.Concat(changed, edited))
	} else {
		ok = !c.All && l.holds(x, slices.Concat(c.Paths, edited))
	}
	if !ok {
		head, no := x.VCS.Tip("HEAD")
		w := watchBy(x, m, nil, func(x sio.IO) (goSet, string, error) { return k.settings(x, m) })
		if l.plain, l.mains, l.dirs, err = goPackages(x, m); err != nil {
			k.mu.Lock()
			delete(k.by, m)
			k.mu.Unlock()
			return nil, nil, nil, err
		}
		if no == nil {
			k.saving.Add(1)
			go func(l listing) { // the hook does not wait for it
				defer k.saving.Done()
				l.remember(x, m, head, c.Mark, w)
			}(l)
		}
	}
	l.mark = c.Mark
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.by == nil {
		k.by = map[string]listing{}
	}
	k.by[m] = l
	return l.plain, l.mains, l.dirs, nil
}

// since asks the index of the workspace what changed after mark.
func since(x sio.IO, mark string) (items.Changes, error) {
	if x.Hub == nil {
		return items.Changes{}, sio.ErrNotFound
	}
	return items.AskRecord[items.Changes](x.Hub, sentinelname.ModuleName, "", items.SinceName, map[string]any{items.FieldMark: mark})
}

// files gives each file that a package or its tests are built from, with its package.
func (l listing) files() map[string]string {
	of := map[string]string{}
	for ip, p := range l.plain {
		for _, f := range slices.Concat(p.sources(), p.TestGoFiles, p.XTestGoFiles, p.TestEmbedFiles, p.XTestEmbedFiles) {
			of[path.Join(l.dirs[ip], f)] = ip
		}
	}
	return of
}

// holds says whether go list would say the same now, after a change of the files changed. When it is not sure, it says no.
func (l listing) holds(x sio.IO, changed []string) bool {
	of := l.files()
	slices.Sort(changed)
	for _, c := range slices.Compact(changed) {
		if slices.Contains([]string{"go.mod", "go.sum", "go.work", "go.work.sum", "modules.txt"}, path.Base(c)) {
			return false
		}
		_, err := x.Files.Read(c)
		if err != nil && !errors.Is(err, sio.ErrNotFound) { // nobody knows what it says
			return false
		}
		ip, known := of[c]
		switch {
		case err != nil && !known: // it came and went; or it is a folder that went, with what was in it
			for f := range of {
				if strings.HasPrefix(f, c+"/") {
					return false
				}
			}
		case (err == nil) != known:
			if l.near(c, of) {
				return false
			}
		case known && path.Ext(c) == ".go" && !l.plain[ip].same(x, l.dirs[ip], c):
			return false
		}
	}
	return true
}

// near says whether go list can take the file c, which came, or went: a Go file, or a file in the folder of a package or
// below one that embeds files.
func (l listing) near(c string, of map[string]string) bool {
	// a folder testdata is no package by itself: a file there counts where a package embeds it, or where one is imported from there
	if _, known := of[c]; known || path.Ext(c) == ".go" && !slices.Contains(strings.Split(c, "/"), "testdata") {
		return true
	}
	for ip, dir := range l.dirs {
		if p := l.plain[ip]; path.Dir(c) == dir || (dir == "." || strings.HasPrefix(c, dir+"/")) && p.embeds() {
			return true
		}
	}
	return false
}

// embeds says whether the package or its tests embed files.
func (p goPackage) embeds() bool {
	return len(p.EmbedFiles)+len(p.TestEmbedFiles)+len(p.XTestEmbedFiles) > 0
}

// same says whether the Go file c of the package in the folder dir gives go list what it gave before: the package's name,
// no build line, and with the files beside it the same imports and the same lines of embedded files.
func (p goPackage) same(x sio.IO, dir, c string) bool {
	name, files, imports, patterns := p.Name, p.GoFiles, p.Imports, p.EmbedPatterns
	switch f := path.Base(c); {
	case slices.Contains(p.TestGoFiles, f):
		files, imports, patterns = p.TestGoFiles, p.TestImports, p.TestEmbedPatterns
	case slices.Contains(p.XTestGoFiles, f):
		name, files, imports, patterns = p.Name+"_test", p.XTestGoFiles, p.XTestImports, p.XTestEmbedPatterns
	case !slices.Contains(files, f):
		return false // cgo's, or left out by a build line
	}
	b, err := x.Files.Read(path.Join(dir, path.Base(c)))
	if err != nil {
		return false
	}
	file, err := parser.ParseFile(token.NewFileSet(), "", b, parser.PackageClauseOnly)
	if err != nil {
		return false
	}
	if head := b[:file.Name.Pos()-1]; bytes.Contains(head, []byte("//go:build")) || bytes.Contains(head, []byte("+build")) {
		return false
	}
	p.Name = name
	return p.told(x, dir, files, imports, patterns)
}

// told says whether the Go files of p in the folder dir have its name, these imports and these lines of embedded files.
func (p goPackage) told(x sio.IO, dir string, files, imports, patterns []string) bool {
	var now, embeds []string
	for _, f := range files {
		b, err := x.Files.Read(path.Join(dir, f))
		if err != nil {
			return false
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, b, parser.ImportsOnly)
		if err != nil || file.Name.Name != p.Name {
			return false
		}
		for l := range strings.Lines(string(b)) {
			if names, ok := strings.CutPrefix(strings.TrimLeft(l, " \t"), "//go:embed"); ok { // a quoted name is another one here: then go is asked
				embeds = append(embeds, strings.Fields(names)...)
			}
		}
		for _, i := range file.Imports {
			ip, _ := strconv.Unquote(i.Path.Value)
			now = append(now, ip)
		}
	}
	slices.Sort(now)
	slices.Sort(embeds)
	return slices.Equal(slices.Compact(now), imports) && slices.Equal(slices.Compact(embeds), patterns)
}
