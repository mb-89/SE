package land

import (
	"bytes"
	"path"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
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
		OS: osdoor.NewFake("linux"), Env: map[string]string{}, Hub: testHub(t)}, tree, g, p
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
	_ = tree.Seed("se.yaml", []byte("rule.chk-035.level: {value: warning, why: slow suite, by: person}\n"))
	if _, err := g.Commit("setting", nil, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	_, _ = g.CommitEmpty("push work to dev", sio.Trailers{{Key: "SE-Push-Dev", Value: "1"}, {Key: "SE-Chat-Setting", Value: "rule.chk-029.level=off"}})
	a, out := release(x, "n\n")
	want := "0.1.0 (first release) on release: 1 push to main\nsteps not done: need, shape, red, build, acceptance; the release may not do what the need says\npasses: all checks\nproject settings off default: " +
		"rule.chk-035.level = warning (by the person: slow suite)\nchat settings: ignored, checks run " +
		"again with project settings\npushes to main under chat settings since the last tag: 1 (push 1: rule.chk-029.level=off)\n" +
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
	} else if bad := checks.ReleaseProblems(".se/releases/0.1.0.yaml", b); len(bad) > 0 { // TPL1.39 (F8.f)
		t.Fatalf("the record does not fit its template: %+v", bad)
	}
	if h, _ := g.Branch(); h != "main" {
		t.Fatalf("head %s", h)
	}
	if a, _ = release(x, "y\n"); a.Kind != cli.Refusal || a.Note.Cause != "nothing to release: no commit since v0.1.0" {
		t.Fatalf("got %+v", a)
	}
	commit(t, tree, g, "notes/a.txt", "feat: a")
	a, out = release(x, "y\n")
	if !strings.HasPrefix(out, "0.2.0 (minor) on release: 0 pushes to main\n") || a.Result != "tagged v0.2.0 on release; not pushed: no remote" ||
		len(a.Warnings) != 0 {
		t.Fatalf("got %+v\n%q", a, out)
	}
}

// F15.e: after a release on GitHub the answer gives the address of its notes; for another host it says nothing of an address.
//
// serves: F15.e
func TestReleaseGivesTheAddressOfItsNotes(t *testing.T) {
	for url, want := range map[string]string{"git@github.com:acme/pump.git": "; its notes: https://github.com/acme/pump/releases/tag/v0.1.0", "https://git.example.org/acme/pump.git": ""} {
		x, _, g, _ := releaseWorld(t)
		g.InitBare(url)
		if err := g.AddRemote("origin", url); err != nil {
			t.Fatal(err)
		}
		if err := g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		a, _ := release(x, "y\n")
		if a.Kind != cli.Done || len(a.Warnings) > 0 || !strings.HasSuffix(a.Result, "tagged v0.1.0 on release"+want) {
			t.Errorf("%s: %+v", url, a)
		}
	}
}

// openWarning opens one warning, which no check closes.
func openWarning(t *testing.T, x sio.IO) {
	t.Helper()
	if err := checks.Apply(x, []api.Finding{{Rule: "chk-031", Path: "se.yaml", Line: 1, Severity: "warning", Cause: "main point late", Remedy: "put the main point first"}}); err != nil {
		t.Fatal(err)
	}
}

// C32 error 1 (F16): an open warning gives no tag, with the finding.
func TestReleaseOpenWarning(t *testing.T) {
	x, _, g, _ := releaseWorld(t)
	openWarning(t, x)
	a, out := release(x, "y\n")
	if a.Kind != cli.Refusal || strings.Contains(out, "Push and tag?") || a.Note.Cause != "no tag: 1 open finding: chk-031 warning in se.yaml:1 (main point late)" ||
		a.Note.Remedy != "put the main point first; then se release" {
		t.Fatalf("got %+v %q", a, out)
	}
	if tags, _ := g.Tags(); len(tags) != 0 {
		t.Fatalf("tags %v", tags)
	}
}

// A release that failed once does not stop the next one: its remedy is "se release again".
func TestReleaseAfterItsOwnFailure(t *testing.T) {
	x, _, g, _ := releaseWorld(t)
	given(t, x, api.Finding{Rule: checks.FailRule, Path: "se release", Severity: "warning", Cause: "se release failed", Remedy: "run se check --all"})
	a, _ := release(x, "y\n")
	if tags, _ := g.Tags(); a.Kind != cli.Done || len(tags) != 1 {
		t.Errorf("got %+v, tags %v", a, tags)
	}
}

// An open information stops no release.
func TestReleaseWithAnInformation(t *testing.T) {
	x, _, _, _ := releaseWorld(t)
	if err := checks.Apply(x, []api.Finding{{Rule: "chk-031", Path: "se.yaml", Line: 1, Severity: "info", Cause: "main point late", Remedy: "put the main point first"}}); err != nil {
		t.Fatal(err)
	}
	if a, out := release(x, "y\n"); a.Kind != cli.Done || !strings.Contains(out, "passes: all checks") {
		t.Errorf("got %+v %q", a, out)
	}
}

// Q9: a rule a chat switched off still finds its breach at release; a release from a work branch releases the dev
// branch and comes back to the work branch.
func TestReleaseChecksWithProjectSettings(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-029.level: \"off\"\n"))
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
	_ = tree.Seed("se.yaml", []byte("rule.chk-042.level: \"off\"\n"))
	if _, err := g.Commit("setting", nil, []string{"se.yaml"}); err != nil {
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

// A warning of another part of SE stops a release too, such as a key of se.yaml that no part knows: the project meant something by it. One on this
// machine, or on a file that the release does not hold, stops none.
//
// serves: F15.e
func TestTheFindingsOfEachPartStopARelease(t *testing.T) {
	for _, c := range []struct {
		path, severity string
		stops          bool
	}{{"se.yaml", "warning", true}, {"se.yaml", "info", false}, {"", "error", false}, {"not/there.md", "error", false}} {
		x, tree, g, _ := releaseWorld(t)
		commit(t, tree, g, "notes/a.txt", "feat: a")
		p, err := x.Hub.Port("settings")
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Write("findings/settings", &msg.Finding{Type: "finding", V: 1, ID: "cfg-001@se.yaml#release.brunch", Rule: "cfg-001", Severity: c.severity, Path: c.path,
			Cause: "se.yaml sets release.brunch, which no element registers", Expectation: "a key that SE knows", Remedy: "use release.branch", Link: "se help cfg-001"}); err != nil {
			t.Fatal(err)
		}
		a, out := release(x, "y\n")
		tags, _ := g.Tags()
		if c.stops != (len(tags) == 0) || c.stops != strings.Contains(a.Note.Cause+out, "release.brunch") {
			t.Errorf("%+v: %+v, tags %v\n%s", c, a, tags, out)
		}
	}
}

// Finding 1 of the wave 4 review (C32, C04, Q9): no level and no on/off in a release comes from a chat, also for
// SE's own rule chk-042.
func TestReleaseIgnoresTheChat(t *testing.T) {
	for _, set := range []string{"rule.chk-042.level: \"off\"\n", "rule.chk-042.level: info\n"} {
		x, tree, g, _ := releaseWorld(t)
		_ = tree.Seed(".se/sessions/c1.yaml", []byte(set)) // as /se:cfg set leaves it
		x.Env["SE_CHAT"] = "c1"
		commit(t, tree, g, "x.rb", "feat: x")
		a, out := release(x, "y\n")
		if a.Kind != cli.Refusal || strings.Contains(out, "Push and tag?") || !strings.Contains(a.Note.Cause, "chk-042 warning in x.rb") {
			t.Fatalf("chat %q: %+v %q", set, a, out)
		}
	}
}

// C32 use 5 (F15, F25): a release stopped by failed suite-only tests logs them as suite-only=<ids>, which E9 reads
// for the overhaul; other failed tests are not named there.
func TestSuiteOnlyFailed(t *testing.T) {
	o := testsel.Outcome{SuiteOnly: []string{"m/a.TestE2E", "m/a.TestBig"}}
	o.Tests = []testsel.Result{{ID: "m/a.TestE2E", Result: "fail"}, {ID: "m/a.TestBig", Result: "fail"},
		{ID: "m/b.TestB", Result: "fail"}, {ID: "m/c.TestC", Result: "pass"}}
	a := refuseRelease(nil, ran{Outcome: o})
	if a.Kind != cli.Refusal || strings.Join(a.Details, " ") != "suite-only=m/a.TestE2E,m/a.TestBig" {
		t.Fatalf("%+v", a)
	}
	o.SuiteOnly = nil
	if a := refuseRelease(nil, ran{Outcome: o}); len(a.Details) != 0 {
		t.Fatalf("%+v", a)
	}
}

// A suite that go stopped at its time limit has no failed test, and no release goes on with it.
func TestNoReleaseWithASuiteOverItsTime(t *testing.T) {
	o := testsel.Outcome{OverTime: []string{"the package a was stopped after 10m"}}
	if a := refuseRelease(nil, ran{Outcome: o}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, o.OverTime[0]) {
		t.Fatalf("%+v", a)
	}
}

// Finding 5 of the round 2 review (C32 use 5): after the suite ran, every refusal logs the failed suite-only tests,
// also when open findings stop the release first.
func TestSuiteOnlyFailedWithFindings(t *testing.T) {
	o := testsel.Outcome{SuiteOnly: []string{"m/a.TestE2E"}}
	o.Tests = []testsel.Result{{ID: "m/a.TestE2E", Result: "fail"}}
	open := []checks.Finding{{Rule: "chk-028", Path: "a.go", Severity: "warning", Remedy: "r"}}
	a := refuseRelease(open, ran{Outcome: o})
	if a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "no tag: 1 open finding") ||
		strings.Join(a.Details, " ") != "findings=1 suite-only=m/a.TestE2E" {
		t.Fatalf("%+v", a)
	}
	if a := refuseRelease(nil, ran{Outcome: o}); a.Kind != cli.Refusal || strings.Join(a.Details, " ") != "suite-only=m/a.TestE2E" {
		t.Fatalf("%+v", a)
	}
	o.Tests[0].Result = "pass"
	if a := refuseRelease(nil, ran{Outcome: o}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
}

// F54.d (WQ4.4): se release refuses a private term in a commit, and pushes no branch and no tag then.
func TestSeededWorkRefusedByRelease(t *testing.T) {
	for _, message := range []string{"feat: a", "feat: as Jane Roe said"} {
		x, tree, g, _ := releaseWorld(t)
		_ = tree.Seed(".se/private.local", []byte("Jane Roe\n"))
		const far = "git@github.com:o/r.git"
		bare := g.InitBare(far)
		if err := g.AddRemote("origin", far); err != nil {
			t.Fatal(err)
		}
		for _, b := range []string{"main", "release"} {
			if err := g.Push("origin", b); err != nil {
				t.Fatal(err)
			}
		}
		before := bare.Refs["release"]
		commit(t, tree, g, "notes/a.txt", message)
		a, _ := release(x, "y\n")
		clean := message == "feat: a"
		if (a.Kind == cli.Done) != clean || (bare.Refs["release"] != before) != clean || (len(bare.Tags) > 0) != clean {
			t.Errorf("%q: %+v, the remote at %s with the tags %v", message, a, bare.Refs["release"], bare.Tags)
		}
		if tags, _ := g.Tags(); !clean && (len(tags) > 0 || strings.Contains(a.Note.Cause, "Roe") || !strings.HasSuffix(a.Note.Remedy, "then se release")) {
			t.Errorf("%q: tags %v, %+v", message, tags, a.Note)
		}
	}
}

// TPL1.39 (F44.d): a record that its template does not allow is refused with its cause and a remedy.
func TestReleaseStopsOnAWrongRecord(t *testing.T) {
	if p, b, wrong := checkedRecord("0.1.0", "release", []string{"passes: all checks"}); wrong != nil || p != ".se/releases/0.1.0.yaml" || len(b) == 0 {
		t.Fatalf("a right record: %s %+v", p, wrong)
	}
	_, _, wrong := checkedRecord("0.1.0", "release", []string{"passes: all checks", ""})
	if wrong == nil || wrong.Kind != cli.Refusal || !strings.Contains(wrong.Note.Cause, "/report/1") || wrong.Note.Remedy == "" {
		t.Fatalf("got %+v", wrong)
	}
}
