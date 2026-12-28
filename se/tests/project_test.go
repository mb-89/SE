package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/agent/statusbar"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings"
)

// se: reads ../../se.yaml ../../.gitignore

// root is the top folder of this repository: se/tests is two folders below it.
const root = "../.."

// TestThisRepositoryIsAnSEProject (MS1.1 P1, WQ1.6): the repository has se.yaml at its top, so SE runs here in SE
// mode (DEC-U13) and the band's feed is written (AB5). The file sets only keys that an element registers, and it
// names the project, so se status names it.
func TestThisRepositoryIsAnSEProject(t *testing.T) {
	if _, err := os.Stat(filepath.Join(root, settings.ProjectFile)); err != nil {
		t.Fatalf("%s at the top of the repository: %v; want the project file, so SE is in SE mode here", settings.ProjectFile, err)
	}
	b, err := os.ReadFile(filepath.Join(root, settings.ProjectFile))
	if err != nil {
		t.Fatal(err)
	}
	keys, probs := settings.ParseProject(b)
	fsys, top := resolve.Builtin()
	items, err := resolve.Value(fsys, top)
	if err != nil {
		t.Fatal(err)
	}
	ms := make([]msg.Message, len(items))
	for i, it := range items {
		ms[i] = it
	}
	params, err := settings.Params(sio.Value{Name: "registry/manifests", Messages: ms, Provided: true}, sio.Value{})
	if err != nil {
		t.Fatal(err)
	}
	_, more := settings.Resolve(params, nil, keys, nil)
	for _, p := range append(probs, more...) {
		t.Errorf("%s: %s; remedy: %s", settings.ProjectFile, p.Cause, p.Remedy)
	}
	if keys["project.name"].Value != "SE" {
		t.Errorf("%s project.name %v; want SE, so se status names the project", settings.ProjectFile, keys["project.name"].Value)
	}
}

// TestMachineLocalFilesAreIgnored (MS1.1 P2): Git ignores each file that SE keeps on this machine only (C41), the
// band's feed included, so SE mode here adds no change to commit.
func TestMachineLocalFilesAreIgnored(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatalf(".gitignore: %v", err)
	}
	lines := strings.Split(string(b), "\n")
	for _, l := range resolve.BuiltinTable().Local {
		if !ignored(lines, l) {
			t.Errorf("%s is not in .gitignore; want each machine-local file of C41 ignored", l)
		}
	}
	if !ignored(lines, statusbar.File) {
		t.Errorf("the band's feed %s is not in .gitignore", statusbar.File)
	}
}

// ignored says whether a line of a .gitignore covers p: the path itself, rooted or not, or a rooted folder with /*.
func ignored(lines []string, p string) bool {
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if strings.TrimPrefix(l, "/") == p {
			return true
		}
		if dir, ok := strings.CutSuffix(strings.TrimPrefix(l, "/"), "*"); ok && dir != "" && strings.HasPrefix(p, dir) {
			return true
		}
	}
	return false
}
