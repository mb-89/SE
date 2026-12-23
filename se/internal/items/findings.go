package items

// This file gives the Items element's own findings (IT1.5, F31.e): a wiki link that reaches no item, a link by a
// file name that several files have, and front matter that is not YAML. It holds the one writer of findings/items,
// which also writes the put findings of IT1.3.
//
// The findings are msg.Finding, the hub's message. CK1.1 (one finding shape) is to give every check one way to
// build them; until then this file builds them itself (finding).

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/templates"
	"se/std"
)

// The rules of the index findings. Each has the severity error.
const (
	RuleLinkMissing   = string(errid.ItemsLinkMissing)
	RuleLinkAmbiguous = string(errid.ItemsLinkAmbiguous)
	RuleUnreadable    = string(errid.ItemsUnreadable)
)

// The rules of the template check (PS2.2). Each has the severity error.
const (
	RuleFieldValue      = string(errid.ItemsFieldValue)
	RuleFieldUnknown    = string(errid.ItemsFieldUnknown)
	RuleFieldMissing    = string(errid.ItemsFieldMissing)
	RuleTemplateUnknown = string(errid.ItemsTemplateUnknown)
)

// The rules of the versions of the templates (PS2.3, F44.b).
const (
	RuleTemplateOld            = string(errid.ItemsTemplateOld) // a warning
	RuleTemplateVersionMissing = string(errid.ItemsTemplateVersionMissing)
	RuleFrozenEdited           = string(errid.TemplatesFrozenEdited)
)

// The parts of findings/items: the links and front matter of the index (IT1.5), the template check of each item
// (PS2.2), and the version of its template (PS2.3).
const (
	partIndex    = "index"
	partTemplate = "template"
	partVersion  = "version"
)

// stateFindings is the key of the index findings in Index.State.
const stateFindings = "items: findings"

// Reporter is the one writer of findings/items. It holds the findings in parts and writes their union, sorted by
// id, when the union changed (templates.Union). Its calls are safe at the same time.
type Reporter struct {
	*templates.Union

	tmu     sync.Mutex             // the template check: one at a time
	set     *templates.Set         // the templates; nil: no template check
	cache   map[string]checkedItem // the template findings by path; a restart loses it (C8)
	checked int                    // the items checked so far, for the tests
	docs    *sedoc.Service         // the templates of the documents, and their kept versions (SET1.4, PS2.3)
}

// checkedItem is the template check of one item: its key (the file's hash and the template's version) and its
// findings.
type checkedItem struct {
	key string
	fs  []msg.Finding
}

// Templates gives the reporter the template set of the workspace, loaded by the module from the template files the
// hub pushes (PS2.1 Cache). With a set, each report checks every item that names a template; with nil, none. An item
// is checked again only when its file or its template's version changed.
func (r *Reporter) Templates(set *templates.Set) {
	r.tmu.Lock()
	r.set = set
	r.tmu.Unlock()
}

// NewReporter gives the writer of findings/items on the port of the instance items. It writes nothing until the
// first Set: the hub gives the default, unknown, until then.
func NewReporter(p sio.HubPort) *Reporter {
	return &Reporter{Union: templates.NewUnion(p, FindingsName), docs: &sedoc.Service{Std: std.FS}}
}

// Tree gives the reporter the files of the project: the kept versions of the templates are there (PS2.3).
func (r *Reporter) Tree(f sio.Files) {
	r.tmu.Lock()
	r.docs = &sedoc.Service{Std: std.FS, Files: f}
	r.tmu.Unlock()
}

// Index reports the findings of the index x. They are computed once per change of the index (Index.State).
func (r *Reporter) Index(x *Index) error {
	fs := x.State(stateFindings, func() any { return IndexFindings(x) }).([]msg.Finding)
	if err := r.Set(partIndex, fs); err != nil {
		return err
	}
	if err := r.Set(partVersion, r.versionFindings(x)); err != nil {
		return err
	}
	return r.Set(partTemplate, r.templateFindings(x))
}

// versionsRestOn says whether the version findings rest on the file p: it holds the versions of the project's modules, or
// it is a kept version of a template.
func versionsRestOn(p string) bool {
	return p == sio.ProjectFile || strings.HasPrefix(p, sedoc.FrozenDir+"/")
}

// versionFindings gives the items whose template has another version now, and the kept versions that somebody edited
// (PS2.3).
func (r *Reporter) versionFindings(x *Index) []msg.Finding {
	r.tmu.Lock()
	defer r.tmu.Unlock()
	var out []msg.Finding
	asked := map[string]sedoc.Version{}
	for _, e := range x.All() {
		ref, line := e.Template, e.Lines["template"]
		if head, ok := e.Fields["se"].(map[string]any); ok && ref == "" { // the head of a document (sedoc.ReadHome)
			ref, _ = head["template"].(string)
			line = e.Lines["se"]
		}
		if !strings.Contains(ref, "@") {
			continue
		}
		v, ok := asked[ref]
		if !ok {
			v = r.docs.Standing(ref)
			asked[ref] = v
			for _, dir := range v.Edited {
				out = append(out, finding(RuleFrozenEdited, RuleFrozenEdited+"@"+dir, dir,
					"a file in "+dir+" is not as SE wrote it; the folder is not used",
					"the kept version of a template does not change", "restore "+dir+" from Git"))
			}
		}
		var f msg.Finding
		move := "set template: " + v.Now + " in " + e.Path + " to move it"
		switch v.State {
		case sedoc.VersionOld:
			f = finding(RuleTemplateOld, RuleTemplateOld+"@"+e.Path, e.Path, e.Path+" is on "+ref+"; the template is now "+v.Now,
				"a person moves an item to the new version of its template", move)
			f.Severity = "warning"
		case sedoc.VersionMissing:
			f = finding(RuleTemplateVersionMissing, RuleTemplateVersionMissing+"@"+e.Path, e.Path,
				e.Path+" is on "+ref+", which neither SE nor "+sedoc.FrozenDir+" has; the template is now "+v.Now,
				"SE has the version of the template that an item names", move)
		default:
			continue
		}
		f.Line = line
		out = append(out, f)
	}
	return out
}

// templateFindings checks each item of x that names a template against it (PS2.2): one finding per bad field, or
// one for a template the set does not have. A file without `template:` or with unreadable front matter is not
// checked.
func (r *Reporter) templateFindings(x *Index) []msg.Finding {
	r.tmu.Lock()
	defer r.tmu.Unlock()
	if r.set == nil {
		r.cache = nil
		return nil
	}
	if r.cache == nil {
		r.cache = map[string]checkedItem{}
	}
	var out []msg.Finding
	seen := map[string]bool{}
	for _, e := range x.All() {
		if e.Template == "" || e.Problem != "" {
			continue
		}
		seen[e.Path] = true
		name := templates.NameOf(e.Template)
		t := r.set.Get(name)
		key := e.Hash + "|"
		if t != nil {
			key += t.Version
		}
		c, ok := r.cache[e.Path]
		if !ok || c.key != key {
			r.checked++
			c = checkedItem{key: key, fs: checkItem(r.docs, e, name, t)}
			r.cache[e.Path] = c
		}
		out = append(out, c.fs...)
	}
	for p := range r.cache {
		if !seen[p] {
			delete(r.cache, p)
		}
	}
	return out
}

// TextRules are the rules of CheckText: what one text says of itself.
func TextRules() []string {
	return []string{RuleUnreadable, RuleTemplateUnknown, RuleFieldValue, RuleFieldUnknown, RuleFieldMissing, RuleFacet}
}

// CheckText gives the findings of one item from its text alone, for an editor whose text is not saved yet (CK6.1): front
// matter that is no YAML, and what the template check of the Reporter finds with the set. With no set no template check
// runs, as in the Reporter. docs are the templates of the documents of the project; nil: those that SE brings.
func CheckText(p string, text []byte, set *templates.Set, docs *sedoc.Service) []msg.Finding {
	e := parse(p, text)
	if e.Problem != "" {
		return []msg.Finding{unreadable(p, e.Problem)}
	}
	if set == nil || e.Template == "" {
		return nil
	}
	if docs == nil {
		docs = &sedoc.Service{Std: std.FS}
	}
	name := templates.NameOf(e.Template)
	return checkItem(docs, e, name, set.Get(name))
}

// Choices gives the values that the template ref of an item lists for the field at the path, from the template that CheckText
// checks the item against (CK6.2). ok is false when it lists none, or when there is no such template.
func Choices(ref string, path []string, set *templates.Set, docs *sedoc.Service) (templates.Choices, bool) {
	name := templates.NameOf(ref)
	if t := set.Get(name); t != nil {
		return templates.ChoicesOf(t.Value, path)
	}
	if docs == nil || !strings.HasPrefix(name, sedoc.Module+"/") {
		return templates.Choices{}, false
	}
	return docs.Choices(strings.TrimSpace(ref), path)
}

// unreadable is the finding of front matter that cannot be read.
func unreadable(p, problem string) msg.Finding {
	return finding(RuleUnreadable, RuleUnreadable+"@"+p, p, "the front matter of "+p+" is not YAML: "+problem,
		"the front matter of every item is YAML", "fix the front matter of "+p)
}

// checkItem gives the template findings of one entry; t is nil for a template the set does not have.
func checkItem(docs *sedoc.Service, e Entry, name string, t *templates.Template) []msg.Finding {
	if t == nil && strings.HasPrefix(name, sedoc.Module+"/") {
		return gateFindings(docs, e)
	}
	if t == nil {
		f := finding(RuleTemplateUnknown, RuleTemplateUnknown+"@"+e.Path, e.Path,
			"the template "+name+" of "+e.Path+" is not in the project's templates",
			"every item names a template that the project has",
			"fix template: in "+e.Path+", or add the template "+name)
		f.Line = e.Lines["template"]
		return []msg.Finding{f}
	}
	line := func(field string) int {
		top, _, _ := strings.Cut(field, ".")
		if top == "body" {
			return e.BodyLine
		}
		return e.Lines[top]
	}
	return append(templates.Findings(e.Path, t.Name, templates.Check(t, templates.ItemOf(t, e.Fields, e.Body)), line), facetFindings(e)...)
}

// Report makes the server write the findings of the index through r after each put.
func (s *Server) Report(r *Reporter) {
	s.mu.Lock()
	s.rep = r
	s.mu.Unlock()
}

// finding builds one finding of the index (Q5: cause, expectation, remedy, link).
func finding(rule, id, p, cause, expectation, remedy string) msg.Finding {
	return msg.Finding{ID: id, Rule: rule, Severity: "error", Path: p, Cause: cause, Expectation: expectation,
		Remedy: remedy, Link: "se help " + rule}
}

// ofATool says whether p is in a folder that a tool keeps for itself, such as .claude or .github. The tool reads the front
// matter there by its own rule.
func ofATool(p string) bool { return strings.HasPrefix(p, ".") && strings.Contains(p, "/") }

// IndexFindings gives the findings of the index, sorted by id: an unreadable front matter, and each link target
// of an item that reaches no item (missing or ambiguous). Two links to one target in one item give one finding.
func IndexFindings(x *Index) []msg.Finding {
	x.mu.RLock()
	defer x.mu.RUnlock()
	byID := map[string]msg.Finding{}
	for p, e := range x.entries {
		if e.Problem != "" && !ofATool(p) {
			f := unreadable(p, e.Problem)
			byID[f.ID] = f
		}
		x.valueFindings(p, e, byID)
		for _, t := range e.Links {
			if x.resolve(t) != "" {
				continue
			}
			name := linkName(t)
			if name == "" {
				continue
			}
			if len(x.byName[strings.TrimSuffix(name, ".md")]) > 1 {
				files := x.byName[strings.TrimSuffix(name, ".md")]
				id := RuleLinkAmbiguous + "@" + p + "#" + t // CK1.1, checks.ID
				byID[id] = finding(RuleLinkAmbiguous, id, p,
					"link [["+t+"]] names more than one item: "+strings.Join(files, ", "),
					"every link names exactly one item",
					"write the link with the folder, for example [["+strings.TrimSuffix(files[0], ".md")+"]]")
				continue
			}
			id := RuleLinkMissing + "@" + p + "#" + t // CK1.1, checks.ID
			byID[id] = finding(RuleLinkMissing, id, p, "link [["+t+"]] names no item",
				"every link names an existing item", "fix the link or add "+name)
		}
	}
	out := make([]msg.Finding, 0, len(byID))
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		out = append(out, byID[id])
	}
	return out
}

// linkName gives the name a link target looks up: without its anchor or alias, and without / at the ends.
func linkName(target string) string {
	name := target
	if i := strings.IndexAny(name, "#|"); i >= 0 {
		name = name[:i]
	}
	return strings.Trim(strings.TrimSpace(name), "/")
}

// checks gives the number of items the template check has checked so far.
func (r *Reporter) checks() int {
	r.tmu.Lock()
	defer r.tmu.Unlock()
	return r.checked
}

// gateFindings gives the findings of an item that names a template of se-std: the errors of the write gate's check
// mode (sedoc.CheckOnly, SET1.4 W4), in the rules of the other template findings. A body, if the file has one, is the
// field "body" as parts.
func gateFindings(g *sedoc.Service, e Entry) []msg.Finding {
	if g.Standing(e.Template).State == sedoc.VersionMissing {
		return nil // versionFindings says it
	}
	inst := map[string]any{}
	maps.Copy(inst, e.Fields)
	if strings.TrimSpace(e.Body) != "" {
		inst["body"] = sedoc.Parts(e.Body)
	}
	errs, err := g.CheckOnly(e.Template, inst)
	if err != nil {
		f := finding(RuleTemplateUnknown, RuleTemplateUnknown+"@"+e.Path, e.Path,
			"the template "+e.Template+" of "+e.Path+" cannot be used: "+err.Error(),
			"every item names a template that the project has", "fix template: in "+e.Path)
		f.Line = e.Lines["template"]
		return []msg.Finding{f}
	}
	kinds := map[string]string{sedoc.RuleValue: RuleFieldValue, sedoc.RuleUnknown: RuleFieldUnknown,
		sedoc.RuleMissing: RuleFieldMissing}
	var out []msg.Finding
	for _, er := range errs {
		field := strings.ReplaceAll(strings.TrimPrefix(er.Path, "/"), "/", ".")
		rule := kinds[er.Rule]
		top, _, _ := strings.Cut(field, ".")
		line := e.Lines[top]
		if top == "body" {
			line = e.BodyLine
		}
		f := finding(rule, rule+"@"+e.Path+"#"+strings.ReplaceAll(field, " ", "-"), e.Path,
			field+" is "+er.Observed+"; the template "+e.Template+" allows "+er.Allowed,
			"each field has a value that its template allows", er.Remedy)
		f.Line = line
		f.Severity = "error"
		out = append(out, f)
	}
	return out
}
