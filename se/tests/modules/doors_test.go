package modules

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// raw are the files of the modules that open a door with no gate around the same call, each with its reason.
func raw() map[string]string {
	return map[string]string{
		"cmd/se/items.go":                              "the rules of the files are set first; the gate is two lines below",
		"cmd/se/main.go":                               "the command line opens the doors of every module and hands them out (app.doors)",
		"cmd/se/toolfile.go":                           "whether SE has a side tool of that name, and the start of a tool file",
		"cmd/runme/main.go":                            "the setup runs before SE is installed, so no manifest stands between",
		"cmd/se-hook/main.go":                          "it starts se and reads nothing",
		"cmd/se/vcread.go":                             "one Git for the workspace, which the part closes; the gate is around what it reads",
		"internal/agent/part/door.go":                  "which project a folder belongs to, before any module is asked",
		"internal/agent/part/band.go":                  "the same, for the folder above the projects",
		"internal/agent/part/lsp.go":                   "the same, for a file in the editor",
		"internal/agent/part/part.go":                  "the gate is two lines below",
		"internal/agent/part/notes.go":                 "the gate is at the end of the function",
		"internal/pages/forms/part.go":                 "whether obs is installed",
		"internal/sentinel/part/part.go":               "one Git for all calls, which the part closes; the gate is around what it reads",
		"internal/process/part/part.go":                "the same",
		"internal/sedoc/modules.go":                    "the folder of a component that the person names (home-folder)",
		"internal/testsel/part/part.go":                "the files wait for the background first; the gate is in startChecks",
		"internal/work/known/queue.go":                 "the queue that se-flow saved, and the address of the repository that it is of",
		"tools/benchmark/replay/cmd/se-replay/main.go": "the folder of a recording that the person names",
	}
}

// A module gets the doors through the gate, which lets through what its manifest names (se/internal/gate). So no module opens one
// by itself: the call stands in a call of the gate, or its file is in raw. The same holds for code that is of no module.
func TestNoModuleOpensADoorPastTheGate(t *testing.T) {
	doors := map[string][]string{"files": {"Real", "Folder"}, "owns": {"Folder"}, "vcs": {"Real", "In", "At", "Beside"}, "programs": {"Real"}, "harness": {"NewReal"}, "world": {"Disk", "Git", "IO", "Installation"}}
	code, open := codeOf(t), raw()
	root, all := goFiles(t)
	for _, f := range all {
		if d, dir := filepath.ToSlash(f), filepath.ToSlash(filepath.Dir(f)); code.of(dir) == "" && !code.shared(dir) || strings.HasPrefix(d, "tests/") || strings.HasPrefix(d, "internal/testkit/") {
			continue
		}
		x, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, filepath.FromSlash(f)), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		of := func(e ast.Expr) (pkg, name string) {
			if s, ok := e.(*ast.SelectorExpr); ok {
				if id, ok := s.X.(*ast.Ident); ok {
					return id.Name, s.Sel.Name
				}
			}
			return "", ""
		}
		found := ""
		ast.Inspect(x, func(n ast.Node) bool {
			var pkg, name string
			switch n := n.(type) {
			case *ast.TypeAssertExpr: // behind the gate the door is another type, so the answer would be a silent no
				if _, field := of(n.X); slices.Contains([]string{"Files", "VCS", "OS", "Programs", "Harness", "Forge"}, field) && open[filepath.ToSlash(f)] == "" {
					t.Errorf("%s asks what kind of door x.%s is: ask gate.As, which looks behind the gate", f, field)
				}
			case *ast.CallExpr:
				if pkg, name = of(n.Fun); pkg == "gate" {
					return false
				}
			case *ast.CompositeLit:
				pkg, name = of(n.Type)
			}
			if slices.Contains(doors[pkg], name) {
				found = pkg + "." + name
			}
			return true
		})
		if _, ok := open[filepath.ToSlash(f)]; found != "" && !ok {
			t.Errorf("%s opens the door %s by itself: hand it through gate.For or gate.Files, which asks the manifest of the module", f, found)
		} else if found != "" {
			delete(open, filepath.ToSlash(f))
		}
	}
	if len(open) > 0 {
		t.Errorf("no door is opened in %s: take it off raw", strings.Join(slices.Sorted(maps.Keys(open)), ", "))
	}
}
