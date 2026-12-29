package main

import (
	"path"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"se/internal/agent/statusbar"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/work"
	wstate "se/internal/work/state"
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
func band(env map[string]string, door func() int, above *statusbar.Above) hub.Part {
	return func(h hub.Host) (func(), error) {
		notes := bandNotes(h.Memory, env, clock.Real{}, door)
		h.Each(func(top string, hb sio.Hub) func() {
			fs := disk(h.Memory, env, top) // once, not at each look: it parses the manifests of the modules
			return feeder(clock.Real{}, notes, feedOf(fs), above.Take)(top, hb)
		})
		_ = above.Start()
		return func() {}, nil
	}
}

// below keeps the feed of the folder above the projects, for the events of a session that started there: a cloud session
// with several repositories does. The projects are the folders one down that are of SE, or that se-flow manages. The hub
// opens each of SE, as if a session worked there. A tool call looks only when this daemon does not know the folder yet.
func below(h hub.Host, env map[string]string, above *statusbar.Above) func(event, cwd string) {
	fs := disk(h.Memory, env, "")
	var queues sync.Map // the reader of the queue of each project that is not of SE, by its top folder
	return func(event, cwd string) {
		look := event == "SessionStart" || event == "UserPromptSubmit"
		folder, names := cwd, []string{cwd}
		if at, in := fs.Holder(cwd); in { // the session's shell went into a checkout
			folder = path.Dir(at.Top)
			names = above.Names(folder, look)
		}
		if !look {
			names = slices.DeleteFunc(names, above.Known)
		}
		if len(names) == 0 {
			return
		}
		list := files.Real{Root: folder, Memory: h.Memory}
		var ps []statusbar.Below
		var se []string
		for _, n := range sio.Below(list, func(string) bool { return true }) {
			top := path.Join(filepath.ToSlash(folder), n)
			x, ok := fs.Holder(top)
			switch {
			case !ok || x.Path != ".":
			case x.SE:
				hubs := vcs.In(h.Memory, filepath.FromSlash(x.Top)).Dir // the name that git gives, by which the hub knows a project
				ps, se = append(ps, statusbar.Below{Top: hubs, Name: n}), append(se, hubs)
			case wstate.FlowIn(list, n):
				b := statusbar.Below{Top: x.Top, Name: n, Step: statusbar.Flow}
				queue, _ := queues.LoadOrStore(x.Top, work.SavedQueue(h.Memory, env, filepath.FromSlash(x.Top)))
				if q := queue.(func() work.Waiting)(); !q.Read.IsZero() {
					b.Counts = map[string]int{"Q": len(q.Packages)}
				}
				ps = append(ps, b)
			}
		}
		for _, n := range names {
			_ = above.Watch(n, ps)
		}
		for _, top := range se {
			_, _ = h.Workspace(top) // its band gives the feed
		}
	}
}

// feedOf says whether the folder of fs is an SE project now. A foreign project gets no feed: SE keeps no file there (AB5
// B2). A project that left SE loses its feed: an old one would show the hub as down there for ever.
func feedOf(fs sio.Files) func(top string) (statusbar.Files, bool) {
	left := false // the feed was taken away already
	return func(string) (statusbar.Files, bool) {
		if sio.IsProject(fs) {
			left = false
			return ofProject{fs}, true
		}
		if !left {
			left = fs.Remove(statusbar.File, statusbar.Instance) == nil
		}
		return nil, false
	}
}

// ofProject is the feed's files port of a project. A look takes a moment, and the person may delete the project in it: a
// write asks again, for it would make the folder anew.
type ofProject struct{ sio.Files }

func (f ofProject) Write(p string, data []byte, by string) error {
	if !sio.IsProject(f.Files) {
		return sio.ErrNotFound
	}
	return f.Files.Write(p, data, by)
}

// feeder gives the starter of the band part: for the workspace at top it keeps the feed of files(top) right on the clock
// c, until its stop, and gives each to took. A look where files says the folder is no SE project writes nothing.
func feeder(c sio.Clock, notes func(top string) func() statusbar.Notes, files func(top string) (statusbar.Files, bool), took func(top string, f statusbar.Feed) error) func(top string, h sio.Hub) func() {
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
					_ = (&statusbar.Writer{Files: fs, Clock: c, Notes: n, Took: func(f statusbar.Feed) { _ = took(top, f) }}).Refresh(h)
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
