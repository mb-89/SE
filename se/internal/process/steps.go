package process

import (
	"errors"
	"path"
	"slices"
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

// WithKey is the setting of the last chapter whose every step is shown to the person as it ends: 0 is none, 7 is all.
const WithKey = "process.with-person"

// withPerson is the value of WithKey that no project set.
const withPerson = 4

// WithPerson gives the last chapter whose every step is shown to the person, as se.yaml sets it.
func WithPerson(f sio.Files) int {
	b, err := f.Read(settings.ProjectFile)
	if err != nil {
		return withPerson
	}
	es, _ := settings.ParseProject(b)
	if n, ok := es[WithKey].Value.(int); ok && n >= 0 && n <= 7 { // any other value is none, as for every setting
		return n
	}
	return withPerson
}

// What the person has to do with the end of a step (F8.c). No end waits: the work goes on, and what they did not say yes to is provisional.
const (
	EndGreen  = "green"  // nothing: its checks end it
	EndShown  = "shown"  // they see a short text of it in the chat, and the yes to the gate takes it
	EndChoice = "choice" // they have a real choice, and say yes to it with a number
	EndGate   = "gate"   // their yes ends the chapter
)

// End says what the person has to do with the end of the step. with is the last chapter whose every step is shown to them; each step
// with the tag asks is a choice in any chapter. The gate preparation is shown by its gate. No other code decides it.
func (u Use) End(with int) string {
	switch {
	case u.Chapter == 0:
		return EndGreen
	case u.Kind == "gate":
		return EndGate
	case slices.Contains(u.Tags, "asks"):
		return EndChoice
	case u.Chapter <= with && !slices.Contains(u.Tags, "gate-prep"):
		return EndShown
	}
	return EndGreen
}

// sizeSet gives the size that se.yaml sets, "" for none, and whether there is a se.yaml.
func sizeSet(f sio.Files) (size string, project bool) {
	b, err := f.Read(settings.ProjectFile)
	if err != nil {
		return "", false
	}
	es, _ := settings.ParseProject(b)
	size, _ = es[SizeKey].Value.(string)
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

// Installed loads the process of the installation of the size, embedded in the binary (C42).
func Installed(size string) (*Model, []msg.Finding) {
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
		return r.Steps(), nil
	}
	m, fs := Load(project)
	if hasError(fs) {
		return nil, fs
	}
	r, _ := Resolve(m, project)
	return r.Steps(), nil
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
