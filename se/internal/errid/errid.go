// Package errid holds the ID of each error that SE gives a person or an agent (ER1.6): one constant for each entry of the
// errors: lists of the module manifests, which are the register. No other package makes an ID, so an error with no ID that a
// module registered does not compile.
//
// A new error: add its entry (id, description, remedy) under errors: in the module.yaml of its module, run
// se test --update se/internal/errid, and give the constant to msg.Refuse, cli.Refuse or cli.Fail.
package errid

import "strings"

// ID is the ID of an error. The zero one is no ID: that of a warning, or of an answer from a program with no IDs.
type ID struct{ id string }

// String gives the ID as a person reads it, and as se help takes it.
func (i ID) String() string { return i.id }

// MarshalText gives the ID as a message holds it.
func (i ID) MarshalText() ([]byte, error) { return []byte(i.id), nil }

// UnmarshalText reads the ID of an error that another process made. A module from outside SE registers its own.
func (i *ID) UnmarshalText(b []byte) error {
	i.id = string(b)
	return nil
}

// Name gives the name of the constant of the error id: LandPushBlocked for land.push.blocked.
func Name(id string) string {
	name := ""
	for _, w := range strings.FieldsFunc(id, func(r rune) bool { return r == '.' || r == '-' }) {
		name += strings.ToUpper(w[:1]) + w[1:]
	}
	return name
}
