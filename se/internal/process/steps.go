package process

import (
	"errors"
	"io/fs"
	"path"
	"testing/fstest"

	sio "se/internal/io"
	"se/internal/msg"
)

// ModelDir is the folder of a project's process model: it has the module's name.
const ModelDir = ModuleName

// ProjectSteps gives the steps/resolved of the project whose files f reaches (PS1.5): its process model in
// process/*.cue, resolved, else the installed process with its guidance. A model that does not load gives its
// findings and no steps.
func ProjectSteps(f sio.Files) ([]msg.Step, []msg.Finding) {
	project, err := modelFiles(f)
	if err != nil {
		return nil, []msg.Finding{finding(ruleModel, ModelDir, 0, "the process files cannot be read: "+err.Error(),
			"the process model is readable", "check the folder "+ModelDir)}
	}
	if m, ok := project.(fstest.MapFS); ok && len(m) == 0 {
		r, fs := InstalledGuidance()
		if hasError(fs) {
			return nil, fs
		}
		return r.Steps(nil), nil
	}
	m, fs := Load(project)
	if hasError(fs) {
		return nil, fs
	}
	r, _ := Resolve(m, project)
	return r.Steps(nil), nil
}

// ModelFile says whether the path p of the project is a file of its process model.
func ModelFile(p string) bool { return path.Dir(p) == ModelDir && path.Ext(p) == ".cue" }

// modelFiles reads the .cue files of process/ into a file system, by their paths in the project; none when the folder
// is missing.
func modelFiles(f sio.Files) (fs.FS, error) {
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
	if len(out) == 0 {
		return fstest.MapFS{}, nil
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
