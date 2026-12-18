package vc

import (
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/resolve"
)

// Run is the vc module's part (MOD1.12): it answers vc/read in each workspace the hub opens, over the workspace's
// Git (PS1.5): the Work module reads the history through it, with no command line in between. It also answers
// ids/take (VC2.6), with one set of given IDs for the module host, so two takers never get one ID.
func Run(h module.Host) (func(), error) {
	env := h.Env
	ids := NewIDs()
	h.Each(func(top string, hb sio.Hub) func() { return startVCRead(env, top, hb, ids) })
	return func() {}, nil
}

// startVCRead answers vc/read and ids/take on h over the Git and the files of the workspace at top, and gives the
// stop.
func startVCRead(env map[string]string, top string, h sio.Hub, ids *IDs) func() {
	p, err := h.Port(ModuleName)
	if err != nil {
		return func() {}
	}
	g := &vcs.Real{Dir: top, Local: resolve.BuiltinTable().Local}
	stop, err := p.Answer("vc/read", func(ask msg.Message) ([]msg.Message, error) {
		data, err := msg.Encode(ask)
		if err != nil {
			return nil, err
		}
		m, err := Serve(g, data)
		if err != nil {
			return nil, err
		}
		return []msg.Message{m}, nil
	})
	if err != nil {
		_ = g.Close()
		return func() {}
	}
	fs := diskOf(env, top)
	w := Workspace{Files: fs, VCS: g, IDs: ids, By: files.Owners(resolve.BuiltinTable().Owners).Owner("se.yaml")}
	stopTake, err := p.Answer("ids/take", func(ask msg.Message) ([]msg.Message, error) { return TakeAsk(w, ask) })
	if err != nil {
		stop()
		_ = g.Close()
		return func() {}
	}
	return func() { stopTake(); stop(); _ = g.Close() }
}

// diskOf gives the files of the workspace at top, with the owned and local paths of the modules (MOD1.5).
func diskOf(env map[string]string, top string) sio.Files {
	home := env["HOME"]
	if home == "" {
		home = env["USERPROFILE"]
	}
	temp := "/tmp"
	for _, k := range []string{"TMPDIR", "TEMP", "TMP"} {
		if d := env[k]; d != "" {
			temp = d
			break
		}
	}
	owned := resolve.BuiltinTable()
	return files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: temp,
		Install: home + "/.se", Home: home}, Clock: clock.Real{}}
}

// Start answers vc/read and ids/take in the workspace at top on the bus h, for a process with no hub (HUB1.3), and
// gives the stop.
func Start(env map[string]string, top string, h sio.Hub) func() {
	return startVCRead(env, top, h, NewIDs())
}
