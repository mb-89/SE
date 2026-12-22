package checks

import (
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/state"
)

// Module is one module of `modules.yaml` (C17, modules/1): its folder, whether it is an I/O module, its contract
// suite, and its block list (texts that only code in its folder may hold).
type Module struct {
	Name   string   `yaml:"name"`
	Folder string   `yaml:"folder"`
	Suite  string   `yaml:"suite"`
	IO     bool     `yaml:"io"`
	Blocks []string `yaml:"blocks"`
}

const (
	modulesPath   = "modules.yaml"
	modulesFormat = "modules/1"
)

// Modules reads `modules.yaml` (ST1.9): `format`, then `module:`, a list of modules in order. No file, or one that does
// not read, gives sio.NotChecked: the project named no modules, and that is not the same as a project with none.
func Modules(f sio.Files) ([]Module, error) {
	not := sio.NotChecked{Input: modulesPath, Remedy: "list the project's modules in " + modulesPath + " (format: " + modulesFormat + ")"}
	b, err := f.Read(modulesPath)
	if err != nil {
		not.Err = err
		return nil, not
	}
	var file struct {
		Format string   `yaml:"format"`
		Module []Module `yaml:"module"`
	}
	if not.Err = api.YAML(modulesPath, modulesFormat, b, &file); not.Err != nil {
		return nil, not
	}
	return file.Module, nil
}

// ModuleOf gives the module whose folder holds p.
func ModuleOf(ms []Module, p string) (Module, bool) {
	for _, m := range ms {
		if strings.HasPrefix(p, strings.TrimSuffix(m.Folder, "/")+"/") {
			return m, true
		}
	}
	return Module{}, false
}

// planted says whether p is test data (a testdata/ folder): its text and its faults are planted for a test, so no rule
// of the project's own files reads it, and an ID in it is no item.
func planted(p string) bool { return slices.Contains(strings.Split(path.Dir(p), "/"), "testdata") }

// isCode: a source file of a language (the trace and block-list rules read it).
func isCode(p string) bool {
	return slices.Contains([]string{".go", ".py", ".js", ".jsx", ".ts", ".tsx", ".rs", ".java", ".kt", ".c", ".h",
		".cpp", ".cs", ".rb", ".swift", ".php"}, path.Ext(p))
}

var (
	rowID     = regexp.MustCompile(`^\s*\|\s*([A-Z][A-Za-z]*(?:-[A-Z]*)?\d+(?:\.\d+)*[a-z]?)\s*\|`)
	idColumn  = regexp.MustCompile(`(?i)^\s*\|[\s*]*ID[\s*]*\|`)
	sectionID = regexp.MustCompile(`^#+ ([A-Z]+-[A-Z]*\d+(?:\.\d+)*[a-z]?)(?:[ \t:]|$)`)
	facetOf   = regexp.MustCompile(`^(.*\d)\.?([a-z])$`)          // a facet of an item: F31.a
	facetText = regexp.MustCompile(`(?:^|[^\w'’])([a-z])[.:)]\s`) // where the item's text names it: "a. Merge: ..."
	commentAt = regexp.MustCompile(`(?m)^\s*(?://|#|--|/?\*)\s*(traces|serves):\s*(.+?)\s*(?:\*/)?$`)
)

// item is the front matter of a Markdown item (C30): id, kind, state, and what it traces to (`traces` or `serves`, D2).
type item struct {
	id, kind, state string
	traces          []string
}

// itemOf reads the front matter of a Markdown file; false when it names no id.
func itemOf(b []byte) (item, bool) {
	s, ok := strings.CutPrefix(string(b), "---\n")
	if !ok {
		return item{}, false
	}
	s, _, ok = strings.Cut(s, "\n---")
	var it item
	for _, l := range strings.Split(s, "\n") {
		k, v, _ := strings.Cut(l, ":")
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "id":
			it.id = v
		case "kind":
			it.kind = v
		case "state":
			it.state = v
		case "traces", "serves":
			it.traces = append(it.traces, state.List(v)...)
		}
	}
	return it, ok && it.id != ""
}

// partIDs gives the items that a page defines beside its own, with their facets: each row of a table whose first column
// is headed ID (| F31 | ...), and each section that starts with an ID of two parts (### DEC-U81 ...). Another row or
// heading only mentions an item, or is no item ("## Q4 results"), and an example in a code fence defines none.
func partIDs(b []byte) []string {
	var out []string
	lines, _ := proseLines(b)
	section, inTable, defines := "", false, false
	for _, l := range lines {
		id := section
		if tableRow.MatchString(l) {
			if !inTable {
				inTable, defines = true, idColumn.MatchString(l)
			}
			if m := rowID.FindStringSubmatch(l); m != nil && defines {
				id = m[1]
				out = append(out, id)
			}
		} else {
			inTable = false
			if headingLine.MatchString(l) {
				section, id = "", ""
				if m := sectionID.FindStringSubmatch(l); m != nil {
					section, id = m[1], m[1]
					out = append(out, id)
				}
			}
		}
		if id != "" {
			out = append(out, facets(id, l)...)
		}
	}
	return out
}

// facets gives the facets of the item id that its text names: "F31.a" for "a. Design: ...".
func facets(id, text string) []string {
	var out []string
	for _, m := range facetText.FindAllStringSubmatch(text, -1) {
		out = append(out, id+"."+m[1])
	}
	return out
}

// ids splits a list of ids: "R1, R2" or "R1 R2", quotes taken off.
func ids(s string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		out = append(out, strings.Trim(f, `"'`))
	}
	return out
}

// untraced is trc-001 (C30): an item, code file or test that traces to nothing. A story is the top of the trace; a
// backlogged item is clipped from it (F53.b). A code file in a module's folder traces to its module: a module of
// modules.yaml, or an element with a manifest.
func untraced(x sio.IO, t *treeIndex, p string, b []byte) []Finding {
	name, to := p, []string(nil)
	if path.Ext(p) == ".md" {
		it, ok := itemOf(b)
		if !ok || it.kind == "story" || it.state == "backlogged" {
			return nil
		}
		name, to = it.id, it.traces
	} else {
		lines := comments(b, "traces")
		if len(lines) == 0 {
			if _, in := ModuleOf(append(t.modules(""), t.elements()...), p); in {
				return nil
			}
			return []Finding{{Cause: p + " has no traces line", Remedy: "name its folder in the code: of the module.yaml that owns it, or add the comment line traces: <id>"}}
		}
		for _, l := range lines {
			to = append(to, ids(l)...)
		}
	}
	ks := t.known()
	if len(to) > 0 && t.treeErr != nil {
		return nil // with no tree, nobody knows whether the item exists
	}
	if slices.ContainsFunc(to, func(id string) bool {
		m := facetOf.FindStringSubmatch(id)
		return ks[id] || m != nil && ks[m[1]+"."+m[2]]
	}) {
		return nil
	}
	cause := name + " traces to nothing"
	if len(to) > 0 {
		cause += " (no item " + strings.Join(to, ", ") + ")"
	}
	return []Finding{{Cause: cause, Remedy: "name an existing item in its traces"}}
}

// comments gives the values of the comment lines `<key>: ...` of a code file.
func comments(b []byte, key string) []string {
	var out []string
	for _, m := range commentAt.FindAllSubmatch(b, -1) {
		if string(m[1]) == key {
			out = append(out, string(m[2]))
		}
	}
	return out
}

// headings gives the heading lines of a Markdown text.
func headings(b []byte) []string {
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

// templateGap is tpl-001 (C05, F8): each heading of the step's template that an output of the step lacks, in an
// SE project. The template is `templates/<template>.md` as the process model names it for the step (C15).
func templateGap(x sio.IO, _ *treeIndex, p string, b []byte) []Finding {
	if state.Mode(x) != "SE" {
		return nil
	}
	model, err := state.Model(x.Files)
	if err != nil {
		return nil
	}
	s, ok := state.Owner(model, p)
	if !ok || s.Template == "" {
		return nil
	}
	tp := "templates/" + s.Template + ".md"
	t, err := x.Files.Read(tp)
	if err != nil {
		return nil
	}
	var out []Finding
	for _, h := range headings(t) {
		if !slices.Contains(headings(b), h) {
			out = append(out, Finding{Cause: fmt.Sprintf("heading %q of %s is missing", h, tp),
				Remedy: "add the heading " + h + " to " + p})
		}
	}
	return out
}

// blockUse is mod-001 (C17, F38): an entry of another module's block list in a code file.
func blockUse(_ sio.IO, t *treeIndex, p string, b []byte) []Finding {
	ms := t.modules("mod-001")
	own, _ := ModuleOf(ms, p)
	var out []Finding
	for _, m := range ms {
		for _, e := range m.Blocks {
			if m.Name != own.Name && strings.Contains(string(b), e) {
				out = append(out, Finding{Line: lineOf(b, e), Cause: "holds " + e + " of " + m.Name + "'s block list",
					Remedy: "call the module " + m.Name + " instead"})
			}
		}
	}
	return out
}

// staleSuite is tst-003 (C17, F39): a file of an I/O module whose code and contract changed since its suite last
// passed against the real module (E7 keeps that pass).
func staleSuite(x sio.IO, t *treeIndex, p string, _ []byte) []Finding {
	m, ok := ModuleOf(t.modules("tst-003"), p)
	if !ok || !m.IO {
		return nil
	}
	args, _ := json.Marshal(map[string]string{"module": m.Name, "folder": m.Folder})
	stale, err := api.Call(x, "E7.io_stale", args)
	t.miss("tst-003", err)
	if stale != true {
		return nil
	}
	return []Finding{{Cause: "module " + m.Name + " changed since its suite last passed against the real module",
		Remedy: "run " + m.Suite + " against the real module"}}
}

// untested is tst-002 (C17, F39): each contract use and error of the project's contracts that no test names in a
// comment line `serves: <C..>.u<n>`.
func untested(_ sio.IO, t *treeIndex, _ string, b []byte) []Finding {
	var doc struct {
		Contracts map[string]struct{ Uses, Errors []string } `json:"contracts"`
	}
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	served := t.serves()
	var out []Finding
	for _, id := range slices.Sorted(maps.Keys(doc.Contracts)) {
		c := doc.Contracts[id]
		for _, l := range []struct {
			kind string
			n    int
		}{{"u", len(c.Uses)}, {"e", len(c.Errors)}} {
			for n := 1; n <= l.n; n++ {
				if u := fmt.Sprintf("%s.%s%d", id, l.kind, n); !served[u] {
					out = append(out, Finding{Line: lineOf(b, `"`+id+`"`), Cause: u + " has no test",
						Remedy: "add a test with the comment line serves: " + u})
				}
			}
		}
	}
	return out
}
