package resolve_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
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
	"se/internal/installed"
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

// nameUse is a module name written in code: a Port literal or a constant.
type nameUse struct{ file, name string }

// namesIn gives each Port("<module>") call and each constant whose value is a module's name in the non-test Go
// files below dir, but the one constant ModuleName of a name.go.
func namesIn(t *testing.T, root, dir string, modules map[string]bool) []nameUse {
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
				if modules[v] {
					return v
				}
			}
			return ""
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if s, ok := x.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Port" && len(x.Args) == 1 {
					if v := lit(x.Args[0]); v != "" {
						out = append(out, nameUse{fset.Position(x.Pos()).String(), v})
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
							out = append(out, nameUse{fset.Position(v.Pos()).String(), name})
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
// own (it uses ModuleName). The hosts are exempt.
func TestNoModuleNamesAnother(t *testing.T) {
	ms := builtinModules(t)
	names := map[string]bool{}
	for _, m := range ms {
		names[m.Element] = true
	}
	for _, m := range ms {
		for _, dir := range m.Code {
			for _, u := range namesIn(t, "../..", dir, names) {
				file, _, _ := strings.Cut(strings.TrimPrefix(u.file, "../../"), ":")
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
	got := namesIn(t, dir, "internal/x", map[string]bool{"learn": true})
	if len(got) != 1 || got[0].name != "learn" || !strings.HasSuffix(got[0].file, "x.go:3:59") {
		t.Errorf("found %v; want one use of learn at x.go:3:59", got)
	}
}

// T2 of MOD1.8: each module's ModuleName is the element of its module.yaml.
func TestNameIsDeclared(t *testing.T) {
	got := map[string]string{
		"internal/agent/module.yaml": agent.ModuleName, "internal/checks/module.yaml": checks.ModuleName,
		"internal/cli/module.yaml": cli.ModuleName, "internal/help/module.yaml": help.ModuleName,
		"internal/hub/module.yaml": hub.ModuleName, "internal/installed/module.yaml": installed.ModuleName,
		"internal/io/clock/module.yaml": clock.ModuleName, "internal/io/programs/module.yaml": programs.ModuleName,
		"internal/items/module.yaml": items.ModuleName, "internal/learn/module.yaml": learn.ModuleName,
		"internal/log/module.yaml": selog.ModuleName, "internal/pages/module.yaml": pages.ModuleName,
		"internal/process/module.yaml": process.ModuleName, "internal/settings/module.yaml": settings.ModuleName,
		"internal/sedoc/module.yaml": sedoc.ModuleName,
		"internal/vc/module.yaml":    vc.ModuleName, "internal/work/module.yaml": work.ModuleName,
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
