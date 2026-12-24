// Package part is the part of the sedoc module: in each workspace the hub opens, the write gate of SE documents. It is a package of
// its own: the documents are a library of other modules, and only the part asks the gate, the disk and the clock.
package part

import (
	"errors"

	"se/internal/errid"
	"se/internal/gate"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/files/owns"
	sio "se/internal/io/port"
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/std"
)

// Run is the part of the sedoc module (MOD1.9.2 H2): it makes sedoc, the write gate of SE documents, the responder
// of doc/create, doc/patch, doc/get and doc/render in each workspace the hub opens (SET1.1, D1).
func Run(h host.Host) (func(), error) {
	env := h.Env
	h.Each(func(top string, hb sio.Hub) func() {
		return start(files.Of(files.Of(h.Memory)), env, top, hb, h.Refused)
	})
	return func() {}, nil
}

// start starts sedoc on the bus h of the workspace at top and gives its stop.
func start(mem *files.Memory, env map[string]string, top string, h sio.Hub, told func(error)) func() {
	p, err := h.Port(sedoc.ModuleName)
	if err != nil {
		return func() {}
	}
	home := sio.Home(env)
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	fs := gate.Files(sedoc.ModuleName, env, files.Real{Root: top, Rules: files.Rules{Owners: sedoc.Owners(owns.Owners(owned.Owners)), Local: owned.Local,
		Temp: sio.Temp(env), Install: home + "/.se", Home: home}, Clock: clock.Real{}, Memory: mem}, told)
	stop, err := (&sedoc.Service{Files: fs, Top: top, Clock: clock.Real{}, Std: std.FS, Changed: func() ([]string, error) { return changed(p) },
		Permit: func(a *msg.Action) error { return permitted(p, a) }}).Serve(p)
	if err != nil {
		return func() {}
	}
	return stop
}

// permitted asks the sentinel for the action a, and gives its refusal.
func permitted(p sio.HubPort, a *msg.Action) error {
	ms, err := p.Call("sentinel/check", a)
	if err != nil {
		return err
	}
	if len(ms) == 1 {
		if v, ok := ms[0].(*msg.Verdict); ok {
			if v.Allow {
				return nil
			}
			return msg.Refuse(errid.ProcessPersonOnly, v.Cause, v.Expectation, v.Remedy)
		}
	}
	return errors.New("sentinel/check gave no verdict")
}

// changed asks vc for the files that differ from the last commit: a new file that is not among them is ignored.
func changed(p sio.HubPort) ([]string, error) {
	ms, err := p.Call("vc/read", &msg.Request{Kind: "vc/read", Args: map[string]any{"op": "changed"}, Actor: "agent"})
	if err != nil {
		return nil, err
	}
	if len(ms) == 1 {
		if it, ok := ms[0].(*msg.Item); ok {
			if all, ok := it.Fields["changed"].([]any); ok {
				out := make([]string, 0, len(all))
				for _, f := range all {
					s, _ := f.(string)
					out = append(out, s)
				}
				return out, nil
			}
			if all, ok := it.Fields["changed"].([]string); ok {
				return all, nil
			}
		}
	}
	return nil, errors.New("vc/read gave no list of changed files")
}
