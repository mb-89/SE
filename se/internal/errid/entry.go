package errid

// Entry is what a manifest registers of an error or a rule, as far as the code needs it. The texts are in the help.
type Entry struct {
	ID    ID
	Name  string
	Level string // info, warning, error or critical, until the person sets rule.<id>.level
	// Fixed says why nobody can turn it down: what was asked cannot go on. "" is a rule, whose level the person sets.
	Fixed string
	// Doors are where the rule looks before an act, so that it can block it: write, command.
	Doors []string
	// Expects is what a rule expects, for its findings.
	Expects string
	// Was is the ID that it had in the settings before; "" for none.
	Was string
}

// Entries gives the register: each entry of the manifests built into SE.
func Entries() []Entry { return append(Rules(), Errors()...) }
