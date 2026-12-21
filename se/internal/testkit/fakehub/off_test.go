package fakehub

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/hub"
)

// S17: with the hub off, the fake hub routes on a static router, and its own tests (F1 to F9) pass on it.
func TestFakeHubOff(t *testing.T) {
	t.Setenv(hub.OffEnv, "1")
	if got := New(t, "checks").Routing(); got != "static" {
		t.Fatalf("the fake hub with %s=1 routes on %q, want static", hub.OffEnv, got)
	}
	for name, f := range map[string]func(*testing.T){
		"F1": TestDefaultNotProvided, "F2": TestGivenIsRead, "F3": TestScriptAnsweredInOrder,
		"F4": TestUnscriptedCallFails, "F5": TestCallOutOfOrderFails, "F5b": TestAskDiffersFails,
		"F6": TestMissingCallFails, "F7": TestLogAppend, "F8": TestAskDrivesTheResponder, "F9": TestScriptJSONAndHub,
	} {
		t.Run(name, f)
	}
	t.Setenv(hub.OffEnv, "")
	if got := New(t, "checks").Routing(); got != "hub" {
		t.Errorf("the fake hub with the hub on routes on %q, want hub", got)
	}
}

// S18: every element suite that runs on the fake hub passes with the hub off too. It runs those packages' tests
// once more with SE_HUB_OFF=1; the suites are not copied.
func TestElementSuitesHubOff(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go test of the element packages; skipped with -short")
	}
	if os.Getenv(hub.OffEnv) == "1" {
		t.Skip("the hub is off already: this run is the hub-off run")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command on the path")
	}
	// the packages are listed as ./... in the module's folder, not as se/...: a pattern of import paths makes go
	// load the whole module graph, and that needs every module's go.mod, which a sealed run cannot download
	gomod, err := exec.Command(goBin, "env", "GOMOD").Output()
	if err != nil || strings.TrimSpace(string(gomod)) == "" {
		t.Fatalf("go env GOMOD: %v %q", err, gomod)
	}
	list := exec.Command(goBin, "list", "-f",
		`{{.ImportPath}} {{join .TestImports " "}} {{join .XTestImports " "}}`, "./...")
	list.Dir = filepath.Dir(strings.TrimSpace(string(gomod)))
	out, err := list.CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	var pkgs []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(line)
		if len(f) > 1 && f[0] != "se/internal/testkit/fakehub" && slices.Contains(f[1:], "se/internal/testkit/fakehub") {
			pkgs = append(pkgs, f[0])
		}
	}
	if len(pkgs) == 0 {
		t.Fatal("no element suite runs on the fake hub")
	}
	t.Logf("the element suites on the fake hub: %s", strings.Join(pkgs, " "))
	cmd := exec.Command(goBin, append([]string{"test"}, pkgs...)...)
	cmd.Env = append(os.Environ(), hub.OffEnv+"=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("the element suites with %s=1: %v\n%s", hub.OffEnv, err, out)
	}
}
