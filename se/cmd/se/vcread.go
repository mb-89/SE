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

// startVC gives the starter of the module vc: it answers vc/read in a workspace, over the workspace's Git (PS1.5): the Work
// module reads the history through it, with no command line in between. It also answers ids/take (VC2.6), with one set of
// given IDs for the process, so two takers never get one ID. Its stop closes the Git.
func startVC() starter {
	ids := vc.NewIDs()
	return func(h host.Host, top string, hb sio.Hub) func() { return answerVC(h, top, hb, ids) }
}

func answerVC(h host.Host, top string, hb sio.Hub, ids *vc.IDs) func() {
	mem := files.Of(h.Memory)
	g := mygit.Real(mem, top)
	none := func() { _ = g.Close() }
	p, err := hb.Port(vc.ModuleName)
	if err != nil {
		none()
		return func() {}
	}
	x := gate.For(vc.ModuleName, sio.IO{Env: h.Env, Refused: h.Refused, Files: world.Disk(mem, h.Env, top), VCS: g})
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
	if err != nil {
		none()
		return func() {}
	}
	w := vc.Workspace{Files: x.Files, VCS: x.VCS, IDs: ids, By: files.Owners(resolve.BuiltinTable().Owners).Owner("se.yaml"),
		Branches: vc.NewBranchIDs(),
		Used: func(prefix string, ids []string) ([]string, int, error) {
			return items.AskUsed(hb, vc.ModuleName, prefix, ids)
		}}
	stopTake, err := p.Answer("ids/take", func(ask msg.Message) ([]msg.Message, error) { return vc.TakeAsk(w, ask) })
	if err != nil {
		stop()
		none()
		return func() {}
	}
	return func() { stopTake(); stop(); none() }
}
