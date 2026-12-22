package resolve_test

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"se/internal/resolve"
	"se/internal/testkit/golden"
)

// T1 (MOD1.3, card): the commands from the moved files equal the golden list, taken from the old shared folder
// before the move: element, name, purpose and places.
func TestHelpListsTheSameCommands(t *testing.T) {
	r, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, tl := range r.Tools() {
		var ps []string
		for k, v := range tl.Places {
			ps = append(ps, k+"="+v)
		}
		slices.Sort(ps)
		lines = append(lines, fmt.Sprintf("%s|%s|%s|%s", tl.Element, tl.Name, tl.Purpose, strings.Join(ps, ";")))
	}
	slices.Sort(lines)
	got := strings.Join(lines, "\n") + "\n"
	if golden.Renew() {
		if err := os.WriteFile("testdata/commands.golden", []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("testdata/commands.golden")
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the commands differ from the golden list; remedy: %s\n got %s\nwant %s", golden.Remedy(t), got, want)
	}
}

// T2 (MOD1.3, card): no shared folder of manifests is left.
func TestNoSharedManifestFolder(t *testing.T) {
	for _, d := range []string{"../registry", "manifests"} {
		if _, err := os.Stat(d); err == nil {
			t.Errorf("%s still exists", d)
		}
	}
}

// T3 (MOD1.3): the built-in declarations are one module.yaml per element, each in its element's folder.
func TestEveryModuleFileLoads(t *testing.T) {
	fsys, root := resolve.Builtin()
	var files []string
	_ = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && path.Base(p) == "module.yaml" { // the modules also bring agent files (MOD1.7)
			files = append(files, p)
		}
		return nil
	})
	// MOD1.2: the modules with only ports got their module.yaml too; MOD1.5: so did each door folder
	want := []string{"internal/agent/module.yaml", "internal/checks/module.yaml", "internal/cli/module.yaml",
		"internal/help/module.yaml", "internal/hub/module.yaml", "internal/installed/module.yaml",
		"internal/io/browser/module.yaml", "internal/io/clock/module.yaml", "internal/io/files/module.yaml",
		"internal/io/forge/module.yaml", "internal/io/harness/module.yaml", "internal/io/localdoor/module.yaml",
		"internal/io/logfile/module.yaml", "internal/io/osdoor/module.yaml", "internal/io/programs/module.yaml",
		"internal/io/releases/module.yaml", "internal/io/statedir/module.yaml", "internal/io/vcs/module.yaml",
		"internal/io/watch/module.yaml", "internal/items/module.yaml", "internal/learn/module.yaml",
		"internal/log/module.yaml", "internal/pages/module.yaml", "internal/process/module.yaml", "internal/sedoc/module.yaml",
		"internal/settings/module.yaml", "internal/vc/module.yaml", "internal/work/module.yaml",
		"tools/benchmark/module.yaml"}
	if !slices.Equal(files, want) || root != "se" {
		t.Errorf("files %v in %q; want %v in se", files, root, want)
	}
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil || len(ms) != len(want) {
		t.Errorf("%d manifests, %v; want %d", len(ms), err, len(want))
	}
}
