package items

import (
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/sedoc"
)

// This file reads the facets that a requirement item has in its front matter (PS2.7). The ID of a facet is the ID of the
// requirement, a dot and its letter. The rules between two facets are here, for the check of a template sees one field at a
// time.

// requirementTemplate is the template whose items have facets.
const requirementTemplate = "requirement"

// facet is one unit of a requirement as the front matter has it; Letter is "" where the requirement is one sentence.
type facet struct {
	Letter string   `yaml:"letter"`
	Name   string   `yaml:"name"`
	Text   string   `yaml:"text"`
	Traces []string `yaml:"traces"`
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
	if yaml.Unmarshal([]byte(head), &m) != nil || !IsRequirement(m.Template) {
		return "", nil
	}
	return m.Statement, m.Facets
}

// IsRequirement says whether the reference of an item to its template names the requirement template.
func IsRequirement(ref string) bool {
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
