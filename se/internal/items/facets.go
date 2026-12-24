package items

import (
	"fmt"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

// This file has the facets that a requirement item has in its front matter (PS2.7). The ID of a facet is the ID of the
// requirement, a dot and its letter. The rules between two facets are here, for the check of a template sees one field at a
// time.

// facet is one unit of a requirement as the front matter has it; Letter is "" where the requirement is one sentence.
type facet struct {
	Letter string   `yaml:"letter"`
	Name   string   `yaml:"name"`
	Text   string   `yaml:"text"`
	Traces []string `yaml:"traces"`
	State  string   `yaml:"state"`
}

// Facet is a lettered facet of a requirement: the words that begin it in the text of the requirement ("a. Design:"), and the
// IDs that it rests on: those that it names, else those of the requirement.
type Facet struct {
	Letter string   `json:"letter"`
	Begins string   `json:"begins"`
	On     []string `json:"on,omitempty"`
}

// facetFindings gives a finding for each facet of the entry that breaks a rule between the facets: the letters go up, a
// facet with a letter has a name and a text, and one without a letter stands alone.
func facetFindings(e Entry) (out []msg.Finding) {
	list, _ := e.Fields["facets"].([]any)
	if !OfTemplate(e.Template, KindRequirement) || len(list) == 0 {
		return nil
	}
	add := func(i int, cause, remedy string) {
		f := Finding(errid.ItemsFacet, fmt.Sprintf("%s#facets.%d", e.Path, i), e.Path, cause,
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
