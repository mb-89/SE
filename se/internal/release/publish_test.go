package release

import (
	"slices"
	"strings"
	"testing"
)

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
		r, at := sample("v0.2.0"), fakeFolder()
		change(&r)
		err := Publish(&Folder{"../down", at}, r)
		if names, _ := at.List("."); err == nil || !strings.Contains(err.Error(), want) || len(names) > 0 {
			t.Errorf("want %q: %v, the place has %v", want, err, names)
		}
	}
	r := sample("v0.2.0")
	r.WithPages, r.Pages, r.Dev = false, nil, nil
	at := fakeFolder()
	if err := Publish(&Folder{"../down", at}, r); err != nil || content(t, at) != "artifacts/v0.2.0/notes.md=# v0.2.0 artifacts/v0.2.0/se.zip=zip v0.2.0" {
		t.Errorf("a project with no pages: %v, the place has %s", err, content(t, at))
	}
}
