package main

import (
	"sync"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module/host"
	"se/internal/settings"
)

// settingsPart is the part of the module settings: it starts the owner of the settings in each workspace.
func settingsPart(h host.Host) (func(), error) {
	var mu sync.Mutex
	held := map[string]*settings.Held{} // by the top folder: a change of se.yaml starts the owner again, also while a call runs
	h.Each(func(top string, hb sio.Hub) func() {
		mu.Lock()
		defer mu.Unlock()
		if held[top] == nil {
			held[top] = &settings.Held{}
		}
		return startSettings(disk(settings.ModuleName, h.Memory, h.Env, top, h.Refused), hb, clock.Real{}, held[top])
	})
	return func() {}, nil
}

// startSettings starts the owner of settings/effective (ST1.1, ST1.2) of the workspace whose files f reaches, on the
// bus h, and gives its stop. With no owner the value has no writer, and each reader says so. held lives longer than this owner; nil: it does not.
func startSettings(f sio.Files, h sio.Hub, c sio.Clock, held *settings.Held) (stop func()) {
	p, err := h.Port(settings.ModuleName)
	if err != nil {
		return func() {}
	}
	if stop, err = (&settings.Service{Port: p, Files: f, Held: held}).Serve(c); err != nil {
		return func() {}
	}
	return stop
}
