package testsel

import (
	"encoding/json"
	"errors"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
)

// This file keeps the last answer of go list for the next run of the tests by se test. A push and a release (extra.sure) take
// it only where all that go read is as it was (listreads.go), for a wrong list there lets a failed test through. go list opens each Go file of the project several times. The answer holds while the tree is the
// same, to the byte, with the settings of go that the environment gives; and after an edit that go list does not see (listing.holds).
//
// The hook after an edit asks too, and there the tree is never the same. It takes the kept answer when none of the files that
// changed since can alter what go list says (listing.holds): Git names them, from the commit and the files that differed from
// it then. So the first edit after a start of SE opens the changed files only. It keeps its own answers in the same file, with no key.

// listFile is where the answer for the module in the folder m stays. It lies beside the results, and is no result.
func listFile(m string) string {
	return resultsDir + "go-list-" + strings.NewReplacer("/", "-", ".", "-").Replace(m) + ".txt"
}

// goListFor is how long an answer counts: a new go, or a setting that go keeps for the person, changes no file of the project.
const goListFor = 24 * time.Hour

// keptListing is the answer: the packages of the project only.
type keptListing struct {
	Key    string               `json:"key"` // of the tree; "" for an answer that the hook kept
	At     time.Time            `json:"at"`
	Plain  map[string]goPackage `json:"plain"`
	Mains  map[string]goPackage `json:"mains"`
	Dirs   map[string]string    `json:"dirs"`
	Beside map[string]string    `json:"beside"` // the Go files in the folders of the packages that Git ignores -> their hash

	Sums map[string]string `json:"sums"` // the files that the packages are built from -> their hash; none from the hook

	Reads string `json:"reads"` // all that go read in the project when it gave the answer (listReads); "" where nobody knows it
	Set   string `json:"set"`   // and its settings then (goSettings)

	Asked string   `json:"asked"` // the question: what is asked, and what of the environment changes the answer
	Head  string   `json:"head"`  // the commit that was checked out; "" where Git did not say
	Loose []string `json:"loose"` // the files that differed from it
}

// toKeep gives the part of l that is kept: the packages of go itself are most of them, and nobody asks for them.
func (l listing) toKeep() keptListing {
	k := keptListing{Plain: map[string]goPackage{}, Mains: map[string]goPackage{}, Dirs: l.dirs}
	own := func(ds []string) (out []string) {
		for _, d := range ds {
			if ip, _, _ := strings.Cut(d, " "); l.dirs[ip] != "" {
				out = append(out, d)
			}
		}
		return out
	}
	for ip, p := range l.plain {
		p.Deps = own(p.Deps)
		k.Plain[ip] = p
	}
	for ip, p := range l.mains {
		k.Mains[ip] = goPackage{ImportPath: p.ImportPath, Deps: own(p.Deps)}
	}
	return k
}

// others gives the files of the packages whose content is not that of then, for Git does not tell each: not that the target of a link
// changed, and not a file that a person took out of its sight (git update-index --skip-worktree).
func (k keptListing) others(x sio.IO) (out []string) {
	for p, was := range k.Sums {
		if b, err := x.Files.Read(p); err != nil || hash(b) != was {
			out = append(out, p)
		}
	}
	return out
}

// sums gives the hash of each file that a package of l is built from.
func sums(x sio.IO, l listing) map[string]string {
	out := map[string]string{}
	for p := range l.files() {
		if b, err := x.Files.Read(p); err == nil {
			out[p] = hash(b)
		}
	}
	return out
}

// write keeps k for the module in the folder m; else the next run asks go.
func (k keptListing) write(x sio.IO, m string) {
	if b, err := json.Marshal(k); err == nil {
		_ = x.Files.Write(listFile(m), b, owner)
	}
}

// fromOutside says whether the module in the folder m builds from a folder outside, or by a go.work outside: go takes one of the folders above
// too. No hash of this tree holds such a folder.
func fromOutside(x sio.IO, m string) bool {
	return x.Files.Above("go.work") || slices.ContainsFunc(moduleFiles(m), func(p string) bool {
		if path.Ext(p) == ".sum" {
			return false
		}
		b, err := x.Files.Read(p)
		if err == nil {
			_, err = moduleDirs(x, p, b)
		}
		return err != nil && !errors.Is(err, sio.ErrNotFound) // one that does not read may name one
	})
}

// listed is goPackages, from the kept answer when that still holds: the listing says so.
func (s selection) listed(x sio.IO, m string) (listing, error) {
	if fromOutside(x, m) {
		return asked(x, m)
	}
	var k keptListing
	key, beside := hash([]byte("1 "+m+" "+s.whole)), map[string]string(nil)
	head, no := x.VCS.Tip("HEAD")
	keep := func(x sio.IO, l listing, at time.Time, read, set string) { // for the next command
		k := l.toKeep()
		k.Sums = sums(x, l)
		k.Key, k.At, k.Beside, k.Asked, k.Loose = key, at, beside, asking(x, m), s.differ
		k.Reads, k.Set = read, set
		if no == nil {
			k.Head = head
		}
		k.write(x, m)
	}
	var err0 error // of the look at the files that Git ignores: then nothing is taken, and nothing is kept
	if b, err := x.Files.Read(listFile(m)); err == nil && s.sure && json.Unmarshal(b, &k) == nil && k.Reads != "" && k.Asked == asking(x, m) {
		now, err := listReads(x, m, s.tree)
		if age := x.Clock.Now().Sub(k.At); err == nil && now.key == k.Reads && age >= 0 && age < goListFor {
			if set, err := goSettings(x, m); err == nil && set.key == k.Set {
				return listing{plain: k.Plain, mains: k.Mains, dirs: k.Dirs, kept: true, env: set.env}, nil
			}
		}
	} else if err == nil && !s.sure && json.Unmarshal(b, &k) == nil {
		beside, err0 = s.beside(x, k.Dirs)
		if age := x.Clock.Now().Sub(k.At); err0 == nil && age >= 0 && age < goListFor && sameBeside(k.Beside, beside) {
			if k.Key == key {
				return listing{plain: k.Plain, mains: k.Mains, dirs: k.Dirs, kept: true}, nil
			}
			l, changed, ok := remembered(x, m, func(from string) ([]string, error) {
				if no == nil && from == head {
					return s.differ, nil
				}
				return x.VCS.Changed(from)
			})
			if ok && l.holds(x, slices.Concat(changed, k.others(x))) { // an edit that go list does not see
				keep(x, l, k.At, k.Reads, k.Set) // go gave the answer for what it read then
				l.kept = true
				return l, nil
			}
		}
	}
	w := watch(x, m, s.tree)
	l, err := asked(x, m)
	if err != nil {
		return l, err
	}
	l.env = w.set.env
	after := x
	after.Files = sio.Still(x.Files) // the files as they are now, after go looked
	if beside, err0 = s.beside(after, l.dirs); err0 == nil {
		for p := range l.files() {
			if _, ignored := beside[p]; !ignored && !s.tree[p] { // go saw a file that came since, or one that Git ignores
				after.VCS = sio.OneLook(x.VCS)
				break
			}
		}
		// Where a file changed while go looked, nobody knows of which tree the answer is, so none is kept: the next command asks go again.
		if _, whole, _, _, err := treeHashes(after); err == nil && whole == s.whole {
			read, set := w.saw(after, l)
			keep(after, l, x.Clock.Now(), read, set)
		}
	}
	return l, nil
}

// watched is what go is about to read for the module in the folder m, and its settings; no reads where nobody knows them.
type watched struct {
	m     string
	reads *reads
	set   goSet
	state string // of all that set comes from (goSet.state); "": go is asked for its settings once more
}

// watch looks at both from the disk of now, whatever x remembers, before go list is asked. known is that of listReads. It asks go for
// the settings, and so does saw.
func watch(x sio.IO, m string, known map[string]bool) watched {
	return watchBy(x, m, known, func(x sio.IO) (goSet, string, error) { set, err := goSettings(x, m); return set, "", err })
}

// watchBy is watch with settings, which gives the settings with their state.
func watchBy(x sio.IO, m string, known map[string]bool, settings func(x sio.IO) (goSet, string, error)) watched {
	x.Files = sio.Still(x.Files)
	r, err := listReads(x, m, known)
	if err != nil {
		return watched{}
	}
	set, state, err := settings(x)
	if err != nil {
		return watched{}
	}
	return watched{m, r, set, state}
}

// saw gives the keys of the two for the answer l of go: "" where go can have read something else.
func (w watched) saw(x sio.IO, l listing) (read, set string) {
	if w.reads == nil || !w.reads.covers(l) || !l.agrees(x, w.set) {
		return "", ""
	}
	if !w.same(x) || !w.reads.still(x) { // the stamps last: agrees read the files too
		return "", ""
	}
	return w.reads.key, w.set.key
}

// same says whether the settings of go are those of before.
func (w watched) same(x sio.IO) bool {
	if w.state != "" {
		now, err := w.set.state(x, w.m, time.Time{})
		return err == nil && now == w.state
	}
	now, err := goSettings(x, w.m)
	return err == nil && now.key == w.set.key
}

// asked is goPackages as a listing.
func asked(x sio.IO, m string) (l listing, err error) {
	l.plain, l.mains, l.dirs, err = goPackages(x, m)
	return l, err
}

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
// moved meanwhile. w is what go was about to read. A failed write costs one start of go.
func (l listing) remember(x sio.IO, m, head, mark string, w watched) {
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
	k := l.toKeep()
	k.At, k.Asked, k.Head, k.Loose = x.Clock.Now(), asking(x, m), head, slices.Concat(loose, during.Paths)
	committed, err := x.VCS.Files("HEAD")
	if err != nil {
		return
	}
	seen := map[string]bool{}
	for _, p := range slices.Concat(committed, k.Loose) {
		seen[p] = true
	}
	for f := range l.files() {
		if !seen[f] {
			return
		}
	}
	after := x
	after.Files = sio.Still(x.Files)
	k.Reads, k.Set = w.saw(after, l)
	k.write(x, m)
}

// remembered gives the listing that is kept for the module in the folder m, for the hook after an edit, and the files that can have
// changed since, as differ gives them from the commit then; false: there is none, it is the answer to another question, or it is of files that Git tells
// nothing of.
func remembered(x sio.IO, m string, differ func(from string) ([]string, error)) (l listing, changed []string, ok bool) {
	b, err := x.Files.Read(listFile(m))
	var k keptListing
	if err != nil || json.Unmarshal(b, &k) != nil || k.Head == "" || k.Asked != asking(x, m) || len(k.Beside) > 0 || fromOutside(x, m) {
		return l, nil, false
	}
	if changed, err = differ(k.Head); err != nil { // the commit is gone
		return l, nil, false
	}
	return listing{plain: k.Plain, mains: k.Mains, dirs: k.Dirs}, slices.Concat(k.Loose, changed), true
}

// beside gives the Go files in the folders dirs that are not in the hash of the tree, for Git ignores them, each with its hash.
func (s selection) beside(x sio.IO, dirs map[string]string) (map[string]string, error) {
	out := map[string]string{}
	for _, dir := range dirs {
		names, err := x.Files.List(dir)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		for _, n := range names {
			if p := path.Join(dir, n); path.Ext(n) == ".go" && !s.tree[p] {
				b, err := x.Files.Read(p)
				if errors.Is(err, sio.ErrNotFound) {
					continue
				}
				if err != nil {
					return nil, err
				}
				out[p] = hash(b)
			}
		}
	}
	return out, nil
}

func sameBeside(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	return !slices.ContainsFunc(keysOf(a), func(p string) bool { return a[p] != b[p] })
}

func keysOf(m map[string]string) (out []string) {
	for k := range m {
		out = append(out, k)
	}
	return out
}
