package part

import (
	"io/fs"
	"os"
	. "se/internal/sedoc"
	"se/internal/sedoc/templates"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/msg"
	"se/std"
)

// company makes the test company module (M8): a copy of ../testdata/company in a temporary folder, which the test's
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
func checkout(name string, c templates.Component) (fs.FS, error) { return files.Folder(c.Remote), nil }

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
	fs := files.NewFake(files.Rules{Owners: Owners(files.Owners{templates.FrozenDir + "/": ModuleName})})
	se := "components:\n  acme:\n    remote: " + dir + "\n    version: v1.0.0\n" + tr
	if err := fs.Write("se.yaml", []byte(se), Owner); err != nil {
		t.Fatal(err)
	}
	return &Documents{Service: templates.Service{Files: fs, Std: std.FS, Fetch: checkout}, Clock: clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))}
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

// doc/trust gives the version and the hash of the module's tree, for the person to record (M6).
func TestTrustAnswersTheHash(t *testing.T) {
	dir := company(t)
	s := companyService(t, dir, "")
	m, err := s.Module("acme")
	if err != nil {
		t.Fatal(err)
	}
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
