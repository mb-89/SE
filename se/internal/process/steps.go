package process

import (
	"errors"
	"path"
	"testing/fstest"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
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

// SizeOf gives the size of the installed process that se.yaml sets; a project that sets none starts small.
func SizeOf(f sio.Files) string {
	b, err := f.Read(settings.ProjectFile)
	if err != nil {
		return Small
	}
	es, _ := settings.ParseProject(b)
	if es[SizeKey].Value == Full {
		return Full
	}
	return Small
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

// ProjectSteps gives the steps/resolved of the project whose files f reaches (PS1.5): its process model in
// process/*.cue, resolved, else the installed process with its guidance. A model that does not load gives its
// findings and no steps. The uses are those of the model, in its order.
func ProjectSteps(f sio.Files) ([]msg.Step, []Use, []msg.Finding) {
	project, err := ModelFiles(f)
	if err != nil {
		return nil, nil, []msg.Finding{finding(ruleModel, ModelDir, 0, "the process files cannot be read: "+err.Error(),
			"the process model is readable", "check the folder "+ModelDir)}
	}
	if len(project) == 0 {
		r, fs := InstalledGuidance(SizeOf(f))
		if hasError(fs) {
			return nil, nil, fs
		}
		var uses []Use
		for _, u := range r.Uses() {
			uses = append(uses, u.Use)
		}
		return r.Steps(nil), uses, nil
	}
	m, fs := Load(project)
	if hasError(fs) {
		return nil, nil, fs
	}
	r, _ := Resolve(m, project)
	return r.Steps(nil), m.Uses(), nil
}

// ProjectGuidance gives the process of the project whose files f reaches, with the installed notes that the tags of its
// steps pick: the project's own process, else the installed one.
func ProjectGuidance(f sio.Files) (*Resolution, []msg.Finding) {
	project, err := ModelFiles(f)
	if err != nil || len(project) == 0 {
		return InstalledGuidance(SizeOf(f))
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
