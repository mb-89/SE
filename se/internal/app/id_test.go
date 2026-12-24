package app

import (
	"regexp"
	"strings"
	"testing"

	"se/internal/vc/idform"
)

var idForm = regexp.MustCompile(`^REQ-[0-9A-Z]{5}$`)

// T1 (VC2.6, card): the agent's MCP tool se_id gives a new ID of the prefix's form, through ids/take.
func TestAgentTakesAnID(t *testing.T) {
	x := hubWorld(t)
	daemon(t, x)
	text, isErr := callTool(t, x, "se_id", `{"prefix": "REQ"}`)
	if isErr || !idForm.MatchString(strings.TrimSpace(text)) {
		t.Fatalf("se_id: %q, error %v", text, isErr)
	}
	if taken, err := idform.Taken(x.Files); err != nil || !taken[strings.TrimSpace(text)] {
		t.Errorf("the ledger does not hold %s", text)
	}
}

// T2 (VC2.6): se id REQ 2 prints two different IDs; an unknown prefix is refused; with --for it is added.
func TestCommandTakesAnID(t *testing.T) {
	x, tree := world(t, true)
	daemon(t, x)
	code, out, errs := run(x, "", "id", "REQ", "2")
	lines := strings.Fields(out)
	if code != 0 || len(lines) != 2 || lines[0] == lines[1] || !idForm.MatchString(lines[0]) || !idForm.MatchString(lines[1]) {
		t.Fatalf("se id REQ 2: %d %q %q", code, out, errs)
	}
	if code, out, errs := run(x, "", "id", "XYZ"); code == 0 || !strings.Contains(out+errs, "XYZ is not known") {
		t.Errorf("se id XYZ: %d %q %q; want refused", code, out, errs)
	}
	code, out, errs = run(x, "", "id", "XYZ", "--for", "experiments")
	if code != 0 || !strings.HasPrefix(strings.TrimSpace(out), "XYZ-") {
		t.Fatalf("se id XYZ --for experiments: %d %q %q", code, out, errs)
	}
	if b, _ := tree.Read("se.yaml"); !strings.Contains(string(b), "XYZ") {
		t.Errorf("se.yaml has no XYZ: %q", b)
	}
}
