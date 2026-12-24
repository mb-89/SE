package checks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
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
	templatesDir  = "templates/" // the templates of the steps' outputs (C15)
	modulesPath   = "modules.yaml"
	modulesFormat = "modules/1"
)

// Modules reads `modules.yaml` (ST1.9): `format`, then `module:`, a list of modules in order. No file, or one that does
// not read, gives sio.NotChecked: the project named no modules, and that is not the same as a project with none. Other tools
// have a modules.yaml too: a file that reads and has neither key is theirs, and SE's own is missing.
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
		if otherModules(b) {
			return nil, sio.NotChecked{Input: "SE's list of the modules (" + modulesPath + " is of another tool)",
				Remedy: "nothing to do while the project has no modules of SE; the rules can be switched off (/se:cfg set rule.<id>.level off --project --why <why>)"}
		}
		return nil, not
	}
	return file.Module, nil
}

// otherModules says whether b is the modules.yaml of another tool: it reads, and has neither key of SE's list.
func otherModules(b []byte) bool {
	var top any
	err := yaml.Unmarshal(b, &top)
	keys, _ := top.(map[string]any)
	return err == nil && top != nil && keys["format"] == nil && keys["module"] == nil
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
	facetOf   = regexp.MustCompile(`^(.*\d)\.?([a-z])$`) // a facet of an item: F31.a
	commentAt = regexp.MustCompile(`(?m)^\s*(?://|#|--|/?\*)\s*((?i:traces|serves)):\s*(.+?)\s*(?:\*/)?\s*$`)
)

// item is the front matter of a Markdown item (C30): id, kind, state, template, and what it traces to (`traces` or `serves`, D2).
type item struct {
	id, kind, state, template string
	traces                    []string
}

// itemOf reads the front matter of a Markdown file; false when it is no item (vc.ItemID).
func itemOf(b []byte) (item, bool) {
	var it item
	for k, v := range vc.FrontKeys(b) {
		switch k {
		case "id":
			it.id = v
		case "kind":
			it.kind = v
		case "state":
			it.state = v
		case "template":
			it.template = v
		case "traces", "serves":
			it.traces = append(it.traces, wstate.List(v)...)
		}
	}
	return it, vc.ItemID(b) != ""
}

// ids splits a list of ids: "R1, R2" or "R1 R2", quotes taken off.
func ids(s string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		out = append(out, strings.Trim(f, `"'`))
	}
	return out
}

// untraced is chk-028 (C30): an item, code file or test that traces to nothing. A story is the top of the trace; a
// backlogged item is clipped from it (F53.b). A code file in a module's folder traces to its module: a module of
// modules.yaml, or an element with a manifest.
func untraced(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
	name, to := tracesOf(p, b)
	if name == "" || strings.HasPrefix(p, wstate.ChangesDir+"/") { // a change request says what it changes, or the step that it enters
		return nil
	}
	code := path.Ext(p) != ".md"
	inModule := func() bool { return t.inModule(p) }
	bare := func() []Finding { // no line of the code names an item
		if inModule() {
			return nil
		}
		doc, ok := t.shaped(p, b)
		if ok {
			return nil
		}
		if doc != "" {
			return []Finding{{Cause: p + " serves no requirement that a document names",
				Remedy: "name the file in " + doc + ", with what it does and the requirement it serves; or delete it; a script for once goes into .se/scratch/"}}
		}
		remedy := "name its folder in the code: of the module.yaml that owns it, or add the comment line serves: <id>"
		if len(t.modules("")) == 0 && len(t.elements()) == 0 {
			switch some, ok := t.anItem(string(errid.TraceNothing)); {
			case !ok:
				return nil
			case !some:
				remedy = t.firstItem()
			}
		}
		return []Finding{{Cause: p + " has no serves line", Remedy: remedy}}
	}
	if code && to == nil {
		return bare()
	}
	module := slices.ContainsFunc(t.modules(""), func(m Module) bool { return slices.Contains(to, m.Name) })
	if module && !slices.ContainsFunc(to, vc.ItemForm) {
		return nil
	}
	switch one, ok := t.holds(string(errid.TraceNothing), traceIDs(to)); {
	case !ok:
		return nil
	case one || module:
		return t.unknown(p, to)
	}
	if code && len(comments(b, "traces")) == 0 && inModule() { // it names a use of a contract, and its module is its trace
		return nil
	}
	if code {
		read := t.document
		if _, ok := t.shaped(p, b); ok || slices.ContainsFunc(to, func(id string) bool { return wstate.Defines(t.outputs(), id, read) }) {
			return t.unknown(p, to) // R1 of docs/need.md: a line in a document, and no item of its own
		}
	}
	if code && !slices.ContainsFunc(to, vc.ItemForm) { // words that are no trace: serves: static files
		return bare()
	}
	cause, remedy := name+" traces to nothing", "name an existing item in its traces; an item with nothing above it is a story: write kind: story"
	if code {
		cause, remedy = name+" serves nothing", "name an existing item in its comment line serves: <id>, or write the first one: "+storyPage
	}
	if len(to) > 0 {
		cause += " (no item " + strings.Join(to, ", ") + ")"
	}
	return []Finding{{Cause: cause, Remedy: remedy}}
}

// firstItem gives the remedy of the code of a project with no item: a line in the document of the process that defines its
// items, else a page.
func (t *checkRun) firstItem() string {
	for _, h := range t.outputs() {
		for _, n := range h.Names {
			if strings.HasSuffix(n.From, "/") { // the items of the full process are pages
				continue
			}
			return noItem + "a line - " + n.Prefix + "1: <what it must do> in " + n.From + "; then name it in the code with the comment line serves: " + n.Prefix + "1"
		}
	}
	return noItem + storyPage + "; then name it in the code with the comment line serves: S1, or name the folder in the code: of a module.yaml"
}

// inModule says whether a module of the project holds the file p: it is the trace of its files.
func (t *checkRun) inModule(p string) bool {
	_, in := ModuleOf(append(t.modules(""), t.elements()...), p)
	return in
}

// noItemHas is in the cause of chk-028 for a file that serves something, and names what nobody has beside it.
const noItemHas = ", and no item has the ID"

// unknown is the part of chk-028 for a file that serves something: the IDs of its line to that no item has (gone). An ID is
// silent while the project holds none of its kind, for nothing tells then that it is wrong.
func (t *checkRun) unknown(p string, to []string) []Finding {
	var out []string
	for _, id := range t.gone(to) {
		t.rests.Kinds = append(t.rests.Kinds, items.Letters(id))
		if t.kinds[items.Letters(id)] {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	word := " traces to "
	if path.Ext(p) != ".md" {
		word = " serves "
	}
	s := ""
	if len(out) > 1 {
		s = "s"
	}
	list := strings.Join(out, ", ")
	return []Finding{{Cause: p + ":" + word + list + noItemHas + s + " " + list,
		Remedy: "write the ID of the item it serves; or drop the link"}}
}

// wholeIDs gives for each of to that is a part of an item (R1.b) the ID of the item, and of its first part, which says
// whether the item has parts.
func wholeIDs(to []string) []string {
	var out []string
	for _, id := range to {
		if m := facetOf.FindStringSubmatch(id); m != nil {
			out = append(out, m[1], m[1]+".a")
		}
	}
	return out
}

// shaped says whether a document of the process traces the code file p (wstate.Traced), and where it can be named.
func (t *checkRun) shaped(p string, b []byte) (doc string, ok bool) {
	return wstate.Traced(t.outputs(), p, string(b), t.document)
}

// document gives the text of a document that the findings of the file in work rest on; "" for one that is not there.
func (t *checkRun) document(p string) string {
	t.rests.Links, t.rests.Texts = append(t.rests.Links, p), append(t.rests.Texts, p)
	text, _ := t.read(p)
	return string(text)
}

// tracesOf gives the name of the item or the code file p and what it traces to; a name of "" when p needs no trace. A
// code file with no serves line has none (nil).
func tracesOf(p string, b []byte) (name string, to []string) {
	if path.Ext(p) == ".md" {
		it, ok := itemOf(b)
		if !ok || it.kind == "story" || it.state == "backlogged" || items.IsRaid(it.template) { // a risk serves nothing
			return "", nil
		}
		return it.id, it.traces
	}
	lines := comments(b, "serves", "traces")
	if len(lines) == 0 {
		return p, nil
	}
	to = []string{}
	for _, l := range lines {
		to = append(to, ids(l)...)
	}
	return p, to
}

// traceIDs gives the IDs that make a trace to one of to good: each itself, and a facet in its form with a dot, as the
// text of its item gives it (F31a is F31.a).
func traceIDs(to []string) []string {
	out := slices.Clone(to)
	for _, id := range to {
		if m := facetOf.FindStringSubmatch(id); m != nil {
			out = append(out, m[1]+"."+m[2])
		}
	}
	return out
}

// comments gives the values of the comment lines `<key>: ...` of a code file, in any letter case. The word that SE's
// messages use is serves; traces counts as well.
func comments(b []byte, keys ...string) []string {
	low := bytes.ToLower(b) // most files name none, and the pattern below is slow
	if !slices.ContainsFunc(keys, func(k string) bool { return bytes.Contains(low, []byte(k)) }) {
		return nil
	}
	var out []string
	for _, m := range commentAt.FindAllSubmatch(b, -1) {
		if slices.Contains(keys, strings.ToLower(string(m[1]))) {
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

// isModel says whether p is a file of the project's own process model.
func isModel(p string) bool { return path.Dir(p)+"/" == state.ModelPath && path.Ext(p) == ".cue" }

// modelFault is prc-002: the place at which the process model does not load. The other rules check all the same.
func modelFault(_ sio.IO, t *checkRun, p string, _ []byte) []Finding {
	if t.steps(); t.fault.Path != p && (t.fault.Path == "" || isModel(t.fault.Path)) { // a fault of no one file stands at each
		return nil
	}
	return []Finding{{Line: t.fault.Line, Cause: t.fault.Cause, Remedy: t.fault.Remedy}}
}

// templateGap is chk-032 (C05, F8): each heading of the step's template that an output of the step lacks, in an
// SE project. The template is `templates/<template>.md` as the process model names it for the step (C15).
func templateGap(x sio.IO, t *checkRun, p string, b []byte) []Finding {
	if !t.se() {
		return nil
	}
	s, ok := state.Owner(t.steps(), p)
	if !ok || s.Template == "" {
		return nil
	}
	tp := templatesDir + s.Template + ".md"
	template, err := x.Files.Read(tp)
	if err != nil {
		if !errors.Is(err, sio.ErrNotFound) {
			t.miss(string(errid.StepHeading), err)
		}
		return nil
	}
	var out []Finding
	for _, h := range headings(template) {
		if !slices.Contains(headings(b), h) {
			out = append(out, Finding{Cause: fmt.Sprintf("heading %q of %s is missing", h, tp),
				Remedy: "add the heading " + h + " to " + p})
		}
	}
	return out
}

// blockUse is chk-033 (C17, F38): each line of a code file with an entry of another module's block list.
func blockUse(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
	ms := t.modules(string(errid.ModuleBlock))
	own, _ := ModuleOf(ms, p)
	var out []Finding
	for _, m := range ms {
		for _, e := range m.Blocks {
			if m.Name == own.Name || e == "" {
				continue
			}
			for line, at := 0, 0; ; {
				i := bytes.Index(b[at:], []byte(e))
				if i < 0 {
					break
				}
				at += i + len(e)
				if n := bytes.Count(b[:at-len(e)], []byte("\n")) + 1; n > line {
					line = n
				} else {
					continue // the same line holds it twice
				}
				out = append(out, Finding{Line: line, Cause: "holds " + e + " of " + m.Name + "'s block list",
					Remedy: "call the module " + m.Name + " instead"})
			}
		}
	}
	return out
}

// staleSuite is chk-036 (C17, F39): a file of an I/O module whose code and contract changed since its suite last
// passed against the real module (E7 keeps that pass).
func staleSuite(x sio.IO, t *checkRun, p string, _ []byte) []Finding {
	m, ok := ModuleOf(t.modules(string(errid.TestRealOld)), p)
	if !ok || !m.IO {
		return nil
	}
	t.rests.Suite = m.Name
	stale, asked := t.stale[m.Name]
	if !asked {
		args, _ := json.Marshal(map[string]string{"module": m.Name, "folder": m.Folder})
		v, err := api.Call(x, "E7.io_stale", args)
		t.miss(string(errid.TestRealOld), err)
		stale = v == true
		if err == nil { // else the next file of the module tells it too
			t.stale[m.Name] = stale
		}
	}
	if !stale {
		return nil
	}
	return []Finding{{Cause: "module " + m.Name + " changed since its suite last passed against the real module",
		Remedy: "run " + m.Suite + " against the real module"}}
}

// untested is chk-035 (C17, F39): each contract use and error of the project's contracts that no test names in a
// comment line `serves: <C..>.u<n>`.
func untested(_ sio.IO, t *checkRun, _ string, b []byte) []Finding {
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
