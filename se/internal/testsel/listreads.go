package testsel

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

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
//
// Two looks back, once go gave its answer, find what this list does not know of. Each folder and each file that the answer names in the project was
// looked at (covers). And nothing that was looked at changed meanwhile, also not and back: each has the stamp that it had before (still).

// goKnown is the newest go 1.x whose reads this file knows. TestRealWhatGoListReads fails on a newer one: look, then raise it.
const goKnown = 27

// readsForm goes up when the text that listReads makes changes.
const readsForm = "2"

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

// reads walks the project for listReads, and is what it found.
type reads struct {
	x     sio.IO
	m     string          // the folder of the module that go is asked for
	known map[string]bool // the files that Git names: each is a file, or a folder went into its place
	above map[string]bool // the folders above them
	lines []string
	n     int
	embed map[string][]string // the folder of a file with an embed line -> the first element of each name in it

	key     string            // of all that go list reads
	files   map[string]bool   // each file that is in the key, by its content or by its name
	folders map[string]bool   // each folder that was listed
	stamps  map[string]string // of each folder, and of each file whose content is in the key, from before it was read
}

// listReads gives what go list reads in the project for the module in the folder m, from the disk. known are files that Git names, which spares a
// question for each; nil: none.
func listReads(x sio.IO, m string, known map[string]bool) (*reads, error) {
	r := &reads{x: x, m: m, known: known, above: map[string]bool{}, embed: map[string][]string{}, files: map[string]bool{}, folders: map[string]bool{}, stamps: map[string]string{}}
	for p := range known {
		for d := path.Dir(p); d != "." && !r.above[d]; d = path.Dir(d) {
			r.above[d] = true
		}
	}
	if err := r.walk(".", 0, false); err != nil {
		return nil, err
	}
	for _, d := range slices.Sorted(maps.Keys(r.embed)) {
		names, err := x.Files.List(d)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			if slices.ContainsFunc(r.embed[d], func(e string) bool { ok, err := path.Match(e, n); return ok || err != nil || e == "." }) {
				if err := r.one(path.Join(d, n), n, 0, true); err != nil {
					return nil, err
				}
			}
		}
	}
	slices.Sort(r.lines)
	r.key = hash([]byte(readsForm + strings.Join(r.lines, "\x00")))
	return r, nil
}

// still says whether nothing that r looked at changed since, also not and back.
func (r *reads) still(x sio.IO) bool {
	for p, was := range r.stamps {
		if now, err := x.Files.Stamp(p); err != nil || now != was {
			return false
		}
	}
	return true
}

// covers says whether r looked at each folder and each file of the project that the answer l names.
func (r *reads) covers(l listing) bool {
	for _, d := range l.dirs {
		if !r.folders[d] {
			return false
		}
	}
	for p := range l.files() {
		if !r.files[p] {
			return false
		}
	}
	return r.folders[path.Clean(r.m)]
}

// walk reads the folder d. all: each name counts, as below an embedded folder; else those that go list knows.
func (r *reads) walk(d string, depth int, all bool) error {
	if depth > 40 { // a link to a folder above it
		return unsure("the folders have no end")
	}
	if err := r.stamp(d); err != nil { // before the look: a change after it shows
		return err
	}
	names, err := r.x.Files.List(d)
	if err != nil {
		return err
	}
	r.folders[d] = true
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

func (r *reads) stamp(p string) (err error) {
	r.stamps[p], err = r.x.Files.Stamp(p)
	return err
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
		if err = r.stamp(p); err == nil {
			b, err = r.x.Files.Read(p)
		}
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
			r.lines, r.files[p] = append(r.lines, p), true
		}
		return nil
	case path.Ext(n) == ".go":
		b = goHead(b)
		r.embeds(path.Dir(p), b)
	case n == "go.mod" || n == "go.work":
		if err := r.sees(p, b); err != nil {
			return err
		}
	}
	r.lines, r.files[p] = append(r.lines, p+"\x01"+hash(b)), true
	return nil
}

// sees says that r is not sure where the go.mod or the go.work at p with the text b names the folder of a module that r does not look at. Below
// testdata go takes such a file only for the module that it is asked for, or where a go.work names it.
func (r *reads) sees(p string, b []byte) error {
	d := path.Dir(p)
	if within(d, "testdata") && d != path.Clean(r.m) {
		return nil
	}
	dirs, err := moduleDirs(r.x, p, b)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		if hidden(d) || path.Base(p) == "go.work" && within(d, "testdata") {
			return unsure(p + " names " + d)
		}
	}
	return nil
}

// within says whether the path p has the element e.
func within(p, e string) bool { return slices.Contains(strings.Split(p, "/"), e) }

// hidden says whether a part of the path p begins with a dot: no walk goes there.
func hidden(p string) bool {
	return p != "." && slices.ContainsFunc(strings.Split(p, "/"), func(e string) bool { return strings.HasPrefix(e, ".") })
}

// drive begins an absolute path of Windows.
var drive = regexp.MustCompile(`^[A-Za-z]:`)

// moduleDirs gives the folders, from the top of the project, of the modules that the go.mod or the go.work at p with the text b takes from a folder:
// by replace, and by use. One outside the project is errUnsure, and so is a line that this file does not read.
func moduleDirs(x sio.IO, p string, b []byte) (out []string, err error) {
	block := ""
	for l := range strings.Lines(string(b)) {
		words, ok := modWords(l)
		if !ok {
			return nil, unsure(p + " has the line " + strings.TrimSpace(l))
		}
		if len(words) == 0 {
			continue
		}
		verb := block
		switch {
		case block != "" && words[0] == ")":
			block = ""
			continue
		case block == "":
			verb, words = words[0], words[1:]
			if len(words) > 0 && words[0] == "(" {
				block, words = verb, words[1:]
			}
		}
		dir := ""
		switch {
		case verb == "use" && len(words) > 0:
			dir = words[0]
		case verb == "replace":
			i := slices.Index(words, "=>")
			if i < 0 || i+1 >= len(words) {
				break
			}
			// so go tells a folder from the name of a module
			if to := strings.ReplaceAll(words[i+1], `\`, "/"); to == "." || to == ".." || strings.HasPrefix(to, "./") || strings.HasPrefix(to, "../") || strings.HasPrefix(to, "/") || drive.MatchString(to) {
				dir = to
			}
		}
		if dir == "" {
			continue
		}
		dir = strings.ReplaceAll(dir, `\`, "/")
		if !strings.HasPrefix(dir, "/") && !drive.MatchString(dir) {
			dir = path.Join(path.Dir(p), dir)
		}
		if dir, err = x.Files.Rel(dir); err != nil {
			return nil, unsure(p + " names a folder outside")
		}
		out = append(out, dir)
	}
	return out, nil
}

// modWords gives the words of the line l of a go.mod, without its comment and without quotes; false where the quotes do not fit.
func modWords(l string) (out []string, ok bool) {
	for l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "//"); l = strings.TrimSpace(l) {
		if l[0] == '"' || l[0] == '`' {
			q, err := strconv.QuotedPrefix(l)
			if err != nil {
				return nil, false
			}
			w, err := strconv.Unquote(q)
			if err != nil {
				return nil, false
			}
			out, l = append(out, w), l[len(q):]
			continue
		}
		if l[0] == '(' || l[0] == ')' || l[0] == ',' || l[0] == '[' || l[0] == ']' {
			out, l = append(out, l[:1]), l[1:]
			continue
		}
		end := strings.IndexAny(l, " \t()[],\"`")
		if end < 0 {
			end = len(l)
		}
		if c := strings.Index(l[:end], "//"); c >= 0 {
			end = c
		}
		out, l = append(out, l[:end]), l[end:]
	}
	return out, true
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

// goEnvArgs asks go for its settings that go list knows: those of the build and of the modules; and for the machine, which Filtered needs. With no names go starts the C compiler too.
// TestRealGoHasNoOtherSetting has the others.
func goEnvArgs() []string {
	return []string{"env", "-json", "GOVERSION", "GOROOT", "GOTOOLCHAIN", "GOENV", "GOFLAGS", "GO111MODULE", "GOMOD", "GOWORK", "GOPATH", "GOMODCACHE", "GOOS", "GOARCH",
		"GO386", "GOAMD64", "GOARM", "GOARM64", "GOMIPS", "GOMIPS64", "GOPPC64", "GORISCV64", "GOWASM", "GOEXPERIMENT", "GODEBUG", "GOFIPS140", "CGO_ENABLED", "CC", "GOHOSTOS", "GOHOSTARCH"}
}

// goSet is the settings with which go works in one module, as go itself says them.
type goSet struct {
	key string // of all of them
	env map[string]string
}

// goSettings gives the settings of go in the module in the folder m.
func goSettings(x sio.IO, m string) (goSet, error) {
	r, err := x.Programs.Run("go", inModule(m, goEnvArgs()), "")
	if err != nil {
		return goSet{}, err
	}
	var env map[string]string
	if err := json.Unmarshal([]byte(r.Stdout), &env); err != nil || r.Exit != 0 {
		return goSet{}, unsure("go does not say its settings")
	}
	v := goMinor.FindStringSubmatch(env["GOVERSION"])
	if v == nil {
		return goSet{}, unsure("the version of go is " + env["GOVERSION"])
	}
	if n, err := strconv.Atoi(v[1]); err != nil || n > goKnown {
		return goSet{}, unsure(env["GOVERSION"] + " is newer than this SE")
	}
	if env["GO111MODULE"] == "off" {
		return goSet{}, unsure("go takes the packages of GOPATH")
	}
	for _, f := range strings.Fields(env["GOFLAGS"]) { // another one can name a file that go reads
		name, _, _ := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if !slices.Contains([]string{"tags", "mod", "race", "trimpath", "buildvcs", "count", "timeout", "vet", "v", "p"}, name) {
			return goSet{}, unsure("GOFLAGS has " + f)
		}
	}
	for name, base := range map[string]string{"GOMOD": "go.mod", "GOWORK": "go.work"} { // one of another place or another name is in no key
		w := env[name]
		if w == "" || name == "GOWORK" && w == "off" {
			continue
		}
		if p, err := x.Files.Rel(w); err != nil || path.Base(p) != base || hidden(p) {
			return goSet{}, unsure("go takes " + w + " as " + name)
		}
	}
	return goSet{key: hash([]byte(r.Stdout)), env: env}, nil
}

// state tells one state of all that the settings s in the module in the folder m come from, from another, without a start of go: go and the C
// compiler, the file of go env -w, the files of go's own folder, the variables, the module files, and whether a go.work
// stands above the project. A change that it does not see, such as in a script that chooses the go, shows in the text of the settings: a push asks go
// for that (listed).
func (s goSet) state(x sio.IO, m string, since time.Time) (string, error) {
	cc, _, _ := strings.Cut(s.env["CC"], " ")
	cc, _ = x.Programs.Where(cmp.Or(cc, "gcc"))
	bin, ok := x.Programs.Where("go")
	if !ok {
		return "", unsure("go is not there")
	}
	of := []string{bin, path.Join(s.env["GOROOT"], "VERSION"), path.Join(s.env["GOROOT"], "go.env")}
	for _, f := range []string{s.env["GOENV"], cc} {
		if f != "" && f != "off" {
			of = append(of, f)
		}
	}
	out, err := x.Files.Outside(of, since)
	if err != nil {
		return "", err
	}
	out += fmt.Sprint(x.Files.Above("go.work")) + asking(x, m) + "\x00" + x.Env["PATH"] + "\x00" + x.Env["CC"]
	for _, p := range moduleFiles(m) {
		if path.Ext(p) == ".sum" {
			continue
		}
		at, err := x.Files.Stamp(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return "", err
		}
		out += "\x00" + at
	}
	return hash([]byte(out)), nil
}

// context gives how go chooses the files of a package with these settings, over the files of x.
func (s goSet) context(x sio.IO) build.Context {
	c := build.Default
	c.GOOS, c.GOARCH, c.CgoEnabled, c.Compiler, c.BuildTags = s.env["GOOS"], s.env["GOARCH"], s.env["CGO_ENABLED"] == "1", "gc", nil
	for _, f := range strings.Fields(s.env["GOFLAGS"]) {
		if v, ok := strings.CutPrefix(strings.TrimLeft(f, "-"), "tags="); ok {
			c.BuildTags = append(c.BuildTags, strings.Split(v, ",")...)
		}
	}
	c.ReleaseTags = nil
	if v := goMinor.FindStringSubmatch(s.env["GOVERSION"]); v != nil {
		n, _ := strconv.Atoi(v[1])
		for i := 1; i <= n; i++ {
			c.ReleaseTags = append(c.ReleaseTags, fmt.Sprint("go1.", i))
		}
	}
	c.JoinPath = path.Join
	c.OpenFile = func(p string) (io.ReadCloser, error) {
		b, err := x.Files.Read(p)
		return io.NopCloser(bytes.NewReader(b)), err
	}
	return c
}

// agrees says whether the Go files of the packages of l say now what l says of them, with the settings set: go can answer from what it kept of a file
// that has another text now, but the size and the time of before.
func (l listing) agrees(x sio.IO, set goSet) bool {
	c := set.context(x)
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
				if takes, err := c.MatchFile(dir, n); err != nil || takes == slices.Contains(p.IgnoredGoFiles, n) {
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
