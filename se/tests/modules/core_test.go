package modules

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/checks/boundary"
	"se/internal/hub"
	"se/internal/resolve"
	"se/internal/testkit/real"
)

// owners gives the module that owns a folder of SE, by the code: of the module.yaml files; "" for the core and the doors.
type owners map[string]string

func codeOf(t *testing.T) owners {
	t.Helper()
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	out := owners{}
	for _, m := range ms {
		name := m.Element
		if name == hub.ModuleName || strings.Contains(m.Path(), "/internal/io/") { // the core and the doors, which it reaches the world through
			name = ""
		}
		for _, d := range m.Code {
			out[d] = name
		}
	}
	return out
}

// of gives the module of the folder dir, from se/.
func (o owners) of(dir string) string {
	m, _ := o.find(dir)
	return m
}

// shared says whether the folder dir is below internal and no code: names it or a folder above it. Each module may import
// such code. So it imports no module and opens no door by itself, or a module would do both through it.
func (o owners) shared(dir string) bool {
	_, named := o.find(dir)
	return !named && strings.HasPrefix(dir, "internal/")
}

func (o owners) find(dir string) (m string, named bool) {
	for d := dir; d != "."; d = filepath.ToSlash(filepath.Dir(d)) {
		if m, ok := o[d]; ok {
			return m, true
		}
	}
	return "", false
}

// goFiles gives each Go file of SE that is no test, from se/.
func goFiles(t *testing.T) (root string, files []string) {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return fs.SkipDir
		}
		if rel, _ := filepath.Rel(root, p); strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return root, files
}

// Q17.d (MOD2): the core program builds when the code of every module is gone.
func TestCoreBuildsWithoutModules(t *testing.T) {
	code := codeOf(t)
	root, files := goFiles(t)
	gone := map[string]string{} // go build -overlay: a file with no replacement is not there
	for _, f := range files {
		if dir := filepath.ToSlash(filepath.Dir(f)); code.of(dir) != "" {
			gone[filepath.Join(root, filepath.FromSlash(f))] = ""
		}
	}
	if len(gone) < 100 {
		t.Fatalf("only %d files are of a module", len(gone))
	}
	b, _ := json.Marshal(map[string]any{"Replace": gone})
	overlay := filepath.Join(t.TempDir(), "overlay.json")
	if err := os.WriteFile(overlay, b, 0o600); err != nil {
		t.Fatal(err)
	}
	build := func(pkg string) (string, error) {
		c := exec.Command("go", "build", "-overlay", overlay, "-o", t.TempDir()+string(filepath.Separator), pkg)
		c.Dir = root
		out, err := c.CombinedOutput()
		return string(out), err
	}
	if out, err := build("./cmd/se-hub"); err != nil {
		t.Errorf("the core does not build without the modules: %v\n%s", err, out)
	}
	if _, err := build("./internal/app"); err == nil {
		t.Error("a package of a module builds, so the modules were not gone")
	}
}

// between is testdata/between.yaml: the packages of other modules that the code of a module imports today.
type between struct {
	Imports map[string][]string // module -> packages, from se/
	Circle  []boundary.Link     // the links that still hold a circle of folders
}

// betweenNow reads testdata/between.yaml.
func betweenNow(t *testing.T) (list between) {
	t.Helper()
	b, err := os.ReadFile("testdata/between.yaml")
	if err == nil {
		err = yaml.Unmarshal(b, &list)
	}
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// Q17.d (MOD2): no folders of the code need each other in a circle, so each can be changed, built and tested alone. The rest that is
// known stands in between.yaml under circle, which only gets shorter.
func TestNoFoldersNeedEachOther(t *testing.T) {
	fs, err := boundary.Circles(os.DirFS("../.."), betweenNow(t).Circle)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		t.Errorf("%s:%d %s; expected: %s; remedy: %s", f.Path, f.Line, f.Cause, f.Expectation, f.Remedy)
	}
}

// Q17.d (MOD2): a module builds alone once it imports no other module. The list of the imports between modules only gets
// shorter: each one becomes a request before the module moves to a folder of its own.
func TestTheImportsBetweenModulesOnlyShrink(t *testing.T) {
	code := codeOf(t)
	root, files := goFiles(t)
	found := map[string]map[string]bool{}
	for _, f := range files {
		m, shared := code.of(filepath.ToSlash(filepath.Dir(f))), code.shared(filepath.ToSlash(filepath.Dir(f)))
		if m == "" && !shared {
			continue
		}
		x, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, filepath.FromSlash(f)), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range x.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			dir, own := strings.CutPrefix(p, "se/")
			if to := code.of(dir); own && to != "" && shared {
				t.Errorf("%s is of no module and imports %s, which is of the module %s: take what it needs as a value, or name its folder in the code: of a module", f, dir, to)
			} else if own && to != "" && to != m && !found[m][dir] {
				if found[m] == nil {
					found[m] = map[string]bool{}
				}
				found[m][dir] = true
			}
		}
	}
	list := betweenNow(t)
	for _, m := range slices.Sorted(maps.Keys(found)) {
		for _, p := range slices.Sorted(maps.Keys(found[m])) {
			if !slices.Contains(list.Imports[m], p) {
				t.Errorf("the module %s imports %s, which is of the module %s: ask that module over the hub", m, p, code.of(p))
			}
		}
	}
	for _, m := range slices.Sorted(maps.Keys(list.Imports)) {
		for _, p := range list.Imports[m] {
			if !found[m][p] {
				t.Errorf("the module %s imports %s no more: take it off testdata/between.yaml", m, p)
			}
		}
	}
}

// Q17.f (MOD2; SE_REAL=1): each installed module starts with the hub, before any request, and one process of it serves two
// projects. It still runs when no project uses it any more. A new version of it answers next, and the old process ends.
func TestAModuleStartsOnceAndStays(t *testing.T) {
	r := newRig(t)
	r.install(nil)
	r.in(r.other, "status") // names no module
	pid := 0
	for end := time.Now().Add(15 * time.Second); pid == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the module does not start with the hub")
		}
		pid = real.Child(r.pid(), "echo")
	}
	names := func(p, more string) {
		r.write(filepath.Join(p, "se.yaml"), "project:\n  name: "+filepath.Base(p)+"\n"+more)
	}
	for _, p := range []string{r.proj, r.other} {
		names(p, "components:\n  echo: {}\n")
		r.until(p, "> hi\n", "echo", "hi")
	}
	for _, p := range []string{r.proj, r.other} {
		names(p, "")
		r.until(p, "unknown command echo", "echo", "hi")
	}
	time.Sleep(2 * time.Second) // past the looks of the hub at its projects
	if now := real.Child(r.pid(), "echo"); now != pid {
		t.Errorf("the module runs as process %d now, and was %d; want one that stays", now, pid)
	}

	names(r.proj, "components:\n  echo: {}\n")
	r.until(r.proj, "> hi\n", "echo", "hi")
	r.install(map[string]func(string) string{"module.yaml": func(s string) string { return strings.Replace(s, `*">"`, `*">>"`, 1) }})
	r.until(r.proj, "echo.prefix = >> (default", "cfg", "get", "echo.prefix")
	r.until(r.proj, ">> hi\n", "echo", "hi")
	next := real.Child(r.pid(), "echo")
	if p, err := os.FindProcess(pid); next == pid || next == 0 || err == nil && alive(p) {
		t.Errorf("after an install the module runs as %d, and the process %d of the old version ended: want another one alone", next, pid)
	}
}
