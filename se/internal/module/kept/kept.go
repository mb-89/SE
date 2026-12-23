// Package kept is what a program of SE that runs parts keeps from one start to the next: what it knows of the files and of git. So it
// reads a file again only when it changed.
package kept

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/resolve"
)

// Folder gives the folder in which SE keeps what it knows of the files of the workspace at top.
func Folder(env map[string]string, top string) (string, error) {
	if env[sio.HubDirEnv] != "" { // a hub of its own folder, of a test or of development, never touches the person's index
		return filepath.Join(statedir.OfHub(env), "items", statedir.Workspace(top)), nil
	}
	root, err := statedir.Root(osdoor.Real{}, statedir.Workspace(top))
	return filepath.Join(root, "items"), err
}

// File is the name of the kept memory of the files in that folder (files.Keep).
const File = "files.gob"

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

// Remembers gives each part of a process the memory mem, and keeps that over a restart: the parts open a project file
// only when the file changed (files.Keep). name is the file.
func Remembers(mem *files.Memory, name string) func(module.Part) module.Part {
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
	folder, err := Folder(env, top)
	if err != nil {
		return nil
	}
	if _, err := statedir.Open(folder, top); err != nil {
		return nil
	}
	stop := mem.Keep(folder, name, top, resolve.BuiltinTable().Local, clock.Real{})
	if !sio.IsProject(world.Disk(mem, env, top)) { // the se.yaml of another tool
		stop()
		return nil
	}
	return stop
}

// Memory gives the memory of this process. It keeps what git said, for the next process (vcs.Keep): in the state folder,
// or for a test or development hub in the folder of that one.
func Memory(env map[string]string) *files.Memory {
	mem := files.NewMemory()
	dir, err := filepath.Join(env[sio.HubDirEnv], "git"), error(nil)
	if env[sio.HubDirEnv] == "" {
		dir, err = statedir.Root(osdoor.Real{}, "git")
	}
	if err == nil {
		vcs.Keep(mem, dir)
	}
	return mem
}

// Environ gives the environment of this process.
func Environ() map[string]string {
	env := map[string]string{}
	for _, kv := range (osdoor.Real{}).Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	return env
}

// Parts gives the parts with the memory mem, which the program keeps in the file name: two programs never write one file.
func Parts(mem *files.Memory, name string, parts map[string]module.Part) map[string]module.Part {
	keeps := Remembers(mem, name)
	for n, p := range parts {
		parts[n] = keeps(p)
	}
	return parts
}
