package main

import (
	"crypto/sha256"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"sync"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/help"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/resolve"
	"se/internal/settings"
	wstate "se/internal/work/state"
)

// stepsPart is the part of the daemon that writes steps/resolved, and its gates as steps/gates, in each workspace it opens (PS1.5): the process
// model of the project, resolved by the process module, at once and again when a file of the model changes. The
// program hands it to hub.Serve; the hub names neither (DEC-U88). MOD1.12 moves it into the process module program.
func stepsPart(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() {
			g := gitOf(h.Memory, top)
			stop := startSteps(disk(h.Memory, env, top), g, hb, modulesFolder(env))
			return func() { stop(); _ = g.Close() }
		})
		return func() {}, nil
	}
}

// modulesFolder is the folder of the installed modules, each in a folder with its name.
func modulesFolder(env map[string]string) string {
	return filepath.Join(sio.Home(env), ".se", "modules")
}

// startSteps writes the steps of the project whose files and history f and g reach on h at once, then after each items/changed that
// names a file of the model or a change request, when the item index starts, and when the project sets another process.size.
// findings/process says why a model gives no steps. It also writes registry/manifests where se.yaml names a module that is
// installed below the folder installed. It gives the stop.
func startSteps(f sio.Files, g wstate.Git, h sio.Hub, installed string) func() {
	p, err := h.Port(process.ModuleName)
	if err != nil {
		return func() {}
	}
	var mu sync.Mutex
	last, size := "", "" // of the last write: the digest of the model, and what the settings said of the size
	var faults []msg.Finding
	mods := &moduleManifests{files: f, dir: installed}
	tell := func() {
		levels, _ := p.Read(settings.Name) // not to be read: the levels as they are
		var fs []msg.Message
		for _, x := range api.Leveled(slices.Concat(faults, mods.faults), levels) {
			fs = append(fs, &x)
		}
		_ = p.Write("findings/process", fs...)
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
		steps, found := process.ProjectSteps(f, g) // a model that does not load has no steps: readers show it unknown
		ms, gates := make([]msg.Message, len(steps)), []msg.Message{}
		for i := range steps {
			if ms[i] = &steps[i]; steps[i].Kind == "gate" {
				gates = append(gates, &steps[i])
			}
		}
		faults = found
		tell()
		if p.Write("steps/gates", gates...) == nil && p.Write("steps/resolved", ms...) == nil {
			last = sum
		}
	}
	mods.write(p)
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
	unfollow, err := p.Watch("files/changed", func(sio.Value) { // se.yaml can name another module now
		mu.Lock()
		defer mu.Unlock()
		if mods.write(p) {
			tell()
		}
	})
	if err != nil {
		unfollow = func() {}
	}
	return func() { unfollow(); quiet(); stop() }
}

// moduleManifests writes registry/manifests: the manifests of SE, and those of the installed modules that se.yaml names, each
// from <dir>/<name>/module.yaml. Until a project uses one, it writes nothing, and each reader has the ones built into SE.
type moduleManifests struct {
	files  sio.Files
	dir    string
	last   string // the manifests of the last write, "" for none
	faults []msg.Finding
}

// moduleName is the form of the name of a module, so that it names a folder below dir and no other.
var moduleName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// write writes the value when a manifest came, went or changed since the last write, and says whether it did.
func (m *moduleManifests) write(p sio.HubPort) bool {
	text, _ := m.files.Read(settings.ProjectFile)
	found, sum := map[string][]byte{}, ""
	for _, name := range settings.ComponentNames(text) {
		if !moduleName.MatchString(name) {
			continue
		}
		if b, err := m.files.Read(filepath.Join(m.dir, name, "module.yaml")); err == nil { // else a component that is no module, or not installed
			found[name] = b
			sum += name + "\x00" + string(b) + "\x00"
		}
	}
	if sum == m.last {
		return false
	}
	items, refused, err := resolve.WithInstalled(found)
	if err != nil {
		return false
	}
	ms := make([]msg.Message, len(items))
	for i, it := range items {
		ms[i] = it
	}
	if p.Write(help.ManifestsName, ms...) != nil {
		return false
	}
	m.last, m.faults = sum, nil
	for _, name := range slices.Sorted(maps.Keys(refused)) {
		id := errid.ProcessModuleInstalled.String()
		m.faults = append(m.faults, msg.Finding{Type: "finding", V: msg.Version("finding"), ID: id + "@" + name, Rule: id, Severity: "error",
			Path: settings.ProjectFile, Cause: "the module " + name + " adds nothing: " + resolve.RefusedLine(refused[name]),
			Expectation: "each installed module has a manifest that SE can read, and declares only its own",
			Remedy:      "correct the manifest, or take " + name + " out of components in se.yaml", Link: "se help " + id})
	}
	return true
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
