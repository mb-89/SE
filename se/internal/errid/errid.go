// Package errid holds the ID of each error that SE gives a person or an agent (ER1.6): one constant for each entry of the
// errors: lists of the module manifests, which are the register. No other package makes an ID, so an error with no ID that a
// module registered does not compile.
//
// A new error: add its entry (id, description, remedy) under errors: in the module.yaml of its module, run
// se test --update se/internal/errid, and give the constant to msg.Refuse, cli.Refuse or cli.Fail.
package errid

import "strings"

// ID is the ID of an error. Only the constants of this package are one: a text, or a type of another package, is none. nil is
// no ID: that of a warning, or of an answer from a program with no IDs.
type ID interface {
	String() string // as a person reads it, and as se help takes it
	registered()
}

// known is the type of the constants. It is not exported, so nobody else makes one.
type known string

func (k known) String() string { return string(k) }
func (known) registered()      {}

// Read gives the ID that a message holds. A module from outside SE registers its own errors. Only msg calls it,
// and settings for the manifests of such modules.
func Read(s string) ID {
	if s == "" {
		return nil
	}
	return known(s)
}

// Text gives the ID as a person reads it, "" for none.
func Text(i ID) string {
	if i == nil {
		return ""
	}
	return i.String()
}

// Name gives the name of the constant of the error id: LandPushBlocked for land.push.blocked.
func Name(id string) string {
	name := ""
	for _, w := range strings.FieldsFunc(id, func(r rune) bool { return r == '.' || r == '-' }) {
		name += strings.ToUpper(w[:1]) + w[1:]
	}
	return name
}
