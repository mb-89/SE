package main

import (
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module/host"
	"se/internal/settings"
)

// settingsPart is the part of the module settings: it starts the owner of the settings in each workspace.
func settingsPart() host.Part {
	return each(func(h host.Host, top string, hb sio.Hub) func() {
		return startSettings(disk(settings.ModuleName, files.Of(h.Memory), h.Env, top, h.Refused), hb, clock.Real{})
	})
}

// startSettings starts the owner of settings/effective (ST1.1, ST1.2) of the workspace whose files f reaches, on the
// bus h, and gives its stop. With no owner the value has no writer, and each reader says so.
func startSettings(f sio.Files, h sio.Hub, c sio.Clock) (stop func()) {
	p, err := h.Port(settings.ModuleName)
	if err != nil {
		return func() {}
	}
	if stop, err = (&settings.Service{Port: p, Files: f}).Serve(c); err != nil {
		return func() {}
	}
	return stop
}
