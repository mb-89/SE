package errid

// Entry is what a manifest registers of an error or a rule, as far as the code needs it. The texts are in the help.
type Entry struct {
	ID    ID
	Name  string
	Level string // info, warning, error or critical, until the person sets rule.<id>.level
	// Fixed says why nobody can turn it down: what was asked cannot go on. "" is a rule, whose level the person sets.
	Fixed string
	// Expects is what a rule expects, for its findings.
	Expects string
	// Was is the ID that it had in the settings before; "" for none.
	Was string
}

// Shown gives the ID of the rule that SE names name, else the name: a rule of an installed module is not in here.
func Shown(name string) string {
	for _, e := range Rules() {
		if e.Name == name {
			return e.ID.String()
		}
	}
	return name
}

// Entries gives the register: each entry of the manifests built into SE.
func Entries() []Entry { return append(Rules(), Errors()...) }
