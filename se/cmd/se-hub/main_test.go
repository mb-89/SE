package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/hub"
	"se/internal/resolve"
)

// T1 of MOD1.9.1 (card): se-hub names no module package: no package of its dependencies is in a module's code:,
// but the doors of se/internal/io/, which the core reaches the world through (MOD1.9 L1), and the hub itself.
func TestCoreNamesNoModule(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	code := map[string]string{} // package path -> module
	for _, m := range ms {
		if m.Element == hub.ModuleName { // the hub is the core; its module.yaml declares its machine findings (HUB1.9)
			continue
		}
		for _, d := range m.Code {
			code["se/"+d] = m.Element
		}
	}
	for _, p := range strings.Fields(string(out)) {
		if strings.HasPrefix(p, "se/internal/io/") {
			continue // a door
		}
		for dir, mod := range code {
			if p == dir || strings.HasPrefix(p, dir+"/") {
				t.Errorf("se-hub depends on %s, code of the module %s", p, mod)
			}
		}
	}
}

// The hub says why it does not start in the one form of SE's errors: the ID, the cause and the remedy.
func TestTheHubsStartErrorHasTheForm(t *testing.T) {
	if got := notStarted(errors.New("no such file")); !strings.HasPrefix(got, "se: refused: "+errid.HubStartFailed.String()+": the next hub did not start: no such file; expected: ") ||
		!strings.Contains(got, "; remedy: ") {
		t.Errorf("%q", got)
	}
	folder := filepath.Join(t.TempDir(), "a file") // the hub cannot have its runtime folder there
	if err := os.WriteFile(folder, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	says, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	was := os.Stderr
	os.Stderr = w
	code := run(map[string]string{hub.DirEnv: folder, "HOME": t.TempDir()})
	os.Stderr = was
	_ = w.Close()
	b, _ := io.ReadAll(says)
	if code != 1 || !strings.HasPrefix(string(b), "se: refused: hub-") || !strings.Contains(string(b), "; remedy: ") {
		t.Errorf("exit %d, %q", code, b)
	}
}
