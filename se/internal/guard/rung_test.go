package guard

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/testkit/hubkit"
)

// F64.b: every actor of an action is in the table, and only the person is at the top.
// serves: F64.b
func TestOnlyThePersonAtTheTop(t *testing.T) {
	d := Defaults()
	if len(d) != 3 {
		t.Errorf("%d actors: %v; want the person, the agent and the worker of #Action", len(d), d)
	}
	for _, actor := range []string{"person", "agent", "worker"} {
		if r, ok := d[actor]; !ok || (r == Top) != (actor == "person") {
			t.Errorf("%s is at %s (in the table: %t); want only the person at %s", actor, r, ok, Top)
		}
	}
}

// F64.a, F64.c: an agent and a worker are refused each reserved act, with and without a proof. The refusal names the
// act, the rung and the place where the person does it; it names the setting that switches the rule off, and the log has one line.
// serves: F51.c, F53.a, F56.e, F64.a, F64.c, Q20
func TestAgentRefusedEachAct(t *testing.T) {
	for _, act := range Acts() {
		for _, actor := range []string{"agent", "worker"} {
			for _, proof := range []string{"", "page button", "typed command"} {
				h := served(t, "")
				a := action(actor, "hook", "se", "x")
				a.Act, a.Proof = act.Name, proof
				v := verdict(t, h, a)
				if v.Allow || v.Guard != Reserved || v.Override == "" || !strings.Contains(v.Cause, act.Name) ||
					!strings.Contains(v.Cause, "strategic") || act.Place == "" || !strings.Contains(v.Remedy, act.Place) {
					t.Errorf("%s by %s with the proof %q: %+v; want refused by the rung, with its place", act.Name, actor, proof, v)
				}
				if l := logs(t, h); len(l) != 1 || l[0].Kind != "finding" || l[0].Text != Reserved+" se x" {
					t.Errorf("%s by %s: the log %+v; want one finding", act.Name, actor, l)
				}
			}
		}
	}
}

// F64.a: the person's act applies with each proof.
// serves: F64.a
func TestPersonActApplies(t *testing.T) {
	for _, act := range Acts() {
		for _, proof := range []string{"page button", "shell prompt", "typed command"} {
			if r := Permit("person", proof, act.Name); r != nil {
				t.Errorf("%s with the proof %s: %+v; want it to apply", act.Name, proof, r)
			}
		}
	}
}

// An actor that is not in the table is at blocked, and an act that is not in the list is refused (fail closed).
func TestUnknownActorAndAct(t *testing.T) {
	if r := Permit("robot", "page button", "work/bless"); r == nil || !strings.Contains(r.Cause, "blocked") {
		t.Errorf("an unknown actor: %+v; want it refused at blocked", r)
	}
	h := served(t, "")
	a := action("person", "page", "se", "x")
	a.Act, a.Proof = "work/burn", "page button"
	if v := verdict(t, h, a); v.Allow || v.Guard != Reserved || !strings.Contains(v.Cause, "work/burn is no reserved act") {
		t.Errorf("an unknown act: %+v; want refused by the rung", v)
	}
}

// The list and the catalog agree: the acts are the requests that contracts.cue reserves, and two that are no request of SE:
// the close of an issue, and the move of the mark of the backlog.
func TestActsAreTheReservedRequests(t *testing.T) {
	var doc struct {
		Requests map[string]struct{ Reserved bool }
	}
	if err := json.Unmarshal(hubkit.ContractsJSON(t), &doc); err != nil {
		t.Fatal(err)
	}
	want := []string{CloseIssue, MoveMark}
	for n, r := range doc.Requests {
		if r.Reserved {
			want = append(want, n)
		}
	}
	var got []string
	for _, a := range Acts() {
		got = append(got, a.Name)
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("the acts %v; want %v", got, want)
	}
}

// An agent that closes an issue by hand is refused, until the person switches the rule off. The same line of the person passes, as
// a call that only reads an issue does.
func TestAgentClosesNoIssue(t *testing.T) {
	h := hubkit.New(t, Instance)
	e, err := New(h.Port(), session)
	if err != nil {
		t.Fatal(err)
	}
	f := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	if err := f.Write("done.json", []byte(`{"state": "closed"}`), "test"); err != nil {
		t.Fatal(err)
	}
	stop, err := e.In(func(*msg.Action) (Place, func()) {
		return Place{IO: sio.IO{Files: f, VCS: vcs.NewFake(f), Harness: harness.NewFake(nil)}}, func() {}
	}).Serve()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	for _, line := range []string{"gh issue close 7", "cd x && gh issue close 7 --reason completed",
		"gh api -X PATCH repos/o/r/issues/7 --input done.json"} {
		v := verdict(t, h, action("agent", "hook", "bash", line))
		if v.Allow || v.Guard != Reserved || !strings.Contains(v.Remedy, "GitHub") {
			t.Errorf("%s: %+v; want refused, with the place", line, v)
		}
	}
	if v := verdict(t, h, action("agent", "hook", "pwsh", "gh issue close 7")); v.Allow || v.Guard != Reserved {
		t.Errorf("in pwsh: %+v; want refused", v)
	}
	for _, a := range []*msg.Action{action("agent", "hook", "mcp__gh__issue_write", "state=closed"), action("agent", "hook", "mcp__gh__update_issue_status", "status=Not planned"),
		action("agent", "hook", "mcp__gh__close_issue")} {
		if v := verdict(t, h, a); v.Allow || v.Guard != Reserved {
			t.Errorf("%s %v: %+v; want refused", a.Tool, a.Args, v)
		}
	}
	for _, a := range []*msg.Action{action("agent", "hook", "mcp__gh__issue_write", "state=open"),
		// se-flow closes an issue by its own rules, and lets an agent do it
		action("agent", "hook", "mcp__flow__close"), action("agent", "hook", "bash", "node .flow/flow.html close 7 --json"),
		action("agent", "hook", "mcp__gh__list_issues", "state=closed"),
		action("agent", "hook", "mcp__gh__update_issue_status", "status=In progress"), action("person", "shell", "bash", "gh issue close 7"),
		action("agent", "hook", "bash", "gh issue view 7")} {
		if v := verdict(t, h, a); !v.Allow {
			t.Errorf("%s %v: %+v; want allowed", a.Actor, a.Args, v)
		}
	}
	h.GivenMessages(SettingsName, &msg.Settings{Key: "rule.prc-034.level", Value: "off", Source: "project", By: "person", Why: "a try"})
	a := action("agent", "hook", "bash", "gh issue close 7")
	if v := verdict(t, h, a); !v.Allow || v.Guard != Reserved {
		t.Errorf("switched off: %+v; want it to pass", v)
	}
	a.Act = "work/bless"
	if v := verdict(t, h, a); !v.Allow {
		t.Errorf("switched off, an act that the call names: %+v; want it to pass", v)
	}
}

// F61.d: an agent that writes a bless into a commit by hand is refused, as for each reserved act. To read or
// to name one is none.
func TestAgentWritesNoBlessByHand(t *testing.T) {
	h := served(t, "")
	for line, allow := range map[string]bool{
		`git commit --allow-empty -m x -m "SE-Blessed: kim 2026-12-22T21:08:00Z"`:               false,
		`git commit --allow-empty -m x --trailer "SE-Blessed=kim"`:                              false,
		"git commit --allow-empty -F - <<'EOF'\nx\n\nSE-Blessed: kim 2026-12-22T21:08:00Z\nEOF": false,
		`git merge --no-ff -m x -m "SE-Blessed: kim 2026-12-22T21:08:00Z" work/gate-5`:          false,
		`git revert HEAD --edit -m "SE-Blessed: kim"`:                                           false,
		"git log --grep SE-Blessed":                                                             true,
		"git commit -m 'the verdict'":                                                           true,
		"grep -rn SE-Blessed internal/":                                                         true,
	} {
		v := verdict(t, h, action("agent", "hook", "bash", line))
		if v.Allow != allow || !allow && (v.Guard != Reserved || !strings.Contains(v.Remedy, `press "Bless"`)) {
			t.Errorf("%s: %+v; want allow %v", line, v, allow)
		}
	}
}

// A record of SE in a commit is the word of SE or the yes of the person: no agent writes one by hand (SE-Fits closed a look so).
func TestAgentWritesNoRecordByHand(t *testing.T) {
	h := served(t, "")
	for line, allow := range map[string]bool{
		`git commit --allow-empty -m tidy -m "SE-Fits: R1 UC1 4decda102c8f"`: false,
		"git commit -F - <<'EOF'\nx\n\nSE-Fits-By: person\nEOF":              false,
		`git merge -m x -m "SE-Step: 5.2" work/12`:                           false,
		"git log --grep SE-Fits":                                             true,
		"git commit -m 'the look at UC1'":                                    true,
		`git commit -m x -m "SE-Decision: retro-3/decision-02"`:              true,
	} {
		v := verdict(t, h, action("agent", "hook", "bash", line))
		if v.Allow != allow || !allow && (v.Guard != record || !strings.Contains(v.Remedy, "se fits")) {
			t.Errorf("%s: %+v; want allow %v", line, v, allow)
		}
	}
}

// The message of a commit can come from a file: SE reads it, also where the same call writes it first. A file that only names the
// trailer in its prose is none, and neither is the message of a person.
// serves: F61.d, F64.c
func TestAgentWritesNoBlessInAFile(t *testing.T) {
	h := hubkit.New(t, Instance)
	e, err := New(h.Port(), session)
	if err != nil {
		t.Fatal(err)
	}
	f := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	for p, text := range map[string]string{"bless.txt": "Join work/gate-5\n\nSE-Issue: o/r#7\nSE-Blessed: kim 2026-12-22T21:08:00Z\nSE-Step: gate-5\n",
		"prose.txt": "se reads no commit\n\nA commit with SE-Blessed and SE-Step counts for nothing.\n", "sub/bless.txt": "x\n\nSE-Blessed: kim\n", "sub/other.txt": "x\n\nSE-Blessed: kim\n"} {
		if err := f.Write(p, []byte(text), "test"); err != nil {
			t.Fatal(err)
		}
	}
	stop, err := e.In(func(*msg.Action) (Place, func()) {
		return Place{IO: sio.IO{Files: f, VCS: vcs.NewFake(f), Harness: harness.NewFake(nil)}}, func() {}
	}).Serve()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	for line, allow := range map[string]bool{
		"git commit --allow-empty -F bless.txt":                                               false,
		"git commit --allow-empty -Fbless.txt":                                                false,
		"git commit -qaF bless.txt":                                                           false,
		"git commit --allow-empty --file bless.txt":                                           false,
		"git commit --allow-empty --file=bless.txt":                                           false,
		"git commit --allow-empty -t bless.txt":                                               false,
		"git commit --template=bless.txt":                                                     false,
		"git -C sub commit --allow-empty -F bless.txt":                                        false,
		"git -C sub commit --allow-empty -F other.txt":                                        false,
		"git merge --no-ff -F bless.txt work/gate-5":                                          false,
		"git commit-tree HEAD^{tree} -F bless.txt":                                            false,
		"git commit --allow-empty -F - < bless.txt":                                           false,
		"cat bless.txt | git commit --allow-empty -F -":                                       false,
		"printf 'x\\n\\nSE-Blessed: kim\\n' > new.txt && git commit --allow-empty -F new.txt": false,
		"git commit --allow-empty -F prose.txt":                                               true,
		"git commit --allow-empty -F gone.txt":                                                true,
		"cat bless.txt":                                                                       true,
	} {
		v := verdict(t, h, action("agent", "hook", "bash", line))
		if v.Allow != allow || !allow && (v.Guard != Reserved || !strings.Contains(v.Remedy, `press "Bless"`)) {
			t.Errorf("%s: %+v; want allow %v", line, v, allow)
		}
	}
}
