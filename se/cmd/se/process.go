package main

import (
	"crypto/sha256"
	"se/cmd/internal/start"
	"sync"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/process"
)

// stepsPart is the part of the daemon that writes steps/resolved in each workspace it opens (PS1.5): the process
// model of the project, resolved by the process module, at once and again when a file of the model changes. The
// program hands it to hub.Serve; the hub names neither (DEC-U88). MOD1.12 moves it into the process module program.
func stepsPart(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return startSteps(start.Disk(env, top), hb, clock.Real{}) })
		return func() {}, nil
	}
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
