package process

import (
	"errors"
	"path"
	"slices"
	"testing/fstest"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
	wstate "se/internal/work/state"
	processfiles "se/process"
)

// ModelDir is the folder of a project's process model: it has the module's name.
const ModelDir = ModuleName

// Installed loads the process of the installation, embedded in the binary (C42): every project walks all its chapters. Where a text means
// the project it has processfiles.Project; InstalledFor and ProjectGuidance put the name there.
func Installed() (*Model, []msg.Finding) {
	m, fs := Load(processfiles.Full)
	if !hasError(fs) {
		knowsOldSteps(m)
	}
	return m, fs
}

// knowsOldSteps lets the first step of m take the checkpoints of the steps that SE had before: a project keeps its history,
// and no trailer of it is strange. Such a checkpoint makes no step green, as the first step's own output is not in it.
func knowsOldSteps(m *Model) {
	for _, id := range []string{"kickoff", "notes", "need", "shape", "red", "build", "acceptance"} {
		if !slices.ContainsFunc(m.uses, func(u Use) bool { return u.ID == id || slices.Contains(u.RenamedFrom, id) }) {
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
		r, fs := installedGuidance(f, g)
		if hasError(fs) {
			return nil, fs
		}
		return r.Steps(), ofPlaces(fs)
	}
	m, fs := Load(project)
	if hasError(fs) {
		return nil, fs
	}
	r, _ := Resolve(m, project)
	return r.Steps(), OwnPlaces(f)
}

// ofPlaces gives the findings on the places of the outputs among fs.
func ofPlaces(fs []msg.Finding) []msg.Finding {
	return slices.DeleteFunc(slices.Clone(fs), func(x msg.Finding) bool { return x.Path != settings.ProjectFile })
}

// ProjectGuidance gives the process of the project whose files and history f and g reach, with the installed notes that the tags of its
// steps pick: the project's own process, else the installed one.
func ProjectGuidance(f sio.Files, g wstate.Git) (*Resolution, []msg.Finding) {
	project, err := ModelFiles(f)
	if err != nil || len(project) == 0 {
		return installedGuidance(f, g)
	}
	m, fs := Load(project)
	r, _ := Resolve(m, processfiles.Guidance) // a note that this process does not use is no fault of the project
	return r, append(fs, OwnPlaces(f)...)
}

// installedGuidance resolves the installed process as the project of f and g has it, with the installed guidance.
func installedGuidance(f sio.Files, g wstate.Git) (*Resolution, []msg.Finding) {
	if outputsSet(f) == "" {
		r, fs := InstalledGuidance()
		r.call(nameSet(f))
		return r, fs
	}
	m, fs := InstalledFor(f, g)
	if hasError(fs) {
		return &Resolution{}, fs
	}
	r, more := Resolve(m, processfiles.Guidance)
	r.call(nameSet(f))
	return r, append(fs, more...)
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
