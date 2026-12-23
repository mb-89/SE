package sentinel

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/process/guards/line"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/work/state"
)

// Sentinel gives the sentinel (PS3.1) on port, the one guard of a tool call. at gives the I/O parts of the project of a
// call (its files, git, the harness and the environment), with the folder cwd of the call, and their close. The
// levels of the rules come from settings/effective: WithSettings names its owner. ms are the manifests with the rules; nil:
// SE's own.
func Sentinel(port sio.HubPort, ms []*resolve.Manifest, at func(cwd string) (sio.IO, func())) (*guard.Element, error) {
	return judge(&others{HubPort: port}, ms, at)
}

// judge is Sentinel with the patience of port.
func judge(port *others, ms []*resolve.Manifest, at func(cwd string) (sio.IO, func())) (*guard.Element, error) {
	e, err := element(port, ms)
	if err != nil {
		return nil, err
	}
	return e.In(func(a *msg.Action) (guard.Place, func()) {
		x, done := at(a.Cwd)
		flow := sync.OnceValue(func() bool { // the checks have a git that runs already
			if a, err := ask(port, map[string]any{"flow": true}); err == nil {
				return a["flow"] == true
			}
			return state.Flow(x.VCS)
		})
		return guard.Place{IO: x,
			Release: func() string { return setting(port, releaseKey, "release") },
			Adds:    func(rd line.Reading) []line.Entry { return adds(port, rd) },
			Private: sync.OnceValues(func() (*private.List, error) {
				return private.LoadFrom(x, private.Config{List: setting(port, private.KeyList, "")})
			}),
			Repo: repo(x), Document: documents(x, port), Flow: flow,
			Card: func() bool {
				branch, err := x.VCS.Branch()
				return err == nil && state.CardBranch(branch) && flow()
			}}, done
	}), nil
}

// releaseKey is the setting of the release branch.
const releaseKey = "release.branch"

// setting gives the value of the project for the setting key, as its files hold it now, or def.
func setting(p *others, key, def string) string {
	_ = p.look()
	v, err := p.Read(guard.SettingsName)
	if err != nil {
		return def
	}
	all, _ := settings.InForce(v, "")
	if s := all[key]; s != nil {
		if t, ok := s.Value.(string); ok {
			return t
		}
	}
	return def
}

// callName is the request for what the checks know of a tool call. They run in another program, for the guard judges and does
// nothing else.
const callName = "checks/call"

// askWait is how long a verdict waits for another program: a hook waits 2 s in all.
const askWait = 500 * time.Millisecond

// ask asks the checks.
func ask(p *others, args map[string]any) (map[string]any, error) {
	ms, err := waited(p, askWait, func() ([]msg.Message, error) {
		return p.Call(callName, &msg.Request{Kind: callName, Args: args, Actor: "agent"})
	})
	if err != nil {
		return nil, err
	}
	if len(ms) == 1 {
		if i, ok := ms[0].(*msg.Item); ok {
			return i.Fields, nil
		}
	}
	return nil, errors.New(callName + " gave no answer")
}

// errLate is the error of an answer that did not come in time.
var errLate = errors.New("no answer")

// within gives what fn gives, or an error after limit.
func within[T any](limit time.Duration, fn func() (T, error)) (T, error) {
	type result struct {
		v   T
		err error
	}
	got := make(chan result, 1)
	go func() {
		v, err := fn()
		got <- result{v, err}
	}()
	select {
	case r := <-got:
		return r.v, r.err
	case <-clock.Real{}.After(limit):
		var none T
		return none, fmt.Errorf("%w within %s", errLate, limit)
	}
}

// adds gives what the commit of the shell line rd may not take. When the checks do not answer, the commit waits: a private file
// in a commit is hard to take back.
func adds(p *others, rd line.Reading) (out []line.Entry) {
	a, err := ask(p, map[string]any{"commit": true, "adds": texts(rd.Adds), "updates": texts(rd.Updates)})
	if err != nil {
		return []line.Entry{{Rule: "git.handover", Cause: "SE cannot see now whether the commit adds a private file: " + msg.First(err.Error()),
			Remedy: "wait a moment and commit again; if it stays, se status says what does not run"}}
	}
	es, _ := a["entries"].([]any)
	for _, e := range es {
		m, _ := e.(map[string]any)
		text := func(k string) string { s, _ := m[k].(string); return s }
		out = append(out, line.Entry{Rule: text("rule"), Cause: text("cause"), Remedy: text("remedy")})
	}
	return out
}

// texts gives l as the list of an ask, which is never null.
func texts(l []string) []string { return append([]string{}, l...) }

// documents gives guard.Place.Document over the files of x, and over the disk for another project. Only a file that holds data of
// SE is a question for the checks. When they do not answer, it counts as a document.
func documents(x sio.IO, p *others) func(top, file string) bool {
	return func(top, file string) bool {
		f, args := x.Files, map[string]any{"document": file}
		if top != "" {
			f, args["top"] = files.Real{Root: top}, top
		}
		if !strings.HasSuffix(file, ".md") { // before the read: a log can be long
			return false
		}
		if b, err := f.Read(file); err != nil || !bytes.Contains(b, []byte("\n```se:")) {
			return false
		}
		a, err := ask(p, args)
		return err != nil || a["patched"] == true
	}
}

// Callers are the requests of the block lists that the process of the caller answers itself, so they need no other part.
func Callers() []string { return []string{"push/package", "release/start", "retro/decide"} }

// HandWay says why the act by hand is the way in the project now: SE cannot run the command that does it. "" where it
// can, so the rule refuses the act. tests says why a test command goes by hand, and answered whether a part of SE answers the
// request on the hub now.
func HandWay(tests func(match string) string, s guard.Step, at guard.Place, answered func(request string) bool) string {
	if s.Rule == "tests.direct" {
		return tests(s.Match)
	}
	why := ""
	for _, c := range s.Does {
		switch {
		case c.Request != "" && !slices.Contains(Callers(), c.Request) && !answered(c.Request):
			why = "no part of SE answers " + c.Request + " now, so se " + c.Name + " does not work"
		case c.Request == "push/package":
			why = beyond(at.VCS, s.Line)
		default:
			return ""
		}
		if why == "" { // one that works is enough
			return ""
		}
	}
	return why
}

// repo gives the Git door of the repository at a folder: that of x for the folder of the call.
func repo(x sio.IO) func(dir string) sio.VersionControl {
	return func(dir string) sio.VersionControl {
		if x.VCS != nil && dir == path.Clean(filepath.ToSlash(x.Dir)) {
			return x.VCS
		}
		return vcs.At(filepath.FromSlash(dir))
	}
}

// element gives the sentinel on port with the rules of ms, or of SE's own manifests. Its log session is its instance (LOG1.1).
func element(port sio.HubPort, ms []*resolve.Manifest) (*guard.Element, error) {
	if ms == nil {
		return guard.New(port, guard.Instance)
	}
	return guard.NewFrom(port, guard.Instance, ms), nil
}

// Foreign gives the judge of a call from a folder of no SE project (guard.Foreign), with the I/O parts x: nil when the
// call passes. The folder of the action is the folder of the call. ms are the manifests with the rules; nil: SE's own.
func Foreign(ms []*resolve.Manifest, x sio.IO) func(a *msg.Action) *msg.Verdict {
	e, err := element(nil, ms)
	if err != nil {
		// The manifests built into se do not load: then no guard works, and the sentinel says so.
		return func(*msg.Action) *msg.Verdict { return nil }
	}
	return func(a *msg.Action) *msg.Verdict {
		y := x
		y.Dir = a.Cwd
		return e.Foreign(a, guard.Place{IO: y, Repo: repo(y), Private: func() (*private.List, error) {
			return private.LoadFrom(y, private.Config{}) // the person's own list: a project that is not SE's names none
		}})
	}
}
