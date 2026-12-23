// Package revive starts the hub again after a crash. A program that outlives the hub does it, such as the guard, so this package
// holds nothing of the hub itself.
package revive

import (
	"se/internal/hub/again"
	"se/internal/io/clock"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
)

// Hub gives what starts the hub again after a crash: with only hooks open, nothing else would, and each call would pass with
// no check. Its values are gone (DEC-U73): stand says what it had open, so the new hub opens it and the writers derive
// their values again. A client that starts one at the same moment is no matter: one hub gets the lock.
func Hub(se string) func(stand []byte) {
	return func(stand []byte) {
		if env, ok := again.Env(osdoor.Real{}.Environ(), "it crashed; its values are derived again", clock.Real{}.Now()); ok {
			exe, args := programs.HubOf(se)
			_ = programs.Process{}.Successor(exe, args, env, stand, nil, nil)
		}
	}
}
