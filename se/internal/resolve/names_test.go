package resolve_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/agent"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/help"
	"se/internal/hub"
	"se/internal/install"
	"se/internal/io/clock"
	"se/internal/io/programs"
	"se/internal/items"
	"se/internal/learn"
	selog "se/internal/log"
	"se/internal/pages"
	"se/internal/process"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/toolfile"
	"se/internal/vc"
	"se/internal/work"
	"se/tools/benchmark"
)

// hosts are the programs that open other modules' ports, each with the card that removes it (MOD1.8 P2). The list
// only shrinks.
func hosts() map[string]string {
	return map[string]string{
		"tools/benchmark/replay": "hosts the log module on purpose, for the replay",
	}
}

// words are the constants that name a module and may, each with its reason: the word means something else, or the
// package cannot import the module.
func words() map[string]string {
	return map[string]string{
		"internal/resolve/manifest.go shell": "the place of a command that a person types in a shell",
		"internal/state/model.go process":    "the folder of a project's own process",
		"internal/state/setting.go work":     "the owner of the change requests; an import of work closes a cycle",
		"internal/io/files/files.go install": "the one writer of the installation, which the door of the files lets pass",
	}
}

// playsAnother are the files that open the port of another module by its ModuleName, each with the module and the
// reason (MOD1.16). A place that is gone makes the test red, so the list only shrinks.
func playsAnother() map[string]string {
	const daemon = "runs the part in the daemon until MOD1.12 (#2760) moves it"
	const test = "test support that plays the module on purpose"
	return map[string]string{
		"cmd/se/items.go items":                          daemon,
		"cmd/se/process.go process":                      daemon,
		"cmd/se/settings.go settings":                    daemon,
		"cmd/se/vcread.go vc":                            daemon,
		"internal/testkit/itemindex/itemindex.go items":  test,
		"internal/testkit/itemindex/itemindex.go vc":     test,
		"internal/testkit/toolcall/toolcall.go log":      test,
		"internal/testkit/toolcall/toolcall.go settings": test,
	}
}

// nameUse is a module name written in code: the argument of a Port call or a constant. selector says that the name is
// another module's ModuleName.
type nameUse struct {
	file, name string
	selector   bool
}

// namesIn gives each Port("<module>") call and each constant whose value is a module's name in the non-test Go
// files below dir, but the one constant ModuleName of a name.go. It gives each Port(<pkg>.ModuleName) call too, where
// <pkg> is a package of another module (MOD1.16). modules gives the code: folders of each module.
func namesIn(t *testing.T, root, dir string, modules map[string][]string) []nameUse {
	t.Helper()
	var out []nameUse
	_ = filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		for h := range hosts() {
			if strings.HasPrefix(rel, h+"/") {
				return nil
			}
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		lit := func(e ast.Expr) string {
			if b, ok := e.(*ast.BasicLit); ok && b.Kind == token.STRING {
				v, _ := strconv.Unquote(b.Value)
				if _, ok := modules[v]; ok {
					return v
				}
			}
			return ""
		}
		imports := map[string]string{} // the folder of each import of SE, by its name in the file
		for _, im := range f.Imports {
			v, _ := strconv.Unquote(im.Path.Value)
			if folder, ok := strings.CutPrefix(v, "se/"); ok {
				name := path.Base(folder)
				if im.Name != nil {
					name = im.Name.Name
				}
				imports[name] = folder
			}
		}
		other := func(e ast.Expr) string {
			if s, ok := e.(*ast.SelectorExpr); ok && s.Sel.Name == "ModuleName" {
				if pkg, ok := s.X.(*ast.Ident); ok && imports[pkg.Name] != "" {
					if m := moduleOf(modules, imports[pkg.Name]); m != moduleOf(modules, rel) {
						return m
					}
				}
			}
			return ""
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if s, ok := x.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Port" && len(x.Args) == 1 {
					if v := lit(x.Args[0]); v != "" {
						out = append(out, nameUse{fset.Position(x.Pos()).String(), v, false})
					}
					if v := other(x.Args[0]); v != "" {
						out = append(out, nameUse{fset.Position(x.Pos()).String(), v, true})
					}
				}
			case *ast.GenDecl:
				if x.Tok != token.CONST {
					return true
				}
				for _, sp := range x.Specs {
					vs := sp.(*ast.ValueSpec)
					for i, v := range vs.Values {
						if name := lit(v); name != "" && !(filepath.Base(p) == "name.go" && vs.Names[i].Name == "ModuleName") {
							out = append(out, nameUse{fset.Position(v.Pos()).String(), name, false})
						}
					}
				}
			}
			return true
		})
		return nil
	})
	return out
}

// moduleOf gives the module of modules whose code: holds the path p, by the deepest folder; "" for none.
func moduleOf(modules map[string][]string, p string) string {
	module, deepest := "", ""
	for m, dirs := range modules {
		for _, d := range dirs {
			if (p == d || strings.HasPrefix(p, d+"/")) && len(d) > len(deepest) {
				module, deepest = m, d
			}
		}
	}
	return module
}

// builtinModules gives the modules with ports.
func builtinModules(t *testing.T) []*resolve.Manifest {
	t.Helper()
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(ms, func(m *resolve.Manifest) bool { return len(m.Ports) == 0 })
}

// T1 of MOD1.8 (card): no module's code names a module by a literal: not another module's instance, and not its
// own (it uses ModuleName). The hosts are exempt. MOD1.16.b: no module's code opens a hub port under another module's
// name; the listed files of the shell wait for MOD1.12.
func TestNoModuleNamesAnother(t *testing.T) {
	ms := builtinModules(t)
	names := map[string][]string{}
	for _, m := range ms {
		names[m.Element] = m.Code
	}
	open := playsAnother()
	for _, m := range ms {
		for _, dir := range m.Code {
			for _, u := range namesIn(t, "../..", dir, names) {
				file, _, _ := strings.Cut(strings.TrimPrefix(u.file, "../../"), ":")
				if place := file + " " + u.name; u.selector && playsAnother()[place] != "" {
					delete(open, place)
					continue
				}
				if words()[file+" "+u.name] != "" {
					continue
				}
				what := "its own name; use ModuleName"
				if u.name != m.Element {
					what = "the module " + u.name
				}
				t.Errorf("%s: the code of %s names %s", u.file, m.Element, what)
			}
		}
	}
	for place := range open {
		t.Errorf("playsAnother names %s, which opens that port no more: take the line out", place)
	}
}

// T3 of MOD1.8: no folder is in the code: of two modules, and each module's own folder is in its code:.
func TestEachFolderOneModule(t *testing.T) {
	owner := map[string]string{}
	for _, m := range builtinModules(t) {
		if !slices.Contains(m.Code, strings.TrimSuffix(strings.TrimPrefix(m.Path(), "se/"), "/module.yaml")) {
			t.Errorf("%s: its own folder is not in its code: %v", m.Path(), m.Code)
		}
		for _, d := range m.Code {
			if o, ok := owner[d]; ok {
				t.Errorf("%s is in the code: of %s and of %s", d, o, m.Element)
			}
			owner[d] = m.Element
			if _, err := os.Stat(filepath.Join("../..", d)); err != nil {
				t.Errorf("%s: code: names %s, which is no folder", m.Path(), d)
			}
		}
	}
}

// The scan's own test: a Port literal of another module in a module's code is found with its file and line.
func TestScanFindsAPlantedName(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal/x"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package x\n\nfunc f(h interface{ Port(string) (int, error) }) { _, _ = h.Port(\"learn\") }\n"
	if err := os.WriteFile(filepath.Join(dir, "internal/x/x.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got := namesIn(t, dir, "internal/x", map[string][]string{"learn": {"internal/learn"}})
	if len(got) != 1 || got[0].name != "learn" || !strings.HasSuffix(got[0].file, "x.go:3:59") {
		t.Errorf("found %v; want one use of learn at x.go:3:59", got)
	}
}

// MOD1.16: the scan sees another module's ModuleName in a Port call, under the import's own name too, and lets a
// module's own name pass.
func TestNamesInSeesModuleName(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal/x"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := `package x

import (
	"se/internal/io/clock"
	own "se/internal/x/name"
	tick "se/internal/io/clock"
)

func f(h interface{ Port(string) (int, error) }) {
	_, _ = h.Port(clock.ModuleName)
	_, _ = h.Port(own.ModuleName)
	_, _ = h.Port(tick.ModuleName)
}
`
	if err := os.WriteFile(filepath.Join(dir, "internal/x/x.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got := namesIn(t, dir, "internal/x", map[string][]string{"clock": {"internal/io/clock"}, "x": {"internal/x"}})
	if len(got) != 2 || got[0].name != "clock" || !strings.HasSuffix(got[0].file, "x.go:10:9") ||
		got[1].name != "clock" || !strings.HasSuffix(got[1].file, "x.go:12:9") {
		t.Errorf("found %v; want the uses of clock at x.go:10:9 and x.go:12:9", got)
	}
}

// T2 of MOD1.8: each module's ModuleName is the element of its module.yaml.
func TestNameIsDeclared(t *testing.T) {
	got := map[string]string{
		"internal/agent/module.yaml": agent.ModuleName, "internal/checks/module.yaml": checks.ModuleName,
		"internal/cli/module.yaml": cli.ModuleName, "internal/help/module.yaml": help.ModuleName,
		"internal/hub/module.yaml": hub.ModuleName, "internal/install/module.yaml": install.ModuleName,
		"internal/io/clock/module.yaml": clock.ModuleName, "internal/io/programs/module.yaml": programs.ModuleName,
		"internal/items/module.yaml": items.ModuleName, "internal/learn/module.yaml": learn.ModuleName,
		"internal/log/module.yaml": selog.ModuleName, "internal/pages/module.yaml": pages.ModuleName,
		"internal/process/module.yaml": process.ModuleName, "internal/settings/module.yaml": settings.ModuleName,
		"internal/sedoc/module.yaml":    sedoc.ModuleName,
		"internal/toolfile/module.yaml": toolfile.ModuleName, "internal/vc/module.yaml": vc.ModuleName, "internal/work/module.yaml": work.ModuleName,
		"tools/benchmark/module.yaml": benchmark.ModuleName,
	}
	ms := builtinModules(t)
	if len(ms) != len(got) {
		t.Errorf("%d modules with ports, %d names", len(ms), len(got))
	}
	for _, m := range ms {
		p := strings.TrimPrefix(m.Path(), "se/")
		if got[p] != m.Element {
			t.Errorf("%s: ModuleName %q, want the element %q", p, got[p], m.Element)
		}
	}
}
