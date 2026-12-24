package testsel

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
)

// This file says what go list read, so that a push can take the answer that go gave for the same (keptListing.Reads). It trusts neither
// Git nor what the answer itself names: it looks at the disk. What go reads is (go/build, cmd/go/internal/modload):
//   - its settings: the environment, the file of go env -w, its version, whether a C compiler is there, a go.work anywhere above;
//   - each go.mod, go.sum, go.work, go.work.sum and vendor/modules.txt;
//   - the names of the files with an ending that go knows, in each folder, and the first lines of each up to its imports;
//   - of a file with an embed line all of it, and the names of all that the line can take.
//
// Where it is not sure, it says so (errUnsure), and go is asked. A module of the cache and go itself do not change under one version.

// goKnown is the newest go 1.x whose reads this file knows. TestRealWhatGoListReads fails on a newer one: look, then raise it.
const goKnown = 27

// readsForm goes up when the text that listReads makes changes.
const readsForm = "1"

// readsMost is how many files and folders listReads looks at: a tree with more is left to go.
const readsMost = 50000

var errUnsure = errors.New("SE does not know all that go list reads here")

func unsure(why string) error { return fmt.Errorf("%w: %s", errUnsure, why) }

// goSource says whether go takes the file of the name n into account by its name.
func goSource(n string) bool {
	return slices.Contains([]string{".go", ".c", ".cc", ".cpp", ".cxx", ".m", ".h", ".hh", ".hpp", ".hxx", ".f", ".F", ".for", ".f90", ".s", ".S", ".sx",
		".swig", ".swigcxx", ".syso"}, path.Ext(n)) || goRules(n)
}

func goRules(n string) bool {
	return slices.Contains([]string{"go.mod", "go.sum", "go.work", "go.work.sum", "modules.txt"}, n)
}

// goHead gives what go list reads of the Go file b: all up to the end of its last import; or all of it, where a line can embed files, or
// where it does not parse. A comment around the line, far from it, changes what the line says.
func goHead(b []byte) []byte {
	if strings.Contains(string(b), "go:embed") {
		return b
	}
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "", b, parser.ImportsOnly)
	if err != nil {
		return b
	}
	end := f.Name.End()
	for _, d := range f.Decls {
		end = max(end, d.End())
	}
	return b[:set.PositionFor(end, false).Offset]
}

// reads walks the project for listReads.
type reads struct {
	x     sio.IO
	known map[string]bool // the files that Git names: each is a file, or a folder went into its place
	above map[string]bool // the folders above them
	lines []string
	n     int
	embed map[string][]string // the folder of a file with an embed line -> the first element of each name in it
}

// listReads gives the hash of all that go list reads in the project, from the disk. known are files that Git names, which spares a question for
// each; nil: none.
func listReads(x sio.IO, known map[string]bool) (string, error) {
	r := reads{x: x, known: known, above: map[string]bool{}, embed: map[string][]string{}}
	for p := range known {
		for d := path.Dir(p); d != "." && !r.above[d]; d = path.Dir(d) {
			r.above[d] = true
		}
	}
	if err := r.walk(".", 0, false); err != nil {
		return "", err
	}
	for _, d := range slices.Sorted(maps.Keys(r.embed)) {
		names, err := x.Files.List(d)
		if err != nil {
			return "", err
		}
		for _, n := range names {
			if slices.ContainsFunc(r.embed[d], func(e string) bool { ok, err := path.Match(e, n); return ok || err != nil || e == "." }) {
				if err := r.one(path.Join(d, n), n, 0, true); err != nil {
					return "", err
				}
			}
		}
	}
	slices.Sort(r.lines)
	return hash([]byte(readsForm + strings.Join(r.lines, "\x00"))), nil
}

// walk reads the folder d. all: each name counts, as below an embedded folder; else those that go list knows.
func (r *reads) walk(d string, depth int, all bool) error {
	if depth > 40 { // a link to a folder above it
		return unsure("the folders have no end")
	}
	names, err := r.x.Files.List(d)
	if err != nil {
		return err
	}
	for _, n := range names {
		if !all && strings.HasPrefix(n, ".") {
			continue
		}
		if err := r.one(path.Join(d, n), n, depth, all); err != nil {
			return err
		}
	}
	return nil
}

// one reads p, whose name is n: a file, or a folder with all in it.
func (r *reads) one(p, n string, depth int, all bool) error {
	if slices.Contains([]string{".git", ".hg", ".svn", ".bzr"}, n) { // go embeds none of them
		return nil
	}
	if r.n++; r.n > readsMost {
		return unsure("the project has too many files")
	}
	source := goSource(n)
	folder := r.above[p]
	if !folder && !source {
		read := !r.known[p]
		if !read {
			_, err := r.x.Files.Read(p) // the memory of this command has it
			read = err != nil
		}
		if read {
			_, _, err := r.x.Files.Look(p, 0)
			folder = err != nil
		}
	}
	if folder {
		if _, err := r.x.Files.List(p); err == nil {
			return r.walk(p, depth+1, all)
		}
	}
	b, err := []byte(nil), error(nil)
	if source || folder {
		b, err = r.x.Files.Read(p)
	}
	switch {
	case errors.Is(err, sio.ErrNotFound): // a link to nothing
		r.lines = append(r.lines, p+"\x01gone")
		return nil
	case err != nil:
		if _, no := r.x.Files.List(p); no == nil { // a folder with the name of a file
			return r.walk(p, depth+1, all)
		}
		return err
	case !source:
		if all {
			r.lines = append(r.lines, p)
		}
		return nil
	case path.Ext(n) == ".go":
		b = goHead(b)
		r.embeds(path.Dir(p), b)
	case (n == "go.mod" || n == "go.work") && !slices.Contains(strings.Split(p, "/"), "testdata") && outsideModule.Match(b):
		return unsure(p + " names a folder outside")
	}
	r.lines = append(r.lines, p+"\x01"+hash(b))
	return nil
}

// embeds notes what the embed lines of the text b of a file in the folder d can take, by the first element of each name.
func (r *reads) embeds(d string, b []byte) {
	for l := range strings.Lines(string(b)) {
		_, names, ok := strings.Cut(l, "go:embed")
		if !ok {
			continue
		}
		for _, n := range strings.Fields(names) {
			first, _, _ := strings.Cut(strings.TrimPrefix(n, "all:"), "/")
			if strings.ContainsAny(names, "\"`") { // a name in quotes can hold anything
				first = "."
			}
			r.embed[d] = append(r.embed[d], first)
		}
	}
}

var goMinor = regexp.MustCompile(`^go1\.(\d+)`)

// goEnvArgs asks go for its settings that go list knows: those of the build and of the modules. With no names go starts the C compiler too.
// TestRealGoHasNoOtherSetting has the others.
func goEnvArgs() []string {
	return []string{"env", "-json", "GOVERSION", "GOROOT", "GOTOOLCHAIN", "GOENV", "GOFLAGS", "GO111MODULE", "GOMOD", "GOWORK", "GOPATH", "GOMODCACHE", "GOOS", "GOARCH",
		"GO386", "GOAMD64", "GOARM", "GOARM64", "GOMIPS", "GOMIPS64", "GOPPC64", "GORISCV64", "GOWASM", "GOEXPERIMENT", "GODEBUG", "GOFIPS140", "CGO_ENABLED", "CC"}
}

// goSettings gives the settings with which go works in the module in the folder m, as go itself says them.
func goSettings(x sio.IO, m string) (string, error) {
	r, err := x.Programs.Run("go", inModule(m, goEnvArgs()), "")
	if err != nil {
		return "", err
	}
	var env map[string]string
	if err := json.Unmarshal([]byte(r.Stdout), &env); err != nil || r.Exit != 0 {
		return "", unsure("go does not say its settings")
	}
	v := goMinor.FindStringSubmatch(env["GOVERSION"])
	if v == nil {
		return "", unsure("the version of go is " + env["GOVERSION"])
	}
	if n, err := strconv.Atoi(v[1]); err != nil || n > goKnown {
		return "", unsure(env["GOVERSION"] + " is newer than this SE")
	}
	for _, f := range strings.Fields(env["GOFLAGS"]) { // another one can name a file that go reads
		name, _, _ := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if !slices.Contains([]string{"tags", "mod", "race", "trimpath", "buildvcs", "count", "timeout", "vet", "v", "p"}, name) {
			return "", unsure("GOFLAGS has " + f)
		}
	}
	if w := env["GOWORK"]; w != "" && w != "off" {
		if _, err := x.Files.Rel(w); err != nil {
			return "", unsure("go takes a go.work outside")
		}
	}
	return hash([]byte(r.Stdout)), nil
}

// agrees says whether the Go files of the packages of l say now what l says of them: a file can change while go looks, and be put back.
func (l listing) agrees(x sio.IO) bool {
	for ip, p := range l.plain {
		dir := l.dirs[ip]
		outer := p
		outer.Name += "_test"
		if !p.told(x, dir, slices.Concat(p.GoFiles, p.CgoFiles), p.Imports, p.EmbedPatterns) || !p.told(x, dir, p.TestGoFiles, p.TestImports, p.TestEmbedPatterns) ||
			!outer.told(x, dir, p.XTestGoFiles, p.XTestImports, p.XTestEmbedPatterns) {
			return false
		}
		names, err := x.Files.List(dir)
		if err != nil {
			return false
		}
		in := slices.Concat(p.GoFiles, p.CgoFiles, p.IgnoredGoFiles, p.TestGoFiles, p.XTestGoFiles)
		there := 0
		for _, n := range names {
			if path.Ext(n) == ".go" && n[0] != '.' && n[0] != '_' {
				if there++; !slices.Contains(in, n) {
					return false
				}
			}
		}
		if there != len(in) {
			return false
		}
	}
	return true
}
