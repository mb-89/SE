// Package behind looks for what only the door of the real machine can do, behind the gate that stands before it (se/internal/gate). It
// imports no door and no manifest, so a module that asks this hangs on neither.
package behind

import (
	"errors"
	"reflect"

	"se/internal/errid"
	"se/internal/msg"
)

// Call is one call of a door: the outside thing that it is for, its name, whether it changes the thing, and what it is of, such as a path.
type Call struct {
	Thing, Name string
	Changes     bool
	Of          []string
}

// May says why a call may not be made, or nil.
type May func(Call) error

// gate makes a door that embeds its May one that As looks behind: the first field of such a struct is the door itself.
func (m May) gate() May { return m }

// As gives the ability T that only the door of the real machine has, such as a lock that does not wait: through the gate, where
// the module may make the call c, and of a door with no gate too. ok is false where the door has none.
func As[T any](door any, c Call) (t T, ok bool) {
	if g, gated := door.(interface{ gate() May }); gated {
		if g.gate()(c) != nil {
			return t, false
		}
		return As[T](reflect.ValueOf(door).Field(0).Interface(), c)
	}
	t, ok = door.(T)
	return t, ok
}

// Refused says whether err is the refusal of a gate, and not what the door itself says.
func Refused(err error) bool {
	var r *msg.Refusal
	return errors.As(err, &r) && r.ID == errid.ModuleDoorUnnamed
}
