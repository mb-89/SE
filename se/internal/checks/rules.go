package checks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

const templatesDir = "templates/" // the templates of the steps' outputs (C15)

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

// untraced is chk-028 (C30): an item, code file or test that traces to nothing. A story is the top of the trace; a
// backlogged item is clipped from it (F53.b). A code file in a module's folder traces to its module: a module of
// modules.yaml, or an element with a manifest.
func untraced(_ sio.IO, t *checkRun, p string, b []byte) []store.Finding {
	name, to := tracesOf(p, b)
	if name == "" {
		return nil
	}
	code := path.Ext(p) != ".md"
	inModule := func() bool { return t.inModule(p) }
	bare := func() []store.Finding { // no line of the code names an item
		if inModule() {
			return nil
		}
		doc, ok := t.Shaped(p, b)
		if ok {
			return nil
		}
		if doc != "" {
			return []store.Finding{{Cause: p + " serves no requirement that a document names",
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
		return []store.Finding{{Cause: p + " has no serves line", Remedy: remedy}}
	}
	if code && to == nil {
		return bare()
	}
	module := slices.ContainsFunc(t.modules(""), func(m trace.Module) bool { return slices.Contains(to, m.Name) })
	if module && !slices.ContainsFunc(to, vc.ItemForm) {
		return nil
	}
	switch one, ok := t.holds(string(errid.TraceNothing), trace.TraceIDs(to)); {
	case !ok:
		return nil
	case one || module:
		return t.unknown(p, to)
	}
	if code && len(trace.Comments(b, "traces")) == 0 && inModule() { // it names a use of a contract, and its module is its trace
		return nil
	}
	if code {
		read := t.Document
		if _, ok := t.Shaped(p, b); ok || slices.ContainsFunc(to, func(id string) bool { return wstate.Defines(t.Outputs(), id, read) }) {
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
	return []store.Finding{{Cause: cause, Remedy: remedy}}
}

// firstItem gives the remedy of the code of a project with no item: a line in the document of the process that defines its
// items, else a page.
func (t *checkRun) firstItem() string {
	for _, h := range t.Outputs() {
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
	_, in := trace.ModuleOf(append(t.modules(""), t.elements()...), p)
	return in
}

// unknown is the part of chk-028 for a file that serves something: the IDs of its line to that no item has (gone). An ID is
// silent while the project holds none of its kind, for nothing tells then that it is wrong.
func (t *checkRun) unknown(p string, to []string) []store.Finding {
	var out []string
	for _, id := range t.Gone(to) {
		t.Rests.Kinds = append(t.Rests.Kinds, items.Letters(id))
		if t.Kinds[items.Letters(id)] {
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
	return []store.Finding{{Cause: p + ":" + word + list + trace.NoItemHas + s + " " + list,
		Remedy: "write the ID of the item it serves; or drop the link"}}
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
	lines := trace.Comments(b, "serves", "traces")
	if len(lines) == 0 {
		return p, nil
	}
	to = []string{}
	for _, l := range lines {
		to = append(to, trace.IDs(l)...)
	}
	return p, to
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
func modelFault(_ sio.IO, t *checkRun, p string, _ []byte) []store.Finding {
	if t.Steps(); t.Fault.Path != p && (t.Fault.Path == "" || isModel(t.Fault.Path)) { // a fault of no one file stands at each
		return nil
	}
	return []store.Finding{{Line: t.Fault.Line, Cause: t.Fault.Cause, Remedy: t.Fault.Remedy}}
}

// templateGap is chk-032 (C05, F8): each heading of the step's template that an output of the step lacks, in an
// SE project. The template is `templates/<template>.md` as the process model names it for the step (C15).
func templateGap(x sio.IO, t *checkRun, p string, b []byte) []store.Finding {
	if !t.IsSE() {
		return nil
	}
	s, ok := state.Owner(t.Steps(), p)
	if !ok || s.Template == "" {
		return nil
	}
	tp := templatesDir + s.Template + ".md"
	template, err := x.Files.Read(tp)
	if err != nil {
		if !errors.Is(err, sio.ErrNotFound) {
			t.Miss(string(errid.StepHeading), err)
		}
		return nil
	}
	var out []store.Finding
	for _, h := range headings(template) {
		if !slices.Contains(headings(b), h) {
			out = append(out, store.Finding{Cause: fmt.Sprintf("heading %q of %s is missing", h, tp),
				Remedy: "add the heading " + h + " to " + p})
		}
	}
	return out
}

// blockUse is chk-033 (C17, F38): each line of a code file with an entry of another module's block list.
func blockUse(_ sio.IO, t *checkRun, p string, b []byte) []store.Finding {
	ms := t.modules(string(errid.ModuleBlock))
	own, _ := trace.ModuleOf(ms, p)
	var out []store.Finding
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
				out = append(out, store.Finding{Line: line, Cause: "holds " + e + " of " + m.Name + "'s block list",
					Remedy: "call the module " + m.Name + " instead"})
			}
		}
	}
	return out
}

// staleSuite is chk-036 (C17, F39): a file of an I/O module whose code and contract changed since its suite last
// passed against the real module (E7 keeps that pass).
func staleSuite(x sio.IO, t *checkRun, p string, _ []byte) []store.Finding {
	m, ok := trace.ModuleOf(t.modules(string(errid.TestRealOld)), p)
	if !ok || !m.IO {
		return nil
	}
	t.Rests.Suite = m.Name
	stale, asked := t.stale[m.Name]
	if !asked {
		args, _ := json.Marshal(map[string]string{"module": m.Name, "folder": m.Folder})
		v, err := api.Call(x, "E7.io_stale", args)
		t.Miss(string(errid.TestRealOld), err)
		stale = v == true
		if err == nil { // else the next file of the module tells it too
			t.stale[m.Name] = stale
		}
	}
	if !stale {
		return nil
	}
	return []store.Finding{{Cause: "module " + m.Name + " changed since its suite last passed against the real module",
		Remedy: "run " + m.Suite + " against the real module"}}
}

// untested is chk-035 (C17, F39): each contract use and error of the project's contracts that no test names in a
// comment line `serves: <C..>.u<n>`.
func untested(_ sio.IO, t *checkRun, _ string, b []byte) []store.Finding {
	var doc struct {
		Contracts map[string]struct{ Uses, Errors []string } `json:"contracts"`
	}
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	served := t.serves()
	var out []store.Finding
	for _, id := range slices.Sorted(maps.Keys(doc.Contracts)) {
		c := doc.Contracts[id]
		for _, l := range []struct {
			kind string
			n    int
		}{{"u", len(c.Uses)}, {"e", len(c.Errors)}} {
			for n := 1; n <= l.n; n++ {
				if u := fmt.Sprintf("%s.%s%d", id, l.kind, n); !served[u] {
					out = append(out, store.Finding{Line: trace.LineOf(b, `"`+id+`"`), Cause: u + " has no test",
						Remedy: "add a test with the comment line serves: " + u})
				}
			}
		}
	}
	return out
}
