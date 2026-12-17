package boundary

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"se/internal/msg"
	"se/internal/resolve"
)

// ImportRule is the rule of the findings of the import check (AT1.5).
const ImportRule = "boundary.import"

// The folders of the rules (AT1.5 B3, B4), from the module's top. Only a door touches the outside world
// (DEC-U63); the hub is no door. Test support meets the world on purpose and is never in a shipped program.
const DoorFolder = "internal/io/"

// testSupport are the folders of test support (B4).
func testSupport() []string { return []string{"tests/", "internal/testkit/"} }

// outside gives what an import reaches of the outside world and the door to use, or ok false (B2). Git libraries
// are the Git check's (B6).
func outside(p string) (what, door string, ok bool) {
	switch {
	case p == "os":
		return "files, processes and the environment", "the files door sio.Files, or the OS door sio.OS", true
	case p == "os/exec":
		return "programs", "the programs door sio.Programs", true
	case p == "os/signal", p == "os/user", p == "syscall", p == "golang.org/x/sys" ||
		strings.HasPrefix(p, "golang.org/x/sys/"):
		return "the operating system", "the OS door sio.OS", true
	case p == "net" || strings.HasPrefix(p, "net/"):
		return "the network", "a door in se/" + DoorFolder, true
	case strings.Contains(p, "anthropic") || strings.Contains(p, "openai"):
		return "a model", "the harness door sio.Harness", true
	}
	return "", "", false
}

// clockReads are the names of package time that read or wait on the system clock (B2). Durations are free.
func clockReads() []string {
	return []string{"Now", "Since", "Until", "Sleep", "After", "AfterFunc", "Tick", "NewTicker", "NewTimer"}
}

// wiring are the names a main may use of os, os/signal and syscall (B10): its arguments, standard streams,
// environment, working folder, the folders the system names, its signals and its exit code. A main only wires doors.
func wiring() map[string][]string {
	return map[string][]string{
		"os": {"Args", "Stdin", "Stdout", "Stderr", "Exit", "Environ", "Getenv", "Getwd", "TempDir", "UserCacheDir",
			"Interrupt", "Signal"},
		"os/signal": {"Notify"},
		"syscall":   {"SIGTERM"},
	}
}

// hit is one break in a file.
type hit struct {
	line                       int
	cause, expectation, remedy string
}

// Imports gives an error finding for each reach of the outside world outside the doors (AT1.5): an import of B2
// outside a door or a main, a use of os, os/signal or syscall in a main beyond wiring, a read of the clock outside a
// door, and an import of test support by code outside it. fsys is the module's top folder. Test files and the
// folders testdata, vendor and hidden folders are not read; every other Go file is, whatever its build tag. A file
// that does not parse is an error.
func Imports(fsys fs.FS) ([]msg.Finding, error) {
	module := moduleName(fsys)
	var out []msg.Finding
	fset := token.NewFileSet()
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); p != "." && (n == "testdata" || n == "vendor" || strings.HasPrefix(n, ".")) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		src, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, p, src, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("the import check cannot read %s: %w", p, err)
		}
		for _, h := range breaks(fset, f, p, module) {
			out = append(out, importFinding(p, h))
		}
		return nil
	})
	return out, err
}

// moduleName gives the module path of go.mod, or "se".
func moduleName(fsys fs.FS) string {
	b, _ := fs.ReadFile(fsys, "go.mod")
	for _, l := range strings.Split(string(b), "\n") {
		if m, ok := strings.CutPrefix(strings.TrimSpace(l), "module "); ok {
			return strings.Trim(strings.TrimSpace(m), `"`)
		}
	}
	return "se"
}

// breaks gives the breaks of the parsed file f at p.
func breaks(fset *token.FileSet, f *ast.File, p, module string) []hit {
	line := func(n ast.Node) int { return fset.Position(n.Pos()).Line }
	support := slices.ContainsFunc(testSupport(), func(dir string) bool { return strings.HasPrefix(p, dir) })
	var out []hit
	for _, im := range f.Imports {
		ip, _ := strconv.Unquote(im.Path.Value)
		for _, dir := range testSupport() {
			if !support && strings.HasPrefix(ip+"/", module+"/"+dir) {
				out = append(out, hit{line(im), p + " imports the test support " + ip,
					"only test code and test support import test support, so it is never in a program SE ships (AT1.5 B4)",
					"move the code it needs out of test support, or move this code into a _test.go file"})
			}
		}
	}
	if support || strings.HasPrefix(p, DoorFolder) {
		return out
	}
	main := f.Name.Name == "main"
	names := map[string]string{} // local name -> import path, for the packages whose uses count
	for _, im := range f.Imports {
		ip, _ := strconv.Unquote(im.Path.Value)
		local := path.Base(ip)
		if im.Name != nil {
			local = im.Name.Name
		}
		_, wires := wiring()[ip]
		if ip == "time" || (main && wires) {
			if local == "." || local == "_" {
				out = append(out, hit{line(im), p + " imports " + strconv.Quote(ip) + " as " + local +
					", which hides its uses", "the uses of " + ip + " are named, so the check sees them",
					"import " + strconv.Quote(ip) + " by its name"})
				continue
			}
			names[local] = ip
			continue
		}
		if what, door, ok := outside(ip); ok {
			exp := "only a door in se/" + DoorFolder + " reaches the outside world (DEC-U63, AT1.5)"
			if main {
				exp = "a main only wires doors; " + exp
			}
			out = append(out, hit{line(im), p + " imports " + strconv.Quote(ip) + " and so reaches " + what, exp,
				"use " + door})
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		s, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		x, ok := s.X.(*ast.Ident)
		if !ok {
			return true
		}
		ip, ok := names[x.Name]
		switch {
		case !ok:
		case ip == "time" && slices.Contains(clockReads(), s.Sel.Name):
			exp := "only the clock door reads the clock, so tests run on a fake clock (CL1, AT1.5 B2)"
			if main {
				exp = "a main only wires doors; " + exp
			}
			out = append(out, hit{line(s), p + " reads the system clock with time." + s.Sel.Name, exp,
				"take a sio.Clock and call it"})
		case ip != "time" && !slices.Contains(wiring()[ip], s.Sel.Name):
			out = append(out, hit{line(s), p + " uses " + x.Name + "." + s.Sel.Name + " in a main",
				"a main only wires doors: arguments, standard streams, environment, working folder, signals, exit " +
					"(AT1.5 B10)", "move the work behind a door in se/" + DoorFolder + " and call it"})
		}
		return true
	})
	slices.SortStableFunc(out, func(a, b hit) int { return a.line - b.line })
	return out
}

// importFinding gives the error finding of a break.
func importFinding(p string, h hit) msg.Finding {
	return msg.Finding{
		Type: "finding", V: 1,
		ID:          fmt.Sprintf("%s@%s:%d", ImportRule, p, h.line), // CK1.1, checks.ID
		Rule:        ImportRule,
		Severity:    "error",
		Path:        p,
		Line:        h.line,
		Cause:       h.cause,
		Expectation: h.expectation,
		Remedy:      h.remedy,
		Link:        "se help " + ImportRule,
	}
}

// DoorOutside maps each door folder of se/internal/io/ to the outside things of the modules it leads to (B5).
func DoorOutside() map[string][]string {
	return map[string][]string{
		"browser":   {"browser"},
		"clock":     {"clock"},                                              // the system clock
		"files":     {"project-files", "se-yaml", "se-documents"},           // the working tree, se.yaml and the SE documents
		"vcs":       {"vcs"},                                                // Git, in SE's process or one Git process
		"harness":   {"harness"},                                            // the agent harness: hooks and transcripts
		"localdoor": {"harness", "local-door"},                              // SE's local port: the harness's HTTP hooks and the hook forwarder (AB1.5)
		"logfile":   {"state-folder"},                                       // the session logs
		"statedir":  {"state-folder"},                                       // the machine state of a workspace
		"watch":     {"project-files"},                                      // changes of the working tree
		"osdoor":    {"installation"},                                       // the system's packages and the installed tools
		"releases":  {"forge"},                                              // SE's releases on the forge
		"forge":     {"forge"},                                              // issues and pull requests on the forge
		"programs":  {"go", "git-cliff", "obs", "terminal", "installation"}, // the listed programs, the terminal, se itself
	}
}

// NoDoor gives the outside things of the modules that no door leads to, each with its reason (B5).
func NoDoor() map[string]string {
	return map[string]string{
		"editor": "the editor talks to SE's language server, which is not built",
		"vale":   "SE runs no Vale yet; it needs an adapter in the programs door first",
		"jj":     "Undo is a side tool outside SE's program (DEC-U32)",
	}
}

// Doors gives an error finding for each break of the door map (B5) of the module at fsys: a door folder with no
// row, a row with no folder, an outside thing that no module names, and an outside thing with no door
// and no reason.
func Doors(fsys fs.FS) ([]msg.Finding, error) { return doors(fsys, DoorOutside(), NoDoor()) }

func doors(fsys fs.FS, table map[string][]string, noDoor map[string]string) ([]msg.Finding, error) {
	// the outside things: those of every module's module.yaml (MOD1.2)
	var ports struct{ Outside map[string]any }
	ports.Outside = map[string]any{}
	where := map[string]string{} // an outside thing -> the module.yaml that names it
	for _, f := range resolve.Files(fsys) {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, err
		}
		var m struct {
			Outside map[string]any `yaml:"outside"`
		}
		if err := yaml.Unmarshal(b, &m); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		for k, v := range m.Outside {
			ports.Outside[k] = v
			where[k] = f
		}
	}
	es, err := fs.ReadDir(fsys, strings.TrimSuffix(DoorFolder, "/"))
	if err != nil {
		return nil, err
	}
	var out []msg.Finding
	add := func(p, cause, remedy string) {
		out = append(out, msg.Finding{
			Type: "finding", V: 1,
			ID:          ImportRule + "@" + p + "#" + cause, // CK1.1
			Rule:        ImportRule,
			Severity:    "error",
			Path:        p,
			Cause:       cause,
			Expectation: "each door leads to outside things of the modules, and each outside thing has a door or a reason (AT1.5 B5)",
			Remedy:      remedy,
			Link:        "se help " + ImportRule,
		})
	}
	const here = "se/internal/checks/boundary/imports.go"
	folders := map[string]bool{}
	for _, e := range es {
		if e.IsDir() {
			folders[e.Name()] = true
			if _, ok := table[e.Name()]; !ok {
				add(DoorFolder+e.Name(), "the door "+DoorFolder+e.Name()+" leads to no outside thing",
					"add its row to DoorOutside() in "+here)
			}
		}
	}
	reached := map[string]bool{}
	for _, door := range slices.Sorted(maps.Keys(table)) {
		if !folders[door] {
			add(DoorFolder+door, "the row "+door+" of DoorOutside() names no door folder", "remove the row in "+here)
		}
		for _, thing := range table[door] {
			reached[thing] = true
			if _, ok := ports.Outside[thing]; !ok {
				add(DoorFolder+door, "the door "+door+" leads to "+thing+", which no module names",
					"name the outside thing in the outside: of its module's module.yaml, or fix the row in "+here)
			}
		}
	}
	for _, thing := range slices.Sorted(maps.Keys(noDoor)) {
		if _, ok := ports.Outside[thing]; !ok {
			add(here, "NoDoor() names "+thing+", which no module names", "remove it in "+here)
		}
	}
	for _, thing := range slices.Sorted(maps.Keys(ports.Outside)) {
		if _, ok := noDoor[thing]; !reached[thing] && !ok {
			add(where[thing], "the outside thing "+thing+" has no door", "give it a door in se/"+DoorFolder+
				" and a row in DoorOutside(), or its reason in NoDoor() of "+here)
		}
	}
	return out, nil
}
