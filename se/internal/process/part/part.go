// Package part is the part of the Process module (MOD1.12): in each workspace the hub opens, the steps of the project and
// the sentinel, which answers guard/check. It is a package of its own: the process model is a library of other modules.
package part

import (
	"sync/atomic"
	"time"

	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/testsel"
)

// Run is the part of the Process module: it starts the sentinel (PS3.7), and then beside that
// writes steps/resolved (PS1.5): to work out the steps takes longer, and no call waits for them.
func Run(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		g := world.Git(h.Memory, top)
		project, _ := world.Disk(h.Memory, h.Env, top).Read(sio.ProjectFile) // none: SE's own
		ms, _, _ := resolve.OfProject(world.Modules(h.Env), project)
		sentinel := Guard(h.Memory, h.Env, top, hb, ms)
		started := make(chan func(), 1)
		go func() {
			stop := func() {}
			if err := module.Caught(func() { stop = Steps(world.Disk(h.Memory, h.Env, top), g, hb) }); err != nil {
				h.Finding(module.Broke("resolves the steps", top, err))
			}
			started <- stop
		}()
		return func() {
			sentinel()
			(<-started)()
			_ = g.Close()
		}
	})
	return func() {}, nil
}

// Guard starts the sentinel on the bus h of the workspace at top, as the module of the wiring, and gives its stop. A
// sentinel that cannot start leaves guard/check with no responder: each call passes, its answer says that it was not
// checked, and SE counts it (DEC-U84, PS3.7 S11). ms are the manifests with the rules; nil: SE's own.
func Guard(mem *files.Memory, env map[string]string, top string, h sio.Hub, ms []*resolve.Manifest) func() {
	p, err := h.Port(guard.Instance)
	if err != nil {
		return func() {}
	}
	x := sio.IO{Files: world.Disk(mem, env, top), Harness: harness.NewReal(top, env), Env: env}
	g := &vcs.Real{Dir: top, Memory: mem, Hurry: true} // one for all calls: it knows the repository, and ends its process when nothing is read
	x.VCS = g
	u, quiet := holdNothing(p)
	e, err := Sentinel(u, func(cwd string) (sio.IO, func()) {
		y := x
		y.Dir = cwd
		return y, func() {}
	})
	if err != nil {
		quiet()
		return func() {}
	}
	if ms != nil {
		e.Of(ms)
	}
	tests := x // what se test needs to say whether it can run the tests here
	tests.VCS, tests.Programs = world.Git(mem, top), programs.Real{Dir: top}
	stop, err := e.WithSettings(looker(p)).
		Unless(func(rule, match string) string { return byHand(tests, rule, match) }).Serve()
	if err != nil {
		quiet()
		return func() {}
	}
	return func() { stop(); quiet(); _ = g.Close() }
}

// lookWait is how long the guard waits for the owner of the settings, who runs in another program: a hook waits 2 s in all.
const lookWait = 300 * time.Millisecond

// looker asks the owner of the settings for a look before a verdict. When it does not answer in time, the verdict takes the
// settings as they were written last, and for a moment the guard does not ask again.
func looker(p sio.HubPort) func() error {
	var late atomic.Int64 // no ask before this time, in Unix nanoseconds
	return func() error {
		now := clock.Real{}.Now()
		if now.UnixNano() < late.Load() {
			return nil
		}
		got := make(chan error, 1)
		go func() { got <- settings.Look(p) }()
		select {
		case err := <-got:
			return err
		case <-clock.Real{}.After(lookWait):
			late.Store(now.Add(5 * time.Second).UnixNano())
			return nil
		}
	}
}

// byHand gives why a test command by hand passes in the workspace of x now, for the rule tests.direct; "" for any other
// rule, and where se test can run the language.
func byHand(x sio.IO, rule, match string) string {
	if rule != "tests.direct" {
		return ""
	}
	return testsel.ByHand(x, match)
}
