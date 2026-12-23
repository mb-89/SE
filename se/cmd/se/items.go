package main

import (
	"maps"
	"sync"
	"sync/atomic"

	"se/internal/hub/core"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/statedir"
	"se/internal/io/watch"
	"se/internal/items"
	"se/internal/module"
	"se/internal/module/kept"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/resolve"
	"se/internal/state"
)

// itemsPart is the part of the module items: it runs the item index in each workspace (IT1.1, IT1.2), answers the requests
// of items and follows the changes of the files.
func itemsPart(me core.Build) module.Part {
	return func(h module.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return startItems(h.Memory, h.Env, top, hb, me, true) })
		return func() {}, nil
	}
}

// startItems answers the requests of items on h for the workspace at top, and gives the stop. With watches the index
// of an SE project starts at once, so that the first ask finds it warm; a folder that is no SE project gets its index
// at the first ask, as no command of SE may come. A process with no daemon watches no files: it ends soon.
func startItems(mem *files.Memory, env map[string]string, top string, h sio.Hub, me core.Build, watches bool) func() {
	p, err := h.Port(items.ModuleName)
	if err != nil {
		return func() {}
	}
	folder, err := kept.Folder(env, top)
	if err != nil {
		return func() {}
	}
	table, tree := resolve.BuiltinTable(), world.Disk(mem, env, top)
	maps.Copy(tree.Rules.Owners, table.Items) // items/put writes these for their modules, and no other part does
	fs, local := files.Patient(tree), table.Local
	owned, stopSteps := followSteps(p)
	o := items.KeepOptions{Options: items.Options{Port: p, Tree: fs, Store: &lateStore{dir: folder, repo: top}, Root: top, Build: me.Kept()}, Clock: clock.Real{},
		Also: func(p string) bool { return process.ModelFile(p) || owned(p) || p == state.UnderWayPath },
		// The record of a se push tells the parts that wait for its end.
		Local: func(p string) bool { return p != state.UnderWayPath && files.IsLocal(local, p) || files.IsTemp(p) }}
	if watches {
		o.Now = sio.IsProject(disk(mem, env, top)) // the start of the workspace waits for this one
		o.Source = func() (sio.Watcher, error) { return watch.Open(top) }
	}
	stop, err := items.Keep(o)
	if err != nil {
		stopSteps()
		return func() {}
	}
	return func() { stop(); stopSteps() }
}

// followSteps says of a path whether a step of the process owns it, as steps/resolved is now: the state of the steps
// follows these files, whatever their kind. stop ends it.
func followSteps(p sio.HubPort) (owned func(path string) bool, stop func()) {
	var owners atomic.Pointer[files.Owners]
	set := func(v sio.Value) {
		o := files.Owners{}
		for _, m := range v.Messages {
			if s, ok := m.(*msg.Step); ok {
				for _, q := range s.Owns {
					o[q] = s.ID
				}
			}
		}
		owners.Store(&o)
	}
	stop, err := p.Watch("steps/resolved", set)
	if err != nil {
		stop = func() {}
	}
	v, _ := p.Read("steps/resolved")
	set(v)
	return func(path string) bool { return owners.Load().Owner(path) != "" }, stop
}

// lateStore is the state folder dir, made at the first read or write: a process that never asks the index makes none.
type lateStore struct {
	dir, repo string
	once      sync.Once
	r         *statedir.Real
	err       error
}

func (s *lateStore) open() error {
	s.once.Do(func() { s.r, s.err = statedir.Open(s.dir, s.repo) })
	return s.err
}

func (s *lateStore) Read(name string) ([]byte, error) {
	if err := s.open(); err != nil {
		return nil, err
	}
	return s.r.Read(name)
}

func (s *lateStore) Write(name string, data []byte) error {
	if err := s.open(); err != nil {
		return err
	}
	return s.r.Write(name, data)
}
