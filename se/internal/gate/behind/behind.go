// Package behind asks for what only the door of the real machine can do, through the gate where one stands before the door. Who only
// asks this needs no more of the gate.
package behind

// Call is one call of a door: the outside thing that it is for, its name, whether it changes the thing, and what it is of, such as a path.
type Call struct {
	Thing, Name string
	Changes     bool
	Of          []string
}

// May says why a call may not be made, or nil.
type May func(Call) error

// Gated is a door with a gate before it.
type Gated interface{ Behind() (door any, may May) }

// As gives the ability T that only the door of the real machine has, such as a lock that does not wait: through the gate, where
// the module may make the call c, and of a door with no gate too. ok is false where the door has none.
func As[T any](door any, c Call) (t T, ok bool) {
	if g, gated := door.(Gated); gated {
		inner, may := g.Behind()
		if may(c) != nil {
			return t, false
		}
		return As[T](inner, c)
	}
	t, ok = door.(T)
	return t, ok
}
