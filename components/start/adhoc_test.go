package start

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The tests of `se component add`, moved here from tests/test_se_component.py with the command.

// seRoot is SE's own checkout, whose code template python-component the scaffold renders.
func seRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// add scaffolds its files from the template and places the instance in the overlay wiring; a
// second one is appended to the overlay.
func TestAddComponentScaffoldsTheFilesAndPlacesTheInstanceInTheOverlay(t *testing.T) {
	root := t.TempDir()
	lines, err := AddComponent(context.Background(), seRoot(t), root, "probe")
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, ".se", "components", "probe")
	toml := readText(t, filepath.Join(folder, "component.toml"))
	init := readText(t, filepath.Join(folder, "__init__.py"))
	if !strings.Contains(toml, `name = "probe"`) || !strings.Contains(toml, `[commands."probe run"]`) ||
		!strings.HasPrefix(init, "# se:template se/python-component ") || !strings.Contains(init, `probe = component("probe")`) {
		t.Fatalf("component.toml:\n%s\n__init__.py:\n%s", toml, init)
	}
	overlay := readText(t, filepath.Join(root, ".se", "wiring.toml"))
	if !strings.Contains(overlay, `[instances."probe"]`) || !strings.Contains(overlay, `"run-adhoc", "probe"`) {
		t.Fatalf("overlay:\n%s", overlay)
	}
	if lines[0] != "Scaffolded the ad hoc component probe:" {
		t.Fatalf("lines %q", lines)
	}
	if _, err := AddComponent(context.Background(), seRoot(t), root, "two"); err != nil {
		t.Fatal(err)
	}
	overlay = readText(t, filepath.Join(root, ".se", "wiring.toml"))
	if !strings.Contains(overlay, `[instances."probe"]`) || !strings.Contains(overlay, "\n\n[instances.\"two\"]\n") {
		t.Fatalf("a second component:\n%s", overlay)
	}
}

// add makes the component's empty guidance tree and names it (SE#1632, requirement 4).
func TestAddComponentScaffoldsAnEmptyGuidanceTree(t *testing.T) {
	root := t.TempDir()
	lines, err := AddComponent(context.Background(), seRoot(t), root, "probe")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(root, ".se", "components", "probe", "guidance"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("guidance/: %v, %v", entries, err)
	}
	if !strings.Contains(strings.Join(lines, "\n"), ".se/components/probe/guidance/, empty") {
		t.Fatalf("lines %q", lines)
	}
}

// A name that is not lower-case letters, digits and dashes is refused and writes nothing; so is a
// component that is already there.
func TestAddComponentRefusesABadNameAndOneThatExists(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"Probe", "1probe", "pro_be", "pro be", ""} {
		if _, err := AddComponent(context.Background(), seRoot(t), root, name); err == nil || !strings.Contains(err.Error(), "no component name") {
			t.Fatalf("the name %q: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".se", "components")); err == nil {
		t.Fatal("a refused name wrote the components folder")
	}
	if _, err := AddComponent(context.Background(), seRoot(t), root, "probe"); err != nil {
		t.Fatal(err)
	}
	if _, err := AddComponent(context.Background(), seRoot(t), root, "probe"); err == nil || !strings.Contains(err.Error(), "already") {
		t.Fatalf("again: %v", err)
	}
}
