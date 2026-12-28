package guard_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// door gives an SE project at /w/proj on the branch work, with SE installed at /se; the block lists are built in
// (MOD1.6).
func door(t *testing.T, _ map[string]*string) sio.IO {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p", Install: "/se"})
	_ = tree.Seed("se.yaml", strict())
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	_ = g.CheckoutNew("work")
	_ = tree.Seed("/se/apm.lock", []byte(`{"format": "apm-lock/1", "se": "7.4.0", "components": {}, "files": {}}`))
	return sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj", Install: "/se"}
}

// call runs the door on one shell line of the agent's chat c1.
func call(t *testing.T, x sio.IO, line string) cli.Answer {
	args, _ := json.Marshal(map[string]string{"command": line})
	return Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Chat: "c1", Args: string(args)})
}

// C29 use 1 (CR-11 K3): the door has no rules of its own; it applies the sentinel rules of the modules.
func TestDoorAppliesTheModulesRules(t *testing.T) {
	x := door(t, nil)
	if a := call(t, x, "git push --no-verify origin work"); a.Kind != cli.Refusal {
		t.Errorf("the version control door's entry does not refuse: %+v", a)
	}
	if a := call(t, x, "se hook prompt"); a.Kind != cli.Refusal {
		t.Errorf("the harness door's entry does not refuse: %+v", a)
	}
}

// F11.d: the agent's change of a setting is no matter of the guard. With the chat taken out of its environment it gets the chat ID of
// the call, so the change is on record as the agent's.
func TestASettingOfTheAgentPasses(t *testing.T) {
	x := door(t, nil)
	a := call(t, x, "env -u SE_CHAT se config set rule.chk-035.level warning")
	if a.Kind != cli.Done || !strings.Contains(a.Input, "se --chat c1 config set rule.chk-035.level warning") {
		t.Errorf("%+v", a)
	}
}

// CR-13 #815: se's own --chat before the command does not hide the command from the lists.
func TestDoorReadsPastChat(t *testing.T) {
	x := door(t, nil)
	if a := call(t, x, "se --chat other hook prompt"); a.Kind != cli.Refusal {
		t.Errorf("%+v", a)
	}
}
