package work

import (
	"path/filepath"

	sio "se/internal/io"
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/work/known"
)

// Part gives the part of the Work module (MOD1.9.2 H2): in each workspace it runs the module (Start), with the person's
// queue that se-flow saved on this machine. doors gives the files and the Git of a workspace, as far as the manifest names them.
func Part(doors func(h host.Host, top string) sio.IO, model Model, merges func(f sio.Files, g sio.VersionControl) Merges) host.Part {
	return func(h host.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() {
			x := doors(h, top)
			m := New(nil, x.Files, model, merges(x.Files, x.VCS))
			m.Queue = known.SavedQueue(h.Env, top, func(string) (string, error) { return sio.Origin(x.VCS) })
			return start(m, top, hb)
		})
		return func() {}, nil
	}
}

// Start runs the Work module on h for the workspace at top, whose files f reaches (WQ1.2, DEC-U46): the one writer of
// work/state, and the answer to next/get. It gives the stop. A module that cannot start answers nothing, and a reader
// of work/state sees that it is not known. It is for a process that lives as long as one command (NoMerges).
func Start(top string, f sio.Files, model Model, h sio.Hub) func() {
	return start(New(nil, f, model, NoMerges{}), top, h)
}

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
