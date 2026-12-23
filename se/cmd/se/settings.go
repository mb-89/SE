package main

import (
	"se/internal/app"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/settings"
)

// settingsPart is the part of the module settings: it starts the owner of the settings in each workspace.
func settingsPart(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		return startSettings(disk(h.Memory, h.Env, top), hb, clock.Real{})
	})
	return func() {}, nil
}

// startSettings starts the owner of settings/effective (ST1.1, ST1.2) of the workspace whose files f reaches, on the
// bus h, and gives its stop. With no owner the value has no writer, and each reader says so.
func startSettings(f sio.Files, h sio.Hub, c sio.Clock) (stop func()) {
	p, err := h.Port(settings.ModuleName)
	if err != nil {
		return func() {}
	}
	if stop, err = (&settings.Service{Port: p, Files: f, Elsewhere: app.OwnSettings()}).Serve(c); err != nil {
		return func() {}
	}
	return stop
}
