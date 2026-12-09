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
func Modules(f sio.Files) ([]Module, error) {
	b, err := f.Read(modulesPath)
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
	mdLink    = regexp.MustCompile(`!?\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	commentAt = regexp.MustCompile(`(?m)^\s*(?://|#|--|/?\*)\s*(traces|serves):\s*(.+?)\s*(?:\*/)?$`)
)

// brokenLinks is doc-001: a relative Markdown link to a file that is not there (a web link, a mail link and an
// anchor in the same file are not read).
func brokenLinks(x sio.IO, p string, b []byte) []Finding {
	var out []Finding
	for _, m := range mdLink.FindAllSubmatch(b, -1) {
		target := string(m[1])
		file, _, _ := strings.Cut(target, "#")
		if file == "" || strings.Contains(file, ":") {
			continue
		}
		to := path.Join(path.Dir(p), file)
		if strings.HasPrefix(file, "/") {
			to = path.Clean(strings.TrimPrefix(file, "/"))
		}
		if _, err := x.Files.Read(to); errors.Is(err, sio.ErrNotFound) {
			out = append(out, Finding{Line: lineOf(b, string(m[0])), Cause: "link " + target + " does not resolve",
				Remedy: "link an existing document, or write " + to})
		}
	}
	return out
}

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
func known(x sio.IO) map[string]bool {
	out := map[string]bool{}
	tree, _ := Tree(x.Git)
	for _, p := range tree {
		if path.Ext(p) == ".md" {
			if b, err := x.Files.Read(p); err == nil {
				if it, ok := itemOf(b); ok {
					out[it.id] = true
				}
			}
		}
	}
	ms, _ := Modules(x.Files)
	for _, m := range ms {
		out[m.Name] = true
	}
	return out
}

// untraced is trc-001 (C30): an item, code file or test that traces to nothing. A story is the top of the trace; a
// code file in a module's folder traces to its module.
func untraced(x sio.IO, p string, b []byte) []Finding {
	name, to := p, []string(nil)
	if path.Ext(p) == ".md" {
		it, ok := itemOf(b)
		if !ok || it.kind == "story" {
			return nil
		}
		name, to = it.id, it.traces
	} else {
		lines := comments(b, "traces")
		if len(lines) == 0 {
			ms, _ := Modules(x.Files)
			if _, in := ModuleOf(ms, p); in {
				return nil
			}
			return []Finding{{Cause: p + " has no traces line", Remedy: "add the comment line traces: <id> naming what it implements"}}
		}
		for _, l := range lines {
			to = append(to, ids(l)...)
		}
	}
	ks := known(x)
	if slices.ContainsFunc(to, func(id string) bool { return ks[id] }) {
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
func templateGap(x sio.IO, p string, b []byte) []Finding {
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
func blockUse(x sio.IO, p string, b []byte) []Finding {
	ms, _ := Modules(x.Files)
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
func staleSuite(x sio.IO, p string, _ []byte) []Finding {
	ms, _ := Modules(x.Files)
	m, ok := ModuleOf(ms, p)
	if !ok || !m.IO {
		return nil
	}
	args, _ := json.Marshal(map[string]string{"module": m.Name, "folder": m.Folder})
	if stale, err := api.Call(x, "E7.io_stale", args); err != nil || stale != true {
		return nil
	}
	return []Finding{{Cause: "module " + m.Name + " changed since its suite last passed against the real module",
		Remedy: "run " + m.Suite + " against the real module"}}
}

// untested is tst-002 (C17, F39): each contract use and error of the project's contracts that no test names in a
// comment line `serves: <C..>.u<n>`.
func untested(x sio.IO, _ string, b []byte) []Finding {
	var doc struct {
		Contracts map[string]struct{ Uses, Errors []string } `json:"contracts"`
	}
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	served := map[string]bool{}
	tree, _ := Tree(x.Git)
	for _, p := range tree {
		if !isCode(p) {
			continue
		}
		if c, err := x.Files.Read(p); err == nil {
			for _, l := range comments(c, "serves") {
				for _, id := range ids(l) {
					served[id] = true
				}
			}
		}
	}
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
