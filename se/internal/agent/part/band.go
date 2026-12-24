package part

import (
	"path"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"se/internal/agent"
	"se/internal/agent/statusbar"
	"se/internal/gate"
	"se/internal/io/clock"
	"se/internal/io/files"
	sio "se/internal/io/port"
	"se/internal/io/vcs"
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/work/known"
	wstate "se/internal/work/state"
)

// The clock of the band part (AB5.4). Look is how often it looks when no write told it to: for the age of the queue, the
// notes, and a feed or a project that went. Rest is the least time between two looks: a check writes many values.
const (
	Look = time.Minute
	Rest = time.Second
)

// band keeps the status band's feed right in each workspace the hub opens (AB5.4): at once, and when a value that it shows
// is written. The notes name the port of the local door: the band asks there whether SE lives, so no write has to say it.
func band(h host.Host, notes func(top string) func() statusbar.Notes, above *statusbar.Above) {
	h.Each(func(top string, hb sio.Hub) func() {
		fs := gate.Files(agent.ModuleName, h.Env, world.Disk(files.Of(files.Of(h.Memory)), h.Env, top), h.Refused) // once, not at each look: it parses the manifests of the modules
		return feeder(clock.Real{}, notes, feedOf(fs, above.Left), above.Take)(top, hb)
	})
	_ = above.Start()
}

// below keeps the feed of the folder above the projects, for the events of a session that started there: a cloud session
// with several repositories does. The projects are the folders one down that are of SE, or that se-flow manages. The hub
// opens each of SE, as if a session worked there. A tool call looks only where a project can be new (statusbar.Above.Looks).
func below(h host.Host, above *statusbar.Above) func(event, cwd string) {
	fs := world.Disk(files.Of(h.Memory), h.Env, "")
	var queues sync.Map // the reader of the queue of each project that is not of SE, by its top folder
	return func(event, cwd string) {
		look := event == "SessionStart" || event == "UserPromptSubmit"
		folder, names, own := cwd, []string{cwd}, ""
		if at, in := fs.Holder(cwd); in { // the session's shell went into a checkout
			folder = path.Dir(at.Top)
			names = above.Names(folder, look)
			if at.SE { // a checkout that is not of SE is no reason to look
				own = path.Base(at.Top)
			}
		}
		if !look {
			names = slices.DeleteFunc(names, func(n string) bool { return !above.Looks(n, own, event == "PostToolUse") })
		}
		if len(names) == 0 {
			return
		}
		list := gate.Files(agent.ModuleName, h.Env, files.Real{Root: folder, Memory: files.Of(files.Of(h.Memory))}, h.Refused)
		var ps []statusbar.Below
		var se []string
		all := sio.Below(list, func(string) bool { return true })
		fresh := all
		if !look && own == "" {
			if fresh = above.New(folder, all); len(fresh) == 0 {
				return
			}
		}
		for _, n := range fresh {
			top := path.Join(filepath.ToSlash(folder), n)
			x, ok := fs.Holder(top)
			switch {
			case !ok || x.Path != ".":
			case x.SE:
				hubs := vcs.In(files.Of(files.Of(h.Memory)), filepath.FromSlash(x.Top)).Dir // the name that git gives, by which the hub knows a project
				ps, se = append(ps, statusbar.Below{Top: hubs, Name: n}), append(se, hubs)
			case wstate.FlowIn(list, n):
				b := statusbar.Below{Top: x.Top, Name: n, Step: statusbar.Flow}
				queue, _ := queues.LoadOrStore(x.Top, known.SavedQueue(h.Env, filepath.FromSlash(x.Top), func(top string) (string, error) {
					return vcs.Origin(files.Of(files.Of(h.Memory)), top)
				}))
				if q := queue.(func() known.Waiting)(); !q.Read.IsZero() {
					b.Counts = map[string]int{"Q": len(q.Packages)}
				}
				ps = append(ps, b)
			}
		}
		if len(ps) == 0 {
			news := above.New(folder, all)
			above.Without(folder, all, func(n string) bool {
				if !slices.Contains(news, n) {
					return true
				}
				in, err := list.List(n)
				return err != nil || len(in) > 0
			})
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
func feedOf(fs sio.Files, gone func(top string)) func(top string) (statusbar.Files, bool) {
	left := false // the feed was taken away already
	return func(top string) (statusbar.Files, bool) {
		if sio.IsProject(fs) {
			left = false
			return fs, true
		}
		if !left {
			left = fs.Remove(statusbar.File, statusbar.Instance) == nil
			gone(top)
		}
		return nil, false
	}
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
