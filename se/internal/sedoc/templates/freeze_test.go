package templates

import (
	"io/fs"
	. "se/internal/sedoc"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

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

func mustTemplate(t *testing.T, s *Service, ref string) *Template {
	t.Helper()
	tp, err := s.Template(ref)
	if err != nil {
		t.Fatal(err)
	}
	return tp
}

// PS2.3: a version that neither SE nor the archive has is refused, as before.
func TestVersionMissing(t *testing.T) {
	s, _ := itemsOf(t, nil)
	_, err := s.Template("se-std/pugh@0.9.0")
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

// PS2.3: each template, kept and loaded again, has its version and judges its examples as before.
func TestArchiveRoundTrip(t *testing.T) {
	s := companyService(t, company(t), "")
	for _, ref := range []string{"se-std/pugh", "se-std/item", "se-std/item/card", "acme/risk", "acme/pugh"} {
		tp := mustTemplate(t, s, ref)
		if _, err := s.KeepVersion(tp); err != nil {
			t.Fatal(err)
		}
		_, edited := s.find(tp.Ref())
		old := s.load(tp.Ref())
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
