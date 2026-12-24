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
)

// This file keeps the last answer of go list for the hook after an edit. An edit inside a function changes nothing that
// go list says, and a start of go is slow on some machines. The index says which files changed since the answer; an
// answer holds as long as none of them has another package, import, build line or embedded file. The answer stays on this
// machine when SE stops: then Git says which files changed since. A run of the tests asks go each time.

// Kept keeps the listing of each module of one project between two edits.
type Kept struct {
	turn host.Turn  // go starts for one edit at a time
	by   sync.Map   // the folder of a module -> its listing; an edit that waited too long for its turn reads and writes beside another
	look sync.Mutex // held by view
	seen sio.Files  // the files as the last edit saw them (view)
	mark string     // of the index, before seen

	saving sync.WaitGroup // the listings on their way to the disk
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
	Plain map[string]goPackage `json:"plain"` // the packages of the project as built for use, by import path
	Mains map[string]goPackage `json:"mains"` // the test binary of each package with tests, by the package's import path
	Dirs  map[string]string    `json:"dirs"`  // the folder of each package in the repository
	mark  string
	kept  bool // a run took it from an earlier one, and asked go nothing
}

// packages is goPackages for the hook after the edit of the files edited: it starts go only when the listing that k
// keeps does not hold.
func (k *Kept) packages(x sio.IO, m string, edited []string) (l listing, err error) {
	defer k.turn.Take(x.Clock, ListTurn)()
	was, ok := k.by.Load(m)
	l, _ = was.(listing)
	c, err := since(x, l.mark)
	if err != nil { // no index tells what changed
		return goPackages(x, m)
	}
	if !ok || c.New { // SE started since
		var k keptListing
		if k, ok = keptFor(x, m); ok && len(k.Beside) == 0 { // an ignored file can have changed, and nothing tells of it
			changed, err := x.VCS.Changed(k.Head) // an error: the commit is gone
			l, ok = k.listing, err == nil && k.holds(x, slices.Concat(k.Loose, changed, edited))
		} else {
			ok = false
		}
	} else {
		ok = !c.All && l.holds(x, slices.Concat(c.Paths, edited))
	}
	if !ok {
		head, no := x.VCS.Tip("HEAD")
		if l, err = goPackages(x, m); err != nil {
			k.by.Delete(m)
			return l, err
		}
		if no == nil {
			k.saving.Add(1)
			go func(l listing) { // the hook does not wait for it
				defer k.saving.Done()
				l.remember(x, m, head, c.Mark)
			}(l)
		}
	}
	l.mark = c.Mark
	k.by.Store(m, l)
	return l, nil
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
	for ip, p := range l.Plain {
		for _, f := range slices.Concat(p.sources(), p.TestGoFiles, p.XTestGoFiles, p.TestEmbedFiles, p.XTestEmbedFiles) {
			of[path.Join(l.Dirs[ip], f)] = ip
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
		case known && path.Ext(c) == ".go" && !l.Plain[ip].same(x, l.Dirs[ip], c):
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
	for ip, dir := range l.Dirs {
		if p := l.Plain[ip]; path.Dir(c) == dir || (dir == "." || strings.HasPrefix(c, dir+"/")) && p.embeds() {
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
	var now, embeds []string
	for _, f := range files {
		b, err := x.Files.Read(path.Join(dir, f))
		if err != nil {
			return false
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, b, parser.ImportsOnly)
		if err != nil || file.Name.Name != name {
			return false
		}
		if head := b[:file.Name.Pos()-1]; f == path.Base(c) && (bytes.Contains(head, []byte("//go:build")) ||
			bytes.Contains(head, []byte("+build"))) {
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
