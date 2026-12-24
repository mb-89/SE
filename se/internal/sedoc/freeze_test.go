package sedoc

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/io/files/fakefiles"
	"se/std"
)

// copyStd gives the files of se-std, to change.
func copyStd(t *testing.T) fstest.MapFS {
	t.Helper()
	out := fstest.MapFS{}
	err := fs.WalkDir(std.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(std.FS, p)
		out[p] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// newer is se-std with version 1.2.0 of pugh, whose weights are words and no numbers.
func newer(t *testing.T) fs.FS {
	t.Helper()
	out := copyStd(t)
	c := out["pugh/content.cue"]
	for old, now := range map[string]string{`version: "1.1.0"`: `version: "1.2.0"`, `weight!: int & >=1 & <=5`: `weight!: "low" | "high"`} {
		if !strings.Contains(string(c.Data), old) {
			t.Fatalf("pugh/content.cue has no %s", old)
		}
		c.Data = []byte(strings.Replace(string(c.Data), old, now, 1))
	}
	return out
}

const matrix = "docs/transport.md"

func create(t *testing.T, s *Service, template, p string, inst any) {
	t.Helper()
	if _, err := s.Create(req(CreateName, map[string]any{"template": template, "path": p, "state": Complete, "instance": inst})); err != nil {
		t.Fatal(err)
	}
}

func reweigh(s *Service, p string, w any) error {
	_, err := s.Patch(req(PatchName, map[string]any{"path": p, "patch": []any{map[string]any{"op": "replace", "path": "/criteria/0/weight", "value": w}}}))
	return err
}

// archived gives the files of the archive, sorted.
func archived(t *testing.T, f *fakefiles.Fake) []string {
	t.Helper()
	var out []string
	var walk func(dir string)
	walk = func(dir string) {
		names, err := f.List(dir)
		if err != nil {
			return
		}
		for _, n := range names {
			p := path.Join(dir, n)
			if _, err := f.Read(p); err == nil {
				out = append(out, p)
				continue
			}
			walk(p)
		}
	}
	walk(FrozenDir)
	return out
}

// PS2.3 (the card, F44.b): a changed template leaves a started document on its version until a person moves it.
// serves: F44.b
func TestFrozenUntilMoved(t *testing.T) {
	s1, f := service(t)
	create(t, s1, "pugh", matrix, transport(t))
	s2 := &Service{Files: f, Clock: s1.Clock, Std: newer(t)}
	if err := reweigh(s2, matrix, 4); err != nil {
		t.Fatalf("a patch that version 1.1.0 allows: %v", err)
	}
	if err := reweigh(s2, matrix, "high"); err == nil {
		t.Fatal("version 1.2.0 judged a document on 1.1.0")
	}
	if _, err := s2.Render(req(RenderName, map[string]any{"path": matrix})); err != nil {
		t.Fatal(err)
	}
	home, _ := f.Read(matrix)
	if !strings.Contains(string(home), "template: se-std/pugh@1.1.0\n") {
		t.Fatalf("the patch moved the document:\n%s", home)
	}
	if v := s2.Standing("se-std/pugh@1.1.0"); v.State != VersionOld || v.Now != "se-std/pugh@1.2.0" {
		t.Fatalf("standing %+v", v)
	}
	// A new document starts on the version of now.
	if _, err := s2.Create(req(CreateName, map[string]any{"template": "pugh", "path": "docs/b.md", "state": Complete, "instance": transport(t)})); err == nil {
		t.Fatal("a new document took the old version")
	}
	// The move: a person writes the new version into the document.
	_ = f.Seed(matrix, []byte(strings.Replace(string(home), "pugh@1.1.0", "pugh@1.2.0", 1)))
	_, err := s2.Get(req(GetName, map[string]any{"path": matrix}))
	if r := refusal(t, err, "doc-105"); !strings.Contains(r.Cause, "/criteria/0/weight is 4") {
		t.Fatalf("the moved document is not judged by 1.2.0: %+v", r)
	}
}

// PS2.3: the same for a template of a company module, whose version is the version of the module in se.yaml.
func TestCompanyVersionFrozen(t *testing.T) {
	dir := company(t)
	s := companyService(t, dir, "")
	create(t, s, "acme/pugh", "docs/rigs.md", mustTemplate(t, s, "acme/pugh").Valid["rigs.json"])
	se, _ := s.Files.Read("se.yaml")
	if err := s.Files.Write("se.yaml", []byte(strings.Replace(string(se), "v1.0.0", "v2.0.0", 1)), Owner); err != nil {
		t.Fatal(err)
	}
	for _, again := range []*Service{s, {Files: s.Files, Clock: s.Clock, Std: newer(t), Fetch: checkout}} {
		if err := reweigh(again, "docs/rigs.md", 2); err != nil {
			t.Fatalf("a document on acme/pugh@1.0.0: %v", err)
		}
		if err := reweigh(again, "docs/rigs.md", 4); err == nil {
			t.Fatal("the rule of the company module is gone")
		}
		if v := again.Standing("acme/pugh@1.0.0"); v.State != VersionOld || v.Now != "acme/pugh@2.0.0" {
			t.Fatalf("standing %+v", v)
		}
	}
}

func mustTemplate(t *testing.T, s *Service, ref string) *Template {
	t.Helper()
	tp, err := s.template(ref)
	if err != nil {
		t.Fatal(err)
	}
	return tp
}

// PS2.3: a file that an older SE wrote on the Pugh matrix 1.0.0, with no copy of that version in the project, is read by its own
// version: the file keeps every byte, a field of 1.1.0 is unknown to it, and a write leaves it on 1.0.0 and keeps the copy.
func TestAFileOfAnOlderProject(t *testing.T) {
	was, f := service(t)
	was.templates = map[string]*Template{"se-std/pugh": older("pugh", "1.0.0", std.FS)}
	create(t, was, "pugh", matrix, transport(t))
	for p := range f.Snapshot() {
		if strings.HasPrefix(p, FrozenDir+"/") {
			f.Delete(p)
		}
	}
	first := text(t, f, matrix)
	if !strings.Contains(first, "template: se-std/pugh@1.0.0\n") {
		t.Fatalf("the file of the older SE:\n%s", first)
	}
	s := &Service{Files: f, Clock: was.Clock, Std: std.FS}
	if v := s.Standing("se-std/pugh@1.0.0"); v.State != VersionOld || v.Now != "se-std/pugh@1.1.0" {
		t.Errorf("standing %+v", v)
	}
	if _, err := s.Get(req(GetName, map[string]any{"path": matrix})); err != nil || text(t, f, matrix) != first {
		t.Fatalf("read: %v\n%s", err, text(t, f, matrix))
	}
	if _, err := s.Render(req(RenderName, map[string]any{"path": matrix, "out": "docs/page.html"})); err != nil {
		t.Errorf("its page: %v", err)
	}
	judged := map[string]any{"path": matrix, "patch": []Op{{Op: "add", Path: "/criteria/0/judged_by", Value: "the bill"}}}
	_, err := s.Patch(req(PatchName, judged))
	if r := refusal(t, err, "doc-105"); !strings.Contains(r.Cause, "no field of se-std/pugh@1.0.0") {
		t.Errorf("a field of 1.1.0: %+v", r)
	}
	if err := reweigh(s, matrix, 2); err != nil {
		t.Fatal(err)
	}
	if now := text(t, f, matrix); !strings.Contains(now, "template: se-std/pugh@1.0.0\n") || !strings.Contains(now, "weight: 2") {
		t.Errorf("the write moved the file:\n%s", now)
	}
	if set, _ := (archive{f}).find("se-std/pugh@1.0.0"); set == nil {
		t.Error("the write kept no copy of the version")
	}
}

// PS2.3: a version that neither SE nor the archive has is refused, as before.
func TestVersionMissing(t *testing.T) {
	s, _ := service(t)
	_, err := s.template("se-std/pugh@0.9.0")
	if r := refusal(t, err, "doc-106"); !strings.Contains(r.Cause, "the document needs se-std/pugh@0.9.0; SE has se-std/pugh@1.1.0") {
		t.Fatalf("%+v", r)
	}
	if v := s.Standing("se-std/pugh@0.9.0"); v.State != VersionMissing || v.Now != "se-std/pugh@1.1.0" {
		t.Fatalf("standing %+v", v)
	}
	for _, ref := range []string{"se-std/pugh@1.1.0", "se-std/pugh", "requirement@708ee71f", "acme/risk@1.0.0", "manifest/1"} {
		if v := s.Standing(ref); v.State != VersionCurrent {
			t.Errorf("%s: standing %+v; want nothing to say", ref, v)
		}
	}
}

// PS2.3: the archive of an SE that is newer serves an older SE, which then has nothing to move to.
func TestFrozenByANewerSE(t *testing.T) {
	s1, f := service(t)
	s2 := &Service{Files: f, Clock: s1.Clock, Std: newer(t)}
	inst := clone(transport(t)).(map[string]any)
	for _, c := range inst["criteria"].([]any) {
		c.(map[string]any)["weight"] = "high"
	}
	create(t, s2, "pugh", matrix, inst)
	if err := reweigh(s1, matrix, "low"); err != nil {
		t.Fatal(err)
	}
	if v := s1.Standing("se-std/pugh@1.2.0"); v.State != VersionCurrent {
		t.Fatalf("standing %+v; want no move back", v)
	}
}

// PS2.3: an archive that somebody edited is not used, and its folder is named.
func TestFrozenEdited(t *testing.T) {
	s1, f := service(t)
	create(t, s1, "pugh", matrix, transport(t))
	s2 := &Service{Files: f, Clock: s1.Clock, Std: newer(t)}
	var p string
	for _, q := range archived(t, f) {
		if strings.HasSuffix(q, "pugh/content.cue") {
			p = q
		}
	}
	b, err := f.Read(p)
	if err != nil {
		t.Fatal(err)
	}
	// Git on Windows can check a file out with other line ends: that is no edit.
	_ = f.Seed(p, []byte(strings.ReplaceAll(string(b), "\n", "\r\n")))
	if err := reweigh(s2, matrix, 4); err != nil {
		t.Fatalf("the archive with the line ends of Windows: %v", err)
	}
	_ = f.Seed(p, []byte(strings.Replace(string(b), "<=5", "<=9", 1)))
	refusal(t, reweigh(s2, matrix, 5), "doc-106")
	v := s2.Standing("se-std/pugh@1.1.0")
	if v.State != VersionMissing || !slices.Equal(v.Edited, []string{strings.TrimSuffix(p, "/se-std/pugh/content.cue")}) {
		t.Fatalf("standing %+v", v)
	}
}

// PS2.3: each template, kept and loaded again, has its version and judges its examples as before.
func TestArchiveRoundTrip(t *testing.T) {
	s := companyService(t, company(t), "")
	a := archive{s.Files}
	for _, ref := range []string{"se-std/pugh", "se-std/item", "se-std/item/card", "acme/risk", "acme/pugh"} {
		tp := mustTemplate(t, s, ref)
		if _, err := a.keep(tp); err != nil {
			t.Fatal(err)
		}
		old, edited := a.load(tp.Ref(), std.FS)
		if old == nil || len(edited) > 0 {
			t.Fatalf("%s is not in the archive (edited: %v)", tp.Ref(), edited)
		}
		if old.Ref() != tp.Ref() || old.HomeForm != tp.HomeForm || !slices.Equal(old.Ancestry, tp.Ancestry) {
			t.Errorf("%s came back as %s %s %v", tp.Ref(), old.Ref(), old.HomeForm, old.Ancestry)
		}
		for name, v := range tp.Valid {
			if errs := old.Check(v, Complete); len(errs) > 0 {
				t.Errorf("%s refuses its example %s: %+v", ref, name, errs)
			}
			d := Doc{Template: tp.Ref(), ID: "x", State: Complete, Instance: v}
			now, _, err := tp.Render(d)
			if err != nil {
				t.Fatal(err)
			}
			if then, _, err := old.Render(d); err != nil || string(then) != string(now) {
				t.Errorf("%s draws %s in another way (%v)", ref, name, err)
			}
		}
		if errs := old.Check(map[string]any{"nosuch": 1}, Complete); len(errs) != len(tp.Check(map[string]any{"nosuch": 1}, Complete)) || len(errs) == 0 {
			t.Errorf("%s: %+v", ref, errs)
		}
	}
}

// PS2.3: one version is written once, whole, and a write that fails leaves no half version.
func TestFrozenOnce(t *testing.T) {
	s, f := service(t)
	create(t, s, "pugh", matrix, transport(t))
	first := archived(t, f)
	if len(first) != 5 {
		t.Fatalf("the archive: %v; want the content, the layout, its vocabulary, the style and the list", first)
	}
	create(t, s, "pugh", "docs/b.md", transport(t))
	if err := reweigh(s, matrix, 4); err != nil {
		t.Fatal(err)
	}
	if again := archived(t, f); !slices.Equal(again, first) {
		t.Fatalf("the archive changed: %v", again)
	}
}

// PS2.3: a write that names the bare template keeps the version; one that names a version or another template moves.
func TestPin(t *testing.T) {
	for _, c := range [][3]string{
		{"se-std/item/card@2.0.0", "se-std/item/card", "se-std/item/card@2.0.0"},
		{"note@1a2b3c4d", "note", "note@1a2b3c4d"},
		{"se-std/item/card@2.0.0", "se-std/item/card@2.1.0", "se-std/item/card@2.1.0"},
		{"note@1a2b3c4d", "finding", "finding"},
		{"note", "note", "note"},
		{"", "note", "note"},
	} {
		if got := Pin(c[0], c[1]); got != c[2] {
			t.Errorf("Pin(%q, %q) = %q; want %q", c[0], c[1], got, c[2])
		}
	}
}

// PS2.3: the archive belongs into Git. Where Git ignores it, SE writes the lines that bring it in, as few as help; when
// no line helps, .gitignore stays as it was and the answer says it once. Git is asked only when a version is new.
func TestTheArchiveIsNotIgnored(t *testing.T) {
	short, long := exceptions()[0], exceptions()[1]
	for name, c := range map[string]struct {
		was, needs string // Git takes the archive once .gitignore holds needs
		want       string // what .gitignore ends with; "" as it was
		asks       int
		said       bool
	}{
		"not ignored":   {was: "*.log\n", needs: "", asks: 1},
		"a pattern":     {was: "*.json", needs: short[1], want: strings.Join(short, "\n") + "\n", asks: 2},
		"the whole .se": {was: ".se/\n", needs: long[1], want: strings.Join(long, "\n") + "\n", asks: 3},
		"another file":  {was: ".se/\n", needs: "nothing helps", asks: 3, said: true},
		"no .gitignore": {was: "", needs: "nothing helps", asks: 3, said: true},
	} {
		s, f := service(t)
		if c.was != "" {
			_ = f.Seed(".gitignore", []byte(c.was))
		}
		asks := 0
		s.Changed = func() ([]string, error) {
			asks++
			b, _ := f.Read(".gitignore")
			all := archived(t, f)
			if !strings.Contains(string(b), c.needs) {
				all = all[1:]
			}
			return all, nil
		}
		a, err := s.Create(req(CreateName, map[string]any{"template": "pugh", "path": matrix, "state": Complete, "instance": transport(t)}))
		if err != nil {
			t.Fatal(err)
		}
		if said := strings.Contains(a.Text, "Git ignores .se/frozen/"); said != c.said {
			t.Errorf("%s: the answer is %q", name, a.Text)
		}
		b, err := f.Read(".gitignore")
		if c.want == "" && (string(b) != c.was || c.was == "" && err == nil) || !strings.HasPrefix(string(b), c.was) || !strings.HasSuffix(string(b), c.want) {
			t.Errorf("%s: .gitignore is now %q", name, b)
		}
		if strings.Count(string(b), short[1]) > 1 {
			t.Errorf("%s: a line stands there twice: %q", name, b)
		}
		create(t, s, "pugh", "docs/b.md", transport(t))
		if asks != c.asks {
			t.Errorf("%s: Git asked %d times; want %d", name, asks, c.asks)
		}
	}
}

func text(t *testing.T, fs *fakefiles.Fake, p string) string {
	t.Helper()
	b, err := fs.Read(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
