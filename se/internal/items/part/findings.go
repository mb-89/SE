package part

// This file gives the Items element's own findings: a wiki link that reaches no item, a link by a file name that several
// files have, and front matter that is not YAML (IT1.5, F31.e); the fields of an item (PS2.2, F44.d); and the version of its
// template (PS2.3). It holds the one writer of findings/items. The gate of the documents finds what is wrong with a field
// (sedoc.Service.CheckItem, SET1.5).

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
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/std"
)

// The rules of the findings. Each has the severity error, but for the two warnings.
const (
	RuleLinkMissing            = string(errid.ItemsLinkMissing)
	RuleLinkAmbiguous          = string(errid.ItemsLinkAmbiguous)
	RuleUnreadable             = string(errid.ItemsUnreadable)
	RuleTooMany                = string(errid.ItemsTooMany) // a warning
	RuleFieldValue             = string(errid.ItemsFieldValue)
	RuleFieldUnknown           = string(errid.ItemsFieldUnknown)
	RuleFieldMissing           = string(errid.ItemsFieldMissing)
	RuleTemplateUnknown        = string(errid.ItemsTemplateUnknown)
	RuleTemplateOld            = string(errid.ItemsTemplateOld) // a warning
	RuleTemplateVersionMissing = string(errid.ItemsTemplateVersionMissing)
	RuleFrozenEdited           = string(errid.TemplatesFrozenEdited)
	// RuleFacet is the rule of the letters, the names and the texts of the facets of a requirement.
	RuleFacet = string(errid.ItemsFacet)
)

// FindingsName is the value that the element writes.
const FindingsName = "findings/items"

// Reporter is the one writer of findings/items. It writes the findings sorted by id, when they changed. It writes nothing before
// the first report: until then the hub gives the default, unknown. Its calls are safe at the same time.
type Reporter struct {
	port sio.HubPort

	tmu     sync.Mutex             // one report at a time
	cache   map[string]checkedItem // the template findings by path; a restart loses it (C8)
	checked int                    // the items checked so far, for the tests
	docs    *sedoc.Service         // the templates of the documents, and their kept versions (SET1.4, PS2.3)

	mu    sync.Mutex
	found []msg.Finding // of the last report
	last  string        // the last write, as JSON; "" before the first write
	n     int           // the writes so far, for the tests
}

// checkedItem is the template check of one item: its key (the file's hash and the template's version) and its
// findings.
type checkedItem struct {
	key string
	fs  []msg.Finding
}

// NewReporter gives the writer of findings/items on the port of the instance items. Each report checks every item that names a
// template through the gate of the documents (sedoc.Service), against the templates of se-std and those of the project (SET1.5).
// An item is checked again only when its file or its template changed.
func NewReporter(p sio.HubPort) *Reporter {
	r := &Reporter{port: p, cache: map[string]checkedItem{}, docs: &sedoc.Service{Std: std.FS}}
	_, _ = p.Watch(settings.Name, func(sio.Value) { // the person sets a level: the findings follow
		r.mu.Lock()
		defer r.mu.Unlock()
		if len(r.found) > 0 {
			_ = r.write()
		}
	})
	return r
}

// Tree gives the reporter the files of the project: the kept versions of the templates are there (PS2.3).
func (r *Reporter) Tree(f sio.Files) {
	r.tmu.Lock()
	r.docs = &sedoc.Service{Std: std.FS, Files: f}
	r.tmu.Unlock()
}

// Index reports the findings of the index x.
func (r *Reporter) Index(x *Index) error {
	r.tmu.Lock()
	defer r.tmu.Unlock()
	fs := slices.Concat(IndexFindings(x), r.templateFindings(x), r.versionFindings(x))
	r.mu.Lock()
	defer r.mu.Unlock()
	r.found = fs
	return r.write()
}

// write writes the findings of the last report, at the levels that the person set, when they changed. A failed write is written
// again at the next report.
func (r *Reporter) write() error {
	levels, _ := r.port.Read(settings.Name) // not to be read: the levels as they were found
	fs := api.Leveled(r.found, levels)
	slices.SortStableFunc(fs, func(a, b msg.Finding) int { return strings.Compare(a.ID, b.ID) })
	fs = slices.CompactFunc(fs, func(a, b msg.Finding) bool { return a.ID == b.ID })
	ms := make([]msg.Message, len(fs))
	for i := range fs {
		ms[i] = &fs[i]
	}
	ms, b, err := bounded(ms)
	if err != nil || r.last == string(b) {
		return err
	}
	if err := r.port.Write(FindingsName, ms...); err != nil {
		return err
	}
	r.last = string(b)
	r.n++
	return nil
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
			f := finding(RuleTooMany, "", "", fmt.Sprintf("the items have %d findings, and SE shows the first %d", all, i),
				"the findings of the items fit into one message", "repair those that are shown; the others come then")
			f.Severity = "warning"
			ms = append(ms[:i:i], &f)
			break
		}
	}
	b, err := json.Marshal(ms)
	return ms, b, err
}

// templatesRestOn says whether the findings on the templates rest on the file p: it holds the versions of the project's
// modules, or it is a template of the project or a kept version of one.
func templatesRestOn(p string) bool {
	return p == sio.ProjectFile || strings.HasPrefix(p, sedoc.FrozenDir+"/") || strings.HasPrefix(p, sedoc.ProjectDir+"/")
}

// versionFindings gives the items whose template has another version now, and the kept versions that somebody edited
// (PS2.3).
func (r *Reporter) versionFindings(x *Index) []msg.Finding {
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
				out = append(out, finding(RuleFrozenEdited, dir, dir, "a file in "+dir+" is not as SE wrote it; the folder is not used",
					"the kept version of a template does not change", "restore "+dir+" from Git"))
			}
		}
		f := finding(RuleTemplateOld, e.Path, e.Path, e.Path+" is on "+ref+"; the template is now "+v.Now,
			"a person moves an item to the new version of its template", "set template: "+v.Now+" in "+e.Path+" to move it")
		switch v.State {
		case sedoc.VersionOld:
			f.Severity = "warning"
		case sedoc.VersionMissing:
			f = finding(RuleTemplateVersionMissing, e.Path, e.Path,
				e.Path+" is on "+ref+", which neither SE nor "+sedoc.FrozenDir+" has; the template is now "+v.Now,
				"SE has the version of the template that an item names", f.Remedy)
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
	var out []msg.Finding
	own := r.docs.Own() // a changed template of the project counts from this report on
	was := r.cache
	r.cache = make(map[string]checkedItem, len(was))
	for _, e := range x.All() {
		if e.Template == "" || e.Problem != "" {
			continue
		}
		t, err := r.docs.ItemTemplate(e.Template)
		key := e.Hash + "|" + own
		if t != nil {
			key += "|" + t.Ref()
		}
		c, ok := was[e.Path]
		if !ok || c.key != key {
			r.checked++
			c = checkedItem{key: key, fs: checkItem(r.docs, e, t, err)}
		}
		r.cache[e.Path] = c
		out = append(out, c.fs...)
	}
	return out
}

// CheckText gives the findings of one item from its text alone, for an editor whose text is not saved yet (CK6.1): front
// matter that is no YAML, and what the template check of the Reporter finds with the templates that docs has. rules are those by
// which a text alone says what is wrong with it. That a template is unknown, the project says.
func CheckText(p string, text []byte, docs *sedoc.Service) (fs []msg.Finding, rules []string) {
	rules = []string{RuleUnreadable, RuleFieldValue, RuleFieldUnknown, RuleFieldMissing, RuleFacet}
	e := parse(p, text)
	switch {
	case e.Problem != "":
		return []msg.Finding{unreadable(p, e.Problem)}, rules
	case e.Template == "":
		return nil, rules
	}
	t, err := docs.ItemTemplate(e.Template)
	return checkItem(docs, e, t, err), rules
}

// unreadable is the finding of front matter that cannot be read.
func unreadable(p, problem string) msg.Finding {
	return finding(RuleUnreadable, p, p, "the front matter of "+p+" is not YAML: "+problem,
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
		if resolve.Distance(name, n) <= most {
			return n
		}
	}
	return ""
}

// nameOf gives the template name of a front matter reference: "requirement" or "requirement@708ee71f" give
// "requirement". The mark behind the "@" is of the old template versions and says nothing.
func nameOf(ref string) string {
	name, _, _ := strings.Cut(ref, "@")
	return strings.TrimSpace(name)
}

// fieldFinding turns an error that the gate gives for a field of the item at p into a finding (Q5).
func fieldFinding(p, template string, er sedoc.Error) msg.Finding {
	field := er.Field()
	rule, cause := RuleFieldValue, field+" is "+er.Observed+"; the template "+template+" allows "+er.Constraint
	expectation, remedy := "each field has a value that its template allows", "set "+field+" in "+p+" to a value that "+template+" allows: "+er.Constraint
	switch er.Rule {
	case sedoc.RuleUnknown:
		rule, cause = RuleFieldUnknown, "the template "+template+" has no field "+field
		expectation, remedy = "an item has only the fields of its template", "remove "+field+" from "+p+", or name a template that has it"
	case sedoc.RuleMissing:
		rule, cause = RuleFieldMissing, field+" is missing; the template "+template+" requires it"
		expectation, remedy = "an item has every field that its template requires", "add "+field+" to the front matter of "+p
		if sec, ok := strings.CutPrefix(field, "body.sections."); ok && !strings.Contains(sec, ".") {
			remedy = "add the section \"## " + sec + "\" to " + p
		}
	}
	return finding(rule, p+"#"+strings.ReplaceAll(field, " ", "-"), p, cause, expectation, remedy)
}

// checkItem gives the template findings of one entry under its template t of docs, in the words of the findings on fields; err
// says why it has none.
func checkItem(docs *sedoc.Service, e Entry, t *sedoc.Template, err error) []msg.Finding {
	if err != nil {
		name, near := nameOf(e.Template), meant(docs, e.Template)
		switch another := errors.Is(err, sedoc.ErrNoTemplate); {
		case docs.Standing(e.Template).State == sedoc.VersionMissing: // versionFindings says it
			return nil
		case another && near == "" && !strings.HasPrefix(e.Template, sedoc.Module+"/"): // another tool's
			return nil
		case !another:
			err = fmt.Errorf("the template %s of %s cannot be used: %w", e.Template, e.Path, err)
		default:
			err = fmt.Errorf("the template %s of %s is not in the project's templates", name, e.Path)
		}
		remedy := "fix template: in " + e.Path
		if near != "" {
			remedy = "write template: " + near + " in " + e.Path
		}
		f := finding(RuleTemplateUnknown, e.Path, e.Path, err.Error(), "every item names a template that the project has", remedy+", or add the template "+name)
		f.Line = e.Lines["template"]
		return []msg.Finding{f}
	}
	if items.IsRaid(e.Template) {
		return nil // chk-116 says it, and stops a push
	}
	fields := maps.Clone(e.Fields) // as the writer of a document takes them, without the marks that it adds itself
	draft := fields[sedoc.StateKey] == sedoc.Draft
	delete(fields, sedoc.StateKey)
	if !t.Has("template") {
		delete(fields, "template")
	}
	check, out := docs.CheckItem, facetFindings(e)
	if draft {
		check, out = docs.CheckDraft, nil
	}
	for _, er := range check(t, fields, e.Body) {
		f := fieldFinding(e.Path, t.Def(), er)
		top, _, _ := strings.Cut(er.Field(), ".")
		if f.Line = e.Lines[top]; top == "body" {
			f.Line = e.BodyLine
		}
		if draft {
			f.Severity = "warning" // nobody waits for a draft
		}
		out = append(out, f)
	}
	return out
}

// finding builds one finding on the path p (Q5: cause, expectation, remedy, link). Its ID is the rule and the place at (CK1.1, checks.ID).
func finding(rule, at, p, cause, expectation, remedy string) msg.Finding {
	return msg.Finding{ID: rule + "@" + at, Rule: rule, Severity: "error", Path: p, Cause: cause, Expectation: expectation,
		Remedy: remedy, Link: "se help " + rule}
}

// ofATool says whether p is in a folder that a tool keeps for itself, such as .claude or .github. The tool reads the front
// matter there by its own rule.
func ofATool(p string) bool { return strings.HasPrefix(p, ".") && strings.Contains(p, "/") }

// stateFindings is the key of the index findings among the derived values.
const stateFindings = "findings"

// IndexFindings gives the findings of the index, once per change of it: an unreadable front matter, and each link target of an
// item that reaches no item (missing or ambiguous). Two links to one target in one item give one finding.
func IndexFindings(x *Index) []msg.Finding {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return derived(x, stateFindings, func() []msg.Finding {
		byID := map[string]msg.Finding{}
		for p, e := range x.entries {
			if e.Problem != "" && !ofATool(p) {
				f := unreadable(p, e.Problem)
				byID[f.ID] = f
			}
			for _, t := range e.Links {
				name := linkName(t)
				if name == "" || x.resolve(t) != "" {
					continue
				}
				rule, cause := RuleLinkMissing, "link [["+t+"]] names no item"
				expectation, remedy := "every link names an existing item", "fix the link or add "+name
				if files := x.byName[strings.TrimSuffix(name, ".md")]; len(files) > 1 {
					rule, cause = RuleLinkAmbiguous, "link [["+t+"]] names more than one item: "+strings.Join(files, ", ")
					expectation, remedy = "every link names exactly one item", "write the link with the folder, for example [["+strings.TrimSuffix(files[0], ".md")+"]]"
				}
				f := finding(rule, p+"#"+t, p, cause, expectation, remedy)
				byID[f.ID] = f
			}
		}
		return slices.Collect(maps.Values(byID))
	})
}

// linkName gives the name a link target looks up: without its anchor or alias, and without / at the ends.
func linkName(target string) string {
	return strings.Trim(strings.TrimSpace(target[:strings.IndexAny(target+"#", "#|")]), "/")
}

// facetFindings gives a finding for each facet of the entry that breaks a rule between the facets: the letters go up, a
// facet with a letter has a name and a text, and one without a letter stands alone.
func facetFindings(e Entry) []msg.Finding {
	list, _ := e.Fields["facets"].([]any)
	if !items.IsRequirement(e.Template) || len(list) == 0 {
		return nil
	}
	var out []msg.Finding
	add := func(i int, cause, remedy string) {
		f := finding(RuleFacet, fmt.Sprintf("%s#facets.%d", e.Path, i), e.Path, cause,
			"the facets of a requirement have the letters a, b, c and so on, each with a name and a text; one with no letter stands alone", remedy)
		f.Line = e.Lines["facets"]
		out = append(out, f)
	}
	last := ""
	for i, x := range list {
		m, _ := x.(map[string]any)
		said := func(k string) string { s, _ := m[k].(string); return strings.TrimSpace(s) }
		letter, place := said("letter"), fmt.Sprintf("facet %d of %s", i+1, e.ID)
		switch {
		case m == nil: // the check of the template names it
		case letter == "" && len(list) > 1:
			add(i, place+" has no letter, and it is not the only one", "give it the next letter, or make its text a part of the statement")
		case letter == "": // the requirement is one sentence
		case letter <= last:
			add(i, place+" has the letter "+letter+" after "+last, "give it a letter that no facet had before, and keep the letters in their order")
		case said("name") == "" || said("text") == "":
			add(i, place+" ("+letter+") has no name or no text", "write its name and its text")
		}
		last = max(last, letter)
	}
	return out
}
