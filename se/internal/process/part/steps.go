package part

import (
	"crypto/sha256"
	"maps"
	"reflect"
	"slices"
	"sync"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/sedoc"
	"se/internal/settings"
	wstate "se/internal/work/state"
	"se/std"
)

// Steps writes the steps of the project whose files and history f and g reach on h at once, then after each items/changed that
// names a file of the model or a change request, when the item index starts, and when the project sets another process.size.
// findings/process says why a model gives no steps, and what the outputs of the finished steps lack (process.Outputs): after a
// change of the step states, and of a file that such a step owns. It gives the stop.
func Steps(f sio.Files, g wstate.Git, h sio.Hub) func() {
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
	last, size := "", ""           // of the last write: the digest of the model, and what the settings said of the size
	var uses []process.Use         // of the model that the last write read
	var states map[string]string   // each step's state (work/state); nil before the first
	var faults, outs []msg.Finding // of the model, and of the outputs of the finished steps
	tell := func() {
		levels, _ := p.Read(settings.Name) // not to be read: the levels as they are
		var fs []msg.Message
		for _, x := range api.Leveled(slices.Concat(faults, outs), levels) {
			fs = append(fs, &x)
		}
		_ = p.Write(process.Findings, fs...)
	}
	judge := func() { // the outputs, and the findings when they changed
		if now := process.Outputs(uses, states, f, made); !reflect.DeepEqual(now, outs) {
			outs = now
			tell()
		}
	}
	write := func(force bool) {
		mu.Lock()
		defer mu.Unlock()
		sum := modelSum(f)
		if !force && sum == last {
			return
		}
		v, _ := p.Read(settings.Name) // before the files: an edit after it comes as one more change
		size = sizeOf(v)
		steps, used, found := process.ProjectSteps(f, g) // a model that does not load has no steps: readers show it unknown
		ms, gates := make([]msg.Message, len(steps)), []msg.Message{}
		for i := range steps {
			if ms[i] = &steps[i]; steps[i].Kind == "gate" {
				gates = append(gates, &steps[i])
			}
		}
		uses, faults, outs = used, found, process.Outputs(used, states, f, made)
		tell()
		if p.Write("steps/gates", gates...) == nil && p.Write("steps/resolved", ms...) == nil {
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
			return ok && (process.ModelFile(it.Path) || wstate.IsRequest(it.Path))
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
	quiet, err := p.Watch(settings.Name, func(v sio.Value) { // the person sets the size or a level: the steps and the findings follow
		mu.Lock()
		same := sizeOf(v) == size
		if same {
			tell()
		}
		mu.Unlock()
		if !same {
			write(true)
		}
	})
	if err != nil {
		return stop
	}
	still, err := p.Watch(wstate.Name, func(v sio.Value) {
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
		return func() { quiet(); stop() }
	}
	return func() { still(); quiet(); stop() }
}

// sizeOf gives what a value of the settings says of process.size: the size and who set it, "" for none. A project that goes on
// with the full process while it sets no size takes the small one when a person sets that, though small is the default too. The
// size is the project's: a value that only a session has does not count.
func sizeOf(v sio.Value) string {
	for _, m := range v.Messages {
		if s, ok := m.(*msg.Settings); ok && s.Key == process.SizeKey && s.Source != "session" {
			size, _ := s.Value.(string)
			return s.Source + " " + size
		}
	}
	return ""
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
