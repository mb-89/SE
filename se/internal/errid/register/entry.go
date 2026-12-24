// Package register holds the register of errors and rules: what the manifests built into SE say of each ID of errid. It stands apart
// from the IDs, for nearly all of SE names an ID, and few parts read what an entry says.
package register

import "se/internal/errid"

// Entry is what a manifest registers of an error or a rule, as far as the code needs it. The texts are in the help.
type Entry struct {
	ID    errid.ID
	Name  string
	Level string // info, warning, error or critical, until the person sets rule.<id>.level
	// Fixed says why nobody can turn it down: what was asked cannot go on. "" is a rule, whose level the person sets.
	Fixed string
	// Doors are where the rule looks before an act, so that it can block it: write, command.
	Doors []string
	// Expects is what a rule expects, for its findings.
	Expects string
}

// Entries gives the register: each entry of the manifests built into SE.
func Entries() []Entry { return append(Rules(), Errors()...) }
