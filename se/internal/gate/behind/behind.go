// Package behind is what a module knows of the gate (se/internal/gate) that stands before its doors: how to ask for an ability that only
// the door of the real machine has. The gate itself, and so each new method of a door, reaches only who opens doors.
package behind

// As gives the ability T that only the door of the real machine has, such as a lock that does not wait: through the gate, where
// the module may make the call name for the thing, and of a door with no gate too. ok is false where the door has none.
func As[T any](door any, thing, name string, changes bool) (t T, ok bool) {
	for {
		gated, is := door.(interface {
			Behind(thing, name string, changes bool) (any, bool)
		})
		if !is {
			t, ok = door.(T)
			return t, ok
		}
		if door, ok = gated.Behind(thing, name, changes); !ok {
			return t, false
		}
	}
}
