package items

// This file gives the Items element's own findings (IT1.5, F31.e): a wiki link that reaches no item, a link by a
// file name that several files have, and front matter that is not YAML. It holds the one writer of findings/items,
// which also writes the put findings of IT1.3.
//
// The findings are msg.Finding, the hub's message. CK1.1 (one finding shape) is to give every check one way to
// build them; until then this file builds them itself (finding).

import (
	"errors"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve/spelling"
	"se/internal/sedoc"
	"se/std"
)

// The rules of the index findings. Each has the severity error.
const (
	RuleLinkMissing   = string(errid.ItemsLinkMissing)
	RuleLinkAmbiguous = string(errid.ItemsLinkAmbiguous)
	RuleUnreadable    = string(errid.ItemsUnreadable)
	RuleTooMany       = string(errid.ItemsTooMany) // a warning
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
// id, when the union changed (union). Its calls are safe at the same time.
type Reporter struct {
	*union

	tmu     sync.Mutex             // the template check: one at a time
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

// NewReporter gives the writer of findings/items on the port of the instance items. It writes nothing until the
// first Set: the hub gives the default, unknown, until then. Each report checks every item that names a
// template through the gate of the documents (sedoc.Service), against the templates of se-std and those of the project (SET1.5).
// An item is checked again only when its file or its template changed.
func NewReporter(p sio.HubPort) *Reporter {
	return &Reporter{union: newUnion(p), docs: &sedoc.Service{Std: std.FS}}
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

// templatesRestOn says whether the findings on the templates rest on the file p: it holds the versions of the project's
// modules, or it is a template of the project or a kept version of one.
func templatesRestOn(p string) bool {
	return p == sio.ProjectFile || strings.HasPrefix(p, sedoc.FrozenDir+"/") || strings.HasPrefix(p, sedoc.ProjectDir+"/")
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
// one for a template that there is not. A file without `template:` or with unreadable front matter is not
// checked.
func (r *Reporter) templateFindings(x *Index) []msg.Finding {
	r.tmu.Lock()
	defer r.tmu.Unlock()
	if r.cache == nil {
		r.cache = map[string]checkedItem{}
	}
	var out []msg.Finding
	own := r.docs.Own() // a changed template of the project counts from this report on
	seen := map[string]bool{}
	for _, e := range x.All() {
		if e.Template == "" || e.Problem != "" {
			continue
		}
		seen[e.Path] = true
		t, err := r.docs.ItemTemplate(e.Template)
		key := e.Hash + "|" + own
		if t != nil {
			key += "|" + t.Ref()
		}
		c, ok := r.cache[e.Path]
		if !ok || c.key != key {
			r.checked++
			c = checkedItem{key: key, fs: checkItem(r.docs, e, t, err)}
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
	return []string{RuleUnreadable, RuleTemplateUnknown, RuleFieldValue, RuleFieldUnknown, RuleFieldMissing, RuleFacet, RuleEntry}
}

// CheckText gives the findings of one item from its text alone, for an editor whose text is not saved yet (CK6.1): front
// matter that is no YAML, what the template check of the Reporter finds with the templates that docs has, and what is wrong in an
// entry of the RAID register.
func CheckText(p string, text []byte, docs *sedoc.Service) []msg.Finding {
	e := parse(p, text)
	if e.Problem != "" {
		return []msg.Finding{unreadable(p, e.Problem)}
	}
	if e.Template == "" {
		return EntryFindings(p, text)
	}
	t, err := docs.ItemTemplate(e.Template)
	return append(EntryFindings(p, text), checkItem(docs, e, t, err)...)
}

// Wrong gives the findings of this module on the files changed, from the files themselves: what the Reporter keeps can be of a
// tree before. tree holds the files, and all names each of them. Test data that is wrong on purpose has none.
func Wrong(tree sio.Files, all, changed []string) ([]msg.Finding, error) {
	es := map[string]Entry{}
	for p := range markdownOf(slices.Concat(all, changed)) {
		es[p] = Entry{Path: p, ID: strings.TrimSuffix(path.Base(p), ".md")} // its name alone: a link can reach it
	}
	read := func(ps []string) error {
		for p := range markdownOf(ps) {
			b, err := tree.Read(p)
			if errors.Is(err, sio.ErrNotFound) {
				delete(es, p)
			} else if err != nil {
				return err
			} else {
				es[p] = parse(p, b)
			}
		}
		return nil
	}
	mine := slices.DeleteFunc(slices.Clone(changed), Planted)
	if err := read(mine); err != nil {
		return nil, err
	}
	index := func() *Index { return fromEntries(slices.Collect(maps.Values(es))) }
	of := func(fs []msg.Finding) []msg.Finding {
		return slices.DeleteFunc(fs, func(f msg.Finding) bool {
			return !slices.ContainsFunc(mine, func(p string) bool { return p == f.Path || strings.HasPrefix(p, f.Path+"/") })
		})
	}
	x := index()
	found := of(IndexFindings(x))
	if slices.ContainsFunc(found, func(f msg.Finding) bool { return f.Rule != RuleUnreadable }) { // the link can name the ID of another file
		if err := read(all); err != nil {
			return nil, err
		}
		found = of(IndexFindings(index()))
	}
	r := &Reporter{docs: &sedoc.Service{Std: std.FS, Files: tree}}
	return slices.Concat(found, of(r.versionFindings(x)), of(r.templateFindings(x))), nil
}

// unreadable is the finding of front matter that cannot be read.
func unreadable(p, problem string) msg.Finding {
	return finding(RuleUnreadable, RuleUnreadable+"@"+p, p, "the front matter of "+p+" is not YAML: "+problem,
		"the front matter of every item is YAML", "fix the front matter of "+p)
}

// meant gives the template that an item means with a name that no template has: one of SE or of the project that is a slip of the hand
// away; "" for none. Other tools have a field template too, with names of their own.
func meant(docs *sedoc.Service, ref string) string {
	name := strings.ToLower(nameOf(ref))
	most := 1
	if len(name) > 5 {
		most = 2
	}
	for _, n := range slices.Sorted(maps.Keys(docs.ItemTemplates())) {
		if spelling.Distance(name, n) <= most {
			return n
		}
	}
	return ""
}

// asMade gives the fields of e as the writer of a document takes them, without the marks that it adds itself, and whether e is a draft.
func asMade(t *sedoc.Template, e Entry) (fields map[string]any, draft bool) {
	fields = maps.Clone(e.Fields)
	draft = fields[sedoc.StateKey] == sedoc.Draft
	delete(fields, sedoc.StateKey)
	if !t.Has("template") {
		delete(fields, "template")
	}
	return fields, draft
}

// checkItem gives the template findings of one entry under its template t of docs, in the words of the findings on fields; err
// says why it has none.
func checkItem(docs *sedoc.Service, e Entry, t *sedoc.Template, err error) []msg.Finding {
	if err != nil {
		if docs.Standing(e.Template).State == sedoc.VersionMissing {
			return nil // versionFindings says it
		}
		name, near := nameOf(e.Template), meant(docs, e.Template)
		if errors.Is(err, sedoc.ErrNoTemplate) && near == "" && !strings.HasPrefix(e.Template, sedoc.Module+"/") {
			return nil // another tool's
		}
		f := finding(RuleTemplateUnknown, RuleTemplateUnknown+"@"+e.Path, e.Path,
			"the template "+name+" of "+e.Path+" is not in the project's templates",
			"every item names a template that the project has",
			"fix template: in "+e.Path+", or add the template "+name)
		if near != "" {
			f.Remedy = "write template: " + near + " in " + e.Path + ", or add the template " + name
		}
		if !errors.Is(err, sedoc.ErrNoTemplate) {
			f.Cause = "the template " + e.Template + " of " + e.Path + " cannot be used: " + err.Error()
		}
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
	if IsRaid(e.Template) {
		return nil // chk-116 says it, and stops a push
	}
	fields, draft := asMade(t, e)
	if !draft {
		return append(fieldFindings(e.Path, t.Def(), docs.CheckItem(t, fields, e.Body), line), facetFindings(e)...)
	}
	fs := fieldFindings(e.Path, t.Def(), docs.CheckDraft(t, fields, e.Body), line)
	for i := range fs {
		fs[i].Severity = "warning" // nobody waits for a draft
	}
	return fs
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
