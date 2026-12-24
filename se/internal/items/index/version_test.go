package index

import (
	"slices"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/io/files"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/sedoc/part"
	"se/std"
)

// moduleAt is a se.yaml whose module acme, a folder of the repository, has the version v.
func moduleAt(v string) string {
	return "project: {name: x}\ncomponents:\n  acme: {dev: true, path: ../../sedoc/testdata/company, version: " + v + "}\n"
}

// PS2.3 (F44.b): a document whose template changed is one warning that names the move; a version that nobody has is
// an error; an edited archive is named. The document that moved has no finding.
// serves: F44.b
func TestVersionFindings(t *testing.T) {
	w := newWorldWith(t, part.Owners(files.Owners(resolve.BuiltinTable().Owners)))
	w.seed("se.yaml", moduleAt("v1.0.0"))
	docs := &part.Service{Service: sedoc.Service{Files: w.tree, Std: std.FS}}
	_, err := docs.Create(&msg.Request{Kind: sedoc.CreateName, Args: map[string]any{"template": "acme/risk", "path": "docs/risk.md", "state": "complete",
		"instance": map[string]any{"title": "Supplier fails", "level": "high"}}})
	if err != nil {
		t.Fatal(err)
	}
	w.seed("docs/gone.md", "---\nid: G1\ntemplate: acme/risk@0.9.0\n---\n")
	w.seed("docs/bare.md", "---\nid: B1\ntemplate: finding\n---\n")
	w.commit()
	x, _ := w.start()
	rep := NewReporter(w.port, w.tree)
	r := watchWith(t, w, x, rep)
	missing := string(errid.ItemsTemplateVersionMissing) + "@docs/gone.md"
	fs, _ := r.findings()
	if !slices.Equal(ids(fs), []string{missing}) {
		t.Fatalf("before the change: %v; want %s", ids(fs), missing)
	}
	if f := fs[missing]; f.Severity != "error" || f.Line != 3 || !strings.Contains(f.Remedy, "template: acme/risk@1.0.0 in docs/gone.md") {
		t.Errorf("%+v", f)
	}

	w.seed("se.yaml", moduleAt("v2.0.0"))
	r.edit("docs/bare.md", "---\nid: B1\ntemplate: finding\n---\nEdited.\n")
	r.burst()
	old := string(errid.ItemsTemplateOld) + "@docs/risk.md"
	fs, _ = r.findings()
	if !slices.Equal(ids(fs), []string{old, missing}) {
		t.Fatalf("after the change: %v; want %s", ids(fs), old)
	}
	if f := fs[old]; f.Severity != "warning" || f.Line != 2 || !strings.Contains(f.Cause, "acme/risk@1.0.0") || !strings.Contains(f.Remedy, "template: acme/risk@2.0.0 in docs/risk.md") {
		t.Errorf("%+v", f)
	}
	q5(t, fs[missing])

	b, _ := w.tree.Read("docs/risk.md")
	r.edit("docs/risk.md", strings.Replace(string(b), "@1.0.0", "@2.0.0", 1))
	r.burst()
	if fs, _ = r.findings(); !slices.Equal(ids(fs), []string{missing}) {
		t.Fatalf("after the move: %v", ids(fs))
	}

	names, err := w.tree.List(sedoc.FrozenDir)
	if err != nil || len(names) != 1 {
		t.Fatalf("the archive: %v %v", names, err)
	}
	dir := sedoc.FrozenDir + "/" + names[0]
	w.seed(dir+"/acme/risk/content.cue", "edited\n")
	r.edit("docs/risk.md", string(b))
	r.burst()
	fs, _ = r.findings()
	edited := string(errid.TemplatesFrozenEdited) + "@" + dir
	if want := []string{missing, string(errid.ItemsTemplateVersionMissing) + "@docs/risk.md", edited}; !slices.Equal(ids(fs), want) {
		t.Fatalf("an edited archive: %v; want %v", ids(fs), want)
	}
	q5(t, fs[edited])
}

// PS2.3: a put that names the bare template leaves the item on its version.
func TestPutKeepsTheVersion(t *testing.T) {
	w := newWorldWith(t, files.Owners(resolve.BuiltinTable().Items))
	w.seed("docs/findings/a.md", "---\nid: A1\ntemplate: finding@1a2b3c4d\n---\nOld.\n")
	w.commit()
	x, _ := w.start()
	s := NewServer(x, w.tree)
	put := func(template, want string) {
		t.Helper()
		ask := &msg.Request{Kind: items.PutName, Args: map[string]any{"path": "docs/findings/a.md", "template": template, "fields": map[string]any{}}, Actor: "worker"}
		ask.Source = "learn"
		ms, err := s.Ask(ask)
		if err != nil {
			t.Fatal(err)
		}
		if got := ms[0].(*msg.Item).Template; got != want {
			t.Errorf("a put with %s gives %s; want %s", template, got, want)
		}
	}
	put("finding", "finding@1a2b3c4d")
	put("finding@5e6f7a8b", "finding@5e6f7a8b")
	put("retro-report", "retro-report")
}
