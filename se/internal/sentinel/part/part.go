// Package part is the part of the sentinel that judges each act before it happens (MOD1.12): it answers sentinel/check in each
// workspace that the hub opens.
package part

import (
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/learn/privacy"
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/resolve"
	"se/internal/sentinel"
	"se/internal/state"
	"se/internal/testsel"
	wstate "se/internal/work/state"
	"slices"
)

// Judge is the part that runs in a program of its own (module.yaml apart), so that no fault of another part holds it (PS3.7).
func Judge(h host.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		project, _ := gate.Files(sentinel.ModuleName, h.Env, world.Disk(h.Memory, h.Env, top), h.Refused).Read(sio.ProjectFile) // none: SE's own
		ms, _, _ := resolve.OfProject(world.Modules(h.Env), project)
		return Start(h.Memory, h.Env, top, hb, ms, h.Refused)
	})
	return func() {}, nil
}

// Start starts the sentinel on the bus h of the workspace at top, as the module of the wiring, and gives its stop. A
// sentinel that cannot start leaves sentinel/check with no responder: each call passes, its answer says that it was not
// checked, and SE counts it (DEC-U84, PS3.7 S11). ms are the manifests with the rules; nil: SE's own. told
// hears each door that the gate refuses.
func Start(mem *files.Memory, env map[string]string, top string, h sio.Hub, ms []*resolve.Manifest, told func(error)) func() {
	p, err := h.Port(sentinel.ModuleName)
	if err != nil {
		return func() {}
	}
	x := sio.IO{Files: world.Disk(mem, env, top), Harness: harness.NewReal(top, env), Env: env, Install: sio.Home(env) + "/.se", Refused: told, Clock: clock.Real{}}
	g := &vcs.Real{Dir: top, Memory: mem, Hurry: true} // one for all calls: it knows the repository, and ends its process when nothing is read
	x.VCS = g
	x = gate.For(sentinel.ModuleName, x)
	go state.Flow(x.VCS) // a push needs what it asks, and a tool call waits 1.8 s: git tells it before
	o, quiet := besideOthers(p, func() bool { return mem.AtWork().In(top, 0) })
	e, err := Sentinel(o, ms, func(cwd string) (sio.IO, func()) {
		y := x
		y.Dir = cwd
		return y, func() {}
	})
	if err != nil {
		quiet()
		return func() {}
	}
	o.words = wordsOf(x, o, ms)
	tests := x // what se test needs to say whether it can run the tests here
	tests.VCS, tests.Programs = world.Git(mem, top), programs.Real{Dir: top, Works: mem.AtWork().Program}
	tests = gate.For(sentinel.ModuleName, tests)
	stop, err := e.WithSettings(o.look).
		Unless(func(s sentinel.Step, at sentinel.Place) string {
			return HandWay(tests, s, at, func(request string) bool { return answered(p, request) })
		}).
		Instead(func(rule string, words []string, at sentinel.Place) string { return instead(tests, rule, words, at) }).Serve()
	if err != nil {
		quiet()
		return func() {}
	}
	return func() { stop(); quiet(); _ = g.Close() }
}

// wordsOf gives the verdict on a call by its words alone (others.words), with the I/O parts x of the project; nil: the rules do not load. A push
// that Git would have to read goes through, for the hook of Git looks at it again. A comment meets no such hook, so its text is read here.
func wordsOf(x sio.IO, o *others, ms []*resolve.Manifest) func(msg.Message) ([]msg.Message, error) {
	e, err := element(unlogged{o}, ms) // the look that goes on beside it writes the log
	if err != nil {
		return nil
	}
	x.VCS = nil
	return e.In(func(a *msg.Action) (sentinel.Place, func()) {
		y := x
		y.Dir = a.Cwd
		return sentinel.Place{IO: y, Late: true, Document: documents(y), Private: func() (*private.List, error) { return privacy.PrivateList(y) },
			Flow: func() bool { return wstate.HasFlow(y.Files) }}, func() {}
	}).WithSettings(o.look).Check
}

// instead gives the line of se test for a test command by hand, which the call at runs in its folder.
func instead(x sio.IO, rule string, words []string, at sentinel.Place) string {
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
