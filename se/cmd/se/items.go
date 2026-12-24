package main

import (
	"maps"
	"path/filepath"
	"sync"
	"sync/atomic"

	"se/internal/gate"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/io/watch"
	"se/internal/items"
	"se/internal/items/index"
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/resolve"
	"se/internal/state"
)

// itemsPart is the part of the module items: it runs the item index in each workspace (IT1.1, IT1.2), answers the requests
// of items and follows the changes of the files.
func itemsPart(h host.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() { return startItems(h.Memory, h.Env, top, hb, true, h.Refused) })
	return func() {}, nil
}

// indexFolder gives the folder in which SE keeps what it knows of the files of the workspace at top.
func indexFolder(env map[string]string, top string) (string, error) {
	if env[hub.DirEnv] != "" { // a hub of its own folder, of a test or of development, never touches the person's index
		return filepath.Join(hubDir(env), "items", hub.Workspace(top)), nil
	}
	return index.Folder(osdoor.Real{}, hub.Workspace(top))
}

// memoryFile is the name of the kept memory of the files in that folder (files.Keep).
const memoryFile = "files.gob"

// remembers gives each part of a process the memory mem, and keeps that over a restart: the parts open a project file
// only when the file changed (files.Keep). name is the file: two programs never write one.
func remembers(mem *files.Memory, name string) func(host.Part) host.Part {
	var mu sync.Mutex
	stops := map[string]func(){} // by the top folder
	forget := func(top string) { // when a workspace stops: its folder can be gone for good, as a worktree is after its work
		if programs.StampOf(top) != "" {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if stop := stops[top]; stop != nil {
			stop()
			delete(stops, top)
		}
		vcs.Forget(mem, top)
	}
	return func(p host.Part) host.Part {
		return func(h host.Host) (func(), error) {
			h.Memory = mem
			if h.AtWork != nil {
				h.AtWork(mem.AtWork().In)
			}
			h.Each(func(top string, _ sio.Hub) func() {
				mu.Lock()
				defer mu.Unlock()
				gone := func() { forget(top) }
				if stops[top] != nil || programs.StampOf(filepath.Join(top, sio.ProjectFile)) == "" {
					return gone // SE keeps nothing of a folder that is no SE project
				}
				if folder, err := indexFolder(h.Env, top); err == nil {
					if _, err := statedir.Open(folder, top); err == nil {
						stops[top] = mem.Keep(folder, name, top, resolve.BuiltinTable().Local, clock.Real{})
					}
				}
				if stop := stops[top]; stop != nil && !sio.IsProject(disk(items.ModuleName, mem, h.Env, top, h.Refused)) { // the se.yaml of another tool
					stop()
					delete(stops, top)
				}
				return gone
			})
			end, err := p(h)
			return func() {
				mu.Lock()
				for top, stop := range stops { // first: then no part waits for the kept memory any more
					stop()
					delete(stops, top)
				}
				mu.Unlock()
				end()
			}, err
		}
	}
}

// startItems answers the requests of items on h for the workspace at top, and gives the stop. With watches the index
// of an SE project starts at once, so that the first ask finds it warm; a folder that is no SE project gets its index
// at the first ask, as no command of SE may come. A process with no daemon watches no files: it ends soon.
func startItems(mem *files.Memory, env map[string]string, top string, h sio.Hub, watches bool, told func(error)) func() {
	p, err := h.Port(items.ModuleName)
	if err != nil {
		return func() {}
	}
	folder, err := indexFolder(env, top)
	if err != nil {
		return func() {}
	}
	table, tree := resolve.BuiltinTable(), world.Disk(mem, env, top)
	maps.Copy(tree.Rules.Owners, table.Items) // items/put writes these for their modules, and no other part does
	fs, local := gate.For(items.ModuleName, sio.IO{Env: env, Refused: told, Files: files.Patient(tree)}).Files, table.Local
	owned, stopSteps := followSteps(p)
	o := index.KeepOptions{Options: index.Options{Port: p, Tree: fs, Store: &lateStore{dir: folder, repo: top}, Root: top}, Clock: clock.Real{},
		Also: func(p string) bool { return process.ModelFile(p) || owned(p) || p == state.UnderWayPath },
		// The record of a se push tells the parts that wait for its end.
		Local: func(p string) bool { return p != state.UnderWayPath && files.IsLocal(local, p) || files.IsTemp(p) }}
	if watches {
		o.Now = sio.IsProject(disk(items.ModuleName, mem, env, top, told)) // the start of the workspace waits for this one
		o.Open = func() (sio.Watcher, error) {
			w, err := watch.Open(top)
			if err != nil {
				return nil, err
			}
			return world.Git(mem, top).Follow(w), nil // the parts then share a look at the tree
		}
	}
	stop, err := index.Keep(o)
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
