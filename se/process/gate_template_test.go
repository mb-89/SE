package processfiles_test

import (
	"io/fs"
	"path"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/process"
	"se/internal/sedoc"
	wstate "se/internal/work/state"
	"se/std"
)

// serves: F8.f
// The template of a gate preparation has a field for each section that the step asks for, and for no other of its own but the
// points of earlier chapters, which SE asks for when there are some. So the form and the step cannot
// drift apart, and the end of the step takes a document of the template.
func TestTheTemplateHasTheSectionsOfAGatePreparation(t *testing.T) {
	tp, err := sedoc.Load(std.FS, "step/gate-preparation")
	if err != nil {
		t.Fatal(err)
	}
	b, err := fs.ReadFile(std.FS, path.Join("step/gate-preparation", "content.cue"))
	if err != nil {
		t.Fatal(err)
	}
	r, fails := process.InstalledGuidance(process.Full)
	if len(fails) > 0 {
		t.Fatal(fails)
	}
	want := map[string]bool{"Points from earlier chapters": true}
	preps := 0
	for _, u := range r.Uses() {
		if u.Name != "Gate preparation" {
			continue
		}
		preps++
		if !strings.Contains(string(b), `"`+u.ID+`"`) {
			t.Errorf("the template has no step %s", u.ID)
		}
		for _, h := range u.Holds {
			for _, s := range h.Sections {
				want[s.Name] = true
			}
		}
	}
	if preps != 7 {
		t.Errorf("%d gate preparations; want 7", preps)
	}
	var good map[string]any
	for _, v := range tp.Valid {
		good = v.(map[string]any)
	}
	common := map[string]bool{"id": true, "title": true, "bottom_line": true, "overview": true, "step": true}
	for f := range good {
		name := strings.ToUpper(f[:1]) + strings.ReplaceAll(f[1:], "_", " ")
		if !common[f] && !want[name] {
			t.Errorf("the template has %s, and the step does not ask for it", name)
		}
		delete(want, name)
	}
	checked := false
	for _, u := range r.Uses() {
		if u.ID != good["step"] {
			continue
		}
		f := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
		doc, err := tp.Home(sedoc.Doc{Template: tp.Ref(), ID: "GP-5", State: sedoc.Complete, Instance: good})
		if err == nil {
			err = f.Seed(u.Owns[0]+"p.md", doc)
		}
		if err != nil {
			t.Fatal(err)
		}
		lacks, err := wstate.Missing(u.Holds, f)
		if checked = err == nil; len(lacks) > 0 || err != nil {
			t.Errorf("the step refuses a document of its template: %v %v", lacks, err)
		}
		if text, _ := wstate.Text(f, u.Owns[0]); !strings.Contains(text, "- point: gate-4 OP2; state: done; seen: ch5/decision-record/DR-1.md\n") {
			t.Errorf("a point of an earlier gate does not stand on one line:\n%s", text)
		}
	}
	if !checked {
		t.Errorf("no step %v", good["step"])
	}
	for name := range want {
		t.Errorf("the step asks for %q, and the template has no such field", name)
	}
}
