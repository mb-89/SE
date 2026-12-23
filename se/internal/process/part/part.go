// Package part is the part of the Process module (MOD1.12): in each workspace the hub opens, the steps of the project and
// the sentinel, which answers guard/check. It is a package of its own: the process model is a library of other modules.
package part

import (
	"io/fs"
	"slices"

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
	"se/internal/settings"
)

// Run is the part of the Process module: it writes steps/resolved (PS1.5) and then starts the sentinel (PS3.7).
func Run(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		g := world.Git(h.Memory, top)
		steps := Steps(world.Disk(h.Memory, h.Env, top), g, hb)
		ms := manifests(world.Disk(h.Memory, h.Env, top), world.Modules(h.Env), hb)
		sentinel := Guard(h.Memory, h.Env, top, hb, ms)
		return func() { sentinel(); steps(); _ = g.Close() }
	})
	return func() {}, nil
}

// manifests gives the manifests of the project whose files f reaches: SE's own, and those of the installed modules that it
// names. With one of these it writes registry/manifests, so the settings and the help know the module too; without a
// writer they take SE's own.
func manifests(f sio.Files, modules fs.FS, h sio.Hub) []*resolve.Manifest {
	project, _ := f.Read(sio.ProjectFile) // none: SE's own
	ms, more, err := resolve.OfProject(modules, project)
	if err != nil {
		return nil
	}
	p, err := h.Port(process.ModuleName)
	if err != nil {
		return ms
	}
	if !more {
		if v, err := p.Read(manifestsName); err != nil || !v.Provided { // else the project named one before
			return ms
		}
	}
	var out []msg.Message
	for _, it := range resolve.Items(ms) {
		out = append(out, it)
	}
	_ = p.Write(manifestsName, out...)
	return ms
}

// manifestsName is the value with the manifests of a project.
const manifestsName = "registry/manifests"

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
	e, err := Sentinel(p, func(cwd string) (sio.IO, func()) {
		y := x
		y.Dir = cwd
		return y, func() {}
	})
	if err != nil {
		return func() {}
	}
	if ms != nil {
		e.Of(ms)
	}
	tests := x // what se test needs to say whether it can run the tests here
	tests.VCS, tests.Programs = world.Git(mem, top), programs.Real{Dir: top}
	stop, err := e.WithSettings(func() error { return settings.Look(p) }).
		Unless(func(s guard.Step, at guard.Place) string {
			return HandWay(tests, s, at, func(request string) bool { return answered(p, request) })
		}).Serve()
	if err != nil {
		return func() {}
	}
	return func() { stop(); _ = g.Close() }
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
