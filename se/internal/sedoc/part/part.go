// Package part is the part of the module sedoc (MOD1.9.2 H2): the write gate of SE documents as the hub asks it. It is a
// package of its own, for the other modules use only the templates.
package part

import (
	"errors"

	"se/internal/errid"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/std"
)

// Run makes sedoc the responder of doc/create, doc/patch, doc/get and doc/render in each workspace the hub opens (SET1.1, D1).
func Run(h module.Host) (func(), error) {
	env := h.Env
	h.Each(func(top string, hb sio.Hub) func() { return start(h.Memory, env, top, hb, h.Refused) })
	return func() {}, nil
}

// start starts sedoc on the bus h of the workspace at top and gives its stop.
func start(mem *files.Memory, env map[string]string, top string, h sio.Hub, told func(error)) func() {
	p, err := h.Port(sedoc.ModuleName)
	if err != nil {
		return func() {}
	}
	stop, err := (&Documents{Service: sedoc.Service{Files: gate.Files(sedoc.ModuleName, env, writer(world.Disk(mem, env, top)), told), Top: top, Std: std.FS}, Clock: clock.Real{},
		Changed: func() ([]string, error) { return changed(p) }, Permit: func(a *msg.Action) error { return permitted(p, a) }}).Serve(p)
	if err != nil {
		return func() {}
	}
	return stop
}

// writer gives the files door disk to the writer of the documents (Owners).
func writer(disk files.Real) files.Real {
	disk.Rules.Owners = Owners(disk.Rules.Owners)
	return disk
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
