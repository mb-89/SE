package template

import (
	"encoding/json"
	"fmt"
)

// Reasons say why each rule holds, stated once per rule as scripts/templates.py's REASONS states
// them, which the shared cases hold this table to (testdata/cases/reasons.json): every finding of a
// rule carries its reason beside its fix, so an agent refused learns the cause, not only the symptom.
var Reasons = map[string]string{
	"required":       "a reader acts on every required section; an empty one or a placeholder leaves them guessing, where `Not in input` shows the gap honestly",
	"choice":         "code and readers act on the value, so only a value it knows can be acted on",
	"not-picked":     "naming the alternative not taken shows the choice was weighed, so nobody proposes it again unaware",
	"duplicate":      "each section says what only it says; a copied text hides what is missing and doubles the reading",
	"dangling":       "a command or path that does not exist sends the reader nowhere; name what exists, or say that this work adds it",
	"words":          "a long section is skimmed; the limit keeps it read whole",
	"first-sentence": "the first sentence is taken alone as a title, so it must be short and complete",
	"actor":          "a step or a check that names nobody is done by nobody",
	"one-sentence":   "one sentence per step keeps each step one action that can be checked off",
	"bare-number":    "a number alone says nothing to a reader who does not open it; a link or a name does",
	"board":          "the tracker owns status, labels, priority, assignee and milestone; a copy in the text goes stale",
	"terms":          "the reader does not know SE's inside words; the plain word is understood without them",
	"unnamed-entry":  "an entry that is a number alone says nothing until it is opened",
	"title-shape":    "the title is what a list shows; it says in plain words what changes, and only there",
	"checker":        "code that owns this text's format reads it; what that code refuses, it cannot read",
	"line":           "code finds and reads the text by this line; without it the text is not read",
	"title":          "code reads the title by its shape; a title of another shape is not read",
	"template":       "a template shapes only the writes it applies to; its marker elsewhere claims a shape the text does not have",
	"node":           "a document's parts are found by their place and their entries; out of place they are not read",
	"version":        "a document is read against the template version it records; across a major version its shape no longer fits",
	"quote":          "a quote is evidence of what the raw input said; one the input does not hold word for word is invented",
	"slot":           "the fill slot marks where the text goes; a section that still holds it was never written",
	"private":        "the repository is publishable at any time; a private term written there is published",
	"name":           "the name is the branch too; one outside the name rule breaks the branch and the list",
	"after-merge":    "the worker checks every acceptance item before delivery, and the integrator checks after every landing that the merge worked and main is green; an item only the merge can check is one no worker can tick",
	"checkable":      "a requirement is met or not by one test or one look; two statements in one, or a word nobody can measure, cannot be checked off",
}

// Why is the reason of the finding's rule: why the rule holds.
func (f Finding) Why() string { return Reasons[f.Rule] }

// String is the finding as a refusal line names it: severity, field, rule, what fails and the fix,
// then why the rule holds.
func (f Finding) String() string {
	return fmt.Sprintf("%s: %s [%s]: %s (why: %s)", f.Severity, f.Field, f.Rule, f.Fix, f.Why())
}

type findingJSON struct {
	Field    string `json:"field"`
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Fix      string `json:"fix"`
	Why      string `json:"why"`
}

// MarshalJSON writes the finding with its reason, as the verbs answer it.
func (f Finding) MarshalJSON() ([]byte, error) {
	return json.Marshal(findingJSON{f.Field, f.Rule, f.Severity, f.Fix, f.Why()})
}
