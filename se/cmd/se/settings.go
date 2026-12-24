package main

import (
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module/host"
	"se/internal/settings"
)

// startSettings starts the owner of settings/effective (ST1.1, ST1.2) of the workspace at top, and gives its stop. With no
// owner the value has no writer, and each reader says so.
func startSettings(h host.Host, top string, hb sio.Hub) (stop func()) {
	p, err := hb.Port(settings.ModuleName)
	if err != nil {
		return func() {}
	}
	if stop, err = (&settings.Service{Port: p, Files: disk(settings.ModuleName, files.Of(h.Memory), h.Env, top, h.Refused)}).Serve(clock.Real{}); err != nil {
		return func() {}
	}
	return stop
}
