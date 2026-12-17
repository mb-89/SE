// Package boundary holds the boundary checks of SE's own code (Q11.d, Q11.f): which package may meet the outside
// world in which way.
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

	"se/internal/msg"
)

// VCSPort is the folder of the version control port (VC1.1), from the module's top. Only code in it runs git (DEC28).
const VCSPort = "internal/io/vcs/"

// GitRule is the rule of the findings of the Git boundary check.
const GitRule = "boundary.git"

// GitDoors are the files outside the version control port that may run git, each with its reason (VC1.3 G3). A
// door that runs no git any more gives a finding, so the list only shrinks.
func GitDoors() map[string]string {
	return map[string]string{
		"internal/io/osdoor/real.go": "the OS door probes the installed Git version with git --version for the " +
			"install element (C44, CR-13 #828); open: move the probe into the version control port",
	}
}

// gitLibraries are the import paths of Git libraries that run Git in SE's process (SP10, Q21).
func gitLibraries() []string {
	return []string{"github.com/go-git/", "gopkg.in/src-d/go-git", "github.com/libgit2/git2go"}
}

// starters are the functions that start or find a program by its name: os/exec, os, syscall, and the doors of
// programs (Run, Sealed, Interactive, Detach) and of the OS (Start).
func starters() []string {
	return []string{"Command", "CommandContext", "StartProcess", "ForkExec", "Exec", "LookPath", "Run", "Start",
		"Sealed", "Interactive", "Detach"}
}

// call is one Git call in a file.
type call struct {
	line int
	why  string
}

// Git gives an error finding for each Git call in the module's Go files outside the version control port and the
// doors, and for each door that runs no git any more. fsys is the module's top folder; doors maps a file to its
// reason. Test files and the folders testdata, vendor and hidden folders are not read. A file that does not parse is
// an error.
func Git(fsys fs.FS, doors map[string]string) ([]msg.Finding, error) {
	var out []msg.Finding
	runs := map[string]bool{}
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
			return fmt.Errorf("the Git boundary check cannot read %s: %w", p, err)
		}
		calls := gitCalls(fset, f)
		if len(calls) > 0 {
			runs[p] = true
		}
		if strings.HasPrefix(p, VCSPort) || doors[p] != "" {
			return nil
		}
		for _, c := range calls {
			out = append(out, finding(p, c))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, p := range slices.Sorted(maps.Keys(doors)) {
		if !runs[p] {
			out = append(out, msg.Finding{
				Stamp:       msg.Stamp{Type: "finding", V: 1},
				ID:          GitRule + "@" + p + "#door", // CK1.1, checks.ID
				Rule:        GitRule,
				Severity:    "error",
				Path:        p,
				Cause:       "the door " + p + " runs no git any more",
				Expectation: "each door of the Git boundary runs git, so the list of doors only shrinks",
				Remedy:      "take " + p + " off GitDoors() in se/internal/checks/boundary/git.go",
				Link:        "se help " + GitRule,
			})
		}
	}
	return out, nil
}

// finding gives the error finding of a Git call outside the port.
func finding(p string, c call) msg.Finding {
	return msg.Finding{
		Stamp:       msg.Stamp{Type: "finding", V: 1},
		ID:          fmt.Sprintf("%s@%s:%d", GitRule, p, c.line), // CK1.1, checks.ID
		Rule:        GitRule,
		Severity:    "error",
		Path:        p,
		Line:        c.line,
		Cause:       p + " runs git directly: " + c.why,
		Expectation: "only the version control port se/" + VCSPort + " runs git (DEC28, VC1.3)",
		Remedy: "call the port sio.VersionControl (vc/read, vc/write) instead, or name a door with its reason in " +
			"GitDoors() (se/internal/checks/boundary/git.go)",
		Link: "se help " + GitRule,
	}
}

// gitCalls gives the Git calls of a parsed file (VC1.3 G2): an import of a Git library; a call of a starter whose
// first text argument names git; and, in a file that starts a process, the text "git" anywhere.
func gitCalls(fset *token.FileSet, f *ast.File) []call {
	var out []call
	line := func(n ast.Node) int { return fset.Position(n.Pos()).Line }
	starts := false
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		if p == "os/exec" {
			starts = true
		}
		for _, lib := range gitLibraries() {
			if strings.HasPrefix(p, lib) {
				out = append(out, call{line(im), "imports the Git library " + p})
			}
		}
	}
	named := map[*ast.BasicLit]bool{} // the texts that a starter call already reported
	var texts []*ast.BasicLit
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BasicLit:
			if isGit(n) {
				texts = append(texts, n)
			}
		case *ast.CallExpr:
			name := callee(n)
			if slices.Contains([]string{"StartProcess", "ForkExec", "Exec"}, name) {
				starts = true
			}
			if !slices.Contains(starters(), name) {
				return true
			}
			for _, a := range n.Args {
				lit, ok := a.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				if isGit(lit) {
					named[lit] = true
					out = append(out, call{line(lit), "calls " + name + " with the program " + lit.Value})
				}
				break // the first text argument names the program
			}
		}
		return true
	})
	if starts {
		for _, lit := range texts {
			if !named[lit] {
				out = append(out, call{line(lit), "starts a process and names the program " + lit.Value})
			}
		}
	}
	slices.SortFunc(out, func(a, b call) int { return a.line - b.line })
	return out
}

// callee gives the name of the called function: f of f(...) or x.f(...).
func callee(c *ast.CallExpr) string {
	switch fn := c.Fun.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	}
	return ""
}

// isGit says whether a text names the program git: git or git.exe, alone or at the end of a path.
func isGit(lit *ast.BasicLit) bool {
	if lit.Kind != token.STRING {
		return false
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return false
	}
	b := strings.ToLower(path.Base(strings.ReplaceAll(s, `\`, "/")))
	return b == "git" || b == "git.exe"
}
