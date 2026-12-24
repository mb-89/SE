package index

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

	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/std"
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
				out = append(out, items.NewFinding(items.RuleFrozenEdited, items.RuleFrozenEdited+"@"+dir, dir,
					"a file in "+dir+" is not as SE wrote it; the folder is not used",
					"the kept version of a template does not change", "restore "+dir+" from Git"))
			}
		}
		var f msg.Finding
		move := "set template: " + v.Now + " in " + e.Path + " to move it"
		switch v.State {
		case sedoc.VersionOld:
			f = items.NewFinding(items.RuleTemplateOld, items.RuleTemplateOld+"@"+e.Path, e.Path, e.Path+" is on "+ref+"; the template is now "+v.Now,
				"a person moves an item to the new version of its template", move)
			f.Severity = "warning"
		case sedoc.VersionMissing:
			f = items.NewFinding(items.RuleTemplateVersionMissing, items.RuleTemplateVersionMissing+"@"+e.Path, e.Path,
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
			c = checkedItem{key: key, fs: items.CheckItem(r.docs, e, t, err)}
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
			f := items.Unreadable(p, e.Problem)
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
				id := items.RuleLinkAmbiguous + "@" + p + "#" + t // CK1.1, checks.ID
				byID[id] = items.NewFinding(items.RuleLinkAmbiguous, id, p,
					"link [["+t+"]] names more than one item: "+strings.Join(files, ", "),
					"every link names exactly one item",
					"write the link with the folder, for example [["+strings.TrimSuffix(files[0], ".md")+"]]")
				continue
			}
			id := items.RuleLinkMissing + "@" + p + "#" + t // CK1.1, checks.ID
			byID[id] = items.NewFinding(items.RuleLinkMissing, id, p, "link [["+t+"]] names no item",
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
