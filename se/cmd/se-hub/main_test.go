package main

import (
	"os/exec"
	"strings"
	"testing"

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
