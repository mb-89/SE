package main

import (
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/state"
	"se/internal/vc"
)

// vcPart is the part of the module vc: it answers vc/read in each workspace, over the workspace's Git (PS1.5): the Work
// module reads the history through it, with no command line in between. It also answers ids/take (VC2.6), with one set of
// given IDs for the process, so two takers never get one ID.
func vcPart(h module.Host) (func(), error) {
	ids := vc.NewIDs()
	h.Each(func(top string, hb sio.Hub) func() {
		g := gitOf(h.Memory, top)
		go state.Flow(g) // the guard of a push needs what it asks, and a tool call waits 1.8 s: git tells it before
		return startVCRead(g, h.Memory, h.Env, top, hb, ids)
	})
	return func() {}, nil
}

// gitOf gives the Git that answers vc/read for the workspace at top.
func gitOf(mem *files.Memory, top string) *vcs.Real {
	return world.Git(mem, top)
}

// startVCRead answers vc/read and ids/take on h over the Git g and the files of the workspace at top, and gives the
// stop, which closes g.
func startVCRead(g *vcs.Real, mem *files.Memory, env map[string]string, top string, h sio.Hub, ids *vc.IDs) func() {
	p, err := h.Port(vc.ModuleName)
	if err != nil {
		_ = g.Close()
		return func() {}
	}
	x := gate.For(vc.ModuleName, sio.IO{Env: env, Files: world.Disk(mem, env, top), VCS: g})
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
		_ = g.Close()
		return func() {}
	}
	w := vc.Workspace{Files: x.Files, VCS: x.VCS, IDs: ids, By: files.Owners(resolve.BuiltinTable().Owners).Owner("se.yaml"),
		Branches: vc.NewBranchIDs(),
		Used: func(prefix string, ids []string) ([]string, int, error) {
			return items.AskUsed(h, vc.ModuleName, prefix, ids)
		}}
	stopTake, err := p.Answer("ids/take", func(ask msg.Message) ([]msg.Message, error) { return vc.TakeAsk(w, ask) })
	if err != nil {
		stop()
		_ = g.Close()
		return func() {}
	}
	return func() { stopTake(); stop(); _ = g.Close() }
}
