package checks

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
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Install: "/se"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	_ = g.CheckoutNew("work")
	_ = tree.Seed("/se/apm.lock", []byte(`{"format": "apm-lock/1", "se": "7.2.0", "components": {}, "files": {}}`))
	return sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj", Install: "/se"}
}

// call runs the door on one shell line of the agent's chat c1.
func call(x sio.IO, line string) cli.Answer {
	args, _ := json.Marshal(map[string]string{"command": line})
	return Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Chat: "c1", Args: string(args)})
}

// C29 use 1 (CR-11 K3, MOD1.6): the door has no rules of its own; it applies the doors' block lists, built into se
// from their module.yaml. A list built in cannot go missing, so the door gives no se-008 for one, even with no
// installed checks/ folder.
func TestDoorAppliesTheDoorsLists(t *testing.T) {
	x := door(t, nil)
	if a := call(x, "git push --no-verify origin work"); a.Kind != cli.Refusal {
		t.Errorf("the version control door's entry does not refuse: %+v", a)
	}
	if a := call(x, "se hook prompt"); a.Kind != cli.Refusal {
		t.Errorf("the harness door's entry does not refuse: %+v", a)
	}
	for _, f := range call(x, "go test ./...").Findings {
		if f.Rule == "se-008" {
			t.Errorf("a finding se-008 with the lists built in: %+v", f)
		}
	}
}

// C29 use 8: each refusal and warning is logged with its module and entry, so the retro can count the false ones.
// A direct go test is refused by default (F29.a, CK3.1).
func TestDoorLogsModuleAndEntry(t *testing.T) {
	x := door(t, nil)
	call(x, "git push --no-verify origin work")
	call(x, "go test ./...")
	call(x, "echo x > /etc/a")
	b, _ := x.Files.Read(".se/op.log")
	for _, want := range []string{"\trefused\tmodule=git\tentry=git push --no-verify\n",
		"\trefused\tmodule=programs\tentry=go test\n", "\trefused\tmodule=files\tentry=outside the repository\n"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("no %q in the op log:\n%s", want, b)
		}
	}
}

// C04 error 2: {args} in an entry's remedy is the rest of the command, so the remedy is what the person types.
func TestDoorRemedyNamesTheCommand(t *testing.T) {
	x := door(t, nil)
	a := call(x, "env -u SE_CHAT se config set rule.tst-002.level warning")
	if a.Kind != cli.Refusal || a.Note.Remedy != "ask the person to run se config set rule.tst-002.level warning in a terminal; it needs --project --reason \"<why>\"" {
		t.Errorf("%+v", a)
	}
}

// CR-13 #815: se's own --chat before the command does not hide the command from the lists.
func TestDoorReadsPastChat(t *testing.T) {
	x := door(t, nil)
	if a := call(x, "se --chat other config set rule.x off"); a.Kind != cli.Refusal {
		t.Errorf("%+v", a)
	}
}
