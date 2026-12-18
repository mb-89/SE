package main

import (
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/vc"
)

// vcPart is the part of the daemon that answers vc/read in each workspace it opens, over the workspace's Git
// (PS1.5): the Work module reads the history through it, with no command line in between. MOD1.12 moves it into the
// vc module program.
func vcPart() hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return startVCRead(top, hb) })
		return func() {}, nil
	}
}

// startVCRead answers vc/read on h over the Git of the workspace at top, and gives the stop.
func startVCRead(top string, h sio.Hub) func() {
	p, err := h.Port(vc.ModuleName)
	if err != nil {
		return func() {}
	}
	g := &vcs.Real{Dir: top, Local: resolve.BuiltinTable().Local}
	stop, err := p.Answer("vc/read", func(ask msg.Message) ([]msg.Message, error) {
		data, err := msg.Encode(ask)
		if err != nil {
			return nil, err
		}
		m, err := vc.Serve(g, data)
		if err != nil {
			return nil, err
		}
		return []msg.Message{m}, nil
	})
	if err != nil {
		_ = g.Close()
		return func() {}
	}
	return func() { stop(); _ = g.Close() }
}
