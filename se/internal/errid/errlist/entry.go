// Package errlist is the register of the errors and rules that the manifests built into SE name (ER1.7): the entry of each one, with
// its level. It stands apart from the IDs, for each package that refuses something needs an ID, and few read the register.
package errlist

import (
	"strings"

	"se/internal/errid"
)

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

// RuleID gives the ID of the rule that SE names name, else the name: a rule of an installed module is not in here.
func RuleID(name string) string {
	name = strings.TrimPrefix(name, "sentinel.") // as a person types it
	for _, e := range Rules() {
		if e.Name == name {
			return e.ID.String()
		}
	}
	return name
}
