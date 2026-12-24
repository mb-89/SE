package items

// This file checks the fields of one page against its template (PS2.2, F44.d), and gives what is wrong as findings. The gate of
// the documents finds it (sedoc.Service.CheckItem, SET1.5).

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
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

// RuleFacet is the rule of the letters, the names and the texts of the facets of a requirement. Its severity is error.
const RuleFacet = string(errid.ItemsFacet)

// TextRules are the rules of CheckText: what one text says of itself.
func TextRules() []string {
	return []string{RuleUnreadable, RuleTemplateUnknown, RuleFieldValue, RuleFieldUnknown, RuleFieldMissing, RuleFacet}
}

// CheckText gives the findings of one item from its text alone, for an editor whose text is not saved yet (CK6.1): front
// matter that is no YAML, and what the template check of the Reporter finds with the templates that docs has.
func CheckText(p string, text []byte, docs *sedoc.Service) []msg.Finding {
	e := Parse(p, text)
	if e.Problem != "" {
		return []msg.Finding{Unreadable(p, e.Problem)}
	}
	if e.Template == "" {
		return nil
	}
	t, err := docs.ItemTemplate(e.Template)
	return CheckItem(docs, e, t, err)
}

// Unreadable is the finding of front matter that cannot be read.
func Unreadable(p, problem string) msg.Finding {
	return NewFinding(RuleUnreadable, RuleUnreadable+"@"+p, p, "the front matter of "+p+" is not YAML: "+problem,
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

// CheckItem gives the template findings of one entry under its template t of docs, in the words of the findings on fields; err
// says why it has none.
func CheckItem(docs *sedoc.Service, e Entry, t *sedoc.Template, err error) []msg.Finding {
	if err != nil {
		if docs.Standing(e.Template).State == sedoc.VersionMissing {
			return nil // versionFindings says it
		}
		name, near := nameOf(e.Template), meant(docs, e.Template)
		if errors.Is(err, sedoc.ErrNoTemplate) && near == "" && !strings.HasPrefix(e.Template, sedoc.Module+"/") {
			return nil // another tool's
		}
		f := NewFinding(RuleTemplateUnknown, RuleTemplateUnknown+"@"+e.Path, e.Path,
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

// facetFindings gives a finding for each facet of the entry that breaks a rule between the facets: the letters go up, a
// facet with a letter has a name and a text, and one without a letter stands alone.
func facetFindings(e Entry) []msg.Finding {
	list, _ := e.Fields["facets"].([]any)
	if !IsRequirement(e.Template) || len(list) == 0 {
		return nil
	}
	var out []msg.Finding
	add := func(i int, cause, remedy string) {
		f := NewFinding(RuleFacet, fmt.Sprintf("%s@%s#facets.%d", RuleFacet, e.Path, i), e.Path, cause,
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

// nameOf gives the template name of a front matter reference: "requirement" or "requirement@708ee71f" give
// "requirement". The mark behind the "@" is of the old template versions and says nothing.
func nameOf(ref string) string {
	name, _, _ := strings.Cut(strings.TrimSpace(ref), "@")
	return strings.TrimSpace(name)
}

// fieldFindings turns the errors that the gate gives for the item at p into findings (Q5), all errors. The id is
// <rule>@<p>#<field>, with "-" for a space. line gives the line of a field in the file, 0 for none.
func fieldFindings(p, template string, errs []sedoc.Error, line func(field string) int) []msg.Finding {
	out := make([]msg.Finding, 0, len(errs))
	for _, er := range errs {
		field := er.Field()
		f := msg.Finding{Rule: RuleFieldValue, Severity: "error", Path: p, Line: line(field)}
		switch er.Rule {
		case sedoc.RuleUnknown:
			f.Rule = RuleFieldUnknown
			f.Cause = "the template " + template + " has no field " + field
			f.Expectation = "an item has only the fields of its template"
			f.Remedy = "remove " + field + " from " + p + ", or name a template that has it"
		case sedoc.RuleMissing:
			f.Rule = RuleFieldMissing
			f.Cause = field + " is missing; the template " + template + " requires it"
			f.Expectation = "an item has every field that its template requires"
			f.Remedy = "add " + field + " to the front matter of " + p
			if sec, ok := strings.CutPrefix(field, "body.sections."); ok && !strings.Contains(sec, ".") {
				f.Remedy = "add the section \"## " + sec + "\" to " + p
			}
		default:
			f.Cause = field + " is " + er.Observed + "; the template " + template + " allows " + er.Constraint
			f.Expectation = "each field has a value that its template allows"
			f.Remedy = "set " + field + " in " + p + " to a value that " + template + " allows: " + er.Constraint
		}
		f.ID, f.Link = f.Rule+"@"+p+"#"+strings.ReplaceAll(field, " ", "-"), "se help "+f.Rule
		out = append(out, f)
	}
	return out
}

// NewFinding builds one finding of the items (Q5: cause, expectation, remedy, link).
func NewFinding(rule, id, p, cause, expectation, remedy string) msg.Finding {
	return msg.Finding{ID: id, Rule: rule, Severity: "error", Path: p, Cause: cause, Expectation: expectation,
		Remedy: remedy, Link: "se help " + rule}
}
