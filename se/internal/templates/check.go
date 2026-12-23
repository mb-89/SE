// Package templates gives the findings on an item, on the outputs of the steps and on a page that SE derives from an item. The
// templates are in se-std, and the write gate checks against them (se/internal/sedoc).
package templates

// This file gives the findings on the fields of an item (PS2.2, F44.d). The gate of the documents finds what is wrong
// (sedoc.Service.CheckItem, SET1.5).

import (
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

// The kinds of a problem.
const (
	KindValue   = "value"   // a wrong type, or a value outside an enum, a pattern or a bound
	KindUnknown = "unknown" // a field the closed template does not declare
	KindMissing = "missing" // a required field, or a regular field with no default, that the item does not write
)

// Problem is one field of an item that its template does not allow.
type Problem struct {
	Field   string // the path of the field, dotted: "title", "sipoc.outputs"
	Kind    string // KindValue, KindUnknown or KindMissing
	Got     string // the item's value as JSON; "" when the item has none
	Allowed string // what the template allows there, as CUE
}

// NameOf gives the template name of a front matter reference: "requirement" or "requirement@708ee71f" give
// "requirement". The version is PS2.3's.
func NameOf(ref string) string {
	name, _, _ := strings.Cut(strings.TrimSpace(ref), "@")
	return strings.TrimSpace(name)
}

// Findings turns the problems of the item at p into findings of one value (Q5). The rules are items.field-value,
// items.field-unknown and items.field-missing, all errors; the id is <rule>@<p>#<field>, with "-" for a
// space. line gives the line of a field in the file, 0 for none; it may be nil.
func Findings(p, template string, ps []Problem, line func(field string) int) []msg.Finding {
	out := make([]msg.Finding, 0, len(ps))
	for _, pr := range ps {
		rule := map[string]string{KindValue: string(errid.ItemsFieldValue), KindUnknown: string(errid.ItemsFieldUnknown), KindMissing: string(errid.ItemsFieldMissing)}[pr.Kind]
		f := msg.Finding{ID: rule + "@" + p + "#" + strings.ReplaceAll(pr.Field, " ", "-"), Rule: rule,
			Severity: "error", Path: p, Link: "se help " + rule}
		if line != nil {
			f.Line = line(pr.Field)
		}
		switch pr.Kind {
		case KindUnknown:
			f.Cause = "the template " + template + " has no field " + pr.Field
			f.Expectation = "an item has only the fields of its template"
			f.Remedy = "remove " + pr.Field + " from " + p + ", or name a template that has it"
		case KindMissing:
			f.Cause = pr.Field + " is missing; the template " + template + " requires it"
			f.Expectation = "an item has every field that its template requires"
			f.Remedy = "add " + pr.Field + " to the front matter of " + p
			if sec, ok := strings.CutPrefix(pr.Field, "body.sections."); ok && !strings.Contains(sec, ".") {
				f.Remedy = "add the section \"## " + sec + "\" to " + p
			}
		default:
			f.Cause = pr.Field + " is " + pr.Got + "; the template " + template + " allows " + pr.Allowed
			f.Expectation = "each field has a value that its template allows"
			f.Remedy = "set " + pr.Field + " in " + p + " to a value that " + template + " allows: " + pr.Allowed
		}
		out = append(out, f)
	}
	return out
}
