package app

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/pages"
	"se/internal/pages/data"
)

const cockpitWant = "https://mb-89.github.io/se-flow/dev/#repos=acme/app"

// withCockpit is a world whose hub has the answer to pages/open, as the daemon gives it.
func withCockpit(t *testing.T) sio.IO {
	t.Helper()
	x, _ := publishWorld(t, "")
	p, err := x.Hub.Port(pages.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := ServeCockpit(p, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return x
}

// The cockpit is se-flow's page: se cockpit prints its link for the repository of origin; no server starts.
func TestCockpitCommandGivesTheSeFlowLink(t *testing.T) {
	x := withCockpit(t)
	code, out, errs := run(x, "", "cockpit")
	if code != 0 || !strings.Contains(out, cockpitWant) {
		t.Errorf("se cockpit: %d %q %q; want the link %s", code, out, errs, cockpitWant)
	}
}

// The agent's se_cockpit gives the same link.
func TestCockpitToolGivesTheSeFlowLink(t *testing.T) {
	x := withCockpit(t)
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
