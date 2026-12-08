// Package state is E2 Session and state.
package state

import sio "se/internal/io"

// Mode is the project mode (C13): "SE" when the marker file se.toml is in the repository root, else "foreign".
func Mode(f sio.Files) string {
	if _, err := f.Read("se.toml"); err != nil {
		return "foreign"
	}
	return "SE"
}
