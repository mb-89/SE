package sentinel

import (
	"errors"
	"slices"
	"sync/atomic"
	"time"

	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings"
)

// Judge is the part of the module in the program of the guard: the sentinel (PS3.7) in each workspace.
func Judge(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		project, _ := world.Disk(h.Memory, h.Env, top).Read(sio.ProjectFile) // none: SE's own
		ms, _, _ := resolve.OfProject(world.Modules(h.Env), project)
		return Guard(h.Memory, h.Env, top, hb, ms)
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
	o := &others{HubPort: u}
	e, err := judge(o, func(cwd string) (sio.IO, func()) {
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
	stop, err := e.WithSettings(o.look).
		Unless(func(s guard.Step, at guard.Place) string {
			return HandWay(func(match string) string { return byHand(o, match) }, s, at, func(request string) bool { return answered(p, request) })
		}).
		Instead(func(rule string, words []string, at guard.Place) string { return instead(o, rule, words, at) }).Serve()
	if err != nil {
		quiet()
		return func() {}
	}
	return func() { stop(); quiet(); _ = g.Close() }
}

// lookWait is how long the guard waits for the owner of the settings, who runs in another program: a hook waits 2 s in all.
const lookWait = 300 * time.Millisecond

// others is the port of the guard to the programs that answer it. Once one of them did not answer in time, no verdict waits for them
// for a moment.
type others struct {
	sio.HubPort
	late atomic.Int64 // no ask before this time, in Unix nanoseconds
}

// lateFor is how long no verdict waits for a program that did not answer in time.
const lateFor = 5 * time.Second

// waited gives what fn gives, or errLate.
func waited[T any](o *others, limit time.Duration, fn func() (T, error)) (T, error) {
	now := clock.Real{}.Now()
	if now.UnixNano() < o.late.Load() {
		var none T
		return none, errLate
	}
	v, err := within(limit, fn)
	if errors.Is(err, errLate) {
		o.late.Store(now.Add(lateFor).UnixNano())
	}
	return v, err
}

// look asks the owner of the settings for a look before a verdict. When it does not answer, the verdict takes the settings as they
// were written last. After a start of the hub they are not written yet: a rule that the person made stricter would count as its default,
// so the verdict waits for them.
func (o *others) look() error {
	_, _ = waited(o, lookWait, func() (int, error) { return 0, settings.Look(o) })
	if v, err := o.Read(guard.SettingsName); err == nil && v.Provided {
		return nil
	}
	_, _ = waited(o, askWait, func() (int, error) {
		for end := (clock.Real{}).Now().Add(askWait); (clock.Real{}).Now().Before(end); (clock.Real{}).Sleep(lookEvery) {
			if v, err := o.Read(guard.SettingsName); err == nil && v.Provided {
				return 0, nil
			}
		}
		return 0, errLate
	})
	return nil
}

// lookEvery is the time between two looks at the settings that are not written yet.
const lookEvery = 20 * time.Millisecond

// byHand says why the test command match goes by hand here; "": it does not, or the checks do not answer.
func byHand(p *others, match string) string {
	a, _ := ask(p, map[string]any{"match": match})
	why, _ := a["why"].(string)
	return why
}

// instead gives the line of se test for a test command by hand, which the call at runs in its folder.
func instead(p *others, rule string, words []string, at guard.Place) string {
	if rule != "tests.direct" || at.Files == nil || len(words) == 0 {
		return ""
	}
	dir, err := at.Files.Rel(at.Path("."))
	if err != nil {
		return "" // a folder outside the project
	}
	a, _ := ask(p, map[string]any{"words": words, "folder": dir})
	l, _ := a["line"].(string)
	return l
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
