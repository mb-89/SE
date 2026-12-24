package testsel

import (
	"encoding/json"
	"errors"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
)

// This file keeps the last answer of go list for the next run of the tests by se test. A push and a release ask go each time (extra.sure):
// SE does not know all that go reads, and a wrong list there lets a failed test through. go list opens each Go file of the project several times. The answer holds
// with the settings of go that the environment gives, while the tree is the same, to the byte; and after an edit that go list does not see (listing.holds).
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
	listing
	Key    string            `json:"key"` // the hash of the tree (treeSum.whole); "" for an answer that the hook kept
	At     time.Time         `json:"at"`
	Beside map[string]string `json:"beside"` // the Go files in the folders of the packages that Git ignores -> their hash

	Sums map[string]string `json:"sums"` // the files that the packages are built from -> their hash; none from the hook

	Asked string   `json:"asked"` // the question: what is asked, and what of the environment changes the answer
	Head  string   `json:"head"`  // the commit that was checked out; "" where Git did not say
	Loose []string `json:"loose"` // the files that differed from it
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

// outsideModule finds a module that go.mod or go.work takes from another folder: no hash of this tree holds it. Two slashes are a comment.
var outsideModule = regexp.MustCompile(`(?m)(?:=>|^\s*use|^\s*)\s*"?(?:\.\.[/\\]|/[^/]|[A-Za-z]:[/\\])`)

// fromOutside says whether the module in the folder m builds from a folder outside, or by a go.work outside: go takes one of the folders above
// too.
func fromOutside(x sio.IO, m string) bool {
	return x.Files.Above("go.work") || slices.ContainsFunc(moduleFiles(m), func(p string) bool {
		b, err := x.Files.Read(p)
		return path.Ext(p) != ".sum" && !errors.Is(err, sio.ErrNotFound) && (err != nil || outsideModule.Match(b)) // one that does not read may name one
	})
}

// listed is goPackages, from the kept answer when that still holds: the listing says so.
func (s selection) listed(x sio.IO, m string) (listing, error) {
	if fromOutside(x, m) {
		return goPackages(x, m)
	}
	head, no := x.VCS.Tip("HEAD")
	keep := func(x sio.IO, l listing, at time.Time, beside map[string]string) { // for the next command
		k := keptListing{listing: l, Key: s.whole, At: at, Beside: beside, Sums: sums(x, l), Asked: asking(x, m), Loose: s.differ}
		if no == nil {
			k.Head = head
		}
		k.write(x, m)
	}
	if k, ok := keptFor(x, m); ok && !s.sure {
		beside, err := s.beside(x, k.Dirs)
		if age := x.Clock.Now().Sub(k.At); err == nil && age >= 0 && age < goListFor && maps.Equal(k.Beside, beside) {
			k.kept = true
			if k.Key == s.whole {
				return k.listing, nil
			}
			changed, err := s.differ, error(nil)
			if no != nil || k.Head != head {
				changed, err = x.VCS.Changed(k.Head)
			}
			if err == nil && len(beside) == 0 && k.holds(x, slices.Concat(k.Loose, changed, k.others(x))) { // an edit that go list does not see; Git tells of no edit that it ignores
				keep(x, k.listing, k.At, beside)
				return k.listing, nil
			}
		}
	}
	l, err := goPackages(x, m)
	if err != nil {
		return l, err
	}
	after := x
	after.Files = sio.Still(x.Files)                        // the files as they are now, after go looked
	if beside, err := s.beside(after, l.Dirs); err == nil { // else nobody knows what Git ignores, and nothing is kept
		for p := range l.files() {
			if _, ignored := beside[p]; !ignored && !s.tree[p] { // go saw a file that came since, or one that Git ignores
				after.VCS = sio.OneLook(x.VCS)
				break
			}
		}
		// Where a file changed while go looked, nobody knows of which tree the answer is, so none is kept: the next command asks go again.
		if now, err := treeHashes(after); err == nil && now.whole == s.whole {
			keep(after, l, x.Clock.Now(), beside)
		}
	}
	return l, nil
}

// asking names the question of go list as x asks it for the module in the folder m.
func asking(x sio.IO, m string) string {
	return hash([]byte(strings.Join(append(inModule(m, goListArgs()), goSettings(x)...), "\x00")))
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
	k := keptListing{listing: l, At: x.Clock.Now(), Asked: asking(x, m), Head: head, Loose: slices.Concat(loose, during.Paths)}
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
	k.write(x, m)
}

// keptFor gives the listing that is kept for the module in the folder m; false: there is none, or it is the answer to another question, or
// it is of files that Git tells nothing of.
func keptFor(x sio.IO, m string) (k keptListing, ok bool) {
	b, err := x.Files.Read(listFile(m))
	ok = err == nil && json.Unmarshal(b, &k) == nil && k.Head != "" && k.Asked == asking(x, m) && !fromOutside(x, m)
	return k, ok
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
