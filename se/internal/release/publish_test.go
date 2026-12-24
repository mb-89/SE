package release

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// fakeTarget keeps the files of a place, and the steps that it took. It fails at the step fail.
type fakeTarget struct {
	files Files
	steps []string
	fail  int
}

func (f *fakeTarget) Name() string { return "fake" }

func (f *fakeTarget) Has(version string) (bool, error) {
	_, ok := f.files["artifacts/"+version+"/notes.md"]
	return ok, nil
}

func (f *fakeTarget) Takes(Release) error { return nil }

func (f *fakeTarget) step(name string) error {
	if f.steps = append(f.steps, name); len(f.steps) == f.fail {
		return errors.New("the disk is full")
	}
	return nil
}

func (f *fakeTarget) Put(dir string, files Files) error {
	if err := f.step(dir); err != nil {
		return err
	}
	for p := range f.files {
		if strings.HasPrefix(p, dir+"/") {
			delete(f.files, p)
		}
	}
	for p, b := range files {
		f.files[dir+"/"+p] = b
	}
	return nil
}

func (f *fakeTarget) Finish(file string, body []byte, _ string) error {
	if err := f.step(file); err != nil {
		return err
	}
	f.files[file] = body
	return nil
}

// sample is a release with one file, and pages.
func sample(version string) Release {
	return Release{Version: version, Artifacts: Files{"se.zip": []byte("zip " + version)}, WithPages: true,
		Pages: Files{"index.html": []byte("pages " + version), "a/b.html": []byte("b")}, Dev: Files{"index.html": []byte("dev")}, Notes: "# " + version + "\n"}
}

func listed(files Files) string {
	var out []string
	for p, b := range files {
		out = append(out, p+"="+strings.TrimSpace(string(b)))
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

const whole = "artifacts/v0.2.0/notes.md=# v0.2.0 artifacts/v0.2.0/se.zip=zip v0.2.0 dev/index.html=dev v0.2.0/a/b.html=b v0.2.0/index.html=pages v0.2.0"

// F15.f: a release sends its files, its pages and the pages of the version in work to the target, in this order.
func TestPublishToFakeTarget(t *testing.T) {
	f := &fakeTarget{files: Files{}}
	if err := Publish(f, sample("v0.2.0")); err != nil {
		t.Fatal(err)
	}
	if got := listed(f.files); got != whole {
		t.Errorf("the place has\n %s\nwant\n %s", got, whole)
	}
	if got := strings.Join(f.steps, " "); got != "artifacts/v0.2.0 v0.2.0 dev artifacts/v0.2.0/notes.md" {
		t.Errorf("the steps %s", got)
	}
}

// F15.f: a release that is not whole sends nothing.
func TestPublishChecksFirst(t *testing.T) {
	for want, change := range map[string]func(r *Release){
		`the version ""`:                   func(r *Release) { r.Version = "" },
		`the version "dev"`:                func(r *Release) { r.Version = "dev" },
		`the name ""`:                      func(r *Release) { r.Artifacts[""] = nil },
		`the name "../x"`:                  func(r *Release) { r.Pages["../x"] = nil },
		`the name "/x"`:                    func(r *Release) { r.Dev["/x"] = nil },
		`the name ".."`:                    func(r *Release) { r.Pages[".."] = nil },
		`the name "a//b"`:                  func(r *Release) { r.Pages["a//b"] = nil },
		"the name Notes.md":                func(r *Release) { r.Artifacts["Notes.md"] = nil },
		"the release has no pages":         func(r *Release) { r.Pages = nil },
		"the version in work has no pages": func(r *Release) { r.Dev = nil },
	} {
		r, f := sample("v0.2.0"), &fakeTarget{files: Files{}}
		change(&r)
		if err := Publish(f, r); err == nil || !strings.Contains(err.Error(), want) || len(f.steps) > 0 {
			t.Errorf("want %q: %v, the steps %v", want, err, f.steps)
		}
	}
	r := sample("v0.2.0")
	r.WithPages, r.Pages, r.Dev = false, nil, nil
	f := &fakeTarget{files: Files{}}
	if err := Publish(f, r); err != nil || listed(f.files) != "artifacts/v0.2.0/notes.md=# v0.2.0 artifacts/v0.2.0/se.zip=zip v0.2.0" {
		t.Errorf("a project with no pages: %v, the place has %s", err, listed(f.files))
	}
}

// F15.f: an error stops the release at its step, which the error names, and the place does not have the release then.
// A second try completes it.
func TestPublishStopsAndNamesTheStep(t *testing.T) {
	for i, step := range []string{"the files", "the pages of v0.2.0", "the pages of the version in work", "the notes"} {
		f := &fakeTarget{files: Files{}, fail: i + 1}
		err := Publish(f, sample("v0.2.0"))
		if s := (*StepError)(nil); !errors.As(err, &s) || s.Step != step || err.Error() != step+": the disk is full" || len(f.steps) != i+1 {
			t.Errorf("step %d: %v after %v", i+1, err, f.steps)
		}
		if there, _ := f.Has("v0.2.0"); there {
			t.Errorf("stopped at %s, and the place has the release", step)
		}
		if err := Publish(f, sample("v0.2.0")); err != nil || listed(f.files) != whole {
			t.Errorf("the second try after %s: %v %s", step, err, listed(f.files))
		}
	}
}

// F15.f: a second release of the version leaves the same place, and another version stays.
func TestPublishTwice(t *testing.T) {
	f := &fakeTarget{files: Files{}}
	for _, v := range []string{"v0.1.0", "v0.2.0", "v0.2.0"} {
		if err := Publish(f, sample(v)); err != nil {
			t.Fatal(err)
		}
	}
	if got := listed(f.files); strings.Count(got, "v0.1.0/") != 4 || len(f.files) != 9 {
		t.Error(fmt.Sprint(len(f.files), " files: ", got))
	}
}
