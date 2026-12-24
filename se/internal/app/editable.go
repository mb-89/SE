package app

import (
	"se/internal/install"
	"se/internal/state/session"
)

// Editable gives the setup of RUNME what it asks of the settings (install.Tags): the setup runs with no hub that it could ask.
func Editable() install.Tags { return session.EditableTags() }
