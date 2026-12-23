package main

import (
	"maps"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/io/watch"
	"se/internal/items"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/state"
)

// itemsPart is the part of the module items: it runs the item index in each workspace (IT1.1, IT1.2), answers the requests
// of items and follows the changes of the files.
func itemsPart(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() { return startItems(h.Memory, h.Env, top, hb, true) })
	return func() {}, nil
}

// indexFolder gives the folder in which SE keeps what it knows of the files of the workspace at top.
func indexFolder(env map[string]string, top string) (string, error) {
	if env[hub.DirEnv] != "" { // a hub of its own folder, of a test or of development, never touches the person's index
		return filepath.Join(hubDir(env), "items", hub.Workspace(top)), nil
	}
	return items.Folder(osdoor.Real{}, hub.Workspace(top))
}

// memoryFile is the name of the kept memory of the files in that folder (files.Keep).
const memoryFile = "files.gob"

// keptPlaces are the projects whose memory of the files a process keeps, by the top folder.
type keptPlaces struct {
	mu sync.Mutex // held for a moment only: nothing reads a disk under it
	of map[string]*keptPlace
}

// keptPlace is one of them. Its lock is its own: a folder that does not answer holds no other project.
type keptPlace struct {
	mu   sync.Mutex
	stop func() // nil: it is not kept
}

// look runs keep for the project at top, which gives its stop, unless the project is kept.
func (k *keptPlaces) look(top string, keep func() (stop func())) {
	k.mu.Lock()
	p := k.of[top]
	if p == nil {
		p = &keptPlace{}
		if k.of == nil {
			k.of = map[string]*keptPlace{}
		}
		k.of[top] = p
	}
	k.mu.Unlock()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stop == nil {
		p.stop = keep()
	}
}

// end stops every keeping. One whose folder does not answer is left: the process ends.
func (k *keptPlaces) end() {
	k.mu.Lock()
	places := slices.Collect(maps.Values(k.of))
	k.of = nil
	k.mu.Unlock()
	for _, p := range places {
		if p.mu.TryLock() {
			if p.stop != nil {
				p.stop()
			}
			p.mu.Unlock()
		}
	}
}

// remembers gives each part of a process the memory mem, and keeps that over a restart: the parts open a project file
// only when the file changed (files.Keep). name is the file.
func remembers(mem *files.Memory, name string) func(module.Part) module.Part {
	places := &keptPlaces{}
	return func(p module.Part) module.Part {
		return func(h module.Host) (func(), error) {
			h.Memory = mem
			h.Each(func(top string, _ sio.Hub) func() {
				places.look(top, func() func() { return keepMemory(mem, name, h.Env, top) })
				return nil
			})
			end, err := p(h)
			return func() {
				places.end() // first: then no part waits for the kept memory any more
				end()
			}, err
		}
	}
}

// keepMemory keeps mem for the project at top in the file name, and gives the stop; nil: SE keeps nothing of a folder that is no
// SE project.
func keepMemory(mem *files.Memory, name string, env map[string]string, top string) func() {
	if programs.StampOf(filepath.Join(top, sio.ProjectFile)) == "" {
		return nil
	}
	folder, err := indexFolder(env, top)
	if err != nil {
		return nil
	}
	if _, err := statedir.Open(folder, top); err != nil {
		return nil
	}
	stop := mem.Keep(folder, name, top, world.Table(mem).Local, clock.Real{})
	if !sio.IsProject(disk(mem, env, top)) { // the se.yaml of another tool
		stop()
		return nil
	}
	return stop
}

// startItems answers the requests of items on h for the workspace at top, and gives the stop. With watches the index
// of an SE project starts at once, so that the first ask finds it warm; a folder that is no SE project gets its index
// at the first ask, as no command of SE may come. A process with no daemon watches no files: it ends soon.
func startItems(mem *files.Memory, env map[string]string, top string, h sio.Hub, watches bool) func() {
	p, err := h.Port(items.ModuleName)
	if err != nil {
		return func() {}
	}
	folder, err := indexFolder(env, top)
	if err != nil {
		return func() {}
	}
	table, tree := world.Table(mem), world.Disk(mem, env, top)
	tree.Rules.Owners = maps.Clone(tree.Rules.Owners)
	maps.Copy(tree.Rules.Owners, table.Items) // items/put writes these for their modules, and no other part does
	fs, local := files.Patient(tree), table.Local
	owned, stopSteps := followSteps(p)
	o := items.KeepOptions{Options: items.Options{Port: p, Tree: fs, Store: &lateStore{dir: folder, repo: top}, Root: top}, Clock: clock.Real{},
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
