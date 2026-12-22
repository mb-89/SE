package main

import (
	"time"

	"se/internal/agent/statusbar"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/settings"
)

// Beat is how often the band part writes the feed of each open workspace (AB5.4). The band shows the hub as down
// when the feed's beat is three beats old.
const Beat = 5 * time.Second

// band is the part of the daemon that keeps the status band's feed fresh in each workspace the daemon opens
// (AB5.4): at once, then every Beat. Each write carries the daemon's time, so the band sees when the daemon stops.
// The program hands it to hub.Serve; the hub names neither the part nor the band (DEC-U88).
func band(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		notes := bandNotes(env, clock.Real{})
		h.Each(func(top string, hb sio.Hub) func() {
			fs := disk(env, top) // once, not at each beat: it parses the manifests of the modules
			return beater(clock.Real{}, notes, feedOf(fs))(top, hb)
		})
		return func() {}, nil
	}
}

// feedOf says whether the folder of fs is an SE project now. A foreign project gets no feed: SE keeps no file there (AB5
// B2). A project that left SE loses its feed: an old one would show the hub as down there for ever.
func feedOf(fs sio.Files) func(top string) (statusbar.Files, bool) {
	left := false // the feed was taken away already
	return func(string) (statusbar.Files, bool) {
		if _, err := fs.Read(settings.ProjectFile); err == nil {
			left = false
			return fs, true
		}
		if !left {
			left = fs.Remove(statusbar.File, statusbar.Instance) == nil
		}
		return nil, false
	}
}

// beater gives the starter of the band part: for the workspace at top it writes the feed through files(top) on
// the clock c, until its stop. A tick where files says the folder is no SE project writes nothing.
func beater(c sio.Clock, notes func(top string) func() statusbar.Notes, files func(top string) (statusbar.Files, bool)) func(top string, h sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		var n func() statusbar.Notes
		if notes != nil {
			n = notes(top)
		}
		done := make(chan struct{})
		stopped := func() bool {
			select {
			case <-done:
				return true
			default:
				return false
			}
		}
		go func() {
			for !stopped() {
				next := c.After(Beat) // asked before the write: the next beat is due 5 s after this one
				if fs, ok := files(top); ok {
					// A failed write leaves the beat old: the band then shows the hub as down.
					_ = (&statusbar.Writer{Files: fs, Clock: c, Notes: n}).Refresh(h)
				}
				select {
				case <-done:
				case <-next:
				}
			}
		}()
		return func() { close(done) }
	}
}
