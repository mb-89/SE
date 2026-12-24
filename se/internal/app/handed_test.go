package app

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/osdoor"
)

// eachCommand gives a call of each command, and of each option that changes something else: what stands behind its name.
func eachCommand() map[string][]string {
	return map[string][]string{
		"bench": {"", "--live", "--agent"}, "change": {`add the pump is louder --enters need`, "suspects", "gates"}, "check": {"a.md", "--changed", "--all"},
		"findings": {"", "--open"}, "fits": {"F1 --why it.says.the.same"}, "id": {"REQ", "ZZQ --for zebra"}, "mode": {""}, "new": {"rig"}, "next": {""}, "note": {"check the pump"},
		"pre-push": {"--on", "--off", "origin --refs -"}, "push": {"", "--bump minor"}, "raid": {"add risk late --p 1 --i 1"}, "release": {""}, "retro": {"", "--overhaul"},
		"showcase": {""}, "state": {""}, "status": {"", "S"}, "step": {"", "done kickoff --reason squashed"}, "test": {"", "--all", "--checks"}, "trace": {"", "F1"}, "update": {""}, "version": {""},
		"cfg get": {"*"}, "cfg renew": {""}, "form": {"/h/Downloads/form.html"}, "help": {"vc"},
	}
}

// Each command, and each option that changes something else, runs once on the doors that the manifests give. What it answers is the
// matter of other tests; run refuses an answer with a refused door in it.
func TestEachCommandHasTheDoorsThatItNeeds(t *testing.T) {
	lines := eachCommand()
	for name := range commands() {
		if lines[name] == nil {
			t.Errorf("se %s has no line here", name)
		}
	}
	for name, ends := range lines {
		for _, end := range ends {
			t.Run(strings.TrimSpace(name+" "+end), func(t *testing.T) {
				x, _ := world(t, true)
				x.Home, x.Install, x.OS = "/h", "/h/.se", osdoor.NewFake("linux")
				daemon(t, x)
				run(x, "", append(strings.Fields(name), strings.Fields(end)...)...)
			})
		}
	}
}

// The code of a module can take a refused door for an empty one. The answer names each refusal all the same.
func TestARefusedDoorAlwaysSpeaks(t *testing.T) {
	x, _ := world(t, true)
	a := spoken(func(told func(error)) cli.Answer {
		y := gate.Through(x, gate.Of("demo", nil, told))
		_, _ = y.Files.Read("a.md")
		_, _ = y.Files.Read("b.md")
		return cli.Result("all is well")
	})
	if len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, errid.ModuleDoorUnnamed.String()+": the module demo reads project-files") {
		t.Errorf("%+v", a)
	}
}

// The remote that does not give more history ends the search with what is there. A door that SE itself holds shut is no such answer.
func TestAShallowCloneIsNotReadHalfForARefusedDoor(t *testing.T) {
	x, _ := world(t, true)
	cut := func() ([]string, error) { return []string{"c1"}, nil }
	for names, refused := range map[string]bool{"history read-only": false, "vcs": true} {
		err := sio.Deepened(gate.Through(x, gate.Of("demo", map[string]string{names: "a test"})).VCS, "origin", cut)
		if gate.Refused(err) != refused || !refused && err != nil {
			t.Errorf("with %s: %v", names, err)
		}
	}
	if gate.Refused(errors.New("no")) || slices.Contains([]bool{gate.Refused(nil)}, true) {
		t.Error("another error is no refusal of a gate")
	}
}
