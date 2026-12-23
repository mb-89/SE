package sedoc

import (
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"testing"
	"testing/fstest"

	"go.yaml.in/yaml/v3"

	"se/internal/testkit/golden"
	"se/std"
)

// recorded holds each version of each template of se-std with the hash of its files. A row never changes.
const recorded = "testdata/versions.yaml"

// unraised gives what is wrong with the versions of the templates of data against the rows known: a template whose
// files changed and whose version did not, and one whose version has no row yet. now has the rows of today.
func unraised(t *testing.T, data fs.FS, known map[string]string) (changed []string, now map[string]string) {
	t.Helper()
	now = map[string]string{}
	err := fs.WalkDir(data, ".", func(p string, _ fs.DirEntry, err error) error {
		if err != nil || path.Base(p) != "content.cue" {
			return err
		}
		tp, err := Load(data, path.Dir(p))
		if err != nil {
			return err
		}
		set := fstest.MapFS{} // the files that the archive keeps
		for q, b := range tp.files {
			set[q] = &fstest.MapFile{Data: lines(b)}
		}
		h, err := folderName(set)
		now[tp.Ref()] = h
		if was, ok := known[tp.Ref()]; ok && was != h {
			changed = append(changed, tp.Ref())
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return changed, now
}

func rows(t *testing.T) map[string]string {
	t.Helper()
	known := map[string]string{}
	b, err := os.ReadFile(recorded)
	if err == nil {
		err = yaml.Unmarshal(b, &known)
	}
	if err != nil {
		t.Fatal(err)
	}
	return known
}

// PS2.3 (F44.b): a template of se-std that changes gets a new version, or documents on the old one change with it.
// se test --update adds the row of a new version; it never changes a row.
func TestAChangedTemplateHasANewVersion(t *testing.T) {
	known := rows(t)
	changed, now := unraised(t, std.FS, known)
	for _, ref := range changed {
		t.Errorf("the template %s changed and its version did not; remedy: raise version in se/std/%s/content.cue, then %s",
			ref, TemplateName(ref), golden.Remedy(t))
	}
	if len(now) == 0 {
		t.Fatal("se-std has no template")
	}
	if len(changed) > 0 {
		return
	}
	var missing []string
	for _, ref := range slices.Sorted(maps.Keys(now)) {
		if known[ref] == "" {
			missing = append(missing, ref)
			known[ref] = now[ref]
		}
	}
	if len(missing) > 0 && golden.Renew() {
		b, err := yaml.Marshal(known)
		if err != nil {
			t.Fatal(err)
		}
		head := "# Each version of each template of se-std, with the hash of its files (TestAChangedTemplateHasANewVersion).\n# A row never changes: a changed template gets a new version.\n"
		if err := os.WriteFile(recorded, append([]byte(head), b...), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, ref := range missing {
		t.Errorf("the version %s is not recorded; remedy: %s", ref, golden.Remedy(t))
	}
}

// The check sees a change with the same version, also one in an ancestor, and accepts one with a new version.
func TestAnUnraisedVersionIsFound(t *testing.T) {
	known := rows(t)
	if changed, _ := unraised(t, newer(t), known); len(changed) != 0 {
		t.Errorf("pugh with a new version: %v", changed)
	}
	for p, want := range map[string][]string{
		"pugh/content.cue":       {"se-std/pugh@1.1.0"},
		"pugh/layout.cue":        {"se-std/pugh@1.1.0"},
		"item/content.cue":       {"se-std/item/card@2.0.0", "se-std/item/designinput@1.0.0", "se-std/item/requirement@1.0.0", "se-std/item/stepitem@1.0.0", "se-std/item@1.0.1"},
		"item/sipoc/content.cue": {"se-std/item/sipoc@1.0.0", "se-std/item/stepitem@1.0.0"},
	} {
		data := copyStd(t)
		data[p].Data = append(slices.Clone(data[p].Data), "\n// changed\n"...)
		changed, _ := unraised(t, data, known)
		if slices.Sort(changed); !slices.Equal(changed, want) {
			t.Errorf("%s changed: %v; want %v", p, changed, want)
		}
	}
}
