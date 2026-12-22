package main

import (
	"crypto/sha256"
	"maps"
	"reflect"
	"slices"
	"sync"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/sedoc"
	wstate "se/internal/work/state"
	"se/std"
)

// stepsPart is the part of the daemon that writes steps/resolved in each workspace it opens (PS1.5): the process
// model of the project, resolved by the process module, at once and again when a file of the model changes. The
// program hands it to hub.Serve; the hub names neither (DEC-U88). MOD1.12 moves it into the process module program.
func stepsPart(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return startSteps(disk(h.Memory, env, top), hb) })
		return func() {}, nil
	}
}

// startSteps writes the steps of the project whose files f reaches on h at once, then after each items/changed that
// names a file of the model, and when the item index starts. findings/process says why a model gives no steps, and what the
// outputs of the finished steps lack (process.Outputs): after a change of the step states, and of a file that such a step
// owns. It gives the stop.
func startSteps(f sio.Files, h sio.Hub) func() {
	p, err := h.Port(process.ModuleName)
	if err != nil {
		return func() {}
	}
	docs := &sedoc.Service{Std: std.FS, Files: f}
	made := func(p, want string) (string, bool) {
		b, err := f.Read(p)
		if err != nil {
			return "", true // it is gone: no output with a wrong template
		}
		return docs.MadeFrom(b, want)
	}
	var mu sync.Mutex
	last := ""
	var uses []process.Use         // of the model that the last write read
	var states map[string]string   // each step's state (work/state); nil before the first
	var faults, outs []msg.Finding // of the model, and of the outputs of the finished steps
	report := func() {
		fs := make([]msg.Message, 0, len(faults)+len(outs))
		for _, l := range [][]msg.Finding{faults, outs} {
			for i := range l {
				fs = append(fs, &l[i])
			}
		}
		_ = p.Write(process.Findings, fs...)
	}
	judge := func() { // the outputs, and the findings when they changed
		if now := process.Outputs(uses, states, f, made); !reflect.DeepEqual(now, outs) {
			outs = now
			report()
		}
	}
	write := func(force bool) {
		mu.Lock()
		defer mu.Unlock()
		sum := modelSum(f)
		if !force && sum == last {
			return
		}
		var steps []msg.Step
		steps, uses, faults = process.ProjectSteps(f) // a model that does not load has no steps: readers show it unknown
		ms := make([]msg.Message, len(steps))
		for i := range steps {
			ms[i] = &steps[i]
		}
		outs = process.Outputs(uses, states, f, made)
		report()
		if p.Write("steps/resolved", ms...) == nil {
			last = sum
		}
	}
	write(true) // before the bus is given out: a reader finds the steps at once
	stop, err := p.Watch("items/changed", func(v sio.Value) {
		if len(v.Messages) == 0 { // the index starts to follow the files: they may have changed before
			write(false)
			return
		}
		if slices.ContainsFunc(v.Messages, func(m msg.Message) bool {
			it, ok := m.(*msg.Item)
			return ok && process.ModelFile(it.Path)
		}) {
			write(true)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if slices.ContainsFunc(v.Messages, func(m msg.Message) bool { // an output of a finished step changed
			it, ok := m.(*msg.Item)
			return ok && slices.ContainsFunc(uses, func(u process.Use) bool {
				return process.Done(states[u.ID]) && wstate.OwnerOf(u.Owns, it.Path) != ""
			})
		}) {
			judge()
		}
	})
	if err != nil {
		return func() {}
	}
	quiet, err := p.Watch(wstate.Name, func(v sio.Value) {
		now, gates := wstate.StepsOf(v)
		maps.Copy(now, gates)
		mu.Lock()
		defer mu.Unlock()
		if !maps.Equal(now, states) {
			states = now
			judge()
		}
	})
	if err != nil {
		return stop
	}
	return func() { quiet(); stop() }
}

// modelSum is a digest of the model's files: their names and bytes, or why they cannot be read, so that a later good read
// writes the steps.
func modelSum(f sio.Files) string {
	model, err := process.ModelFiles(f)
	h := sha256.New()
	if err != nil {
		h.Write([]byte(err.Error()))
	}
	for _, p := range slices.Sorted(maps.Keys(model)) {
		h.Write([]byte(p + "\x00"))
		h.Write(model[p].Data)
	}
	return string(h.Sum(nil))
}
