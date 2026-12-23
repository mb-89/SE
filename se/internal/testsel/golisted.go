package testsel

import (
	"bytes"
	"encoding/json"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/module"
)

// This file keeps the last answer of go list for the hook after an edit. An edit inside a function changes nothing that
// go list says, and a start of go is slow on some machines. The index says which files changed since the answer; an
// answer holds as long as none of them has another package, import, build line or embedded file. The answer stays on this
// machine when SE stops: then Git says which files changed since. A run of the tests asks go each time.

// Kept keeps the listing of each module of one project between two edits.
type Kept struct {
	turn module.Turn        // go starts for one edit at a time
	mu   sync.Mutex         // held for a moment only
	by   map[string]listing // by the folder of the module

	saving sync.WaitGroup // the listings on their way to the disk
}

// ListTurn is how long an edit waits for the go list of the one before: as long as the hook of that one does. A start of
// go that never ends then costs one hook.
const ListTurn = 12 * time.Second

// listing is an answer of go list, and the mark of the index before it.
type listing struct {
	mark         string
	plain, mains map[string]goPackage
	dirs         map[string]string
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
		l, changed, ok = remembered(x, m)
		ok = ok && l.holds(x, slices.Concat(changed, edited))
	} else {
		ok = !c.All && l.holds(x, slices.Concat(c.Paths, edited))
	}
	if !ok {
		head, no := x.VCS.Tip("HEAD")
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
				l.remember(x, m, head, c.Mark)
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

// keptList is a listing on the disk, beside the results of the tests, and the state of the files that it is of.
type keptList struct {
	Asked        string   `json:"asked"` // the question: what is asked, and what of the environment changes the answer
	Head         string   `json:"head"`  // the commit that was checked out
	Loose        []string `json:"loose"` // the files that differed from it
	Plain, Mains map[string]goPackage
	Dirs         map[string]string
}

// listFile is where the listing of the module in the folder m stays.
func listFile(m string) string { return resultsDir + "go-list-" + hash([]byte(m))[:12] + ".kept" }

// asking names the question of go list as x asks it for the module in the folder m.
func asking(x sio.IO, m string) string {
	parts := inModule(m, goListArgs())
	for _, k := range slices.Sorted(maps.Keys(x.Env)) {
		if strings.HasPrefix(k, "GO") || strings.HasPrefix(k, "CGO") {
			parts = append(parts, k+"="+x.Env[k])
		}
	}
	return hash([]byte(strings.Join(parts, "\x00")))
}

// remember keeps the listing for the next start of SE; head is the commit and mark the last change before go was asked. It
// keeps none where a file of a package is one that Git ignores, for Git will not tell of its change, and none when the commit
// moved meanwhile. A failed write costs one start of go.
func (l listing) remember(x sio.IO, m, head, mark string) {
	loose, err := x.VCS.Changed("HEAD")
	if err != nil {
		return
	}
	during, err := since(x, mark) // what changed while go looked, also when it is as in the commit again
	if err != nil || during.New || during.All {
		return
	}
	if now, err := x.VCS.Tip("HEAD"); err != nil || now != head {
		return
	}
	out := keptList{Asked: asking(x, m), Head: head, Loose: slices.Concat(loose, during.Paths), Plain: l.slim(l.plain), Mains: l.slim(l.mains), Dirs: l.dirs}
	committed, err := x.VCS.Files("HEAD")
	if err != nil {
		return
	}
	seen := map[string]bool{}
	for _, p := range slices.Concat(committed, out.Loose) {
		seen[p] = true
	}
	for f := range l.files() {
		if !seen[f] {
			return
		}
	}
	if b, err := json.Marshal(out); err == nil {
		_ = x.Files.Write(listFile(m), b, owner)
	}
}

// slim leaves out of the packages ps what a listing is not asked for: the packages outside the module that they build from.
func (l listing) slim(ps map[string]goPackage) map[string]goPackage {
	out := map[string]goPackage{}
	for ip, p := range ps {
		p.Dir = ""
		p.Deps = slices.DeleteFunc(slices.Clone(p.Deps), func(d string) bool {
			d, _, _ = strings.Cut(d, " ")
			_, own := l.plain[d]
			return !own
		})
		out[ip] = p
	}
	return out
}

// remembered gives the listing that an earlier SE kept for the module in the folder m, and the files that can have changed
// since; false: there is none, or it is the answer to another question.
func remembered(x sio.IO, m string) (l listing, changed []string, ok bool) {
	b, err := x.Files.Read(listFile(m))
	var k keptList
	if err != nil || json.Unmarshal(b, &k) != nil || k.Head == "" || k.Asked != asking(x, m) {
		return l, nil, false
	}
	if changed, err = x.VCS.Changed(k.Head); err != nil { // the commit is gone
		return l, nil, false
	}
	return listing{plain: k.Plain, mains: k.Mains, dirs: k.Dirs}, slices.Concat(k.Loose, changed), true
}

// since asks the index of the workspace what changed after mark.
func since(x sio.IO, mark string) (items.Changes, error) {
	if x.Hub == nil {
		return items.Changes{}, sio.ErrNotFound
	}
	return items.AskRecord[items.Changes](x.Hub, checks.ModuleName, "", items.SinceName, map[string]any{items.FieldMark: mark})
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
		ip, known := of[c]
		switch {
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

// near says whether go list can take the file c, which came, or went: a Go file, a file in the folder of a package or
// below one that embeds files, or a folder with such files.
func (l listing) near(c string, of map[string]string) bool {
	if slices.Contains(strings.Split(c, "/"), "testdata") {
		return false
	}
	if _, known := of[c]; known || path.Ext(c) == ".go" {
		return true
	}
	for f := range of {
		if strings.HasPrefix(f, c+"/") {
			return true
		}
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
			if names, ok := strings.CutPrefix(l, "//go:embed"); ok { // a quoted name is another one here: then go is asked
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
