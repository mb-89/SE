package items

import (
	"se/internal/sedoc"
)

// This file reads the facets that a requirement item has in its front matter (PS2.7). The ID of a facet is the ID of the
// requirement, a dot and its letter. The rules between two facets are in the package index.

// requirementTemplate is the template whose items have facets.
const requirementTemplate = "requirement"

// facet is one unit of a requirement as the front matter has it; Letter is "" where the requirement is one sentence.
type facet struct {
	Letter string   `yaml:"letter"`
	Name   string   `yaml:"name"`
	Text   string   `yaml:"text"`
	Traces []string `yaml:"traces"`
}

// IsRequirement says whether the reference of an item to its template names the requirement template.
func IsRequirement(ref string) bool {
	name, _ := sedoc.ItemName(ref)
	return name == requirementTemplate
}

// Facet is a lettered facet of a requirement: the words that begin it in the text of the requirement ("a. Design:"), and the
// IDs that it rests on: those that it names, else those of the requirement.
type Facet struct {
	Letter string   `json:"letter"`
	Begins string   `json:"begins"`
	On     []string `json:"on,omitempty"`
}
