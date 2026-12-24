package boundary

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks/store"
	"se/internal/msg"
)

// Link is one folder of code that needs another one: internal/work -> internal/checks. The folders are those below internal, cmd and
// the other folders at the module's top, each with all below it.
type Link struct{ From, To string }

func (l Link) String() string { return l.From + " -> " + l.To }

// place is a line of a file.
type place struct {
	path string
	line int
}

// Circles gives an error finding for each circle of folders that need each other: none of them can be changed, built or tested alone.
// It names the import that most likely closed it, and the way round. known are the links of circles that stand still open to repair: they
// count as gone, and one that closes no circle any more gives a finding too, so the list only shrinks. fsys is the module's top folder.
// Test files, test support and the folders testdata, vendor and hidden folders are not read. A file that does not parse is an error.
func Circles(fsys fs.FS, known []Link) ([]msg.Finding, error) {
	links := map[Link][]place{}
	module := moduleName(fsys)
	err := walkGo(fsys, "the check of the circles", func(fset *token.FileSet, p string, f *ast.File) {
		if slices.ContainsFunc(testSupport(), func(dir string) bool { return strings.HasPrefix(p, dir) }) {
			return
		}
		for _, im := range f.Imports {
			ip, _ := strconv.Unquote(im.Path.Value)
			dir, own := strings.CutPrefix(ip, module+"/")
			if l := (Link{folderOf(path.Dir(p)), folderOf(dir)}); own && l.From != l.To {
				links[l] = append(links[l], place{p, fset.Position(im.Pos()).Line})
			}
		}
	})
	if err != nil {
		return nil, err
	}
	var out []msg.Finding
	for _, l := range known {
		if links[l] == nil || way(links, l.To, l.From) == nil {
			out = append(out, store.New(ImportRule, "error", l.From, 0, l.String(), "the link "+l.String()+" closes no circle any more",
				"the list of the known links of circles only shrinks", "take "+l.String()+" off the list"))
		}
	}
	for _, l := range known {
		delete(links, l)
	}
	for {
		l, ok := closes(links)
		if !ok {
			return out, nil
		}
		at := links[l][0]
		round := append([]string{l.From}, way(links, l.To, l.From)...)
		out = append(out, store.New(ImportRule, "error", at.path, at.line, "",
			fmt.Sprintf("%s imports from %s, which closes a circle: %s", at.path, l.To, strings.Join(round, " -> ")),
			"no folders of code need each other in a circle, so each can be changed, built and tested alone",
			"move the question that "+l.From+" asks into a package below both, or take the answer as a required argument where the program (cmd/se) puts the parts together"))
		delete(links, l) // the next circle, if one is left
	}
}

// folderOf gives the folder that stands for dir in a Link: its first two names.
func folderOf(dir string) string {
	q := strings.Split(dir, "/")
	return strings.Join(q[:min(2, len(q))], "/")
}

// closes gives the link of a circle that most likely closed it: first one whose end opens all circles, then one with few imports.
func closes(links map[Link][]place) (Link, bool) {
	var in []Link
	for l := range links {
		if way(links, l.To, l.From) != nil {
			in = append(in, l)
		}
	}
	if len(in) == 0 {
		return Link{}, false
	}
	left := map[Link]int{} // how many links stand in a circle when this one is gone
	for _, l := range in {
		less := maps.Clone(links)
		delete(less, l)
		for _, o := range in {
			if o != l && way(less, o.To, o.From) != nil {
				left[l]++
			}
		}
	}
	return slices.MinFunc(in, func(a, b Link) int {
		return cmp.Or(cmp.Compare(left[a], left[b]), cmp.Compare(len(links[a]), len(links[b])), strings.Compare(a.String(), b.String()))
	}), true
}

// way gives the folders of the shortest way over links from one folder to another, both with it; nil: there is none.
func way(links map[Link][]place, from, to string) []string {
	next := map[string][]string{}
	for l := range links {
		next[l.From] = append(next[l.From], l.To)
	}
	ways := [][]string{{from}}
	seen := map[string]bool{from: true}
	for len(ways) > 0 {
		w := ways[0]
		ways = ways[1:]
		last := w[len(w)-1]
		if last == to {
			return w
		}
		slices.Sort(next[last])
		for _, n := range next[last] {
			if !seen[n] {
				seen[n] = true
				ways = append(ways, append(slices.Clone(w), n))
			}
		}
	}
	return nil
}
