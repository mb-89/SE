package items

// This file gives the findings that the text of one item has: front matter that is no YAML, a template that there is not, and
// fields that the template does not allow (PS2.2, F44.d). The gate of the documents finds what is wrong with a field
// (sedoc.Service.CheckItem, SET1.5).

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/resolve/spelling"
	"se/internal/sedoc"
)

// Finding builds one finding of the items, an error (Q5: cause, expectation, remedy, link): on is the thing in its ID, p its
// file.
func Finding(rule errid.ID, on, p, cause, expectation, remedy string) msg.Finding {
	r := fmt.Sprint(rule)
	return msg.Finding{ID: r + "@" + on, Rule: r, Severity: "error", Path: p, Cause: cause, Expectation: expectation,
		Remedy: remedy, Link: "se help " + r}
}

// CheckText gives the findings of one item from its text alone, for an editor whose text is not saved yet (CK6.1): front
// matter that is no YAML, what Check finds with the templates that docs has, and what is wrong in an entry of the RAID register.
func CheckText(p string, text []byte, docs *sedoc.Service) []msg.Finding {
	e := Parse(p, text)
	if e.Problem != "" {
		return []msg.Finding{Unreadable(e)}
	}
	if e.Template == "" {
		return EntryFindings(p, text)
	}
	t, err := docs.ItemTemplate(e.Template)
	return append(EntryFindings(p, text), Check(docs, e, t, err)...)
}

// Unreadable is the finding of front matter that cannot be read.
func Unreadable(e Entry) msg.Finding {
	return Finding(errid.ItemsUnreadable, e.Path, e.Path, "the front matter of "+e.Path+" is not YAML: "+e.Problem,
		"the front matter of every item is YAML", "fix the front matter of "+e.Path)
}

// Check gives the template findings of one entry under its template t of docs; err says why it has none.
func Check(docs *sedoc.Service, e Entry, t *sedoc.Template, err error) []msg.Finding {
	if err != nil {
		return noTemplate(docs, e, err)
	}
	if IsRaid(e.Template) {
		return nil // chk-116 says it, and stops a push
	}
	// The writer of a document takes the fields without the marks that it adds itself.
	fields := maps.Clone(e.Fields)
	draft := fields[sedoc.StateKey] == sedoc.Draft
	delete(fields, sedoc.StateKey)
	for _, k := range []string{"template", "values"} { // any item can name values (F63.a), and the index checks them
		if !t.Has(k) {
			delete(fields, k)
		}
	}
	if !draft {
		return append(fieldFindings(e, t.Def(), docs.CheckItem(t, fields, e.Body)), facetFindings(e)...)
	}
	fs := fieldFindings(e, t.Def(), docs.CheckDraft(t, fields, e.Body))
	for i := range fs {
		fs[i].Severity = "warning" // nobody waits for a draft
	}
	return fs
}

// noTemplate gives the finding of an item whose template cannot be used, as err says; none when that is no fault. Other tools
// have a field template too, with names of their own: a name counts as SE's when it is a slip of the hand away from one.
func noTemplate(docs *sedoc.Service, e Entry, err error) []msg.Finding {
	if docs.Standing(e.Template).State == sedoc.VersionMissing {
		return nil // the version findings of the index say it
	}
	name, _, _ := strings.Cut(strings.TrimSpace(e.Template), "@") // the mark behind the "@" is of the old template versions
	name = strings.TrimSpace(name)
	most, near := 1, ""
	if len(name) > 5 {
		most = 2
	}
	for _, n := range slices.Sorted(maps.Keys(docs.ItemTemplates())) {
		if near == "" && spelling.Distance(strings.ToLower(name), n) <= most {
			near = n
		}
	}
	unknown := errors.Is(err, sedoc.ErrNoTemplate)
	if unknown && near == "" && !strings.HasPrefix(e.Template, sedoc.Module+"/") {
		return nil // another tool's
	}
	f := Finding(errid.ItemsTemplateUnknown, e.Path, e.Path, "the template "+name+" of "+e.Path+" is not in the project's templates",
		"every item names a template that the project has", "fix template: in "+e.Path+", or add the template "+name)
	if near != "" {
		f.Remedy = "write template: " + near + " in " + e.Path + ", or add the template " + name
	}
	if !unknown {
		f.Cause = "the template " + e.Template + " of " + e.Path + " cannot be used: " + err.Error()
	}
	f.Line = e.Lines["template"]
	return []msg.Finding{f}
}

// fieldFindings turns the errors that the gate gives for the item e into findings (Q5), all errors, each at the line of its
// field. The id is <rule>@<path>#<field>, with "-" for a space.
func fieldFindings(e Entry, template string, errs []sedoc.Error) []msg.Finding {
	out := make([]msg.Finding, 0, len(errs))
	for _, er := range errs {
		p, field := e.Path, er.Field()
		on := p + "#" + strings.ReplaceAll(field, " ", "-")
		var f msg.Finding
		switch er.Rule {
		case sedoc.RuleUnknown:
			f = Finding(errid.ItemsFieldUnknown, on, p, "the template "+template+" has no field "+field,
				"an item has only the fields of its template", "remove "+field+" from "+p+", or name a template that has it")
		case sedoc.RuleMissing:
			f = Finding(errid.ItemsFieldMissing, on, p, field+" is missing; the template "+template+" requires it",
				"an item has every field that its template requires", "add "+field+" to the front matter of "+p)
			if sec, ok := strings.CutPrefix(field, "body.sections."); ok && !strings.Contains(sec, ".") {
				f.Remedy = "add the section \"## " + sec + "\" to " + p
			}
		default:
			f = Finding(errid.ItemsFieldValue, on, p, field+" is "+er.Observed+"; the template "+template+" allows "+er.Constraint,
				"each field has a value that its template allows", "set "+field+" in "+p+" to a value that "+template+" allows: "+er.Constraint)
		}
		top, _, _ := strings.Cut(field, ".")
		if f.Line = e.Lines[top]; top == "body" {
			f.Line = e.BodyLine
		}
		out = append(out, f)
	}
	return out
}
