package items

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/sedoc"
)

// This file reads the facets that a requirement item has in its front matter (PS2.7). The ID of a facet is the ID of the
// requirement, a dot and its letter. The rules between two facets are here, for the check of a template sees one field at a
// time.

// requirementTemplate is the template whose items have facets.
const requirementTemplate = "requirement"

// RuleFacet is the rule of the letters, the names and the texts of the facets of a requirement. Its severity is error.
const RuleFacet = string(errid.ItemsFacet)

// facet is one unit of a requirement as the front matter has it; Letter is "" where the requirement is one sentence.
type facet struct {
	Letter string   `yaml:"letter"`
	Name   string   `yaml:"name"`
	Text   string   `yaml:"text"`
	Traces []string `yaml:"traces"`
	State  string   `yaml:"state"`
}

// unitsOf gives the statement and the facets of the front matter head of a requirement item; none for any other item and for
// one that does not read, which the check of the template names.
func unitsOf(head string) (statement string, fs []facet) {
	if !strings.Contains(head, "facets:") {
		return "", nil
	}
	var m struct {
		Template  string  `yaml:"template"`
		Statement string  `yaml:"statement"`
		Facets    []facet `yaml:"facets"`
	}
	if yaml.Unmarshal([]byte(head), &m) != nil || !isRequirement(m.Template) {
		return "", nil
	}
	return m.Statement, m.Facets
}

// isRequirement says whether the reference of an item to its template names the requirement template.
func isRequirement(ref string) bool {
	name, _ := sedoc.ItemName(ref)
	return name == requirementTemplate
}

// saidOf gives the text of a requirement item on one line, in the form in which a table has it: the statement, then "a. Name:
// text" for each facet. So a change of a facet is a change of what the requirement says.
func saidOf(head string) string {
	statement, fs := unitsOf(head)
	var parts []string
	if statement != "" {
		parts = append(parts, statement)
	}
	for _, f := range fs {
		if f.Letter != "" {
			parts = append(parts, f.Letter+". "+f.Name+": "+f.Text)
		}
	}
	return strings.Join(parts, " ")
}

// Facet is a lettered facet of a requirement: the words that begin it in the text of the requirement ("a. Design:"), and the
// IDs that it rests on: those that it names, else those of the requirement.
type Facet struct {
	Letter string   `json:"letter"`
	Begins string   `json:"begins"`
	On     []string `json:"on,omitempty"`
}

// lettered gives the lettered facets of a requirement item, each with the IDs that it names itself.
func lettered(head string) (out []Facet) {
	_, fs := unitsOf(head)
	for _, f := range fs {
		if f.Letter != "" {
			out = append(out, Facet{f.Letter, plain(f.Letter + ". " + f.Name + ":"), f.Traces})
		}
	}
	return out
}

// tracedOf gives what the facets of a requirement item name as their own source.
func tracedOf(head string) (on []string) {
	_, fs := unitsOf(head)
	for _, f := range fs {
		on = append(on, f.Traces...)
	}
	return on
}

// facetFindings gives a finding for each facet of the entry that breaks a rule between the facets: the letters go up, a
// facet with a letter has a name and a text, and one without a letter stands alone.
func facetFindings(e Entry) []msg.Finding {
	list, _ := e.Fields["facets"].([]any)
	if !isRequirement(e.Template) || len(list) == 0 {
		return nil
	}
	var out []msg.Finding
	add := func(i int, cause, remedy string) {
		f := finding(RuleFacet, fmt.Sprintf("%s@%s#facets.%d", RuleFacet, e.Path, i), e.Path, cause,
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
