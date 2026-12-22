package main

import (
	"time"

	"se/internal/agent/statusbar"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
)

// The clock of the band part (AB5.4). Look is how often it looks when no write told it to: for the age of the queue, the
// notes, and a feed or a project that went. Rest is the least time between two looks: a check writes many values.
const (
	Look = time.Minute
	Rest = time.Second
)

// band is the part of the daemon that keeps the status band's feed right in each workspace the daemon opens (AB5.4): at
// once, and when a value that it shows is written. door gives the port of the local door, which the feed names: the band
// asks there whether the daemon lives, so no write has to say it. The program hands the part to hub.Serve; the hub names
// neither the part nor the band (DEC-U88).
func band(env map[string]string, door func() int) hub.Part {
	return func(h hub.Host) (func(), error) {
		notes := bandNotes(h.Memory, env, clock.Real{}, door)
		h.Each(func(top string, hb sio.Hub) func() {
			fs := disk(h.Memory, env, top) // once, not at each look: it parses the manifests of the modules
			return feeder(clock.Real{}, notes, feedOf(fs))(top, hb)
		})
		return func() {}, nil
	}
}

// feedOf says whether the folder of fs is an SE project now. A foreign project gets no feed: SE keeps no file there (AB5
// B2). A project that left SE loses its feed: an old one would show the hub as down there for ever.
func feedOf(fs sio.Files) func(top string) (statusbar.Files, bool) {
	left := false // the feed was taken away already
	return func(string) (statusbar.Files, bool) {
		if sio.IsProject(fs) {
			left = false
			return fs, true
		}
		if !left {
			left = fs.Remove(statusbar.File, statusbar.Instance) == nil
		}
		return nil, false
	}
}

// feeder gives the starter of the band part: for the workspace at top it keeps the feed of files(top) right on the clock
// c, until its stop. A look where files says the folder is no SE project writes nothing.
func feeder(c sio.Clock, notes func(top string) func() statusbar.Notes, files func(top string) (statusbar.Files, bool)) func(top string, h sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		var n func() statusbar.Notes
		if notes != nil {
			n = notes(top)
		}
		wake, done := make(chan struct{}, 1), make(chan struct{})
		unwatch := onWrite(h, statusbar.Names(), func() {
			select {
			case wake <- struct{}{}:
			default: // it will look anyway
			}
		})
		go func() {
			for {
				rest, look := c.After(Rest), c.After(Look) // asked first: the time of a look counts
				if fs, ok := files(top); ok {
					// A failed write leaves the old feed: the next look tries again.
					_ = (&statusbar.Writer{Files: fs, Clock: c, Notes: n}).Refresh(h)
				}
				select {
				case <-done:
					return
				case <-rest:
				}
				select {
				case <-done:
					return
				case <-wake:
				case <-look:
				}
				select {
				case <-done: // it closed while a wake was there too
					return
				default:
				}
			}
		}()
		return func() { unwatch(); close(done) }
	}
}

// onWrite calls fn after each write of one of the names, until stop. A name that the hub does not let the band watch now
// waits for the slow look.
func onWrite(h sio.Hub, names []string, fn func()) (stop func()) {
	var stops []func()
	if p, err := h.Port(statusbar.Instance); err == nil {
		for _, name := range names {
			if s, err := p.Watch(name, func(sio.Value) { fn() }); err == nil {
				stops = append(stops, s)
			}
		}
	}
	return func() {
		for _, s := range stops {
			s()
		}
	}
}
