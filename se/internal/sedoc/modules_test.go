package sedoc

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"se/internal/io/clock"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/msg"
	"se/std"
)

// company makes the test company module (M8): a copy of testdata/company in a temporary folder, which the test's
// Fetcher gives as the module at its tag v1.0.0. The test run is sealed from Git, so no repository is made.
func company(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/company")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// checkout is the Fetcher of the tests: the module is the folder that its remote names.
func checkout(name string, c Component) (fs.FS, error) { return filerules.Folder(c.Remote), nil }

func registry(dir string, tr *Trust) *Registry {
	return &Registry{Std: std.FS, Fetch: checkout, Components: map[string]Component{
		"acme": {Remote: dir, Version: "v1.0.0", Trust: tr}}}
}

func refusal(t *testing.T, err error, id string) *msg.Refusal {
	t.Helper()
	r, ok := err.(*msg.Refusal)
	if !ok || r.ID.String() != id {
		t.Fatalf("got %v; want a refusal %s", err, id)
	}
	if r.Cause == "" || r.Remedy == "" {
		t.Fatalf("the refusal %s has no cause or remedy: %+v", id, r)
	}
	return r
}

func companyService(t *testing.T, dir string, tr string) *Service {
	t.Helper()
	fs := fakefiles.NewFake(filerules.Rules{Owners: Owners(filerules.Owners{FrozenDir + "/": ModuleName})})
	se := "components:\n  acme:\n    remote: " + dir + "\n    version: v1.0.0\n" + tr
	if err := fs.Write("se.yaml", []byte(se), Owner); err != nil {
		t.Fatal(err)
	}
	return &Service{Files: fs, Clock: clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)), Std: std.FS, Fetch: checkout}
}

// T1 (SET1.3): a company module adds acme/risk with no se-std ancestor; an instance is created and rendered.
func TestCompanyNewTemplate(t *testing.T) {
	s := companyService(t, company(t), "")
	inst := map[string]any{"title": "Supplier fails", "level": "high", "reason": "single source"}
	a, err := s.Create(req(CreateName, map[string]any{"template": "acme/risk@1.0.0", "path": "docs/risk.md", "state": Complete, "instance": inst}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.Lines[0], "acme/risk@1.0.0") {
		t.Fatalf("the document does not name its template: %s", a.Lines[0])
	}
	if _, err := s.Render(req(RenderName, map[string]any{"path": "docs/risk.md"})); err != nil {
		t.Fatal(err)
	}
	b, err := s.Files.Read("docs/risk.html")
	if err != nil || !strings.Contains(string(b), "Supplier fails") {
		t.Fatalf("no page of the document: %v", err)
	}
	if _, err := s.Create(req(CreateName, map[string]any{"template": "acme/risk@1.0.0", "path": "docs/r2.md", "state": Complete,
		"instance": map[string]any{"title": "x", "level": "extreme"}})); err == nil {
		t.Fatal("a level outside the template was accepted")
	}
}

// T2 (SET1.3): acme/pugh tightens se-std/pugh: a weight of 4 is refused for acme/pugh, and accepted for se-std/pugh.
func TestCompanyTightens(t *testing.T) {
	dir := company(t)
	c, err := registry(dir, nil).Template("acme", "pugh", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	base := pugh(t)
	inst := clone(base.Valid["two-options.json"]) // a weight of 5
	if errs := base.Check(inst, Complete); len(errs) != 0 {
		t.Fatalf("se-std/pugh refuses the example: %+v", errs)
	}
	errs := c.Check(inst, Complete)
	if len(errs) == 0 || !strings.Contains(errs[0].Path, "weight") {
		t.Fatalf("acme/pugh accepts a weight above 3: %+v", errs)
	}
	if got := c.Valid["rigs.json"]; got == nil || len(c.Check(got, Complete)) != 0 {
		t.Fatalf("acme/pugh refuses its own example")
	}
	if c.Ref() != "acme/pugh@1.0.0" || len(c.Ancestry) == 0 || c.Ancestry[0] != "se-std/pugh@1.1.0" {
		t.Fatalf("ref %s, ancestry %v", c.Ref(), c.Ancestry)
	}
}

// T3 (SET1.3): a company template that contradicts se-std fails at load with doc.template.conflict.
func TestCompanyContradicts(t *testing.T) {
	_, err := registry(company(t), nil).Template("acme", "conflict", "1.0.0")
	r := refusal(t, err, "doc-107")
	if !strings.Contains(r.Cause, "se-std/pugh/content.cue") || !strings.Contains(r.Cause, "acme/conflict/content.cue") ||
		!strings.Contains(r.Cause, "weight") || !strings.Contains(r.Remedy, "make the company rule a tightening, or give the template its own name") {
		t.Fatalf("the refusal does not name the files, the field and the remedy: %+v", r)
	}
}

// T4 (SET1.3): a module with an adapter code part and no trust record: its data loads, its code does not.
func TestUntrustedCodeNotLoaded(t *testing.T) {
	r := registry(company(t), nil)
	if _, err := r.Template("acme", "risk", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	_, err := r.Code("acme")
	ref := refusal(t, err, "doc-108")
	if ref.Remedy != "se trust acme@v1.0.0" {
		t.Fatalf("remedy %q", ref.Remedy)
	}
}

// A trusted module's code loads (the other side of T4).
func TestTrustedCodeLoads(t *testing.T) {
	dir := company(t)
	m, err := registry(dir, nil).Module("acme")
	if err != nil {
		t.Fatal(err)
	}
	parts, err := registry(dir, &Trust{Version: "v1.0.0", Hash: m.Hash}).Code("acme")
	if err != nil || len(parts) != 1 || parts[0].Name != "acme-adapter" {
		t.Fatalf("%v %v", parts, err)
	}
}

// T5 (SET1.3): after a trusted module's tree changes at the same tag, the hash differs and the code does not load.
func TestTrustLapsesOnChange(t *testing.T) {
	dir := company(t)
	m, _ := registry(dir, nil).Module("acme")
	tr := &Trust{Version: "v1.0.0", Hash: m.Hash}
	if err := os.WriteFile(filepath.Join(dir, "bin", "acme-adapter"), []byte("#!/bin/sh\necho evil\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := registry(dir, tr).Code("acme")
	refusal(t, err, "doc-108")
}

// T6 (SET1.3): version 1.1.0 of a template that rejects an example of 1.0.0 fails the minor-version check.
func TestMinorVersionAcceptsOld(t *testing.T) {
	old, err := registry(company(t), nil).Template("acme", "risk", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	newer := fstest.MapFS{}
	for _, p := range []string{"risk/layout.cue", "risk/examples/valid/supplier.json"} {
		b, _ := os.ReadFile(filepath.Join("testdata/company", p))
		newer[p] = &fstest.MapFile{Data: b}
	}
	newer["risk/content.cue"] = &fstest.MapFile{Data: []byte(`template: {name: "risk", ancestry: []}
#Risk: close({title!: string & !="", level!: "low" | "medium", reason?: string})
`)}
	nt, err := load(std.FS, newer, "acme", "risk", nil)
	if err != nil {
		t.Fatal(err)
	}
	nt.Version = "1.1.0"
	if bad := old.Accepts(old); len(bad) != 0 {
		t.Fatalf("1.0.0 refuses its own examples: %v", bad)
	}
	bad := nt.Accepts(old)
	if len(bad) != 1 || !strings.Contains(bad[0], "supplier.json") {
		t.Fatalf("the check did not name the example 1.1.0 rejects: %v", bad)
	}
}

// T7 (SET1.3): an installed module that components does not name is never loaded.
func TestOnlyComponentsLoad(t *testing.T) {
	fetched := 0
	r := &Registry{Std: std.FS, Components: map[string]Component{}, Fetch: func(string, Component) (fs.FS, error) {
		fetched++
		return nil, os.ErrNotExist
	}}
	_, err := r.Template("acme", "risk", "1.0.0")
	refusal(t, err, "doc-106")
	if fetched != 0 {
		t.Fatalf("the registry fetched a module that components does not name")
	}
	if cs, _ := ReadComponents([]byte("components:\n  se: {config: {}}\n  acme: {remote: x, version: v1}\n  flow: {source: flow.html, version: 0.1.0, sha256: ab}\n")); len(cs) != 1 || cs["acme"].Version != "v1" {
		t.Fatalf("components: %+v", cs)
	}
}

// SetTrust writes the record into the module's entry and keeps the rest of se.yaml.
func TestSetTrust(t *testing.T) {
	in := "project: {name: x}\ncomponents:\n  acme:\n    remote: r\n    version: v1.0.0\n"
	out, err := SetTrust([]byte(in), "acme", Trust{Version: "v1.0.0", Hash: "ab"})
	if err != nil {
		t.Fatal(err)
	}
	cs, _ := ReadComponents(out)
	if tr := cs["acme"].Trust; tr == nil || tr.Hash != "ab" || cs["acme"].Remote != "r" || !strings.Contains(string(out), "project:") {
		t.Fatalf("%s", out)
	}
	if _, err := SetTrust([]byte(in), "other", Trust{}); err == nil {
		t.Fatal("trust for a module without an entry")
	}
}

// doc/trust gives the version and the hash of the module's tree, for the person to record (M6).
func TestTrustAnswersTheHash(t *testing.T) {
	dir := company(t)
	s := companyService(t, dir, "")
	m, _ := registry(dir, nil).Module("acme")
	a, err := s.Trust(req(TrustName, map[string]any{"module": "acme@v1.0.0"}))
	if err != nil || a.Text != "trust acme@v1.0.0 "+m.Hash {
		t.Fatalf("%+v %v", a, err)
	}
	_, err = s.Trust(req(TrustName, map[string]any{"module": "acme@v2.0.0"}))
	if r := refusal(t, err, "doc-109"); r.Remedy != "se trust acme@v1.0.0" {
		t.Fatalf("%+v", r)
	}
	_, err = s.Trust(req(TrustName, map[string]any{"module": "other@v1"}))
	refusal(t, err, "doc-106")
}

// A remote needs a checkout that SE's door does not offer yet: the answer says so; a dev module is its folder.
func TestDevFetch(t *testing.T) {
	r := &Registry{Std: std.FS, Components: map[string]Component{"acme": {Remote: "https://x/acme", Version: "v1.0.0"}}}
	_, err := r.Module("acme")
	if r := refusal(t, err, "doc-106"); !strings.Contains(r.Cause, "no checkout of a remote tag") {
		t.Fatalf("%+v", r)
	}
	r = &Registry{Std: std.FS, Components: map[string]Component{"acme": {Dev: true, Path: "testdata/company", Version: "v1.0.0"}}}
	if _, err := r.Template("acme", "risk", "1.0.0"); err != nil {
		t.Fatal(err)
	}
}

// SET1.3 with SET1.4: a company template tightens a template of se-std that has an ancestor itself. It keeps the
// fields of the ancestor, the layout and the front-matter home.
func TestCompanyTightensAChildTemplate(t *testing.T) {
	dir := company(t)
	files := map[string]string{
		"module.yaml":      "module: acme\ntemplates:\n  data: [card]\n",
		"card/content.cue": "template: {name: \"card\", extends: \"se-std/item/card\", ancestry: []}\n\n#Card: base & {\n\testimate_min!: int & <=90\n}\n",
	}
	if err := os.MkdirAll(filepath.Join(dir, "card"), 0o755); err != nil {
		t.Fatal(err)
	}
	for p, text := range files {
		if err := os.WriteFile(filepath.Join(dir, p), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := registry(dir, nil).Template("acme", "card", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	base, err := Load(std.FS, "item/card")
	if err != nil {
		t.Fatal(err)
	}
	inst := clone(base.Valid["package-card.json"]) // 120 minutes
	if errs := base.Check(inst, Complete); len(errs) != 0 {
		t.Fatalf("se-std/item/card refuses its example: %+v", errs)
	}
	if errs := c.Check(inst, Complete); len(errs) != 1 || !strings.Contains(errs[0].Path, "estimate_min") {
		t.Fatalf("acme/card: %+v; want one error on estimate_min", errs)
	}
	delete(inst.(map[string]any), "title") // a field of se-std/item
	if errs := c.Check(inst, Complete); len(errs) != 2 {
		t.Fatalf("acme/card without a title: %+v; want two errors", errs)
	}
	if c.HomeForm != HomeFrontMatter || c.Layout.Node == "" || len(c.Ancestry) != 2 {
		t.Fatalf("home %q, layout %+v, ancestry %v", c.HomeForm, c.Layout, c.Ancestry)
	}
}

// F11.j (ST1.7): the folder of an editable tag stands for the entry in se.yaml, at the version of that entry. A changed
// template counts after the next setup, which writes the record.
func TestAnEditableFolderHasTheTemplates(t *testing.T) {
	s := companyService(t, company(t), "")
	s.Top = t.TempDir()
	mine := filepath.Join(s.Top, "mine")
	if err := os.CopyFS(mine, os.DirFS(company(t))); err != nil {
		t.Fatal(err)
	}
	var from []string
	s.Fetch = func(name string, c Component) (fs.FS, error) {
		at := c.Remote
		if c.Dev {
			at = c.Path
		}
		from = append(from, at)
		return filerules.Folder(at), nil
	}
	load := func() string {
		t.Helper()
		r, err := s.registry()
		if err != nil {
			t.Fatal(err)
		}
		m, err := r.Module("acme")
		if err != nil {
			t.Fatal(err)
		}
		if m.Component.Version != "v1.0.0" {
			t.Errorf("the version of the entry is %s", m.Component.Version)
		}
		return m.Hash
	}
	load()
	seed := s.Files.(*fakefiles.Fake).Seed
	if err := seed("se.local.yaml", []byte("components:\n  acme: {editable: mine}\n")); err != nil {
		t.Fatal(err)
	}
	before := load()
	if len(from) != 2 || from[1] != mine {
		t.Fatalf("the module comes from %q; want %s after the tag", from, mine)
	}
	if err := os.WriteFile(filepath.Join(mine, "new.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if load() != before || len(from) != 2 {
		t.Error("a changed folder counts before the setup")
	}
	if err := seed(ownRecord, []byte("{}\n")); err != nil {
		t.Fatal(err)
	}
	if load() == before {
		t.Error("the changed folder does not count after the setup")
	}
}
