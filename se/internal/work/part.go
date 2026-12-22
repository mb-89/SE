package work

import (
	"path/filepath"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module"
	"se/internal/msg"
)

// Run is the part of the Work module (MOD1.9.2 H2): in each workspace it runs the module (Start), with the person's
// queue that se-flow saved on this machine.
func Run(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		return start(&Module{Files: files.Real{Root: top, Clock: clock.Real{}, Memory: h.Memory}, Queue: savedQueue(h.Env,
			func() string { return gitSettings(top) }, func() (string, error) { return originOf(h.Memory, top) })}, top, hb)
	})
	return func() {}, nil
}

// Start runs the Work module on h for the workspace at top, whose files f reaches (WQ1.2, DEC-U46): the one writer of
// work/state, and the answer to next/get. It gives the stop. A module that cannot start answers nothing, and a reader
// of work/state sees that it is not known.
func Start(top string, f sio.Files, h sio.Hub) func() { return start(&Module{Files: f}, top, h) }

func start(m *Module, top string, h sio.Hub) func() {
	p, err := h.Port(ModuleName)
	if err != nil {
		return func() {}
	}
	m.Port = p
	if top != "" {
		m.Folder = filepath.Base(filepath.Clean(top))
	}
	end, err := p.Answer(NextName, func(ask msg.Message) ([]msg.Message, error) {
		_ = m.Refresh(true) // the tree of now: the news of an edit or a commit of a moment ago may be on its way
		return m.Ask(ask)
	})
	if err != nil {
		return func() {}
	}
	ends := []func(){end}
	for name, answer := range map[string]func(msg.Message) ([]msg.Message, error){BacklogName: m.Backlog, UnbacklogName: m.Unbacklog} {
		if end, err := p.Answer(name, answer); err == nil {
			ends = append(ends, end)
		}
	}
	stop, err := m.Run()
	if err != nil {
		stop = func() {} // next/get still answers: each ask reads anew
	}
	return func() {
		stop()
		for _, end := range ends {
			end()
		}
	}
}
