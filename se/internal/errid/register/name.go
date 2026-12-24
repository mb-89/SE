package register

import "strings"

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

// Name gives the name of the constant of the error id: LandPushBlocked for land.push.blocked.
func Name(id string) string {
	name := ""
	for _, w := range strings.FieldsFunc(id, func(r rune) bool { return r == '.' || r == '-' }) {
		name += strings.ToUpper(w[:1]) + w[1:]
	}
	return name
}
