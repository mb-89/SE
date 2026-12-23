package statusbar

import (
	"encoding/json"
	"maps"
	"slices"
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
	On    func() bool   // SE is installed: else no bar reads the file, and it is written for a folder above projects only

	mu      sync.Mutex
	feeds   map[string]Feed // by the top folder of a project
	folders map[string][]Below
	written map[string]Feed // what stands in the file; nil: not read yet. Only the daemon writes it
}

// Below is a project below a folder: its top folder, and what its band says when SE has no feed of it.
type Below struct {
	Top, Name, Step string
	Counts          map[string]int
}

// Holds says whether the folder has a feed, also one of the daemon before; known: this daemon keeps it already.
func (a *Above) Holds(folder string) (holds, known bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, known = a.folders[folder]; known {
		return true, true
	}
	_, holds = a.read()[folder]
	return holds, false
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
