package main

import (
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/items"
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/module/world/mygit"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/vc"
)

// vcPart is the part of the module vc: it answers vc/read in each workspace, over the workspace's Git (PS1.5): the Work
// module reads the history through it, with no command line in between. It also answers ids/take (VC2.6), with one set of
// given IDs for the process, so two takers never get one ID.
func vcPart() host.Part {
	ids := vc.NewIDs()
	return each(func(h host.Host, top string, hb sio.Hub) func() {
		p, err := hb.Port(vc.ModuleName)
		if err != nil {
			return func() {}
		}
		g := mygit.Real(files.Of(h.Memory), top)
		x := gate.For(vc.ModuleName, sio.IO{Env: h.Env, Refused: h.Refused, Files: world.Disk(files.Of(h.Memory), h.Env, top), VCS: g})
		w := vc.Workspace{Files: x.Files, VCS: x.VCS, IDs: ids, By: files.Owners(resolve.BuiltinTable().Owners).Owner("se.yaml"),
			Branches: vc.NewBranchIDs(),
			Used: func(prefix string, ids []string) ([]string, int, error) {
				return items.AskUsed(hb, vc.ModuleName, prefix, ids)
			}}
		stop, err := p.Answer("vc/read", func(ask msg.Message) ([]msg.Message, error) {
			data, err := msg.Encode(ask)
			if err != nil {
				return nil, err
			}
			m, err := vc.Serve(x.VCS, data)
			if err != nil {
				return nil, err
			}
			return []msg.Message{m}, nil
		})
		if err == nil {
			var stopTake func()
			if stopTake, err = p.Answer("ids/take", func(ask msg.Message) ([]msg.Message, error) { return vc.TakeAsk(w, ask) }); err == nil {
				return func() { stopTake(); stop(); _ = g.Close() }
			}
			stop()
		}
		_ = g.Close()
		return func() {}
	})
}
