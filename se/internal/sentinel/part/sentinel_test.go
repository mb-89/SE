package part

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/checks/edits"
	"se/internal/checks/takes"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel"
	"se/internal/settings"
	"se/internal/testkit/hubkit"
	"se/internal/testsel/byhand"
)

// busHub is a sio.Hub over one bus.
type busHub struct{ b *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h busHub) Close()                             {}

// ofSE is the part as the program of SE puts it together.
func ofSE() Part { return New(edits.NewIn, takes.LineTakes, byhand.Why, byhand.Instead) }

// live gives the bridgehead of one workspace whose bus has the sentinel started by the part (PS3.7), and the bus. No owner of the settings runs.
func live(t *testing.T) (bridgehead.Bridge, *hub.Bus) {
	t.Helper()
	return liveOn(t, nil)
}

// liveOn is live with the owner of the settings, as the daemon starts it, on the files f; nil: no owner.
func liveOn(t *testing.T, f sio.Files) (bridgehead.Bridge, *hub.Bus) {
	return liveIn(t, f, "project:\n  name: proj\n")
}

// liveIn is liveOn in a project with the text se of its se.yaml.
func liveIn(t *testing.T, f sio.Files, se string) (bridgehead.Bridge, *hub.Bus) {
	t.Helper()
	br, b, _ := liveAt(t, f, se)
	return br, b
}

// liveAt is liveIn, and gives the folder of the project too.
func liveAt(t *testing.T, f sio.Files, se string) (bridgehead.Bridge, *hub.Bus, string) {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	if f != nil {
		p, err := b.Port(settings.ModuleName)
		if err != nil {
			t.Fatal(err)
		}
		stop, err := (&settings.Service{Port: p, Files: f}).Serve(c)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(stop)
	}
	top := t.TempDir()
	if err := os.WriteFile(filepath.Join(top, "se.yaml"), []byte(se), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"HOME": "/home/of-no-one"} // outside the temp folder
	t.Cleanup(ofSE().Start(nil, env, top, busHub{b}, nil, func(err error) { t.Error(err) }))
	return bridgehead.Bridge{Env: env, At: func(cwd string) (bridgehead.Place, bool) {
		return bridgehead.Place{Hub: busHub{b}, Files: world.Disk(nil, env, top)}, true
	}}, b, top
}

// bash gives a PreToolUse hook event of the Bash tool with the command line.
func bash(line string) []byte { return toolCall("Bash", map[string]any{"command": line}) }

// toolCall gives a PreToolUse hook event of the tool with its input.
func toolCall(tool string, in map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{"session_id": "s-1", "hook_event_name": "PreToolUse", "tool_name": tool, "tool_input": in})
	return b
}

// decision gives the permission decision, its reason and the context of a hook answer.
func decision(t *testing.T, b []byte) (string, string, string) {
	t.Helper()
	var a struct {
		Spec struct {
			Decision string `json:"permissionDecision"`
			Reason   string `json:"permissionDecisionReason"`
			Context  string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatalf("answer %q is no hook JSON: %v", b, err)
	}
	return a.Spec.Decision, a.Spec.Reason, a.Spec.Context
}

func noHeader(string) string { return "" }

// T2 (PS3.7, card): a force push of the agent, posted by the hook, is refused by the sentinel with its rule, cause
// and remedy.
func TestHookForcePushRefused(t *testing.T) {
	br, _ := live(t)
	d, reason, _ := decision(t, br.Route("claude", bash("git push -f origin main"), noHeader))
	if d != "deny" || !strings.Contains(reason, "git.force-push") || !strings.Contains(reason, "se push") {
		t.Errorf("git push -f: decision %q, reason %q; want a deny by git.force-push with its remedy", d, reason)
	}
	if got := string(br.Route("claude", bash("git status"), noHeader)); got != "{}" {
		t.Errorf("git status: %s; want {}", got)
	}
}

// T3 (PS3.7, the person's change): git push --no-verify is refused at the shipped level; at warn it passes and
// the agent learns why.
func TestHookNoVerifyRefused(t *testing.T) {
	br, _ := live(t)
	d, reason, _ := decision(t, br.Route("claude", bash("git push --no-verify origin main"), noHeader))
	if d != "deny" || !strings.Contains(reason, "git.no-verify") {
		t.Errorf("--no-verify: decision %q, reason %q; want a deny by git.no-verify", d, reason)
	}
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
	if err := tree.Seed("se.yaml", []byte("components:\n  se:\n    config:\n      process:\n        rule.prc-017.level: {value: warning, why: a test}\n"+
		"        rule.prc-036.level: {value: off, why: no Git here tells what the push sends}\n")); err != nil {
		t.Fatal(err)
	}
	br, _ = liveOn(t, tree)
	d, why, ctx := decision(t, br.Route("claude", bash("git push --no-verify origin main"), noHeader))
	if d == "deny" || !strings.Contains(ctx, "git.no-verify warns") {
		t.Errorf("--no-verify at warn: decision %q (%s), context %q; want a pass with the reason", d, why, ctx)
	}
}

// forcePush gives the decision and the reason of a force push of the agent.
func forcePush(t *testing.T, br bridgehead.Bridge) (string, string) {
	t.Helper()
	b := br.Route("claude", bash("git push -f origin main"), noHeader)
	if string(b) == "{}" {
		return "", ""
	}
	d, reason, _ := decision(t, b)
	return d, reason
}

// A setting the person makes is in force at the very next call, with no other command between: off in se.yaml lets
// the force push through, block refuses it again. A set for the chat holds in that chat only.
func TestSettingIsInForceAtTheNextCall(t *testing.T) {
	yaml := func(level string) []byte {
		return []byte("components:\n  se:\n    config:\n      process:\n        rule.prc-016.level: {value: " + level + ", why: a test}\n" +
			"        rule.prc-036.level: {value: off, why: no Git here tells what the push sends}\n")
	}
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
	if err := tree.Seed("se.yaml", yaml("off")); err != nil {
		t.Fatal(err)
	}
	br, b := liveOn(t, tree)
	if d, reason := forcePush(t, br); d == "deny" {
		t.Errorf("off in se.yaml: %s; want a pass", reason)
	}
	if err := tree.Seed("se.yaml", yaml("block")); err != nil {
		t.Fatal(err)
	}
	if d, _ := forcePush(t, br); d != "deny" {
		t.Errorf("block in se.yaml after off: decision %q; want a deny", d)
	}
	p, err := b.Port("agent")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ chat, want string }{{"s-2", "deny"}, {"s-1", ""}} { // the hook's chat is s-1
		if _, err := p.Call("cfg/set", &msg.Request{Kind: "cfg/set", Actor: "person", Proof: "typed command", Session: c.chat,
			Args: map[string]any{"key": "rule.prc-016.level", "value": "off", "scope": "session", "why": "a test"}}); err != nil {
			t.Fatal(err)
		}
		if d, reason := forcePush(t, br); d != c.want {
			t.Errorf("off for the chat %s: decision %q (%s); want %q", c.chat, d, reason, c.want)
		}
	}
}

// With no owner of the settings the rule holds at its default level, and the refusal says that no setting was read.
func TestNoSettingsIsSaid(t *testing.T) {
	br, _ := live(t)
	if d, reason := forcePush(t, br); d != "deny" || !strings.Contains(reason, "not checked: settings/effective is missing") {
		t.Errorf("no owner: decision %q, reason %q; want a deny that says it", d, reason)
	}
}

// A key that SE itself writes in se.yaml is no unknown key: se id adds the prefix of a project there.
func TestAKeyWithItsOwnReaderIsNoFinding(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
	if err := tree.Seed("se.yaml", []byte("project:\nids.prefixes.XYZ: an example\nrule.chk-028.level: info\nnope: 1\n")); err != nil {
		t.Fatal(err)
	}
	_, b := liveOn(t, tree)
	p, err := b.Port("agent")
	if err != nil {
		t.Fatal(err)
	}
	v, err := p.Read("findings/*")
	if err != nil || len(v.Messages) != 1 || !strings.Contains(v.Messages[0].(*msg.Finding).Cause, "nope") {
		t.Errorf("%+v %v; want one finding, on the key nope", v.Messages, err)
	}
}

// PS3.8: the daemon gives the sentinel the files, the harness and the environment of the workspace: a write of the
// settings and a write outside the repository are refused, and se gets the chat ID.
func TestHookJudgesWrites(t *testing.T) {
	br, _ := live(t)
	for _, c := range []struct {
		ev   []byte
		rule string
	}{
		{toolCall("Write", map[string]any{"file_path": "se.yaml", "content": "x"}), "settings.files"},
		{toolCall("Edit", map[string]any{"file_path": "/etc/hosts"}), "files.outside"},
		{bash("echo x > ~/x"), "files.outside"},
		{bash("se cfg set a b"), "settings.agent-change"},
	} {
		if d, reason, _ := decision(t, br.Route("claude", c.ev, noHeader)); d != "deny" || !strings.HasPrefix(reason, c.rule+": ") {
			t.Errorf("%s: decision %q, reason %q; want a deny by %s", c.ev, d, reason, c.rule)
		}
	}
	for _, ev := range [][]byte{toolCall("Read", map[string]any{"file_path": "/etc/hosts"}), toolCall("Write", map[string]any{"file_path": "a.md"})} {
		if got := string(br.Route("claude", ev, noHeader)); got != "{}" {
			t.Errorf("%s: %s; want {}", ev, got)
		}
	}
	if got := string(br.Route("claude", bash("se state"), noHeader)); !strings.Contains(got, `"command":"se --chat s-1 state"`) {
		t.Errorf("se state: %s; want the chat ID", got)
	}
}

// A rule of a text that the person sets to block stops the edit that brings a new break, before the file changes. A break that the file
// had stops nobody, and at any other level the edit goes on.
func TestABlockedRuleStopsANewBreak(t *testing.T) {
	long := strings.Repeat("word ", 30) + "end.\n"
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
	if err := tree.Seed("se.yaml", []byte("project:\n  name: proj\nrule.chk-009.level: block\n")); err != nil {
		t.Fatal(err)
	}
	br, _ := liveIn(t, tree, "project:\n  name: proj\nrule.chk-009.level: block\n")
	at, _ := br.At("")
	if err := os.WriteFile(filepath.Join(at.Files.(files.Real).Root, "a.md"), []byte("# A\n\nOld: "+long+"\nShort.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what, tool string
		in         map[string]any
		deny       bool
	}{
		{"a new file with a long sentence", "Write", map[string]any{"file_path": "b.md", "content": "# B\n\n" + long}, true},
		{"an edit that brings one", "Edit", map[string]any{"file_path": "a.md", "old_string": "Short.", "new_string": "New: " + long}, true},
		{"an edit beside an old one", "Edit", map[string]any{"file_path": "a.md", "old_string": "Short.", "new_string": "Shorter."}, false},
		{"an edit of an old one, still long", "Edit", map[string]any{"file_path": "a.md", "old_string": "Old:", "new_string": "Older:"}, false},
		{"a word of another rule, at its default", "Write", map[string]any{"file_path": "b.md", "content": "# B\n\nWe utilize it.\n"}, false},
	} {
		if d, reason, _ := decision(t, br.Route("claude", toolCall(c.tool, c.in), noHeader)); (d == "deny") != c.deny || c.deny && !strings.Contains(reason, "brings a new break") {
			t.Errorf("%s: decision %q, reason %q; want a refusal: %v", c.what, d, reason, c.deny)
		}
	}
}

// liveWith is liveIn with the settings yaml in force.
func liveWith(t *testing.T, yaml string) bridgehead.Bridge {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
	if err := tree.Seed("se.yaml", []byte(yaml)); err != nil {
		t.Fatal(err)
	}
	br, _ := liveIn(t, tree, yaml)
	return br
}

// A rule at block gets the path of the file in the project, as at a check: what it does not read there passes, and what it reads is stopped.
func TestABlockedRuleReadsThePathInTheProject(t *testing.T) {
	long := strings.Repeat("word ", 30) + "end.\n"
	br := liveWith(t, "project:\n  name: proj\nrule.chk-009.level: block\nrule.chk-116.level: block\nrule.chk-038.level: block\n")
	at, _ := br.At("")
	for p, c := range map[string]struct {
		text string
		deny bool
	}{
		"b.md":                 {"# B\n\n" + long, true},
		".se/scratch/x.md":     {"# B\n\n" + long, false},
		"raid/R1.md":           {"---\nid: 7\n---\n", true},
		"docs/decisions/d1.md": {"# D1\n\nWe take it.\n", true}, // a new file has no old break, though an empty text would have this one
		"elsewhere/raid.md":    {"---\nid: 7\n---\n", false},
	} {
		for _, name := range []string{p, filepath.Join(at.Files.(files.Real).Root, filepath.FromSlash(p))} { // an agent names it either way
			if d, reason, _ := decision(t, br.Route("claude", toolCall("Write", map[string]any{"file_path": name, "content": c.text}), noHeader)); (d == "deny") != c.deny {
				t.Errorf("%s: decision %q, reason %q; want a refusal: %v", name, d, reason, c.deny)
			}
		}
	}
}

// No rule reads a line with too many places, so no level lets it through: else it would hide any act behind them.
func TestALineWithTooManyPlacesPassesAtNoLevel(t *testing.T) {
	for _, level := range []string{"off", "warning", "block"} {
		br := liveWith(t, "project:\n  name: proj\nrule.prc-037.level: {value: \""+level+"\", why: a test}\n")
		at, _ := br.At("")
		var many []string
		for i := range 101 {
			many = append(many, fmt.Sprintf("/elsewhere/f%d", i))
		}
		for _, act := range []string{"git push --force origin main", "sed -i s/a/b/ se.yaml", "echo x > /etc/passwd", "true"} {
			call := bash("touch " + strings.Join(many, " ") + "; " + act)
			call = append([]byte(`{"cwd":"`+filepath.ToSlash(at.Files.(files.Real).Root)+`",`), call[1:]...)
			if d, reason, _ := decision(t, br.Route("claude", call, noHeader)); d != "deny" || !strings.Contains(reason, "places") {
				t.Errorf("shell.unparsed at %s, %s: decision %q, reason %q; want a refusal", level, act, d, reason)
			}
		}
	}
}

// A test run by hand is refused in each form where the project sets the rule to block, and SE changes no call. The refusal has the line to run
// in its place, ready to copy: the whole line of the agent, and se test alone for what names no test that is there.
// serves: F29.a
func TestAGoTestByHandIsRefusedWithTheLineToRun(t *testing.T) {
	br := liveWith(t, "components: {se: {config: {sentinel: {rule.chk-121.level: {value: block, why: a test}}}}}\n") // the rule holds with no Go here
	for call, want := range map[string]string{
		"go test ./...":                 "se test",
		"go test -v ./...":              "se test -v",
		"go test -run TestA ./...":      "se test . -- -run TestA",
		"go test ./nothere/...":         "se test",
		"go test ./docs ./nothere":      "se test",
		"go test -run TestA ./nothere":  "se test",
		"go test ./... | tail -3":       "se test",
		"go vet ./... && go test ./...": "go vet ./... && se test",
		"gofmt -l .; go vet ./... && go test -race ./... 2>&1 | tail -5": "gofmt -l .; go vet ./... && se test . -- -race",
	} {
		answer := br.Route("claude", bash(call), noHeader)
		d, reason, _ := decision(t, answer)
		if d != "deny" || strings.Contains(string(answer), "updatedInput") || !strings.HasSuffix(reason, "; remedy: "+want) || !strings.Contains(reason, "se test --all runs every test") {
			t.Errorf("%s: %s; want the remedy %q", call, answer, want)
		}
	}
}

// The line of se test for a run by hand is that of the folder in which the call stands.
// serves: F29.a
func TestTheLineIsThatOfTheFolderOfTheCall(t *testing.T) {
	f := files.NewFake(files.Rules{Repo: "/r"})
	_ = f.Seed("a/a_test.go", []byte("package a\n\nfunc TestA(t *testing.T) {}\n"))
	x := sio.IO{Files: f, Dir: "/r"}
	for dir, line := range map[string]string{"/r": "go test -race -run TestA ./a", "/r/a": "go test -race -run TestA"} {
		at := sentinel.Place{IO: sio.IO{Files: f, Dir: dir}}
		if got := ofSE().line(x, "tests.direct", strings.Fields(line), at); got != "se test a TestA -- -race" {
			t.Errorf("%s in %s: %q", line, dir, got)
		}
		if got := ofSE().line(x, "git.push-dev", strings.Fields(line), at); got != "" {
			t.Errorf("another rule: %q", got)
		}
	}
}

// In a project with no setting for it, the real part names se test for a test by hand where se test can run the tests, and lets it pass
// with no word where it cannot: with SE's own programs and Git, and with the doors that the manifest of the module names.
// serves: F29.a
func TestATestByHandInAnOrdinaryProject(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real Go and Git: set SE_REAL=1")
	}
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "t")
		t.Setenv("GIT_"+who+"_EMAIL", "t@example.com")
	}
	for name, c := range map[string]struct {
		files map[string]string
		names bool
	}{
		"with a Go test": {map[string]string{"go.mod": "module m\n\ngo 1.24\n", "a_test.go": "package m\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n"}, true},
		"with no test":   {map[string]string{"a.md": "text\n"}, false},
	} {
		br, _, top := liveAt(t, nil, "project:\n  name: proj\n")
		for p, text := range c.files {
			if err := os.WriteFile(filepath.Join(top, p), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		g := vcs.Real{Dir: top}
		if err := g.Init("main"); err != nil {
			t.Fatal(err)
		}
		if _, err := g.Commit("start", nil, append(slices.Collect(maps.Keys(c.files)), "se.yaml")); err != nil {
			t.Fatal(err)
		}
		answer := string(br.Route("claude", bash("go test ./..."), noHeader))
		if names := strings.Contains(answer, "tests.direct warns") && strings.Contains(answer, "Remedy: se test"); names != c.names || strings.Contains(answer, "deny") {
			t.Errorf("a project %s: go test ./... gets %s; want it to pass, and se test named: %v", name, answer, c.names)
		}
	}
}
