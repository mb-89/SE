package index

// This file gives the Items element's own findings (IT1.5, F31.e): a wiki link that reaches no item, a link by a
// file name that several files have, front matter that is not YAML, and what the template of each item says (PS2.2, PS2.3). It
// holds the one writer of findings/items. What the text of one item says is in items.Check.

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/std"
)

const settingsName = "settings/effective"

// Reporter is the one writer of findings/items. It writes nothing before the first Index: until then the hub gives the
// default, unknown. Its calls are safe at the same time.
type Reporter struct {
	port sio.HubPort
	docs *sedoc.Service // the templates of the documents, and their kept versions (SET1.4, PS2.3)

	mu      sync.Mutex
	found   []msg.Finding          // of the last Index
	unseen  []msg.Finding          // that the files are not watched; empty while they are
	last    string                 // what the last write wrote, as JSON; "" before the first write
	cache   map[string]checkedItem // the template findings by path; a restart loses it (C8)
	n       int                    // the writes so far, for the tests
	checked int                    // the items checked so far, for the tests
}

// checkedItem is the template check of one item: its key (the file's hash and the template's version) and its
// findings.
type checkedItem struct {
	key string
	fs  []msg.Finding
}

// NewReporter gives the writer of findings/items on the port of the instance items. Each report checks every item that names a
// template through the gate of the documents (sedoc.Service), against the templates of se-std and those of the project (SET1.5):
// tree has these, and the kept versions of the templates (PS2.3). An item is checked again only when its file or its template
// changed.
func NewReporter(p sio.HubPort, tree sio.Files) *Reporter {
	r := &Reporter{port: p, docs: &sedoc.Service{Std: std.FS, Files: tree}, cache: map[string]checkedItem{}}
	_, _ = p.Watch(settingsName, func(sio.Value) { // the person sets a level: the findings follow
		r.mu.Lock()
		defer r.mu.Unlock()
		if len(r.found)+len(r.unseen) > 0 {
			_ = r.write()
		}
	})
	return r
}

// Index reports the findings of the index x: it writes them when they changed. A failed write is written again at the next
// Index.
func (r *Reporter) Index(x *Index) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	all := x.All()
	r.found = slices.Concat(x.Findings(), r.versionFindings(all), r.templateFindings(all))
	return r.write()
}

// Unwatched reports why the system does not tell of each change of the files, so that each answer reads all changes again; nil:
// it tells again. Before the first Index it writes nothing.
func (r *Reporter) Unwatched(why error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.unseen = nil
	if why != nil {
		remedy := "do what the cause says"
		if u, ok := errors.AsType[*sio.Unwatched](why); ok {
			remedy = u.Remedy
		}
		f := items.Finding(errid.ItemsUnwatched, "", "", why.Error()+"; so each answer reads all changes of the project again, and is slower",
			"the system tells SE of each file that changes", remedy)
		f.Severity = "warning"
		r.unseen = []msg.Finding{f}
	}
	if r.last == "" {
		return nil
	}
	return r.write()
}

// mostFindings is how many bytes of findings a write takes: the hub carries 8 MB in one message, and it adds its stamps to each.
const mostFindings = 4 << 20

// bounded gives as many of ms as a write takes, and their JSON. Where some are left out, one finding more says so: the
// items must not go without an index because their findings are too many.
func bounded(ms []msg.Message) ([]msg.Message, []byte, error) {
	size, all := 0, len(ms)
	for i, m := range ms {
		b, err := json.Marshal(m)
		if err != nil {
			return nil, nil, err
		}
		if size += len(b) + 1; size > mostFindings {
			f := items.Finding(errid.ItemsTooMany, "", "", fmt.Sprintf("the items have %d findings, and SE shows the first %d", all, i),
				"the findings of the items fit into one message", "repair those that are shown; the others come then")
			f.Severity = "warning"
			ms = append(ms[:i:i], &f)
			break
		}
	}
	b, err := json.Marshal(ms)
	return ms, b, err
}

// write writes the findings, sorted by id, at the levels that the person set, when that changed. The caller holds r.mu.
func (r *Reporter) write() error {
	levels, _ := r.port.Read(settingsName) // not to be read: the levels as they were found
	fs := api.Leveled(slices.Concat(r.found, r.unseen), levels)
	slices.SortStableFunc(fs, func(a, b msg.Finding) int { return strings.Compare(a.ID, b.ID) })
	fs = slices.CompactFunc(fs, func(a, b msg.Finding) bool { return a.ID == b.ID })
	ms := make([]msg.Message, 0, len(fs))
	for i := range fs {
		ms = append(ms, &fs[i])
	}
	ms, b, err := bounded(ms)
	if err != nil || r.last == string(b) {
		return err
	}
	if err := r.port.Write(items.FindingsName, ms...); err != nil {
		return err
	}
	r.last = string(b)
	r.n++
	return nil
}

// templatesRestOn says whether the findings on the templates rest on the file p: it holds the versions of the project's
// modules, or it is a template of the project or a kept version of one.
func templatesRestOn(p string) bool {
	return p == sio.ProjectFile || strings.HasPrefix(p, sedoc.FrozenDir+"/") || strings.HasPrefix(p, sedoc.ProjectDir+"/")
}

// versionFindings gives the items whose template has another version now, and the kept versions that somebody edited
// (PS2.3).
func (r *Reporter) versionFindings(all []Entry) (out []msg.Finding) {
	asked := map[string]sedoc.Version{}
	for _, e := range all {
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
				out = append(out, items.Finding(errid.TemplatesFrozenEdited, dir, dir,
					"a file in "+dir+" is not as SE wrote it; the folder is not used",
					"the kept version of a template does not change", "restore "+dir+" from Git"))
			}
		}
		var f msg.Finding
		move := "set template: " + v.Now + " in " + e.Path + " to move it"
		switch v.State {
		case sedoc.VersionOld:
			f = items.Finding(errid.ItemsTemplateOld, e.Path, e.Path, e.Path+" is on "+ref+"; the template is now "+v.Now,
				"a person moves an item to the new version of its template", move)
			f.Severity = "warning"
		case sedoc.VersionMissing:
			f = items.Finding(errid.ItemsTemplateVersionMissing, e.Path, e.Path,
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
func (r *Reporter) templateFindings(all []Entry) (out []msg.Finding) {
	own := r.docs.Own() // a changed template of the project counts from this report on
	seen := map[string]bool{}
	for _, e := range all {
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
			c = checkedItem{key: key, fs: items.Check(r.docs, e, t, err)}
			r.cache[e.Path] = c
		}
		out = append(out, c.fs...)
	}
	maps.DeleteFunc(r.cache, func(p string, _ checkedItem) bool { return !seen[p] })
	return out
}

// ofATool says whether p is in a folder that a tool keeps for itself, such as .claude or .github. The tool reads the front
// matter there by its own rule.
func ofATool(p string) bool { return strings.HasPrefix(p, ".") && strings.Contains(p, "/") }

// Findings gives the findings of the index, computed once per change of it: an unreadable front matter, and each link target
// of an item that reaches no item (missing or ambiguous). Two links to one target in one item give one ID.
func (x *Index) Findings() []msg.Finding {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return x.now.findings()
}

func (x *Index) indexFindings() (out []msg.Finding) {
	for _, p := range x.now.paths() {
		e := x.entries[p]
		if e.Problem != "" && !ofATool(p) {
			out = append(out, items.Unreadable(*e))
		}
		x.valueFindings(p, e, func(f msg.Finding) { out = append(out, f) })
		for _, t := range e.Links {
			name := linkName(t)
			if name == "" || x.resolve(t) != "" {
				continue
			}
			if files := x.byName[strings.TrimSuffix(name, ".md")]; len(files) > 1 {
				out = append(out, items.Finding(errid.ItemsLinkAmbiguous, p+"#"+t, p,
					"link [["+t+"]] names more than one item: "+strings.Join(files, ", "), "every link names exactly one item",
					"write the link with the folder, for example [["+strings.TrimSuffix(files[0], ".md")+"]]"))
			} else {
				out = append(out, items.Finding(errid.ItemsLinkMissing, p+"#"+t, p, "link [["+t+"]] names no item",
					"every link names an existing item", "fix the link or add "+name))
			}
		}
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
