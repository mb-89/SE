package main

import (
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module/host"
	"se/internal/settings"
)

// settingsPart is the part of the module settings: it starts the owner of settings/effective (ST1.1, ST1.2) in each workspace.
// With no owner the value has no writer, and each reader says so.
func settingsPart() host.Part {
	return each(func(h host.Host, top string, hb sio.Hub) func() {
		p, err := hb.Port(settings.ModuleName)
		if err != nil {
			return func() {}
		}
		f := disk(settings.ModuleName, files.Of(h.Memory), h.Env, top, h.Refused)
		stop, err := (&settings.Service{Port: p, Files: f}).Serve(clock.Real{})
		if err != nil {
			return func() {}
		}
		return stop
	})
}
