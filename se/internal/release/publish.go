package release

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// This file sends a finished release to a place where people find it (CK5.6, F15.f): its files, its documentation pages, and
// beside them the pages of the version that is still in work.

// Files are the files of one folder: the path in it, with "/", and the bytes.
type Files map[string][]byte

// Release is what one release sends.
type Release struct {
	Version   string // as its tag says it, such as v0.2.0
	Artifacts Files  // the finished files
	Pages     Files  // the pages of the version
	Dev       Files  // the pages of the version in work
	WithPages bool   // the project has pages: both sets are there
	Notes     string // the notes of the release, which stand beside its files
}

// NotesFile is the name of the notes beside the files of a release. A place has it last: with it the release is whole there.
const NotesFile = "notes.md"

// DevPages is the folder of the pages of the version in work.
const DevPages = "dev"

// Target is one place.
type Target interface {
	// Name is the place as the settings name it.
	Name() string
	// Has says whether the place has the whole release of the version.
	Has(version string) (bool, error)
	// Takes says why the place cannot take the release, or nil. It is asked before the person is, and changes nothing there.
	Takes(r Release) error
	// Put makes files the ones of SE in the folder dir of the place, in place of those of the release before. It touches nothing
	// that SE did not write.
	Put(dir string, files Files) error
	// Finish puts the last file, and everything that Put took is where people find it.
	Finish(file string, body []byte, version string) error
}

// artifactsOf is the folder of the files of a version at a place.
func artifactsOf(version string) string { return "artifacts/" + version }

// parts are the folders that the release fills at a place. The notes come into the one of the files.
func (r Release) parts() map[string]Files {
	artifacts := Files{NotesFile: []byte(r.Notes)}
	for p, b := range r.Artifacts {
		artifacts[p] = b
	}
	out := map[string]Files{artifactsOf(r.Version): artifacts}
	if r.WithPages {
		out[r.Version], out[DevPages] = r.Pages, r.Dev
	}
	return out
}

// Check says why the release cannot go out, or nil. It looks at all of it, before anything leaves.
func (r Release) Check() error {
	if r.Version == "" || r.Version == DevPages {
		return fmt.Errorf("the release has the version %q", r.Version)
	}
	for _, fs := range []Files{r.Artifacts, r.Pages, r.Dev} {
		for _, p := range slices.Sorted(maps.Keys(fs)) {
			if p == "" || path.Clean(p) != p || path.IsAbs(p) || p == ".." || strings.HasPrefix(p, "../") {
				return fmt.Errorf("a file has the name %q", p)
			}
		}
	}
	for p := range r.Artifacts {
		if strings.EqualFold(p, NotesFile) {
			return errors.New("a file has the name " + p + ", which SE gives the notes of the release")
		}
	}
	if r.WithPages && len(r.Pages) == 0 {
		return errors.New("the release has no pages")
	}
	if r.WithPages && len(r.Dev) == 0 {
		return errors.New("the version in work has no pages")
	}
	return nil
}

// StepError is the error of one step of Publish.
type StepError struct {
	Step string
	Err  error
}

func (e *StepError) Error() string { return e.Step + ": " + e.Err.Error() }
func (e *StepError) Unwrap() error { return e.Err }

// Publish sends the release to the target, when that can take all of it: the files, the pages of the version, the pages of the version in work, then the
// notes. It stops at the first error and names the step. A second try does each step again, and leaves the same place.
func Publish(t Target, r Release) error {
	if err := r.Check(); err != nil {
		return err
	}
	if err := t.Takes(r); err != nil {
		return err
	}
	step := func(name string, err error) error {
		if err != nil {
			return &StepError{name, err}
		}
		return nil
	}
	if err := step("the files", t.Put(artifactsOf(r.Version), r.Artifacts)); err != nil {
		return err
	}
	if r.WithPages {
		if err := step("the pages of "+r.Version, t.Put(r.Version, r.Pages)); err != nil {
			return err
		}
		if err := step("the pages of the version in work", t.Put(DevPages, r.Dev)); err != nil {
			return err
		}
	}
	return step("the notes", t.Finish(artifactsOf(r.Version)+"/"+NotesFile, []byte(r.Notes), r.Version))
}
