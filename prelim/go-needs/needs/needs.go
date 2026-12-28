// Package needs finds what each function reaches of the outside world, through every direct call, across packages, and reports
// a package that reaches more than it declares: a line //se:needs files,net above its package clause.
package needs

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Reaches is the fact of a function: what it reaches, each with the call that leads there.
type Reaches struct{ Of map[string]string }

func (*Reaches) AFact()           {}
func (r *Reaches) String() string { return strings.Join(keys(r.Of), ",") }

var Analyzer = &analysis.Analyzer{Name: "needs", Doc: "a package reaches only what it declares", Run: run,
	FactTypes: []analysis.Fact{(*Reaches)(nil)}}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// root says what a function of Go's own library is of the outside world.
func root(f *types.Func) string {
	p := f.Pkg().Path()
	switch {
	case p == "os/exec":
		return "programs"
	case p == "net" || p == "net/http":
		if slices.Contains([]string{"Dial", "DialTimeout", "Listen", "Get", "Post", "Do", "ListenAndServe", "DialContext"}, f.Name()) {
			return "net"
		}
	case p == "time" && f.Signature().Recv() == nil && slices.Contains([]string{"Now", "Sleep", "After", "Since", "Until", "NewTimer", "NewTicker"}, f.Name()):
		return "clock"
	case p == "os" && slices.Contains([]string{"Open", "OpenFile", "Create", "ReadFile", "WriteFile", "Remove", "RemoveAll", "Rename", "Mkdir", "MkdirAll", "ReadDir", "Stat", "Lstat"}, f.Name()):
		return "files"
	case p == "os" && slices.Contains([]string{"Getenv", "LookupEnv", "Environ", "Setenv"}, f.Name()):
		return "env"
	}
	return ""
}

func run(pass *analysis.Pass) (any, error) {
	std := !strings.Contains(strings.Split(pass.Pkg.Path(), "/")[0], ".") && pass.Module != nil && pass.Module.Path == "std"
	if std { // its functions are the roots, by name
		return nil, nil
	}
	declared, says := map[string]bool{}, false
	for _, f := range pass.Files {
		for _, g := range f.Comments {
			for _, c := range g.List {
				if to, ok := strings.CutPrefix(c.Text, "//se:needs"); ok && c.Pos() < f.Package {
					says = true
					for _, w := range strings.FieldsFunc(to, func(r rune) bool { return r == ',' || r == ' ' }) {
						declared[w] = true
					}
				}
			}
		}
	}
	type edge struct {
		to *types.Func
		at ast.Node
	}
	calls, reach := map[*types.Func][]edge{}, map[*types.Func]map[string]string{}
	first := map[string]ast.Node{}
	why := map[string]string{}
	note := func(f *types.Func, what, by string, at ast.Node) bool {
		if reach[f] == nil {
			reach[f] = map[string]string{}
		}
		if _, ok := reach[f][what]; ok {
			return false
		}
		reach[f][what] = by
		if first[what] == nil && !strings.HasSuffix(pass.Fset.Position(at.Pos()).Filename, "_test.go") {
			first[what], why[what] = at, by
		}
		return true
	}
	for _, file := range pass.Files {
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			me := pass.TypesInfo.Defs[fd.Name].(*types.Func)
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident) // a function that is handed on counts as one that is called
				if !ok {
					return true
				}
				to, ok := pass.TypesInfo.Uses[id].(*types.Func)
				if !ok || to.Pkg() == nil {
					return true
				}
				to = to.Origin()
				if to.Pkg() == pass.Pkg {
					calls[me] = append(calls[me], edge{to, id})
				} else if w := root(to); w != "" {
					note(me, w, to.FullName(), id)
				} else {
					var r Reaches
					if pass.ImportObjectFact(to, &r) {
						for _, w := range keys(r.Of) {
							note(me, w, to.FullName()+" -> "+r.Of[w], id)
						}
					}
				}
				return true
			})
		}
	}
	_ = typeutil.Callee
	for again := true; again; {
		again = false
		for f, es := range calls {
			for _, e := range es {
				for _, w := range keys(reach[e.to]) {
					again = note(f, w, e.to.Name()+" -> "+reach[e.to][w], e.at) || again
				}
			}
		}
	}
	for f, of := range reach {
		pass.ExportObjectFact(f, &Reaches{of})
	}
	if says {
		for _, w := range keys(why) {
			if !declared[w] {
				pass.Reportf(first[w].Pos(), "reaches %s, which this package does not declare: %s", w, why[w])
			}
		}
	}
	return nil, nil
}
