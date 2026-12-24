package process

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"testing/fstest"

	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/settings/settingsfile"
	"se/internal/vc/trail"
	wstate "se/internal/work/state"
	processfiles "se/process"
)

// ModelDir is the folder of a project's process model: it has the module's name.
const ModelDir = ModuleName

// The sizes of the installed process (process.size in se.yaml).
const (
	SizeKey = "process.size"
	Small   = "small" // the smallest set of steps that keeps the chain from the need to the acceptance
	Full    = "full"  // the chapters with their gates
)

// SizeOf gives the size of the installed process: the one that se.yaml sets, else full for a project that GoesOn with it.
// Any other project starts small.
func SizeOf(f sio.Files, g wstate.Git) string {
	if size, _ := SizeSet(f); size == Full || GoesOn(f, g) {
		return Full
	}
	return Small
}

// WithKey is the setting of the last chapter whose every step is done with the person: 0 is never, 7 is always.
const WithKey = "process.with-person"

// withPerson is the value of WithKey that no project set.
const withPerson = 4

// WithPerson gives the last chapter whose every step is done with the person, as se.yaml sets it at the place of the module's
// settings (SizeSet). A session cannot change it.
func WithPerson(f sio.Files) int {
	v, _ := set(f, WithKey)
	if n, err := strconv.Atoi(fmt.Sprint(v)); err == nil && n >= 0 && n <= 7 {
		return n
	}
	return withPerson
}

// set gives the value that se.yaml sets for the key at the place of the module's settings, nil for none, and whether there is a se.yaml.
func set(f sio.Files, key string) (value any, project bool) {
	b, err := f.Read(sio.ProjectFile)
	if err != nil {
		return nil, false
	}
	es, _ := settingsfile.ParseProject(b)
	if e := es[key]; e.Module == ModuleName {
		value = e.Value
	}
	return value, true
}

// What ends a step.
const (
	EndGreen = "green" // its checks
	EndYes   = "yes"   // a yes of the person in the session
	EndBless = "bless" // the bless of the person on its issue
)

// End says what ends the step (F8.c). with is the last chapter whose every step is done with the person, and flow says that the
// project has the flow tool, so that there are issues. No other code decides it.
func (u Use) End(with int, flow bool) string {
	asks := u.Step == "Kickoff" || slices.Contains(u.Tags, "asks") // the person has a real choice there
	switch {
	case u.Chapter == 0 && asks && with > 0: // the small process has no chapters: its need and shape are what chapters 1 to 4 decide
		return EndYes
	case u.Chapter == 0 || slices.Contains(u.Tags, "package"): // the packages are issues already and keep their own rules
		return EndGreen
	case u.Kind == "gate":
		return EndBless
	case u.Chapter <= with:
		return EndYes
	case asks && flow:
		return EndBless
	case asks:
		return EndYes
	}
	return EndGreen
}

// SizeSet gives the size that se.yaml sets, "" for none, and whether there is a se.yaml. A size at another place than the one
// of the module's settings, or of another name, is not in force: the owner of the settings says so, and the size is then none.
func SizeSet(f sio.Files) (size string, project bool) {
	v, project := set(f, SizeKey)
	if v == Small || v == Full {
		size, _ = v.(string)
	}
	return size, project
}

// GoesOn says whether the project goes on with the full process though its se.yaml sets no size: a commit of it has a
// step that only the full process has, with the output of that step: the id alone can be of a process before the sizes.
// With no Git (g nil) SE knows of no such step.
func GoesOn(f sio.Files, g wstate.Git) bool {
	if size, project := SizeSet(f); size != "" || !project || g == nil {
		return false
	}
	marks, _, err := g.Trailed("HEAD", trail.TrailerStep)
	if err != nil || len(marks) == 0 {
		return false
	}
	steps := builtin().steps() // no id of it is one of the small process
	named := slices.DeleteFunc(trail.Marks(marks), func(c sio.Commit) bool { return !slices.Contains(steps, c.Trailers.Get(trail.TrailerStep)) })
	if len(named) == 0 {
		return false
	}
	full, _ := Load(processfiles.Full)
	return slices.ContainsFunc(named, func(c sio.Commit) bool {
		i := slices.IndexFunc(full.uses, func(u Use) bool { return u.ID == c.Trailers.Get(trail.TrailerStep) })
		if i < 0 {
			return false
		}
		holds, err := wstate.Holds(g, c.ID, wstate.Step{Owns: full.uses[i].Owns})
		return err == nil && holds
	})
}

// Installed gives the process of the installation of the size, embedded in the binary (C42). It never changes, so a program loads each
// size once: every caller gets the same model, which nobody changes.
func Installed(size string) (*Model, []msg.Finding) {
	of := builtin().small
	if size == Full {
		of = builtin().installed
	}
	m, fs := of()
	return m, slices.Clone(fs)
}

// knowsSteps gives m with a first step that takes the checkpoints of the steps others of the other size: a project that grew
// keeps its history, and no trailer of it is strange. Such a checkpoint makes no step green, as the first step's own output
// is not in it. The model m stays as it is.
func knowsSteps(m *Model, others []string) *Model {
	m = &Model{uses: m.Uses()}
	known := map[string]bool{}
	for _, u := range m.uses {
		known[u.ID] = true
		for _, r := range u.RenamedFrom {
			known[r] = true
		}
	}
	add := []string{"kickoff", "6.1", "6.2", "6.3", "notes"} // the process before the sizes
	for _, id := range append(add, others...) {
		if !known[id] {
			known[id] = true
			m.uses[0].RenamedFrom = append(m.uses[0].RenamedFrom, id)
		}
	}
	return m
}

// ProjectSteps gives the steps/resolved of the project whose files and history f and g reach (PS1.5): its process model in
// process/*.cue, resolved, else the installed process with its guidance. A model that does not load gives its
// findings and no steps. The uses are those of the model, in its order.
func ProjectSteps(f sio.Files, g wstate.Git) ([]msg.Step, []Use, []msg.Finding) {
	project, err := ModelFiles(f)
	if err != nil {
		return nil, nil, []msg.Finding{finding(ruleModel, ModelDir, 0, "the process files cannot be read: "+err.Error(),
			"the process model is readable", "check the folder "+ModelDir)}
	}
	if len(project) == 0 {
		r, fs := InstalledGuidance(SizeOf(f, g))
		if hasError(fs) {
			return nil, nil, fs
		}
		var uses []Use
		for _, u := range r.Uses() {
			uses = append(uses, u.Use)
		}
		return withRequests(r.Steps(), f), uses, nil
	}
	m, fs := Load(project)
	if hasError(fs) {
		return nil, nil, fs
	}
	r, _ := Resolve(m, project)
	return withRequests(r.Steps(), f), m.Uses(), nil
}

// withRequests puts the ID of each open change request at the step that it enters (F37.b). A request that enters at a step
// the process does not have stands nowhere: se change says so.
func withRequests(steps []msg.Step, f sio.Files) []msg.Step {
	rs, _ := wstate.OpenRequests(f)
	for _, r := range rs {
		i := slices.IndexFunc(steps, func(s msg.Step) bool { return s.ID == r.Enters || slices.Contains(s.RenamedFrom, r.Enters) })
		if i >= 0 {
			steps[i].Changes = append(steps[i].Changes, r.ID)
		}
	}
	return steps
}

// ProjectGuidance gives the process of the project whose files and history f and g reach, with the installed notes that the tags of its
// steps pick: the project's own process, else the installed one.
func ProjectGuidance(f sio.Files, g wstate.Git) (*Resolution, []msg.Finding) {
	project, err := ModelFiles(f)
	if err != nil || len(project) == 0 {
		return InstalledGuidance(SizeOf(f, g))
	}
	m, fs := Load(project)
	r, _ := Resolve(m, processfiles.Guidance) // a note that this process does not use is no fault of the project
	return r, fs
}

// ModelFile says whether the path p of the project is a file of its process model.
func ModelFile(p string) bool { return path.Dir(p) == ModelDir && path.Ext(p) == ".cue" }

// Source answers another module's questions about the process model of a project. The program hands it in, so that the module
// imports none of the process (work.Model).
type Source struct{}

// Holds is ModelFile.
func (Source) Holds(p string) bool { return ModelFile(p) }

// In says whether the project has files of a model, and they can be read.
func (Source) In(f sio.Files) bool {
	m, err := ModelFiles(f)
	return err == nil && len(m) > 0
}

// ModelFiles reads the .cue files directly in process/ into a file system, by their paths in the project; none when the
// folder is missing. It is the one reader of a project's process model (PS1.6).
func ModelFiles(f sio.Files) (fstest.MapFS, error) {
	names, err := f.List(ModelDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	out := fstest.MapFS{}
	for _, n := range names {
		if path.Ext(n) != ".cue" {
			continue
		}
		p := path.Join(ModelDir, path.Base(n))
		b, err := f.Read(p)
		if err != nil {
			return nil, err
		}
		out[p] = &fstest.MapFile{Data: b}
	}
	return out, nil
}

func hasError(fs []msg.Finding) bool {
	return slices.ContainsFunc(fs, func(f msg.Finding) bool { return f.Severity == "error" || f.Severity == "critical" })
}
