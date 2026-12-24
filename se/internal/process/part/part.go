// Package part is the part of the Process module (MOD1.12): in each workspace the hub opens, the steps of the project and
// the sentinel, which answers guard/check. It is a package of its own: the process model is a library of other modules.
package part

import (
	"slices"

	"se/internal/gate"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/resolve"
	"se/internal/state"
	"se/internal/testsel"
)

// Run is the part of the Process module: it writes steps/resolved (PS1.5).
func Run(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		g := world.Git(h.Memory, top)
		x := gate.For(process.ModuleName, sio.IO{Env: h.Env, Refused: h.Refused, Files: world.Disk(h.Memory, h.Env, top), VCS: g})
		steps := Steps(x.Files, x.VCS, hb)
		return func() { steps(); _ = g.Close() }
	})
	return func() {}, nil
}

// Judge is the part of the Process module that runs in a program of its own (module.yaml apart): the sentinel (PS3.7).
func Judge(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		project, _ := gate.Files(process.ModuleName, h.Env, world.Disk(h.Memory, h.Env, top), h.Refused).Read(sio.ProjectFile) // none: SE's own
		ms, _, _ := resolve.OfProject(world.Modules(h.Env), project)
		return Guard(h.Memory, h.Env, top, hb, ms, h.Refused)
	})
	return func() {}, nil
}

// Guard starts the sentinel on the bus h of the workspace at top, as the module of the wiring, and gives its stop. A
// sentinel that cannot start leaves guard/check with no responder: each call passes, its answer says that it was not
// checked, and SE counts it (DEC-U84, PS3.7 S11). ms are the manifests with the rules; nil: SE's own. told
// hears each door that the gate refuses.
func Guard(mem *files.Memory, env map[string]string, top string, h sio.Hub, ms []*resolve.Manifest, told func(error)) func() {
	p, err := h.Port(guard.Instance)
	if err != nil {
		return func() {}
	}
	x := sio.IO{Files: world.Disk(mem, env, top), Harness: harness.NewReal(top, env), Env: env, Install: sio.Home(env) + "/.se", Refused: told}
	g := &vcs.Real{Dir: top, Memory: mem, Hurry: true} // one for all calls: it knows the repository, and ends its process when nothing is read
	x.VCS = g
	x = gate.For(process.ModuleName, x)
	go state.Flow(x.VCS) // a push needs what it asks, and a tool call waits 1.8 s: git tells it before
	o, quiet := besideOthers(p)
	e, err := Sentinel(o, ms, func(cwd string) (sio.IO, func()) {
		y := x
		y.Dir = cwd
		return y, func() {}
	})
	if err != nil {
		quiet()
		return func() {}
	}
	tests := x // what se test needs to say whether it can run the tests here
	tests.VCS, tests.Programs = world.Git(mem, top), programs.Real{Dir: top}
	tests = gate.For(process.ModuleName, tests)
	stop, err := e.WithSettings(o.look).
		Unless(func(s guard.Step, at guard.Place) string {
			return HandWay(tests, s, at, func(request string) bool { return answered(p, request) })
		}).
		Instead(func(rule string, words []string, at guard.Place) string { return instead(tests, rule, words, at) }).Serve()
	if err != nil {
		quiet()
		return func() {}
	}
	return func() { stop(); quiet(); _ = g.Close() }
}

// instead gives the line of se test for a test command by hand, which the call at runs in its folder.
func instead(x sio.IO, rule string, words []string, at guard.Place) string {
	if rule != "tests.direct" || at.Files == nil {
		return ""
	}
	dir, err := at.Files.Rel(at.Path("."))
	if err != nil {
		return "" // a folder outside the project
	}
	return testsel.Instead(x, dir, words)
}

// answered says whether a part of SE answers the request in this workspace now. true where the hub does not say it: a rule
// holds unless SE knows that its command does not work.
func answered(p sio.HubPort, request string) bool {
	ms, err := p.Call("hub/services", &msg.Request{Kind: "hub/services", Args: map[string]any{}, Actor: "agent"})
	if err != nil || len(ms) != 1 {
		return true
	}
	a, ok := ms[0].(*msg.Answer)
	return !ok || len(a.Lines) == 0 || slices.Contains(a.Lines, request)
}
