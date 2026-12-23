package process

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"sync"
	"testing/fstest"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
	"se/internal/vc"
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
	if size, _ := sizeSet(f); size == Full || GoesOn(f, g) {
		return Full
	}
	return Small
}

// WithKey is the setting of the last chapter whose every step is done with the person: 0 is never, 7 is always.
const WithKey = "process.with-person"

// withPerson is the value of WithKey that no project set.
const withPerson = 4

// WithPerson gives the last chapter whose every step is done with the person, as se.yaml sets it at the place of the module's
// settings (sizeSet). A session cannot change it.
func WithPerson(f sio.Files) int {
	b, err := f.Read(settings.ProjectFile)
	if err != nil {
		return withPerson
	}
	es, _ := settings.ParseProject(b)
	e := es[WithKey]
	if n, err := strconv.Atoi(fmt.Sprint(e.Value)); e.Module == ModuleName && err == nil && n >= 0 && n <= 7 {
		return n
	}
	return withPerson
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

// sizeSet gives the size that se.yaml sets, "" for none, and whether there is a se.yaml. A size at another place than the one
// of the module's settings, or of another name, is not in force: the owner of the settings says so, and the size is then none.
func sizeSet(f sio.Files) (size string, project bool) {
	b, err := f.Read(settings.ProjectFile)
	if err != nil {
		return "", false
	}
	es, _ := settings.ParseProject(b)
	if e := es[SizeKey]; e.Module == ModuleName && (e.Value == Small || e.Value == Full) {
		size, _ = e.Value.(string)
	}
	return size, true
}

// GoesOn says whether the project goes on with the full process though its se.yaml sets no size: a commit of it has a
// step that only the full process has, with the output of that step: the id alone can be of a process before the sizes.
// With no Git (g nil) SE knows of no such step.
func GoesOn(f sio.Files, g wstate.Git) bool {
	if size, project := sizeSet(f); size != "" || !project || g == nil {
		return false
	}
	marks, _, err := g.Trailed("HEAD", vc.TrailerStep)
	if err != nil || len(marks) == 0 {
		return false
	}
	full, _ := Load(processfiles.Full) // no id of it is one of the small process
	return slices.ContainsFunc(vc.Marks(marks), func(c sio.Commit) bool {
		i := slices.IndexFunc(full.uses, func(u Use) bool { return u.ID == c.Trailers.Get(vc.TrailerStep) })
		if i < 0 {
			return false
		}
		holds, err := wstate.Holds(g, c.ID, wstate.Step{Owns: full.uses[i].Owns})
		return err == nil && holds
	})
}

// The two sizes of the installation's process. A program loads each once: it is embedded in the binary, so it never
// changes while the program runs. A Model gives copies of its uses, so its callers can share it.
var (
	installedSmall = sync.OnceValues(func() (*Model, []msg.Finding) { return installed(Small) })
	installedFull  = sync.OnceValues(func() (*Model, []msg.Finding) { return installed(Full) })
)

// Installed gives the process of the installation of the size (C42).
func Installed(size string) (*Model, []msg.Finding) {
	if size == Full {
		return installedFull()
	}
	return installedSmall()
}

func installed(size string) (*Model, []msg.Finding) {
	files, other := processfiles.Small, processfiles.Full
	if size == Full {
		files, other = other, files
	}
	m, fs := Load(files)
	if o, ofs := Load(other); !hasError(fs) && !hasError(ofs) {
		knowsStepsOf(m, o)
	}
	return m, fs
}

// knowsStepsOf lets the first step of m take the checkpoints of the steps of the other size: a project that grew keeps
// its history, and no trailer of it is strange. Such a checkpoint makes no step green, as the first step's own output
// is not in it.
func knowsStepsOf(m, other *Model) {
	known := map[string]bool{}
	for _, u := range m.uses {
		known[u.ID] = true
		for _, r := range u.RenamedFrom {
			known[r] = true
		}
	}
	add := []string{"kickoff", "6.1", "6.2", "6.3", "notes"} // the process before the sizes
	for _, u := range other.uses {
		add = append(add, u.ID)
	}
	for _, id := range add {
		if !known[id] {
			known[id] = true
			m.uses[0].RenamedFrom = append(m.uses[0].RenamedFrom, id)
		}
	}
}

// ProjectSteps gives the steps/resolved of the project whose files and history f and g reach (PS1.5): its process model in
// process/*.cue, resolved, else the installed process with its guidance. A model that does not load gives its
// findings and no steps.
func ProjectSteps(f sio.Files, g wstate.Git) ([]msg.Step, []msg.Finding) {
	project, err := ModelFiles(f)
	if err != nil {
		return nil, []msg.Finding{finding(ruleModel, ModelDir, 0, "the process files cannot be read: "+err.Error(),
			"the process model is readable", "check the folder "+ModelDir)}
	}
	if len(project) == 0 {
		r, fs := InstalledGuidance(SizeOf(f, g))
		if hasError(fs) {
			return nil, fs
		}
		return withRequests(r.Steps(), f), nil
	}
	m, fs := Load(project)
	if hasError(fs) {
		return nil, fs
	}
	r, _ := Resolve(m, project)
	return withRequests(r.Steps(), f), nil
}

// withRequests puts the ID of each open change request at the step that it enters (F37.b). A request that enters at a step
// the process does not have stands nowhere: se change says so.
func withRequests(steps []msg.Step, f sio.Files) []msg.Step {
	for _, r := range wstate.OpenRequests(f) {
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
	for _, f := range fs {
		if f.Severity == "error" || f.Severity == "critical" {
			return true
		}
	}
	return false
}
