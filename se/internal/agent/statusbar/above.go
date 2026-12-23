package statusbar

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"sync"

	"se/internal/io/files"
	"se/internal/io/releases"
)

// FoldersFile holds, in the installation, the feed of each folder above projects, by the folder: a session with several
// repositories starts there. The folder is not SE's, so SE writes nothing in it. The feed "" is for any other folder with
// no project: it says which SE runs.
const FoldersFile = "folders.json"

// Project is one project in the feed of the folder above it.
type Project struct {
	Name   string         `json:"name"` // its folder
	Counts map[string]int `json:"counts,omitempty"`
	Step   string         `json:"step,omitempty"`
}

// Above keeps the feeds of the folders above projects. Its feed of a project is the one that the project's own band shows.
type Above struct {
	Files Files
	Path  string        // of FoldersFile
	Date  func() string // Feed.Date
	Door  func() int    // Feed.Door
	// Same says whether two names are of one folder: the harness, git and the system each write a path in their own way, with
	// other separators, a short name of Windows, another case, or through a link. nil: no two are.
	Same func(a, b string) bool
	On   func() bool // SE is installed: else no bar reads the file, and it is written for a folder above projects only
	Born string      // tells this daemon from the one before (Mark)

	mu      sync.Mutex
	feeds   map[string]Feed // by the top folder of a project, with slashes
	folders map[string][]Below
	written map[string]Feed // what stands in the file; nil: not read yet. Only the daemon writes it
	news    int             // how often a file that a band reads changed
}

// Mark names the state of all files that a band reads: the feeds, FoldersFile and what RUNME would take. While it stays, a
// band opens none of them. The local door gives it (localdoor.Alive).
func (a *Above) Mark() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.Born + "-" + strconv.Itoa(a.news)
}

// News says that a file that a band reads changed by another hand than Take and Watch.
func (a *Above) News() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.news++
}

// Left says that the project at top has no feed any more.
func (a *Above) Left(top string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.feeds, filepath.ToSlash(top))
	a.news++
}

// Below is a project below a folder: its top folder, and what its band says when SE has no feed of it.
type Below struct {
	Top, Name, Step string
	Counts          map[string]int
}

// Known says whether this daemon keeps the feed of the folder already.
func (a *Above) Known(folder string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.folders[folder]
	return ok
}

// Names gives the names under which feeds of the folder stand, also those of the daemon before: a session asks by the name
// that it started with. With look it asks the disk whether another name is of the same folder.
func (a *Above) Names(folder string, look bool) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.DeleteFunc(slices.Sorted(maps.Keys(a.read())), func(k string) bool {
		return k == "" || filepath.ToSlash(k) != filepath.ToSlash(folder) && !(look && a.Same != nil && a.Same(k, folder))
	})
}

// Start writes the feed "".
func (a *Above) Start() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.write()
}

// Watch keeps the feed of the folder above the projects ps. With no project the folder has no feed.
func (a *Above) Watch(folder string, ps []Below) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.folders == nil {
		a.folders = map[string][]Below{}
	}
	for i := range ps {
		ps[i].Top = filepath.ToSlash(ps[i].Top)
	}
	a.folders[folder] = ps
	return a.write()
}

// Take gets the feed f of the project at top.
func (a *Above) Take(top string, f Feed) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.feeds == nil {
		a.feeds = map[string]Feed{}
	}
	top = filepath.ToSlash(top) // the hub names it as the system does
	if old, ok := a.feeds[top]; !ok || !reflect.DeepEqual(old, f) {
		a.news++
	}
	a.feeds[top] = f
	return a.write()
}

func (a *Above) read() map[string]Feed {
	if a.written == nil {
		if b, err := a.Files.Read(a.Path); err != nil || json.Unmarshal(b, &a.written) != nil || a.written == nil {
			a.written = map[string]Feed{} // the next write makes it whole
		}
	}
	return a.written
}

// write writes the feeds of the folders when one of them changed. The caller holds the lock.
func (a *Above) write() error {
	if len(a.folders) == 0 && !a.On() {
		return nil
	}
	old := a.read()
	all := maps.Clone(old)
	all[""] = a.sum(nil)
	for folder, ps := range a.folders {
		if len(ps) == 0 {
			delete(all, folder)
			continue
		}
		all[folder] = a.sum(ps)
	}
	b, err := json.Marshal(all)
	if was, _ := json.Marshal(old); err != nil || slices.Equal(was, b) {
		return err
	}
	if err := a.Files.Write(a.Path, b, files.Installer); err != nil {
		return err // the next write tries again
	}
	a.written = all
	a.news++
	return nil
}

// sum gives the feed of a folder above the projects ps. A project that SE has not read yet is not in the counts.
func (a *Above) sum(ps []Below) Feed {
	out := Feed{V: 1, Version: releases.This, Date: a.Date(), Door: a.Door(), Counts: map[string]int{}}
	for _, p := range ps {
		f, ok := a.feeds[p.Top]
		if !ok {
			f.Step, f.Counts = p.Step, p.Counts
		}
		for k, n := range f.Counts {
			out.Counts[k] += n
		}
		out.Part = out.Part || f.Part
		out.Projects = append(out.Projects, Project{Name: p.Name, Counts: f.Counts, Step: f.Step})
	}
	return out
}
