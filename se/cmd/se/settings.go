package main

import (
	"se/internal/app"
	sio "se/internal/io"
	"se/internal/settings"
)

// startSettings starts the owner of settings/effective (ST1.1, ST1.2) of the workspace whose files f reaches, on the
// bus h. It gives the owner, for the parts that read a setting right after an edit, and its stop. With no owner the
// value has no writer, and each reader says so.
func startSettings(f sio.Files, h sio.Hub, c sio.Clock) (follow func() error, stop func()) {
	p, err := h.Port(settings.ModuleName)
	if err != nil {
		return nil, func() {}
	}
	s := &settings.Service{Port: p, Files: f, Elsewhere: app.OldSettings()}
	if stop, err = s.Serve(c); err != nil {
		return nil, func() {}
	}
	return s.Follow, stop
}
