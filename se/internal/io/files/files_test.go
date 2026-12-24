package files

import (
	"path/filepath"
	"testing"

	"se/internal/io/files/owns"
	"se/internal/resolve"
)

// owned gives the owners of the modules' owns: (MOD1.5), as se main hands them to the door.
func owned() Owners { return Owners(resolve.BuiltinTable().Owners) }

// CR-9 K4 (C36, Q3): the owner table holds the owned paths of the modules (owns:), not the folders of SE's own
// code: a person's file there has no SE owner. MOD1.5: the owners are module names.
func TestDefaultOwnsNoCodeFolders(t *testing.T) {
	o := owned()
	for _, p := range []string{"install/x.sh", "apm.yml", "apm.lock", "skills/a.md", "rules/a.md", "cli/main.go",
		"justfile", "templates/a.md", "agents/a.md", "checks/a.go", "hooks/a.sh", "styles/a.yml", "testsel/a.go",
		"land/a.go", "learn/a.go", ".vale.ini", ".vale/styles/SE/Words.yml", "lefthook.yml"} { // CR-13 #828, #829
		if got := o.Owner(p); got != "" {
			t.Errorf("%s: owner %q, want none", p, got)
		}
	}
	for p, want := range map[string]string{
		"se.yaml": "settings", ".gitignore": "work", "process/steps.cue": "work",
		"AGENTS.md": "process", "registry/a.yaml": "shell", ".se/findings": "sentinel",
		"modules.yaml": "sentinel", ".se/results/a.json": "sentinel",
		".se/op.log": "learn", ".se/retros/retro-1/retro.yaml": "learn",
	} {
		if got := o.Owner(p); got != want {
			t.Errorf("%s: owner %q, want %q", p, got, want)
		}
	}
}

// A write goes through a temp file: a watcher of the files must know its name.
func TestATempFileIsKnownByItsName(t *testing.T) {
	name, err := tempFile(filepath.Join(t.TempDir(), "status.json"), "x", 0o600)
	if err != nil || !owns.IsTemp(filepath.ToSlash(name)) {
		t.Errorf("%q, %v: want a temp name", name, err)
	}
	for _, p := range []string{".se/status.json", "a.tmp-1", ".tmp-1", ".a.tmp-x", "notes/.a.tmp-1/b"} {
		if owns.IsTemp(p) {
			t.Errorf("%s is no temp name", p)
		}
	}
}
