// Package part is the part of the sentinel that judges each act before it happens (MOD1.12): it answers sentinel/check in each
// workspace that the hub opens.
package part

import (
	"se/internal/api"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/module/world/mygit"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel"
	"se/internal/sentinel/line"
	"se/internal/state"
	"slices"
)

// The questions of the sentinel to the checks and to the tests. Both stand above the sentinel, so the program that runs the part hands them in.
type (
	// Breaks gives what an edit of the file p, which leaves text in it, breaks anew of the rules (edits.NewIn).
	Breaks func(x sio.IO, p, text string, rules []string) []api.Finding
	// Takes gives the refusals of a commit by the shell line rd, of the files that are not committed (takes.LineTakes).
	Takes func(x sio.IO, untracked, changed []string, rd line.Reading, chat string) []line.Entry
	// ByHand says why the test command match passes by hand in the project of x now, or "" (testsel.ByHand).
	ByHand func(x sio.IO, match string) string
	// Instead gives the line of se test for the test command words in the folder dir, or "" (testsel.Instead).
	Instead func(x sio.IO, dir string, words []string) string
)

// Part is the part with its questions.
type Part struct {
	breaks  Breaks
	takes   Takes
	byHand  ByHand
	instead Instead
}

// New gives the part.
func New(breaks Breaks, takes Takes, byHand ByHand, instead Instead) Part {
	return Part{breaks, takes, byHand, instead}
}

// Judge is the part that runs in a program of its own (module.yaml apart), so that no fault of another part holds it (PS3.7).
func (q Part) Judge(h host.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		project, _ := gate.Files(sentinel.ModuleName, h.Env, world.Disk(files.Of(h.Memory), h.Env, top), h.Refused).Read(sio.ProjectFile) // none: SE's own
		ms, _, _ := resolve.OfProject(world.Modules(h.Env), project)
		return q.Start(files.Of(h.Memory), h.Env, top, hb, ms, h.Refused)
	})
	return func() {}, nil
}

// Start starts the sentinel on the bus h of the workspace at top, as the module of the wiring, and gives its stop. A
// sentinel that cannot start leaves sentinel/check with no responder: each call passes, its answer says that it was not
// checked, and SE counts it (DEC-U84, PS3.7 S11). ms are the manifests with the rules; nil: SE's own. told
// hears each door that the gate refuses.
func (q Part) Start(mem *files.Memory, env map[string]string, top string, h sio.Hub, ms []*resolve.Manifest, told func(error)) func() {
	p, err := h.Port(sentinel.ModuleName)
	if err != nil {
		return func() {}
	}
	x := sio.IO{Files: world.Disk(mem, env, top), Harness: harness.NewReal(top, env), Env: env, Install: sio.Home(env) + "/.se", Refused: told, Clock: clock.Real{}}
	g := &vcs.Real{Dir: top, Memory: mem, Hurry: true} // one for all calls: it knows the repository, and ends its process when nothing is read
	x.VCS = g
	x = gate.For(sentinel.ModuleName, x)
	go state.Flow(x.VCS) // a push needs what it asks, and a tool call waits 1.8 s: git tells it before
	o, quiet := besideOthers(p)
	tests := x // what se test needs to say whether it can run the tests here
	tests.VCS, tests.Programs = mygit.Of(mem, top), programs.Real{Dir: top}
	tests = gate.For(sentinel.ModuleName, tests)
	stop, err := q.On(o, ms, o.look, tests, func(cwd string) (sio.IO, func()) {
		y := x
		y.Dir = cwd
		return y, func() {}
	})
	if err != nil {
		quiet()
		return func() {}
	}
	return func() { stop(); quiet(); _ = g.Close() }
}

// On serves the sentinel with the questions of the part on the port p, and gives its stop. look asks the owner of the settings before a
// verdict. tests are the I/O parts with which se test says whether it can run the tests here, and at gives those of a call (Sentinel).
func (q Part) On(p sio.HubPort, ms []*resolve.Manifest, look func() error, tests sio.IO, at func(cwd string) (sio.IO, func())) (func(), error) {
	e, err := Sentinel(p, ms, q.breaks, q.takes, at)
	if err != nil {
		return nil, err
	}
	return e.WithSettings(look).
		Unless(func(s sentinel.Step, at sentinel.Place) string {
			return HandWay(tests, s, at, q.byHand, func(request string) bool { return answered(p, request) })
		}).
		Instead(func(rule string, words []string, at sentinel.Place) string { return q.line(tests, rule, words, at) }).Serve()
}

// line gives the line of se test for a test command by hand, which the call at runs in its folder.
func (q Part) line(x sio.IO, rule string, words []string, at sentinel.Place) string {
	if rule != "tests.direct" || at.Files == nil {
		return ""
	}
	dir, err := at.Files.Rel(at.Path("."))
	if err != nil {
		return "" // a folder outside the project
	}
	return q.instead(x, dir, words)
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
