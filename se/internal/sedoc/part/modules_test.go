package part

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/std"
)

// company makes the test company module (M8): a copy of testdata/company in a temporary folder, which the test's
// Fetcher gives as the module at its tag v1.0.0. The test run is sealed from Git, so no repository is made.
func company(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../testdata/company")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// checkout is the Fetcher of the tests: the module is the folder that its remote names.
func checkout(name string, c sedoc.Component) (fs.FS, error) { return files.Folder(c.Remote), nil }

func registry(dir string, tr *sedoc.Trust) *sedoc.Registry {
	return &sedoc.Registry{Std: std.FS, Fetch: checkout, Components: map[string]sedoc.Component{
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

func companyService(t *testing.T, dir string, tr string) *Documents {
	t.Helper()
	fs := files.NewFake(files.Rules{Owners: Owners(files.Owners{sedoc.FrozenDir + "/": sedoc.ModuleName})})
	se := "components:\n  acme:\n    remote: " + dir + "\n    version: v1.0.0\n" + tr
	if err := fs.Write("se.yaml", []byte(se), Owner); err != nil {
		t.Fatal(err)
	}
	return &Documents{Service: sedoc.Service{Files: fs, Std: std.FS, Fetch: checkout}, Clock: clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))}
}

// T1 (SET1.3): a company module adds acme/risk with no se-std ancestor; an instance is created and rendered.
func TestCompanyNewTemplate(t *testing.T) {
	s := companyService(t, company(t), "")
	inst := map[string]any{"title": "Supplier fails", "level": "high", "reason": "single source"}
	a, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "acme/risk@1.0.0", "path": "docs/risk.md", "state": sedoc.Complete, "instance": inst}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.Lines[0], "acme/risk@1.0.0") {
		t.Fatalf("the document does not name its template: %s", a.Lines[0])
	}
	if _, err := s.Render(req(sedoc.RenderName, map[string]any{"path": "docs/risk.md"})); err != nil {
		t.Fatal(err)
	}
	b, err := s.Files.Read("docs/risk.html")
	if err != nil || !strings.Contains(string(b), "Supplier fails") {
		t.Fatalf("no page of the document: %v", err)
	}
	if _, err := s.Create(req(sedoc.CreateName, map[string]any{"template": "acme/risk@1.0.0", "path": "docs/r2.md", "state": sedoc.Complete,
		"instance": map[string]any{"title": "x", "level": "extreme"}})); err == nil {
		t.Fatal("a level outside the template was accepted")
	}
}

// doc/trust gives the version and the hash of the module's tree, for the person to record (M6).
func TestTrustAnswersTheHash(t *testing.T) {
	dir := company(t)
	s := companyService(t, dir, "")
	m, _ := registry(dir, nil).Module("acme")
	a, err := s.Trust(req(sedoc.TrustName, map[string]any{"module": "acme@v1.0.0"}))
	if err != nil || a.Text != "trust acme@v1.0.0 "+m.Hash {
		t.Fatalf("%+v %v", a, err)
	}
	_, err = s.Trust(req(sedoc.TrustName, map[string]any{"module": "acme@v2.0.0"}))
	if r := refusal(t, err, "doc-109"); r.Remedy != "se trust acme@v1.0.0" {
		t.Fatalf("%+v", r)
	}
	_, err = s.Trust(req(sedoc.TrustName, map[string]any{"module": "other@v1"}))
	refusal(t, err, "doc-106")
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
	s.Fetch = func(name string, c sedoc.Component) (fs.FS, error) {
		at := c.Remote
		if c.Dev {
			at = c.Path
		}
		from = append(from, at)
		return files.Folder(at), nil
	}
	load := func() string {
		t.Helper()
		m, err := s.Module("acme")
		if err != nil {
			t.Fatal(err)
		}
		if m.Component.Version != "v1.0.0" {
			t.Errorf("the version of the entry is %s", m.Component.Version)
		}
		return m.Hash
	}
	load()
	seed := s.Files.(*files.Fake).Seed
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
	if err := seed(".se/modules/components.json", []byte("{}\n")); err != nil {
		t.Fatal(err)
	}
	if load() == before {
		t.Error("the changed folder does not count after the setup")
	}
}
