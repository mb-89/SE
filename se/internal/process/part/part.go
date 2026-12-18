// Package part is the part of the Process module (MOD1.12 Q2): the sentinel, the responder of guard/check, and the
// steps of the project's model, steps/resolved, in each workspace. The module host runs it.
package part

import (
	"crypto/sha256"
	"sync"
	"time"

	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/resolve"
)

// Run is the Process module's part: the sentinel first, so no hook passes a workspace before it answers there
// (PS3.7), then the steps (PS1.5).
func Run(h module.Host) (func(), error) {
	env := h.Env
	h.Each(startSentinel)
	h.Each(func(top string, hb sio.Hub) func() { return startSteps(disk(env, top), hb, clock.Real{}) })
	return func() {}, nil
}

// disk gives the files of the workspace at top, with the owned and local paths of the modules (MOD1.5).
func disk(env map[string]string, top string) sio.Files {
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

// startSentinel starts the sentinel on the bus h of the workspace at top, as the module of the wiring, and
// gives its stop. A sentinel that cannot start leaves guard/check with no responder: each call passes (DEC-U84).
func startSentinel(top string, h sio.Hub) func() {
	p, err := h.Port(guard.Instance)
	if err != nil {
		return func() {}
	}
	e, err := guard.New(p, guard.Instance) // the log session of the element is its instance (LOG1.1)
	if err != nil {
		return func() {}
	}
	stop, err := e.Serve()
	if err != nil {
		return func() {}
	}
	return stop
}

// modelCheck is how often the part reads the model's files again when no items/changed names them.
const modelCheck = time.Minute

// startSteps writes the steps of the project whose files f reaches on h at once, then after each items/changed that
// names a file of the model and each minute whose read of the model differs. It gives the stop.
func startSteps(f sio.Files, h sio.Hub, c sio.Clock) func() {
	p, err := h.Port(process.ModuleName)
	if err != nil {
		return func() {}
	}
	var mu sync.Mutex
	last := ""
	write := func(force bool) {
		mu.Lock()
		defer mu.Unlock()
		sum := modelSum(f)
		if !force && sum == last {
			return
		}
		steps, _ := process.ProjectSteps(f) // a model that does not load writes no steps: readers show it unknown
		if steps == nil {
			return
		}
		ms := make([]msg.Message, len(steps))
		for i := range steps {
			ms[i] = &steps[i]
		}
		if p.Write("steps/resolved", ms...) == nil {
			last = sum
		}
	}
	write(true) // before the bus is given out: a reader finds the steps at once
	stopWatch, err := p.Watch("items/changed", func(v sio.Value) {
		for _, m := range v.Messages {
			if it, ok := m.(*msg.Item); ok && process.ModelFile(it.Path) {
				write(true)
				return
			}
		}
	})
	if err != nil {
		stopWatch = func() {}
	}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case <-c.After(modelCheck):
				write(false)
			}
		}
	}()
	return func() { close(done); stopWatch() }
}

// modelSum is a digest of the model's files: their names and bytes.
func modelSum(f sio.Files) string {
	names, _ := f.List(process.ModelDir)
	h := sha256.New()
	for _, n := range names {
		b, _ := f.Read(process.ModelDir + "/" + n)
		h.Write([]byte(n + "\x00"))
		h.Write(b)
	}
	return string(h.Sum(nil))
}

// Steps starts the steps part in the workspace at top on the bus h, for a process with no hub (HUB1.3), and gives
// its stop.
func Steps(env map[string]string, top string, h sio.Hub) func() {
	return startSteps(disk(env, top), h, clock.Real{})
}
