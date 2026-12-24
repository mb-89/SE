package work

import (
	"path/filepath"

	sio "se/internal/io"
	"se/internal/module/host"
	"se/internal/msg"
	pstate "se/internal/state"
)

// Part is the part of the Work module (MOD1.9.2 H2): in each workspace it runs the module (Start), with the person's
// queue that se-flow saved on this machine. doors gives the files and the Git of a workspace, as the manifest names them.
func Part(doors func(h host.Host, top string) sio.IO) host.Part {
	return func(h host.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() {
			x := doors(h, top)
			return start(&Module{Files: x.Files, Queue: SavedQueue(h.Memory, h.Env, top),
				Merges: &pstate.Merges{Files: x.Files, Git: x.VCS}}, top, hb)
		})
		return func() {}, nil
	}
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
	if m.Behind == nil {
		m.Behind = HubGit{p}.Behind
	}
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
	stop, err := m.Run()
	if err != nil {
		stop = func() {} // next/get still answers: each ask reads anew
	}
	return func() {
		stop()
		end()
	}
}
