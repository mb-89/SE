package land

import (
	"bytes"
	"fmt"
	"path"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/state"
	"se/internal/testsel"
)

// releaseWorld is an SE project on main with commits but no tag, and a release branch at its first commit; the
// programs fake knows no program.
func releaseWorld(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake, *programs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("release"); err != nil {
		t.Fatal(err)
	}
	_ = g.Checkout("main")
	p := programs.NewFake()
	return sio.IO{Files: tree, VCS: g, Programs: p, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		OS: osdoor.NewFake("linux"), Env: map[string]string{}, Hub: fakeHub(t)}, tree, g, p
}

// commit commits a file with the message, as a push to dev brings it.
func commit(t *testing.T, tree *files.Fake, g *vcs.Fake, p, msg string) {
	t.Helper()
	text, paths := msg+"\n", []string{p}
	if path.Ext(p) == ".rs" || path.Ext(p) == ".go" || path.Ext(p) == ".rb" { // traces to a module: no chk-028
		text, paths = "// traces: app\n"+text, append(paths, "modules.yaml")
		_ = tree.Seed("modules.yaml", []byte("format: modules/1\nmodule:\n  - {name: app, folder: app}\n"))
	}
	_ = tree.Seed(p, []byte(text))
	if _, err := g.Commit(msg, nil, paths); err != nil {
		t.Fatal(err)
	}
}

func release(x sio.IO, answer string) (cli.Answer, string) {
	var out bytes.Buffer
	a := Release(x, schema(), cli.Term{In: strings.NewReader(answer), Out: &out})
	return a, out.String()
}

// VC2.7 (F15.e): an agent cannot say yes to a release: with no terminal of a person there is no question, and no tag.
func TestReleaseNeedsAPerson(t *testing.T) {
	x, _, g, _ := releaseWorld(t)
	var out bytes.Buffer
	a := Release(x, schema(), cli.Term{Out: &out})
	if a.Kind != cli.Done || a.Result != "no push, no tag: a release needs the yes of a person; the person runs se release in a terminal of their own" ||
		strings.Contains(out.String(), "Push and tag?") {
		t.Fatalf("got %+v\n%q", a, out.String())
	}
	if tags, _ := g.Tags(); len(tags) != 0 {
		t.Fatalf("tags %v", tags)
	}
}

// VC2.7 (F15.e): the yes of a person releases a project with no tag.
// C32 uses 1 to 3: the report, the question, and on yes the release branch with the record (.se/releases/), and a
// tag on its tip.
func TestReleaseTags(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	_ = tree.Seed("se.yaml", []byte("rule.chk-035.level: \"warning\"\n"))
	if _, err := g.Commit("setting", sio.Trailers{{Key: "SE-Setting", Value: "rule.chk-035.level=warning"}, {Key: "SE-Reason", Value: "slow suite"}}, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	_, _ = g.CommitEmpty("push work to dev", sio.Trailers{{Key: "SE-Push-Dev", Value: "1"}, {Key: "SE-Chat-Setting", Value: "rule.chk-029.on=false"}})
	a, out := release(x, "n\n")
	want := "0.1.0 (first release) on release: 1 push to dev\npasses: all checks\nproject settings off default: " +
		"rule.chk-035.level = warning (since 1 Jan, by the person: reason slow suite)\nchat settings: ignored, checks run " +
		"again with project settings\npushes to dev under chat settings since the last tag: 1 (push 1: rule.chk-029.on=false)\n" +
		"high risks: none\ntested on: linux\nPush and tag? [y/N] "
	if a.Kind != cli.Done || a.Result != "no push, no tag" || out != want {
		t.Fatalf("got %+v\n%q", a, out)
	}
	if tags, _ := g.Tags(); len(tags) != 0 {
		t.Fatalf("tags %v", tags)
	}
	if a, _ = release(x, "y\n"); a.Result != "tagged v0.1.0 on release; not pushed: no remote" {
		t.Fatalf("got %+v", a)
	}
	if b, err := g.Show("v0.1.0", ".se/releases/0.1.0.yaml"); err != nil || !strings.HasPrefix(string(b), "format: release/1\n") ||
		!strings.Contains(string(b), "rule.chk-035.level = warning") || !strings.Contains(string(b), "tested on: linux") {
		t.Fatalf("record %q %v", b, err)
	}
	if h, _ := g.Branch(); h != "main" {
		t.Fatalf("head %s", h)
	}
	if a, _ = release(x, "y\n"); a.Kind != cli.Refusal || a.Note.Cause != "nothing to release: no commit since v0.1.0" {
		t.Fatalf("got %+v", a)
	}
	commit(t, tree, g, "notes/a.txt", "feat: a")
	a, out = release(x, "y\n")
	if !strings.HasPrefix(out, "0.2.0 (minor) on release: 0 pushes to dev\n") || a.Result != "tagged v0.2.0 on release; not pushed: no remote" ||
		len(a.Warnings) != 0 {
		t.Fatalf("got %+v\n%q", a, out)
	}
}

// C32 error 1 (F16): an open warning gives no tag, with the finding.
func TestReleaseOpenWarning(t *testing.T) {
	x, _, g, _ := releaseWorld(t)
	if err := checks.Apply(x, []api.Finding{{Rule: "chk-031", Path: "se.yaml", Line: 1, Severity: "warning", Cause: "main point late", Remedy: "put the main point first"}}); err != nil {
		t.Fatal(err)
	}
	a, out := release(x, "y\n")
	if a.Kind != cli.Refusal || strings.Contains(out, "Push and tag?") || a.Note.Cause != "no tag: 1 open finding: chk-031 warning in se.yaml:1 (main point late)" ||
		a.Note.Remedy != "put the main point first; then se release" {
		t.Fatalf("got %+v %q", a, out)
	}
	if tags, _ := g.Tags(); len(tags) != 0 {
		t.Fatalf("tags %v", tags)
	}
}

// F1.d: the warning of a system that nobody tested stops no release: its suite runs on that system now.
func TestReleaseOnAnUntestedSystem(t *testing.T) {
	x, _, _, _ := releaseWorld(t)
	if err := checks.Apply(x, []api.Finding{{Rule: string(errid.SystemUntested), Path: "system/linux Debian 13", Severity: "warning", Cause: "SE runs on Debian 13", Remedy: "none"}}); err != nil {
		t.Fatal(err)
	}
	if a, out := release(x, "y\n"); a.Kind != cli.Done || a.Result != "tagged v0.1.0 on release; not pushed: no remote" {
		t.Fatalf("got %+v\n%s", a, out)
	}
}

// Q9: a rule a chat switched off still finds its breach at release; a release from a work branch releases the dev
// branch and comes back to the work branch.
func TestReleaseChecksWithProjectSettings(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-029.on: false\n"))
	x.Env["SE_CHAT"] = "c1"
	commit(t, tree, g, "ch6/contracts.json", "x")
	_ = tree.Seed("ch6/contracts.json", []byte(noUsers))
	if _, err := g.Commit("contracts", nil, []string{"ch6/contracts.json"}); err != nil {
		t.Fatal(err)
	}
	if a, _ := release(x, "y\n"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "chk-029 warning in ch6/contracts.json:1 (C1 has no users)") {
		t.Fatalf("got %+v", a)
	}
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {}}`+"\n"))
	if _, err := g.Commit("fix: contracts", nil, []string{"ch6/contracts.json"}); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	delete(x.Env, "SE_CHAT") // the yes is the person's
	if a, _ := release(x, "y\n"); a.Kind != cli.Done || a.Result != "tagged v0.1.0 on release; not pushed: no remote" {
		t.Fatalf("got %+v", a)
	}
	if h, _ := g.Branch(); h != "work" {
		t.Fatalf("head %s", h)
	}
}

// A clone of one branch has no main of its own: the release takes that of the remote. It takes the remote's too when main here is
// behind it. Where the two went apart, or nobody has a main, it says how to go on, and nothing moves.
func TestReleaseTakesTheMainOfTheRemote(t *testing.T) {
	for name, c := range map[string]struct {
		do    func(g *vcs.Fake)
		cause string
	}{
		"no main here":     {func(g *vcs.Fake) { g.SetRemoteHEAD("origin", "main"); _ = g.BranchDelete("main") }, ""},
		"main here behind": {func(*vcs.Fake) {}, ""},
		"apart": {func(g *vcs.Fake) {
			_ = g.Checkout("main")
			_, _ = g.CommitEmpty("mine", nil)
			_ = g.Checkout("walk")
		}, "main and origin/main each have commits that the other lacks"},
	} {
		x, tree, g, _ := releaseWorld(t)
		b := far(t, g)
		if err := g.CheckoutNew("walk"); err != nil {
			t.Fatal(err)
		}
		commit(t, tree, g, "notes/new.txt", "feat: new")
		if err := g.Push("origin", "walk:refs/heads/main"); err != nil { // somebody else landed it
			t.Fatal(err)
		}
		c.do(g)
		a, out := release(x, "y\n")
		if c.cause != "" {
			if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.cause) || !strings.Contains(a.Note.Remedy, "git merge origin/main") || len(b.Tags) != 0 {
				t.Errorf("%s: %+v", name, a)
			}
			continue
		}
		if a.Kind != cli.Done || !strings.Contains(a.Result, "tagged v0.1.0 on release") {
			t.Errorf("%s: %+v\n%s", name, a, out)
			continue
		}
		if _, err := g.Show("v0.1.0", "notes/new.txt"); err != nil {
			t.Errorf("%s: the release lacks the newest work: %v", name, err)
		}
		if on, _ := g.Branch(); on != "walk" {
			t.Errorf("%s: on %s", name, on)
		}
	}
}

// The version comes from the Conventional Commits types since the last tag.
func TestNextVersion(t *testing.T) {
	msgs := func(ms ...string) []sio.Commit {
		var cs []sio.Commit
		for _, m := range ms {
			cs = append(cs, sio.Commit{Message: m})
		}
		return cs
	}
	for _, c := range []struct {
		since      []sio.Commit
		want, kind string
	}{
		{msgs("chore: tidy", "land work"), "1.2.4", "patch"},
		{msgs("fix: a", "feat(cli): b"), "1.3.0", "minor"},
		{msgs("feat!: drop c", "fix: a"), "2.0.0", "major"},
		{msgs("fix: a\n\nBREAKING CHANGE: the flag is gone"), "2.0.0", "major"},
	} {
		if v, kind := nextVersion("v1.2.3", c.since); v != c.want || kind != c.kind {
			t.Errorf("%v: %s %s", c.since, v, kind)
		}
	}
}

// lastTag finds the newest version tag on HEAD's history; other tags do not count.
func TestLastTag(t *testing.T) {
	log := []sio.Commit{{ID: "c3"}, {ID: "c2"}, {ID: "c1"}}
	tags := []sio.Tag{{Name: "v0.9.0", ID: "c1"}, {Name: "v1.0.0", ID: "c2"}, {Name: "nightly", ID: "c3"}, {Name: "v2.0.0", ID: "other"}}
	if last, since := lastTag(tags, log); last != "v1.0.0" || len(since) != 1 || since[0].ID != "c3" {
		t.Fatalf("%s %v", last, since)
	}
}

// Finding 3 of the wave 3 review (C32 error 2, CR-7 G4): tests that did not run (a language with no runner, a
// runner that did not start) give the warning chk-042, which stops the tag until fixed or switched off; the tag
// record then does not name a release suite for them.
func TestReleaseTestsNotRun(t *testing.T) {
	x, tree, g, p := releaseWorld(t)
	commit(t, tree, g, "src/lib.rs", "feat: add")
	a, out := release(x, "y\n")
	if a.Kind != cli.Refusal || strings.Contains(out, "Push and tag?") || !strings.HasPrefix(a.Note.Cause,
		"no tag: 1 open finding: chk-042 warning in src/lib.rs (tests not run: SE has no test runner for rust)") {
		t.Fatalf("no runner: %+v %q", a, out)
	}
	p.Missing("go")
	commit(t, tree, g, "main.go", "feat: main")
	if a, _ = release(x, "y\n"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "2 open findings") ||
		!strings.Contains(a.Note.Cause, "chk-042 warning in main.go (tests not run: go is not installed)") {
		t.Fatalf("runner missing: %+v", a)
	}
	_ = tree.Seed("se.yaml", []byte("rule.chk-042.on: false\n"))
	if _, err := g.Commit("setting", sio.Trailers{{Key: "SE-Setting", Value: "rule.chk-042.on=false"}, {Key: "SE-Reason", Value: "ran by hand"}}, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	a, out = release(x, "y\n")
	if a.Result != "tagged v0.1.0 on release; not pushed: no remote" ||
		!strings.Contains(out, "passes: all checks\ntests not run: rust, go\n") || len(a.Warnings) != 2 {
		t.Fatalf("switched off: %+v\n%q", a, out)
	}
	if o, _ := checks.Open(x); len(o.Findings) != 0 {
		t.Fatalf("open: %+v", o)
	}
}

// Finding 2 of the wave 3 review (C32, F16): a project with prose releases: the breaks of the prose rules are open
// warnings that give no tag; with none, it tags (CR-13 #829: SE's own rules).
func TestReleaseProse(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, "README.md", "We leverage it.")
	if a, _ := release(x, "y\n"); a.Kind != cli.Refusal || a.Note.Cause != "no tag: 1 open finding: chk-011 warning in "+
		"README.md:1 (SE.Words: Use the common word 'use', not 'leverage' (ASD-STE100).)" {
		t.Fatalf("break: %+v", a)
	}
	commit(t, tree, g, "README.md", "We use it.")
	if a, _ := release(x, "y\n"); a.Result != "tagged v0.1.0 on release; not pushed: no remote" {
		t.Fatalf("clean: %+v", a)
	}
}

// C32 error 3 (C43 use 2): a merge conflict between the dev and the release branch is refused before any check
// runs: no findings, no results, no tag, the release branch as it was.
func TestReleaseConflict(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	_ = g.Checkout("release")
	commit(t, tree, g, "notes/a.txt", "fix: a on release")
	_ = g.Checkout("main")
	commit(t, tree, g, "notes/a.txt", "feat: a on main")
	before, rel := tree.Snapshot(), mustLog(t, g, "release")
	a, _ := release(x, "y\n")
	if a.Kind != cli.Refusal || a.Note.Cause != "merge conflict between main and release in notes/a.txt" {
		t.Fatalf("got %+v", a)
	}
	for p := range tree.Snapshot() {
		if _, ok := before[p]; !ok {
			t.Errorf("the refused release wrote %s", p)
		}
	}
	if tags, _ := g.Tags(); len(tags) != 0 || mustLog(t, g, "release") != rel {
		t.Fatalf("tags %v", tags)
	}
}

func mustLog(t *testing.T, g *vcs.Fake, ref string) string {
	t.Helper()
	l, err := g.Log(ref)
	if err != nil {
		t.Fatal(err)
	}
	return l[0].ID
}

// Finding 8 of the wave 3 review: a finding on a file that is gone does not stop the release; it is closed.
func TestReleaseClosesGoneFindings(t *testing.T) {
	x, _, _, _ := releaseWorld(t)
	given(t, x, api.Finding{Rule: "chk-029", Path: "ch6/contracts.json", Line: 1, Severity: "error", Cause: "c", Remedy: "r"})
	if a, _ := release(x, "n\n"); a.Kind != cli.Done || a.Result != "no push, no tag" {
		t.Fatalf("got %+v", a)
	}
	if o, _ := checks.Open(x); len(o.Findings) != 0 {
		t.Fatalf("open: %+v", o)
	}
}

// Finding 1 of the wave 4 review (C32, C04, Q9): no level and no on/off in a release comes from a chat, also for
// SE's own rule chk-042.
func TestReleaseIgnoresTheChat(t *testing.T) {
	for _, set := range []string{"rule.chk-042.on false", "rule.chk-042.level info"} {
		x, tree, g, _ := releaseWorld(t)
		// the person types /se-config set in chat c1
		if a := state.Typed(x, schema(), sio.Event{Name: "se-config", Chat: "c1", Args: "set " + set}); a.Kind != cli.Done {
			t.Fatalf("%s: %+v", set, a)
		}
		x.Env["SE_CHAT"] = "c1"
		commit(t, tree, g, "x.rb", "feat: x")
		a, out := release(x, "y\n")
		if a.Kind != cli.Refusal || strings.Contains(out, "Push and tag?") || !strings.Contains(a.Note.Cause, "chk-042 warning in x.rb") {
			t.Fatalf("chat %q: %+v %q", set, a, out)
		}
	}
}

// A project whose settings do not read has no release: on the default alone it would go to the branch release, and the project may
// name another one.
//
// serves: F15
func TestNoReleaseOnSettingsThatDoNotRead(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, "notes/a.txt", "feat: a")
	_ = tree.Seed("se.yaml", []byte("release: [\n"))
	if _, err := g.Commit("setting", nil, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	was, _ := g.Head("release")
	a, out := release(x, "y\n")
	if now, _ := g.Head("release"); a.Kind != cli.Refusal || out != "" || now.ID != was.ID ||
		!strings.HasPrefix(a.Note.Cause, "cannot read the settings of the project (") {
		t.Fatalf("got %+v\n%q; release was %s, is %s", a, out, was.ID, now.ID)
	}
}

// A slip in the settings of the release stops it: the project named a branch, and the release would go to another one with no word. A rule that the
// project switched off stops none.
//
// serves: F15
func TestNoReleaseOnASettingThatSEDoesNotTake(t *testing.T) {
	const nested = "components: {se: {config: {checks: {%s}}}}\n"
	for text, key := range map[string]string{
		fmt.Sprintf(nested, "release.brunch: live"):         "release.brunch",
		fmt.Sprintf(nested, "release.branch: {valu: live}"): "release.branch.valu",
		fmt.Sprintf(nested, "release.branch: "):             "release.branch",
		fmt.Sprintf(nested, `release.branch: ""`):           "release.branch",
		fmt.Sprintf(nested, "release: {branch: live}"):      "",
		fmt.Sprintf(nested, "release: live"):                "release",
		fmt.Sprintf(nested, "branch: live"):                 "branch",
		"release.branch: live\n":                            "release.branch", // at the top a key of a module does not count
		fmt.Sprintf(nested, "rule.chk-031.on: false"):       "",
		fmt.Sprintf(nested, "release.branch: release"):      "",
	} {
		x, tree, g, _ := releaseWorld(t)
		_ = tree.Seed("se.yaml", []byte(text))
		if _, err := g.Commit("setting", nil, []string{"se.yaml"}); err != nil {
			t.Fatal(err)
		}
		a, _ := release(x, "y\n")
		if tags, _ := g.Tags(); (key != "") != (a.Kind == cli.Refusal) || (key != "") != (len(tags) == 0) || key != "" && !strings.HasPrefix(a.Note.Cause, "se.yaml sets "+key+", and SE does not take it") {
			t.Errorf("%s: %+v, tags %v", text, a, tags)
		}
	}
}

// C32 use 5 (F15, F25): a release stopped by failed suite-only tests logs them as suite-only=<ids>, which E9 reads
// for the overhaul; other failed tests are not named there.
func TestSuiteOnlyFailed(t *testing.T) {
	o := testsel.Outcome{SuiteOnly: []string{"m/a.TestE2E", "m/a.TestBig"}}
	o.Tests = []testsel.Result{{ID: "m/a.TestE2E", Result: "fail"}, {ID: "m/a.TestBig", Result: "fail"},
		{ID: "m/b.TestB", Result: "fail"}, {ID: "m/c.TestC", Result: "pass"}}
	a := refuseRelease(nil, o)
	if a.Kind != cli.Refusal || strings.Join(a.Details, " ") != "suite-only=m/a.TestE2E,m/a.TestBig" {
		t.Fatalf("%+v", a)
	}
	o.SuiteOnly = nil
	if a := refuseRelease(nil, o); len(a.Details) != 0 {
		t.Fatalf("%+v", a)
	}
}

// A suite that go stopped at its time limit has no failed test, and no release goes on with it.
func TestNoReleaseWithASuiteOverItsTime(t *testing.T) {
	o := testsel.Outcome{OverTime: []string{"the package a was stopped after 10m"}}
	if a := refuseRelease(nil, o); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, o.OverTime[0]) {
		t.Fatalf("%+v", a)
	}
}

// Finding 5 of the round 2 review (C32 use 5): after the suite ran, every refusal logs the failed suite-only tests,
// also when open findings stop the release first.
func TestSuiteOnlyFailedWithFindings(t *testing.T) {
	o := testsel.Outcome{SuiteOnly: []string{"m/a.TestE2E"}}
	o.Tests = []testsel.Result{{ID: "m/a.TestE2E", Result: "fail"}}
	open := []checks.Finding{{Rule: "chk-028", Path: "a.go", Severity: "warning", Remedy: "r"}}
	a := refuseRelease(open, o)
	if a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "no tag: 1 open finding") ||
		strings.Join(a.Details, " ") != "findings=1 suite-only=m/a.TestE2E" {
		t.Fatalf("%+v", a)
	}
	if a := refuseRelease(nil, o); a.Kind != cli.Refusal || strings.Join(a.Details, " ") != "suite-only=m/a.TestE2E" {
		t.Fatalf("%+v", a)
	}
	o.Tests[0].Result = "pass"
	if a := refuseRelease(nil, o); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
}

// The y of an agent releases nothing, also in a terminal that it made itself, with the marks of its session or without them. That of the person
// does.
//
// serves: F15.e, F64.a
func TestAnAgentReleasesNothing(t *testing.T) {
	mark := map[string]string{"CLAUDE_CODE_SESSION_ID": "s"}
	for name, c := range map[string]struct {
		own    map[string]string
		above  []sio.Running
		person bool
	}{"the marks": {mark, nil, false}, "one mark": {map[string]string{"CLAUDECODE": "1"}, nil, false}, "the marks taken away": {nil, []sio.Running{{Name: "script"}, {Name: "sh", Env: mark}}, false}, "the shell gone": {nil, []sio.Running{{Name: "script"}, {Name: "claude"}}, false}, "the person": {nil, []sio.Running{{Name: "sh"}}, true}} {
		x, tree, g, p := releaseWorld(t)
		commit(t, tree, g, "notes/a.txt", "feat: a")
		x.Env, p.Over = c.own, c.above
		a, said := release(x, "y\n")
		tags, err := g.Tags()
		if err != nil || (len(tags) == 1) != c.person || strings.Contains(said, "Push and tag?") != c.person {
			t.Errorf("%s: %+v, tags %v, asked %q; want a release: %v", name, a, tags, said, c.person)
		}
	}
}
