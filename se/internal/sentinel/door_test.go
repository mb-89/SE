package sentinel_test

import (
	"encoding/json"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// door gives an SE project at /w/proj on the branch work, with SE installed at /se; the block lists are built in
// (MOD1.6).
func door(t *testing.T, _ map[string]*string) doorset.IO {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p", Install: "/se"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	_ = g.CheckoutNew("work")
	_ = tree.Seed("/se/apm.lock", []byte(`{"format": "apm-lock/1", "se": "1.2.3", "components": {}, "files": {}}`))
	return doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj", Install: "/se"}
}

// call runs the door on one shell line of the agent's chat c1.
func call(t *testing.T, x doorset.IO, line string) cli.Answer {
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

// C04 error 2: {args} in an entry's remedy is the rest of the command, so the remedy is what the person types.
func TestDoorRemedyNamesTheCommand(t *testing.T) {
	x := door(t, nil)
	a := call(t, x, "env -u SE_CHAT se cfg set rule.chk-035.level warning")
	if a.Kind != cli.Refusal || a.Note.Remedy != "/se:cfg set rule.chk-035.level warning" {
		t.Errorf("%+v", a)
	}
}

// CR-13 #815: se's own --chat before the command does not hide the command from the lists.
func TestDoorReadsPastChat(t *testing.T) {
	x := door(t, nil)
	if a := call(t, x, "se --chat other cfg set rule.x off"); a.Kind != cli.Refusal {
		t.Errorf("%+v", a)
	}
}
