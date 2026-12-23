package testsel

import (
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
)

// This file keeps the last answer of go list for the next run of the tests, also of another command: se push after se test
// asks for the same tree. go list opens each Go file of the project several times. The answer holds while the tree is the
// same, to the byte, with the settings of go that the environment gives.

// goListKept is the kept answer for one module. It lies beside the results, and is no result.
const goListKept = resultsDir + "go-list-"

// goListFor is how long an answer counts: a new go, or a setting that go keeps for the person, changes no file of the project.
const goListFor = 24 * time.Hour

// keptListing is the answer: the packages of the project only.
type keptListing struct {
	Key    string               `json:"key"`
	At     time.Time            `json:"at"`
	Plain  map[string]goPackage `json:"plain"`
	Mains  map[string]goPackage `json:"mains"`
	Dirs   map[string]string    `json:"dirs"`
	Beside map[string]string    `json:"beside"` // the Go files in the folders of the packages that Git ignores -> their hash
}

// outsideModule finds a module that go.mod or go.work takes from another folder: no hash of this tree holds it.
var outsideModule = regexp.MustCompile(`(?m)(?:=>|^\s*use|^\s*)\s*"?(?:\.\.[/\\]|/|[A-Za-z]:[/\\])`)

// listed is goPackages, from the kept answer when that still holds.
func (s selection) listed(x sio.IO, m string) (plain, mains map[string]goPackage, dirs map[string]string, err error) {
	name := goListKept + strings.NewReplacer("/", "-", ".", "-").Replace(m) + ".txt"
	for _, p := range moduleFiles(m) {
		if b, err := x.Files.Read(p); err == nil && path.Ext(p) != ".sum" && outsideModule.Match(b) {
			return goPackages(x, m)
		}
	}
	var k keptListing
	key := hash([]byte("1 " + m + " " + s.whole))
	if b, err := x.Files.Read(name); err == nil && json.Unmarshal(b, &k) == nil && k.Key == key {
		if age := x.Clock.Now().Sub(k.At); age >= 0 && age < goListFor && sameBeside(k.Beside, s.beside(x, k.Dirs)) {
			return k.Plain, k.Mains, k.Dirs, nil
		}
	}
	if plain, mains, dirs, err = goPackages(x, m); err != nil {
		return nil, nil, nil, err
	}
	k = keptListing{Key: key, At: x.Clock.Now(), Plain: map[string]goPackage{}, Mains: map[string]goPackage{}, Dirs: dirs, Beside: s.beside(x, dirs)}
	own := func(ds []string) (out []string) { // the packages of go itself are most of them, and nobody asks for them
		for _, d := range ds {
			if ip, _, _ := strings.Cut(d, " "); dirs[ip] != "" {
				out = append(out, d)
			}
		}
		return out
	}
	for ip, p := range plain {
		p.Deps = own(p.Deps)
		k.Plain[ip] = p
	}
	for ip, p := range mains {
		k.Mains[ip] = goPackage{ImportPath: p.ImportPath, Deps: own(p.Deps)}
	}
	if b, err := json.Marshal(k); err == nil {
		_ = x.Files.Write(name, b, owner) // else the next run asks go
	}
	return plain, mains, dirs, nil
}

// beside gives the Go files in the folders dirs that are not in the hash of the tree, for Git ignores them, each with its hash.
func (s selection) beside(x sio.IO, dirs map[string]string) map[string]string {
	out := map[string]string{}
	for _, dir := range dirs {
		names, _ := x.Files.List(dir)
		for _, n := range names {
			if p := path.Join(dir, n); path.Ext(n) == ".go" && !s.tree[p] {
				if b, err := x.Files.Read(p); err == nil {
					out[p] = hash(b)
				}
			}
		}
	}
	return out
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
