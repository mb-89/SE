package app

import (
	"strings"
	"testing"

	"se/internal/pages/data"
)

const cockpitWant = "https://mb-89.github.io/se-flow/dev/#repos=acme/app"

// The cockpit is se-flow's page (21 Dec): se cockpit prints its link for the repository of origin; no server starts.
func TestCockpitCommandGivesTheSeFlowLink(t *testing.T) {
	x, _ := publishWorld(t, "")
	defer answering(t, x, nil)()
	code, out, errs := run(x, "", "cockpit")
	if code != 0 || !strings.Contains(out, cockpitWant) {
		t.Errorf("se cockpit: %d %q %q; want the link %s", code, out, errs, cockpitWant)
	}
}

// The agent's se_cockpit gives the same link.
func TestCockpitToolGivesTheSeFlowLink(t *testing.T) {
	x, _ := publishWorld(t, "")
	text, isErr := callTool(t, x, nil, "se_cockpit", `{}`)
	if isErr || !strings.Contains(text, cockpitWant) {
		t.Errorf("se_cockpit: %v %q; want the link %s", isErr, text, cockpitWant)
	}
}

// With no origin on GitHub the link is the bare page, which shows the person's stored list.
func TestCockpitWithoutOrigin(t *testing.T) {
	x, _ := world(t, true)
	if got := data.CockpitLink(cockpitRepo(x.VCS)); got != data.CockpitBase {
		t.Errorf("the link: %q; want %q", got, data.CockpitBase)
	}
}
