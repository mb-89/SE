package main

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"time"

	"se/internal/app"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/settings"
)

// newWords gives the ear for what a person types in the chats of this daemon (settings.Words).
func newWords() *settings.Words {
	return &settings.Words{Read: harness.Lines, Wait: func() { <-clock.Real{}.After(100 * time.Millisecond) },
		Folder: func(record, cwd string) string { return realPath(harness.SessionFolder(record, cwd)) }, Pick: rand.IntN}
}

// realPath gives a folder with no link in its path, with slashes; "" stays.
func realPath(dir string) string {
	if dir == "" {
		return ""
	}
	if p, err := filepath.EvalSymlinks(filepath.FromSlash(dir)); err == nil {
		dir = p
	}
	return filepath.ToSlash(dir)
}

// startSettings starts the owner of settings/effective (ST1.1, ST1.2) of the workspace whose files f reaches, on the
// bus h. top is their folder. words holds what the person typed; nil: no agent changes a setting. It gives the owner, for the parts that read a setting right after an edit, and its stop. With no owner the
// value has no writer, and each reader says so.
func startSettings(f sio.Files, h sio.Hub, c sio.Clock, top string, words *settings.Words) (follow func() error, stop func()) {
	p, err := h.Port(settings.ModuleName)
	if err != nil {
		return nil, func() {}
	}
	s := &settings.Service{Port: p, Files: f, Elsewhere: app.OldSettings(), Words: words, Top: realPath(top), InRepo: func() bool {
		git, _ := vcs.Common(top, files.ReadWhole)
		_, err := os.Stat(git)
		return err == nil
	}}
	if stop, err = s.Serve(c); err != nil {
		return nil, func() {}
	}
	return s.Follow, stop
}

// lookEvery is how long a look at the settings holds for the calls that come after it. It is shorter than the time in
// which the index tells of a changed file (items.Window), and longer than the calls of one command are apart.
const lookEvery = 100 * time.Millisecond

// fresh is a hub on which each command sees the settings as their files hold them now: before a call, and before a read
// of settings/effective, it asks the owner of the settings for a look. The owner hears of a hand edit a moment after it,
// and se check can come sooner.
type fresh struct {
	sio.Hub
	clock sio.Clock
	mu    sync.Mutex
	at    time.Time // of the last look
}

// Port gives the port of the instance. Its calls and its reads look first.
func (f *fresh) Port(instance string) (sio.HubPort, error) {
	p, err := f.Hub.Port(instance)
	if err != nil {
		return nil, err
	}
	return freshPort{p, f}, nil
}

// look asks the owner for a look. With no answer the settings stay as they were written last.
func (f *fresh) look() {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.clock.Now()
	if !f.at.IsZero() && now.Sub(f.at) < lookEvery {
		return
	}
	if p, err := f.Hub.Port(cli.ModuleName); err == nil {
		_, _ = p.Call(settings.GetName, &msg.Request{Kind: settings.GetName, Args: map[string]any{"query": "project.name"}, Actor: "agent"})
	}
	f.at = now
}

type freshPort struct {
	sio.HubPort
	f *fresh
}

func (p freshPort) Call(name string, ask msg.Message) ([]msg.Message, error) {
	if name != settings.GetName && name != settings.SetName { // the owner answers these, and looks itself
		p.f.look()
	}
	return p.HubPort.Call(name, ask)
}

func (p freshPort) Read(name string, groups ...string) (sio.Value, error) {
	if name == settings.Name {
		p.f.look()
	}
	return p.HubPort.Read(name, groups...)
}
