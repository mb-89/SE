package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/state"
)

// Module is one module of `modules.toml` (C17, modules/1): its folder, whether it is an I/O module, its contract
// suite, and its block list (texts that only code in its folder may hold).
type Module struct {
	Name, Folder, Suite string
	IO                  bool
	Blocks              []string
}

const (
	modulesPath   = "modules.toml"
	modulesFormat = "modules/1"
)

// Modules reads `modules.toml`: a format line, then one [[module]] table per module, each `key = value` on one
// line. No file: no modules.
func Modules(f sio.Files) ([]Module, error) { return modules(f.Read) }

// modulesIn reads `modules.toml` of a view.
func modulesIn(v View) ([]Module, error) { return modules(v.Read) }

// modules reads `modules.toml` through read.
func modules(read func(p string) ([]byte, error)) ([]Module, error) {
	b, err := read(modulesPath)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Module
	format := ""
	for i, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if l == "[[module]]" {
			out = append(out, Module{})
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		bad := api.Unreadable{Path: modulesPath, Format: modulesFormat, Cause: fmt.Sprintf("line %d: %q", i+1, l)}
		if !ok || len(out) == 0 && k != "format" {
			return nil, bad
		}
		if len(out) == 0 {
			if format, err = strconv.Unquote(v); err != nil {
				return nil, bad
			}
			if err := api.Format(modulesPath, format, modulesFormat); err != nil {
				return nil, err
			}
			continue
		}
		m := &out[len(out)-1]
		switch k {
		case "name":
			m.Name, err = strconv.Unquote(v)
		case "folder":
			m.Folder, err = strconv.Unquote(v)
		case "suite":
			m.Suite, err = strconv.Unquote(v)
		case "io":
			m.IO, err = strconv.ParseBool(v)
		case "blocks":
			m.Blocks, err = state.StringArray(v)
		default:
			err = errors.New("unknown key")
		}
		if err != nil {
			return nil, bad
		}
	}
	if format == "" {
		return nil, api.Format(modulesPath, "", modulesFormat)
	}
	return out, nil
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

// isCode: a source file of a language (the trace and block-list rules read it).
func isCode(p string) bool {
	return slices.Contains([]string{".go", ".py", ".js", ".jsx", ".ts", ".tsx", ".rs", ".java", ".kt", ".c", ".h",
		".cpp", ".cs", ".rb", ".swift", ".php"}, path.Ext(p))
}

var (
	commentAt = regexp.MustCompile(`(?m)^\s*(?://|#|--|/?\*)\s*(traces|serves):\s*(.+?)\s*(?:\*/)?$`)
)

// item is the front matter of a Markdown item (C30): id, kind, traces.
type item struct {
	id, kind string
	traces   []string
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
		case "traces":
			it.traces = ids(strings.Trim(v, "[]"))
		}
	}
	return it, ok && it.id != ""
}

// ids splits a list of ids: "R1, R2" or "R1 R2", quotes taken off.
func ids(s string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		out = append(out, strings.Trim(f, `"'`))
	}
	return out
}

// known gives the ids of the tree's items and the names of its modules: what a trace can name.
func known(v View) map[string]bool {
	out := map[string]bool{}
	tree, _ := v.Paths()
	for _, p := range tree {
		if path.Ext(p) == ".md" {
			if b, err := v.Read(p); err == nil {
				if it, ok := itemOf(b); ok {
					out[it.id] = true
				}
			}
		}
	}
	ms, _ := modulesIn(v)
	for _, m := range ms {
		out[m.Name] = true
	}
	return out
}

// untraced is trc-001 (C30): an item, code file or test that traces to nothing. A story is the top of the trace; a
// code file in a module's folder traces to its module.
func untraced(c Ctx, d Doc) []Hit {
	name, to := d.Path, []string(nil)
	if path.Ext(d.Path) == ".md" {
		it, ok := itemOf(d.Data)
		if !ok || it.kind == "story" {
			return nil
		}
		name, to = it.id, it.traces
	} else {
		lines := comments(d.Data, "traces")
		if len(lines) == 0 {
			ms, _ := modulesIn(c.View)
			if _, in := ModuleOf(ms, d.Path); in {
				return nil
			}
			return []Hit{{Cause: d.Path + " has no traces line", Remedy: "add the comment line traces: <id> naming what it implements"}}
		}
		for _, l := range lines {
			to = append(to, ids(l)...)
		}
	}
	ks := known(c.View)
	if slices.ContainsFunc(to, func(id string) bool { return ks[id] }) {
		return nil
	}
	cause := name + " traces to nothing"
	if len(to) > 0 {
		cause += " (no item " + strings.Join(to, ", ") + ")"
	}
	return []Hit{{Cause: cause, Remedy: "name an existing item in its traces"}}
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

// templateGap is tpl-001 (C05, F8): each heading of the step's template that an output of the step lacks. The
// template is `templates/<template>.md` as the process model names it for the step (C15).
func templateGap(c Ctx, d Doc) []Hit {
	model, err := state.Model(viewFiles{c.View})
	if err != nil {
		return nil
	}
	s, ok := state.Owner(model, d.Path)
	if !ok || s.Template == "" {
		return nil
	}
	tp := "templates/" + s.Template + ".md"
	t, err := c.View.Read(tp)
	if err != nil {
		return nil
	}
	var out []Hit
	for _, h := range headings(t) {
		if !slices.Contains(headings(d.Data), h) {
			out = append(out, Hit{Part: slug(h), Cause: fmt.Sprintf("heading %q of %s is missing", h, tp),
				Remedy: "add the heading " + h + " to " + d.Path})
		}
	}
	return out
}

// slug gives a part of an id from a text: its words joined by -, in lower case.
func slug(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !('a' <= r && r <= 'z' || '0' <= r && r <= '9')
	}), "-")
}

// blockUse is mod-001 (C17, F38): an entry of another module's block list in a code file.
func blockUse(c Ctx, d Doc) []Hit {
	ms, _ := modulesIn(c.View)
	own, _ := ModuleOf(ms, d.Path)
	var out []Hit
	for _, m := range ms {
		for _, e := range m.Blocks {
			if m.Name != own.Name && strings.Contains(string(d.Data), e) {
				out = append(out, Hit{Line: lineOf(d.Data, e), Cause: "holds " + e + " of " + m.Name + "'s block list",
					Remedy: "call the module " + m.Name + " instead"})
			}
		}
	}
	return out
}

// staleSuite is tst-003 (C17, F39): a file of an I/O module whose suite has not passed against the real module
// since the module changed. Who keeps the results tells (c.Stale); when no one can tell, the rule gives nothing.
func staleSuite(c Ctx, d Doc) []Hit {
	ms, _ := modulesIn(c.View)
	m, ok := ModuleOf(ms, d.Path)
	if !ok || !m.IO || c.Stale == nil {
		return nil
	}
	if stale, known := c.Stale(m); !known || !stale {
		return nil
	}
	return []Hit{{Cause: "module " + m.Name + " changed since its suite last passed against the real module",
		Remedy: "run " + m.Suite + " against the real module"}}
}

// untested is tst-002 (C17, F39): each contract use and error of the project's contracts that no test names in a
// comment line `serves: <C..>.u<n>`.
func untested(c Ctx, d Doc) []Hit {
	var doc struct {
		Contracts map[string]struct{ Uses, Errors []string } `json:"contracts"`
	}
	if json.Unmarshal(d.Data, &doc) != nil {
		return nil
	}
	served := map[string]bool{}
	tree, _ := c.View.Paths()
	for _, p := range tree {
		if !isCode(p) {
			continue
		}
		if b, err := c.View.Read(p); err == nil {
			for _, l := range comments(b, "serves") {
				for _, id := range ids(l) {
					served[id] = true
				}
			}
		}
	}
	var out []Hit
	for _, id := range slices.Sorted(maps.Keys(doc.Contracts)) {
		ct := doc.Contracts[id]
		for _, l := range []struct {
			kind string
			n    int
		}{{"u", len(ct.Uses)}, {"e", len(ct.Errors)}} {
			for n := 1; n <= l.n; n++ {
				if u := fmt.Sprintf("%s.%s%d", id, l.kind, n); !served[u] {
					out = append(out, Hit{Line: lineOf(d.Data, `"`+id+`"`), Part: u, Cause: u + " has no test",
						Remedy: "add a test with the comment line serves: " + u})
				}
			}
		}
	}
	return out
}
