package retro

import (
	"bytes"
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"math"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	sio "se/internal/io/port"
)

// The hotspots of the repository (LN2.8, F22.g): files that one change carries too far, copies and old names, all by
// measurement. Everything here is a pure function of a Tree that the caller read once.

// Limits are the settings of the measure.
type Limits struct {
	ReachPct int      // the reach in percent from which a file can be central
	Cards    int      // the distinct cards from which a file can be central
	Days     int      // the days back whose commits count as churn
	CopyPct  int      // the share in percent from which two files are a copy
	OldWords []string // the words of an old name
	Ignore   []string // path globs that no measure reads
}

// DefaultLimits are the limits of a project that sets none.
func DefaultLimits() Limits {
	return Limits{ReachPct: 50, Cards: 5, Days: 30, CopyPct: 80, OldWords: []string{"old", "legacy", "v1"}}
}

// Bulk is the number of files from which a commit is a bulk change: it says nothing about one file. The oldest
// commit of a shallow clone is one, as Git shows every file in it.
const Bulk = 200

// Package is one Go package as the Go tool lists it, with paths of the repository.
type Package struct {
	Path   string   // the import path
	Module string   // the folder of its Go module
	Files  []string // the files it builds from, embedded ones too
	Deps   []string // the import paths of all it depends on
}

// Change is one commit: its subject and the files it changed.
type Change struct {
	ID, Subject string
	Files       []string
	Texts       map[string]sio.Text
	Cut         bool // a shallow clone lacks what came before, so each file looks new here
}

// Tree is what the measure reads.
type Tree struct {
	Files    map[string][]byte // the text files of the repository
	Packages []Package         // nil: the reach is unknown
	Changes  []Change          // the commits of the time window
}

// Hotspot is one row: a file, or a name in it, with what was found. Reach is a share, or -1 when it is unknown.
type Hotspot struct {
	Kind    string // Central, Copy or Old
	File    string
	Reach   float64
	Commits int
	Cards   int
	Finding string
}

// The kinds of a hotspot.
const (
	Central = "central"
	Copy    = "copy"
	Old     = "old name"
)

// Hotspots gives the central files, then the copies, then the old names.
func Hotspots(t Tree, l Limits) []Hotspot {
	files := map[string][]byte{}
	for p, b := range t.Files {
		if !skipped(p, l.Ignore) && !Generated(b) && !bytes.Contains(b, []byte{0}) && len(b) <= 1<<20 {
			files[p] = b
		}
	}
	reach := Reach(t.Packages)
	commits, cards := churn(t.Changes)
	row := func(kind, file, finding string) Hotspot {
		h := Hotspot{Kind: kind, File: file, Reach: -1, Commits: commits[file], Cards: len(cards[file]), Finding: finding}
		if t.Packages != nil {
			h.Reach = reach[file]
		}
		return h
	}
	var out []Hotspot
	parsed := map[string]*ast.File{}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if path.Ext(p) == ".go" {
			if a, err := parser.ParseFile(token.NewFileSet(), p, files[p], parser.SkipObjectResolution); err == nil {
				parsed[p] = a
			}
		}
	}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if t.Packages != nil && len(cards[p]) >= l.Cards && reach[p]*100 >= float64(l.ReachPct) {
			out = append(out, row(Central, p, owners(p, files[p], parsed, t.Packages)))
		}
	}
	slices.SortStableFunc(out, func(a, b Hotspot) int {
		return cmp.Compare(b.Reach*float64(b.Cards), a.Reach*float64(a.Cards))
	})
	for _, c := range copies(files, parsed, l.CopyPct) {
		out = append(out, row(Copy, c[0], c[1]))
	}
	for _, o := range oldNames(files, parsed, l.OldWords) {
		out = append(out, row(Old, o[0], o[1]))
	}
	return out
}

// skipped says whether no measure reads the path: test data, foreign code, and the person's globs.
func skipped(p string, ignore []string) bool {
	for _, d := range strings.Split(path.Dir(p), "/") {
		if d == "testdata" || d == "vendor" || d == "node_modules" {
			return true
		}
	}
	return slices.ContainsFunc(ignore, func(g string) bool {
		ok, _ := path.Match(g, p)
		return ok || strings.HasPrefix(p, strings.TrimSuffix(g, "*")) && strings.HasSuffix(g, "/*")
	})
}

var generatedLine = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.\r?$`)

// Generated says whether a program writes the text.
func Generated(b []byte) bool { return generatedLine.Match(b) }

// Reach gives, for each file a package builds from, the share of the packages of its Go module that rebuild when it
// changes.
func Reach(ps []Package) map[string]float64 {
	dependents := map[string]map[string]bool{}
	in := map[string]int{}  // the packages of each module
	all := map[string]int{} // for each file, those of its module
	for _, p := range ps {
		in[p.Module]++
		for _, d := range append([]string{p.Path}, p.Deps...) {
			if dependents[d] == nil {
				dependents[d] = map[string]bool{}
			}
			dependents[d][p.Path] = true
		}
	}
	sets := map[string]map[string]bool{}
	for _, p := range ps {
		for _, f := range p.Files {
			if sets[f] == nil {
				sets[f] = map[string]bool{}
			}
			maps.Copy(sets[f], dependents[p.Path])
			all[f] = in[p.Module]
		}
	}
	out := map[string]float64{}
	for f, s := range sets {
		out[f] = float64(len(s)) / float64(all[f])
	}
	return out
}

var (
	cardID    = regexp.MustCompile(`^[A-Z]+[0-9]+(\.[0-9]+)*\b`)
	workMerge = regexp.MustCompile(`work/([A-Z]+[0-9]+(?:\.[0-9]+)*)`)
	pullID    = regexp.MustCompile(`\(#([0-9]+)\)$`)
)

// CardOf gives the card of a commit: the ID at the start of its subject, the branch work/<ID> of a merge, the
// number of its pull request, else the commit itself.
func CardOf(c Change) string {
	if id := cardID.FindString(c.Subject); id != "" {
		return id
	}
	if m := workMerge.FindStringSubmatch(c.Subject); m != nil {
		return m[1]
	}
	if m := pullID.FindStringSubmatch(c.Subject); m != nil {
		return "#" + m[1]
	}
	return c.ID
}

// churn gives the commits and the distinct cards of each file. A bulk change counts for no file.
func churn(cs []Change) (commits map[string]int, cards map[string]map[string]bool) {
	commits, cards = map[string]int{}, map[string]map[string]bool{}
	for _, c := range cs {
		if len(c.Files) >= Bulk {
			continue
		}
		for _, f := range c.Files {
			commits[f]++
			if cards[f] == nil {
				cards[f] = map[string]bool{}
			}
			cards[f][CardOf(c)] = true
		}
	}
	return commits, cards
}

var cueName = regexp.MustCompile(`(?m)^(#[A-Za-z][A-Za-z0-9]*):`)

// parts gives the top-level names of a Go or CUE file.
func parts(p string, b []byte, a *ast.File) []string {
	var out []string
	if path.Ext(p) == ".cue" {
		for _, m := range cueName.FindAllSubmatch(b, -1) {
			if n := string(m[1]); !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	if a == nil {
		return out
	}
	for _, d := range a.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				out = append(out, d.Name.Name)
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					out = append(out, s.Name.Name)
				case *ast.ValueSpec:
					for _, n := range s.Names {
						out = append(out, n.Name)
					}
				}
			}
		}
	}
	return out
}

// owners says how to split the central file p: each package outside it that uses parts no other package uses, with
// those parts; and the count of the parts that several packages share.
func owners(p string, b []byte, parsed map[string]*ast.File, ps []Package) string {
	names := parts(p, b, parsed[p])
	if len(names) == 0 {
		return "split by owner: no parts found"
	}
	own := map[string]bool{} // the import paths of the packages that build from p
	for _, k := range ps {
		if slices.Contains(k.Files, p) {
			own[k.Path] = true
		}
	}
	users := map[string]map[string]bool{} // part -> the folders that use it
	for f, a := range parsed {
		if strings.HasSuffix(f, "_test.go") || path.Dir(f) == path.Dir(p) {
			continue
		}
		alias := map[string]bool{}
		for _, im := range a.Imports {
			at := strings.Trim(im.Path.Value, `"`)
			if !own[at] {
				continue
			}
			if im.Name != nil {
				alias[im.Name.Name] = true
			} else {
				alias[path.Base(at)] = true
			}
		}
		if len(alias) == 0 {
			continue
		}
		ast.Inspect(a, func(n ast.Node) bool {
			s, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if x, ok := s.X.(*ast.Ident); ok && alias[x.Name] {
				if users[s.Sel.Name] == nil {
					users[s.Sel.Name] = map[string]bool{}
				}
				users[s.Sel.Name][path.Dir(f)] = true
			}
			return true
		})
	}
	by := map[string][]string{}
	shared, unused := 0, 0
	for _, n := range names {
		switch u := users[strings.TrimPrefix(n, "#")]; len(u) {
		case 0:
			unused++
		case 1:
			for d := range u {
				by[d] = append(by[d], strings.TrimPrefix(n, "#"))
			}
		default:
			shared++
		}
	}
	dirs := slices.Collect(maps.Keys(by))
	slices.SortFunc(dirs, func(a, b string) int { return cmp.Or(len(by[b])-len(by[a]), cmp.Compare(a, b)) })
	var out []string
	for _, d := range dirs[:min(4, len(dirs))] {
		ns := by[d]
		more := ""
		if len(ns) > 3 {
			ns, more = ns[:3], fmt.Sprintf(" and %d more", len(ns)-3)
		}
		out = append(out, near(d, p)+": "+strings.Join(ns, ", ")+more)
	}
	if n := len(dirs) - 4; n > 0 {
		out = append(out, fmt.Sprintf("%d more owners", n))
	}
	rest := fmt.Sprintf("shared parts: %d; parts that no other package uses: %d", shared, unused)
	if len(out) == 0 {
		return "no part has one owner: " + rest
	}
	return "split by owner: " + strings.Join(out, "; ") + ". " + strings.ToUpper(rest[:1]) + rest[1:]
}

// near gives the folder d without the part that it shares with the folder of p's package.
func near(d, p string) string {
	up := path.Dir(path.Dir(p))
	if up == "." {
		return d
	}
	return strings.TrimPrefix(d, up+"/")
}

// The sizes from which a file can be judged as a copy, and the files from which a line is too common to count.
const (
	copyLines  = 20
	copyNames  = 5
	commonFrom = 6
)

// copies gives each group of files that are copies of each other, with its first file and the others. A file of a chapter's record, such as
// a spike, is compared as any other: a copy is a copy.
func copies(files map[string][]byte, parsed map[string]*ast.File, pct int) [][2]string {
	kept, in := map[string][]string{}, map[string][]string{} // file -> its lines; line -> its files
	order := slices.Sorted(maps.Keys(files))
	for _, p := range order {
		if strings.HasSuffix(p, ".md") || strings.HasSuffix(p, ".csv") { // text repeats its forms by intent
			continue
		}
		seen := map[string]bool{}
		for _, l := range strings.Split(string(files[p]), "\n") {
			if l = strings.TrimSpace(l); l != "" && !seen[l] {
				seen[l] = true
				in[l] = append(in[l], p)
				kept[p] = append(kept[p], l)
			}
		}
	}
	for p := range kept {
		kept[p] = slices.DeleteFunc(kept[p], func(l string) bool { return len(in[l]) >= commonFrom })
	}
	g := groups{}
	pair := func(a, b, how string, both, fewer int) {
		if share := float64(both) / float64(fewer); share*100 >= float64(pct) {
			g.join(a, b, fmt.Sprintf("%s %.0f %%", how, math.Floor(share*100)))
		}
	}
	count := func(sets map[string][]string, least int, how string) {
		holds := map[string][]string{}
		for _, p := range order {
			if len(sets[p]) >= least {
				for _, l := range sets[p] {
					holds[l] = append(holds[l], p)
				}
			}
		}
		for _, a := range order {
			if len(sets[a]) < least {
				continue
			}
			both := map[string]int{}
			for _, l := range sets[a] {
				if len(holds[l]) >= commonFrom { // a name that many files have, such as main
					continue
				}
				for _, b := range holds[l] {
					if b > a {
						both[b]++
					}
				}
			}
			for _, b := range slices.Sorted(maps.Keys(both)) {
				pair(a, b, how, both[b], min(len(sets[a]), len(sets[b])))
			}
		}
	}
	names := map[string][]string{}
	for _, p := range order {
		if ns := parts(p, files[p], parsed[p]); len(ns) > 0 {
			names[p] = slices.Compact(slices.Sorted(slices.Values(ns)))
		}
	}
	count(kept, copyLines, "lines")
	count(names, copyNames, "names")
	return g.rows()
}

// groups holds the files that are copies of each other: file -> its group, and how each group's first pair is alike.
type groups map[string]*group

type group struct {
	files []string
	how   string
}

func (g groups) join(a, b, how string) {
	x, y := g[a], g[b]
	switch {
	case x == nil && y == nil:
		n := &group{[]string{a, b}, how}
		g[a], g[b] = n, n
	case x == nil:
		y.files, g[a] = append(y.files, a), y
	case y == nil:
		x.files, g[b] = append(x.files, b), x
	case x != y:
		x.files = append(x.files, y.files...)
		for _, f := range y.files {
			g[f] = x
		}
	}
}

// rows gives one row per group, by its first file.
func (g groups) rows() [][2]string {
	var out [][2]string
	for _, p := range slices.Sorted(maps.Keys(g)) {
		fs := slices.Sorted(slices.Values(g[p].files))
		if fs[0] != p {
			continue
		}
		var others []string
		for _, f := range fs[1:min(4, len(fs))] {
			others = append(others, "`"+f+"`")
		}
		more := ""
		if n := len(fs) - 4; n > 0 {
			more = fmt.Sprintf(" and %d more", n)
		}
		out = append(out, [2]string{p, "same as " + strings.Join(others, ", ") + more + " (" + g[p].how + ")"})
	}
	return out
}

// splitName splits a name into words: at a sign that is no letter or digit, and at each change from a lower to an
// upper case letter.
func splitName(s string) []string {
	var out []string
	cur, last := "", rune(0)
	for _, r := range s {
		letter := unicode.IsLetter(r) || unicode.IsDigit(r)
		if cur != "" && (!letter || unicode.IsUpper(r) && !unicode.IsUpper(last)) {
			out = append(out, strings.ToLower(cur))
			cur = ""
		}
		if letter {
			cur += string(r)
		}
		last = r
	}
	if cur != "" {
		out = append(out, strings.ToLower(cur))
	}
	return out
}

func isOld(name string, words []string) bool {
	return slices.ContainsFunc(splitName(name), func(w string) bool { return slices.Contains(words, w) })
}

// oldNames gives each path with an old word, and each package-level name, method or field of Go and definition of
// CUE with one. A file whose path is old gets one row: its names follow from it.
func oldNames(files map[string][]byte, parsed map[string]*ast.File, words []string) [][2]string {
	var out [][2]string
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if isOld(p, words) {
			out = append(out, [2]string{p, "the path has an old name"})
			continue
		}
		var names []string
		add := func(n string) {
			if isOld(n, words) && !slices.Contains(names, "`"+n+"`") {
				names = append(names, "`"+n+"`")
			}
		}
		for _, n := range parts(p, files[p], parsed[p]) {
			add(n)
		}
		if a := parsed[p]; a != nil && !strings.HasSuffix(p, "_test.go") {
			for _, d := range a.Decls {
				if f, ok := d.(*ast.FuncDecl); ok && f.Recv != nil {
					add(f.Name.Name)
				}
			}
			ast.Inspect(a, func(n ast.Node) bool {
				if s, ok := n.(*ast.StructType); ok {
					for _, f := range s.Fields.List {
						for _, n := range f.Names {
							add(n.Name)
						}
					}
				}
				return true
			})
		}
		if len(names) > 0 {
			out = append(out, [2]string{p, "old names: " + strings.Join(names, ", ")})
		}
	}
	return out
}
