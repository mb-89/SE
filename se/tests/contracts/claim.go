package contracts

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"

	sio "se/internal/io/port"
)

// State is the state of a contract case.
type State string

const (
	Pass    State = "pass"          // claimed by one Go test
	Pending State = "not built yet" // claimed by none
	Error   State = "error"         // claimed twice, or a reliance no example meets
)

// Result is the state of one case, with the reason.
type Result struct {
	ID    string
	State State
	Msg   string
}

// Claims are the claims of the Go tests under a folder: per case id the tests that claim it
// ("<file>:<function>"), and per file that claims a case its imports.
type Claims struct {
	By      map[string][]string
	Imports map[string][]string
}

var reClaim = regexp.MustCompile(`^Contract:\s+(.+)$`)

// ScanClaims reads every Go test file under dir (a path from the root of the repository). It parses the files and
// builds nothing. A claim is a line "Contract: <id> [<id> ...]" in the doc comment of a test function.
func ScanClaims(r Reader, dir string) (Claims, error) {
	c := Claims{By: map[string][]string{}, Imports: map[string][]string{}}
	err := walk(r, dir, func(p string, src []byte) error {
		f, err := parser.ParseFile(token.NewFileSet(), p, src, parser.ParseComments)
		if err != nil {
			return err
		}
		claimed := false
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Doc == nil || !strings.HasPrefix(fn.Name.Name, "Test") {
				continue
			}
			for _, l := range strings.Split(fn.Doc.Text(), "\n") {
				m := reClaim.FindStringSubmatch(strings.TrimSpace(l))
				if m == nil {
					continue
				}
				for _, id := range strings.Fields(m[1]) {
					c.By[id] = append(c.By[id], p+":"+fn.Name.Name)
					claimed = true
				}
			}
		}
		if claimed {
			for _, im := range f.Imports {
				v, _ := strconv.Unquote(im.Path.Value)
				c.Imports[p] = append(c.Imports[p], v)
			}
		}
		return nil
	})
	return c, err
}

// walk calls fn for each Go test file under dir, in sorted order; it skips testdata.
func walk(r Reader, dir string, fn func(p string, src []byte) error) error {
	names, err := r.List(dir)
	if errors.Is(err, sio.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, n := range names {
		p := dir + "/" + n
		switch {
		case strings.HasSuffix(n, "_test.go"):
			src, err := r.Read(p)
			if err != nil {
				return err
			}
			if err := fn(p, src); err != nil {
				return err
			}
		case n == "testdata" || strings.HasPrefix(n, ".") || strings.Contains(n, "."):
		default:
			if _, err := r.List(p); err != nil {
				continue // a file, not a folder
			}
			if err := walk(r, p, fn); err != nil {
				return err
			}
		}
	}
	return nil
}

// Status gives the state of each case: claimed once passes, not claimed is pending, claimed twice is an error,
// and a reliance no example meets is an error. The always-on checks are no cases.
func Status(cs []Case, c Claims) []Result {
	var out []Result
	for _, x := range cs {
		if x.Always || x.ID == "" {
			continue
		}
		by := c.By[x.ID]
		switch {
		case x.Unmet != "":
			out = append(out, Result{x.ID, Error, x.Unmet})
		case len(by) == 0:
			out = append(out, Result{x.ID, Pending, "not built yet: no Go test claims " + x.ID + " (" + x.Text + ")"})
		case len(by) > 1:
			out = append(out, Result{x.ID, Error, fmt.Sprintf("%s is claimed %d times: %s", x.ID, len(by), strings.Join(by, ", "))})
		default:
			out = append(out, Result{x.ID, Pass, "claimed by " + by[0]})
		}
	}
	return out
}

// Unknown gives a fault for each claimed id that names no case.
func Unknown(cs []Case, c Claims) []string {
	ids := map[string]bool{}
	for _, x := range cs {
		ids[x.ID] = true
	}
	var out []string
	for id, by := range c.By {
		if !ids[id] {
			out = append(out, fmt.Sprintf("%s claims %s, which is no contract case", strings.Join(by, ", "), id))
		}
	}
	sort.Strings(out)
	return out
}

// Hub is the package of the real hub; a contract test uses the test hub (se/internal/testkit/hubkit).
const Hub = "se/internal/hub"

// Elements gives the Go package of each instance of the wiring that has one: se/internal/<instance>. The instance
// hub (HUB1.9) is the daemon itself: ImportFaults checks the real hub by its own rule.
func Elements(s Source) map[string]string {
	out := map[string]string{}
	for _, i := range s.Wiring.Instances() {
		if "se/internal/"+i == Hub {
			continue
		}
		out[i] = "se/internal/" + i
	}
	return out
}

// ImportFaults gives a fault for each import of a claiming test file that is another element's package or the
// real hub: a contract test runs against stand-ins of the other elements (Q11.b).
func ImportFaults(c Claims, elems map[string]string) []string {
	var files []string
	for f := range c.Imports {
		files = append(files, f)
	}
	sort.Strings(files)
	var out []string
	for _, f := range files {
		own := "se/" + f[:strings.LastIndex(f, "/")]
		for _, im := range c.Imports[f] {
			if im == Hub {
				out = append(out, fmt.Sprintf("%s imports %q, the real hub; a contract test uses se/internal/testkit/hubkit", f, im))
				continue
			}
			for inst, pkg := range elems {
				if (im == pkg || strings.HasPrefix(im, pkg+"/")) && own != pkg && !strings.HasPrefix(own, pkg+"/") {
					out = append(out, fmt.Sprintf("%s imports %q, the package of the element %s; a contract test uses stand-ins", f, im, inst))
				}
			}
		}
	}
	return out
}
