// se:template se/go-package 1.0.0

package delivery_test

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"se/components/delivery"
	publiccheck "se/components/public-check"
)

const workBranch = "feature/worker"

// Landing needs a passing suite and public check recorded on exactly the tree:
// `accept`, the step CI's check job runs after the suite,
// names each verdict a tree misses, and says when it carries all.
func TestAcceptNamesWhatATreeMissesAndSaysWhenItCarriesAll(t *testing.T) {
	f := newFixture(t, "")
	head := f.commit(map[string]string{"work.txt": "work"}, "Change work.txt")
	code, _, errs := f.run("accept", "--worktree", f.root)
	if code != 1 {
		t.Fatalf("accept of a tree without verdicts exits %d", code)
	}
	for _, want := range []string{"error: Not accepted: HEAD's tree is not acceptable on the integration branch main",
		"suite: no verdict is recorded for commit " + head[:12], "public-check: no verdict is recorded"} {
		if !strings.Contains(errs, want) {
			t.Fatalf("accept says\n%s\nwithout %q", errs, want)
		}
	}
	f.accepted(head)
	code, out, _ := f.run("accept", "--worktree", f.root)
	if code != 0 || out != "Accepted: HEAD carries the verdicts the integration branch main needs\n" {
		t.Fatalf("accept of an accepted tree exits %d: %q", code, out)
	}
}

// `accept --run`, as deliver runs it after merging main: the suite runs where its verdict is
// missing, and not again once it passed on exactly that tree.
func TestAcceptRunRunsOnlyTheChecksTheTreeMisses(t *testing.T) {
	f := newFixture(t, "")
	head := f.commit(map[string]string{"work.txt": "work"}, "Change work.txt")
	f.record(delivery.PublicCheckVerdict, head, true)
	f.runs.on(seScript("work_tickets.py", "suite"), func(p delivery.Program) delivery.Done {
		f.record(delivery.SuiteVerdict, "HEAD", true)
		return answered("Suite: 1 passed\n")
	})
	for round := 1; round <= 2; round++ {
		code, out, errs := f.run("accept", "--run", "--worktree", f.root)
		if code != 0 || !strings.Contains(out, "Accepted: HEAD") {
			t.Fatalf("round %d: accept --run exits %d: %s%s", round, code, out, errs)
		}
	}
	if suites := f.runs.ran(seScript("work_tickets.py", "suite")); len(suites) != 1 {
		t.Fatalf("the suite ran %d times, want once", len(suites))
	} else if got := suites[0].Argv[len(suites[0].Argv)-3:]; strings.Join(got, " ") != "suite --worktree "+f.root {
		t.Fatalf("the suite ran as %v", suites[0].Argv)
	}
	if code, _, errs := f.run("accept", "--run", "--rev", "HEAD~1", "--worktree", f.root); code != 1 || !strings.Contains(errs, "--run runs the checks on the checkout, so it judges HEAD") {
		t.Fatalf("accept --run of another commit exits %d: %s", code, errs)
	}
}

// `accept --run` runs the public check it misses as `se public-check --rev HEAD` does, in this
// process, on the checkout with SE's root naming its verdict, and not again once it passed on
// exactly that tree.
func TestAcceptRunRunsTheMissingPublicCheckInProcess(t *testing.T) {
	f := newFixture(t, "")
	head := f.commit(map[string]string{"work.txt": "work"}, "Change work.txt")
	f.record(delivery.SuiteVerdict, head, true)
	t.Setenv("SE_ROOT", "/se")
	var ran []publiccheck.Options
	t.Cleanup(delivery.CheckPublic(func(o *publiccheck.Options, out io.Writer) int {
		ran = append(ran, *o)
		f.record(delivery.PublicCheckVerdict, o.Rev, true)
		_, _ = io.WriteString(out, "public-check: passed\n")
		return 0
	}))
	for round := 1; round <= 2; round++ {
		code, out, errs := f.run("accept", "--run", "--worktree", f.root)
		if code != 0 || !strings.Contains(out, "Accepted: HEAD") {
			t.Fatalf("round %d: accept --run exits %d: %s%s", round, code, out, errs)
		}
	}
	if want := []publiccheck.Options{{Repo: f.root, SE: "/se", Rev: head}}; !reflect.DeepEqual(ran, want) {
		t.Fatalf("the public check ran as %+v, want %+v", ran, want)
	}
}

func verified(f *fixture, ref string) (int, string, string) {
	return f.run("verified", ref, "HEAD", "--worktree", f.root)
}

// The hook's guard (`verified`), which push runs too, needs a passing public check on exactly the
// tree pushed: none, a failure and one on another tree are refused, naming the check and the
// remedy; without the public check (`project.public_check = false`) the suite decides a landing.
func TestTheGuardNeedsAPassingPublicCheckOnTheTree(t *testing.T) {
	for _, c := range []struct {
		name   string
		check  func(f *fixture, head string)
		passes bool
	}{
		{"none", func(*fixture, string) {}, false},
		{"failed", func(f *fixture, head string) { f.record(delivery.PublicCheckVerdict, head, false) }, false},
		{"other tree", func(f *fixture, head string) { f.record(delivery.PublicCheckVerdict, "HEAD~1", true) }, false},
		{"passed", func(f *fixture, head string) { f.record(delivery.PublicCheckVerdict, head, true) }, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, "")
			head := f.commit(map[string]string{"work.txt": "work"}, "Change work.txt")
			f.record(delivery.SuiteVerdict, head, true)
			c.check(f, head)
			code, out, errs := verified(f, "refs/heads/main")
			if c.passes {
				if code != 0 || out != "Verified: HEAD carries the verdicts the integration branch needs\n" {
					t.Fatalf("verified exits %d: %s%s", code, out, errs)
				}
				return
			}
			if code != 1 || !strings.Contains(errs, "public-check: ") || !strings.Contains(errs, "commit "+head[:12]) ||
				!strings.Contains(errs, "se public-check --repo <checkout> --rev") {
				t.Fatalf("verified exits %d: %s", code, errs)
			}
		})
	}
	f := newFixture(t, identityToml+"public_check = false\n")
	f.record(delivery.SuiteVerdict, f.commit(map[string]string{"work.txt": "work"}, "Change"), true)
	for _, ref := range []string{"refs/heads/main", "refs/heads/topic"} {
		if code, _, errs := verified(f, ref); code != 0 {
			t.Fatalf("without the public check a push to %s exits %d: %s", ref, code, errs)
		}
	}
}

// delivered is the work branch, delivered at its tip as deliver records it: its tip.
func delivered(f *fixture) string {
	f.git("checkout", "-b", workBranch)
	tip := f.commit(map[string]string{"fix.txt": "fix"}, "Fix")
	f.accepted(tip)
	if _, err := delivery.RecordDelivered(filepath.Join(f.root, ".se", "work"), workBranch, tip); err != nil {
		f.t.Fatal(err)
	}
	return tip
}

// A push of the delivered work branch at another commit makes the delivery stale: the guard says so
// and lets it through; a push before any delivery, of the delivered tip or of another branch names
// no late push.
func TestALatePushNamesTheStaleDeliveryAndGoesThrough(t *testing.T) {
	f := newFixture(t, "")
	f.git("checkout", "-b", workBranch)
	f.accepted(f.commit(map[string]string{"fix.txt": "fix"}, "Fix"))
	if code, out, errs := verified(f, "refs/heads/"+workBranch); code != 0 || strings.Contains(out+errs, "late push") {
		t.Fatalf("a push before any delivery exits %d: %s%s", code, out, errs)
	}

	f = newFixture(t, "")
	tip := delivered(f)
	if code, out, errs := verified(f, "refs/heads/"+workBranch); code != 0 || strings.Contains(out+errs, "late push") {
		t.Fatalf("a push of the delivered tip exits %d: %s%s", code, out, errs)
	}
	later := f.commit(map[string]string{"late.txt": "late"}, "Late")
	f.accepted(later)
	if code, out, errs := verified(f, "refs/heads/other"); code != 0 || strings.Contains(out+errs, "late push") {
		t.Fatalf("a push of another branch exits %d: %s%s", code, out, errs)
	}
	code, _, errs := verified(f, "refs/heads/"+workBranch)
	want := fmt.Sprintf("warning: late push: %s was delivered at %s and this push moves it to %s: the delivery is now stale and the integrator will refuse it; run work_tickets.py deliver again after this push\n",
		workBranch, tip[:12], later[:12])
	if code != 0 || errs != want {
		t.Fatalf("a late push exits %d and says\n%q\nwant\n%q", code, errs, want)
	}
}

// With se.toml [deliver] late_push = "refuse" a push after the delivery is refused, naming the way
// past; a setting that is neither warn nor refuse is refused, naming the values.
func TestWithTheSettingOnALatePushIsRefused(t *testing.T) {
	f := newFixture(t, identityToml+"[deliver]\nlate_push = \"refuse\"\n")
	tip := delivered(f)
	f.accepted(f.commit(map[string]string{"late.txt": "late"}, "Late"))
	code, _, errs := verified(f, "refs/heads/"+workBranch)
	if code != 1 || !strings.Contains(errs, "error: late push: "+workBranch+" was delivered at "+tip[:12]) ||
		!strings.Contains(errs, "work_tickets.py push --redeliver") {
		t.Fatalf("a refused late push exits %d: %s", code, errs)
	}
	for _, value := range []string{`"loud"`, "true"} {
		f := newFixture(t, identityToml+"[deliver]\nlate_push = "+value+"\n")
		if code, _, errs := verified(f, "refs/heads/"+workBranch); code != 1 || !strings.Contains(errs, "deliver.late_push must be one of warn, refuse") {
			t.Fatalf("late_push = %s exits %d: %s", value, code, errs)
		}
	}
}

// The record: a record replaced is the one restored; restoring none removes it.
func TestARecordedTipIsReplacedAndRestored(t *testing.T) {
	dir := t.TempDir()
	if before, err := delivery.RecordDelivered(dir, "b", "one"); before != nil || err != nil {
		t.Fatalf("a first record replaced %v (%v)", before, err)
	}
	before, _ := delivery.RecordDelivered(dir, "b", "two")
	if *before != (delivery.Delivered{Branch: "b", Tip: "one"}) || *delivery.LoadDelivered(dir) != (delivery.Delivered{Branch: "b", Tip: "two"}) {
		t.Fatalf("the record holds %v after replacing %v", delivery.LoadDelivered(dir), before)
	}
	_ = delivery.RestoreDelivered(dir, before)
	if got := delivery.LoadDelivered(dir); got == nil || got.Tip != "one" {
		t.Fatalf("the restored record is %v", got)
	}
	_ = delivery.RestoreDelivered(dir, nil)
	if got := delivery.LoadDelivered(dir); got != nil {
		t.Fatalf("restoring none leaves %v", got)
	}
}

// A claim pushes the issue's branch at a commit origin's main already holds: the guard passes it
// without a verdict, as it publishes no commit of its own; a commit of the branch's own still needs
// a passing public check.
func TestTheGuardLetsAClaimsBranchThroughAndNothingWithACommitOfItsOwn(t *testing.T) {
	f := newFixture(t, "")
	f.git("fetch", "-q", "origin")
	mainTip := f.git("rev-parse", "origin/main")
	code, out, _ := f.run("verified", "refs/heads/"+workBranch, mainTip, "--worktree", f.root)
	if code != 0 || !strings.Contains(out, "a claim's branch publishing no commit of its own") {
		t.Fatalf("a claim's push exits %d: %s", code, out)
	}
	own := f.commit(map[string]string{"own.txt": "own"}, "Own")
	if code, _, errs := f.run("verified", "refs/heads/"+workBranch, own, "--worktree", f.root); code != 1 || !strings.Contains(errs, "public-check: no verdict is recorded") {
		t.Fatalf("a commit of the branch's own exits %d: %s", code, errs)
	}
	f.record(delivery.PublicCheckVerdict, own, true)
	if code, _, errs := f.run("verified", "refs/heads/"+workBranch, own, "--worktree", f.root); code != 0 {
		t.Fatalf("the checked work branch needs no suite to publish: %d %s", code, errs)
	}
}

// Landing without CI (docs/tests.md "Landing without CI"): where se.toml on the pushed commit's
// parent sets [tests] ci = false, the integrator's commit status stands in for missing local
// verdicts. The guard reads the statuses of the commit and of each pull request head that landed it
// through gh, and ci_trust.py acceptss them, in that order.
func TestWithoutCITheGuardAsksCiTrustOfTheStatusesOfEachHead(t *testing.T) {
	f := newFixture(t, "")
	f.git("config", "remote.origin.url", "https://git.example/o/origin.git")
	f.commit(map[string]string{"se.toml": identityToml + "[tests]\nci = false\n"}, "Setting")
	head := f.commit(map[string]string{"later.txt": "later"}, "Later")
	landing := "ab" + strings.Repeat("c", 38)
	f.signedIn()
	f.runs.on(gh("api"), func(p delivery.Program) delivery.Done {
		switch apiPath(p) {
		case "repos/" + "o/origin/commits/" + head + "/pulls":
			return answered(`[{"merged_at": "2026-11-29T00:00:00Z", "head": {"sha": "` + landing + `"}}]`)
		case "repos/o/origin/commits/" + head + "/statuses?per_page=100":
			return answered(`[{"id": 1, "context": "ci/other"}]`)
		case "repos/o/origin/commits/" + landing + "/statuses?per_page=100":
			return answered(`[{"id": 2, "context": "se integrator verdict"}]`)
		}
		return delivery.Done{Code: 1, Stderr: "no such path " + apiPath(p)}
	})
	var asked string
	f.runs.on(seScript("ci_trust.py", "accepts"), func(p delivery.Program) delivery.Done {
		asked = strings.Join(p.Argv[len(p.Argv)-7:], " ") + " < " + string(p.Stdin)
		return answered(`{"accepted": true, "why": "the integrator alice's status se integrator verdict: tree x passed with suite y (on ` + landing[:12] + `)"}`)
	})
	code, out, errs := verified(f, "refs/heads/main")
	if code != 0 || out != "Verified: HEAD carries the integrator alice's status se integrator verdict: tree x passed with suite y (on "+landing[:12]+")\n" {
		t.Fatalf("verified without CI exits %d: %s%s", code, out, errs)
	}
	var heads map[string][]map[string]any
	stdin := asked[strings.Index(asked, "< ")+2:]
	if err := json.Unmarshal([]byte(stdin), &heads); err != nil || len(heads) != 2 || !strings.HasPrefix(stdin, `{"`+head+`"`) {
		t.Fatalf("ci_trust.py accepts was asked %s (%v)", asked, err)
	}
	if want := "accepts --worktree " + f.root + " --commit " + head + " --owner o"; !strings.HasPrefix(asked, want) {
		t.Fatalf("ci_trust.py was run as %q, want %q", asked, want)
	}

	f.runs.on(seScript("ci_trust.py", "accepts"), func(delivery.Program) delivery.Done {
		return answered(`{"accepted": false, "why": "no accepted status se integrator verdict: ` + head[:12] + `: no status se integrator verdict"}`)
	})
	code, _, errs = verified(f, "refs/heads/main")
	if code != 1 || !strings.Contains(errs, "Refusing to push HEAD") || !strings.Contains(errs, "suite: no verdict is recorded") ||
		!strings.Contains(errs, "  no accepted status se integrator verdict: "+head[:12]+": no status se integrator verdict") {
		t.Fatalf("a refused status exits %d: %s", code, errs)
	}
}

// With CI the guard reads no status and refuses as before; nor can a pushed commit turn CI off for
// itself, as the setting is read from its parent.
// This session's recorded CI probe (scripts/ci_trust.py `PROBE_RECORD`) that found no runner lands
// the integration branch without CI too, as `[tests] ci = false` does: the guard then reads the
// integrator's status. A record of another session, one where CI runs or one that decided nothing
// leaves CI's check, and a malformed `[tests]` setting reads no record: the local verdicts decide.
func TestASessionsProbeWithoutCILetsTheGuardReadTheIntegratorsStatus(t *testing.T) {
	for name, c := range map[string]struct {
		record, setting string
		reads           bool
	}{
		"no runner":        {`{"ci": false, "session": "s1"}`, "", true},
		"no runner, ci on": {`{"ci": false, "session": "s1"}`, "[tests]\nci = true\n", true},
		"cloud CI":         {`{"ci": true, "session": "s1"}`, "", false},
		"nothing decided":  {`{"ci": null, "session": "s1"}`, "", false},
		"another session":  {`{"ci": false, "session": "s0"}`, "", false},
		"malformed":        {`{"ci": false, "session": "s1"}`, "[tests]\nci = \"no\"\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, "")
			if c.setting != "" {
				f.commit(map[string]string{"se.toml": identityToml + c.setting}, "Setting")
			}
			f.commit(map[string]string{"later.txt": "later"}, "Later")
			t.Setenv("SE_SESSION", "s1")
			write(t, filepath.Join(f.root, ".se", ".runtime", "ci-probe.json"), c.record+"\n")
			code, _, errs := verified(f, "refs/heads/main")
			reads := strings.Contains(errs, "the integrator's status se integrator verdict could not be read")
			if code != 1 || !strings.Contains(errs, "Refusing to push HEAD") || reads != c.reads {
				t.Fatalf("verified exits %d, reading the status %v (want %v): %s", code, reads, c.reads, errs)
			}
		})
	}
}

func TestWithCITheGuardReadsNoStatus(t *testing.T) {
	for name, setting := range map[string]func(f *fixture){
		"ci on": func(f *fixture) { f.commit(map[string]string{"later.txt": "later"}, "Later") },
		"ci off with it": func(f *fixture) {
			f.commit(map[string]string{"se.toml": identityToml + "[tests]\nci = false\n"}, "Setting")
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, "")
			setting(f)
			code, _, errs := verified(f, "refs/heads/main")
			if code != 1 || !strings.Contains(errs, "Refusing to push HEAD: its tree is not acceptable on the integration branch main") ||
				strings.Contains(errs, "se integrator verdict") {
				t.Fatalf("verified exits %d: %s", code, errs)
			}
			if calls := f.runs.ran(func(delivery.Program) bool { return true }); len(calls) != 0 {
				t.Fatalf("the guard ran %v", calls[0].Argv)
			}
		})
	}
}

// `accept --json` lists each verdict a tree misses, none where it is accepted, exit code 0: the
// answer integrate's and release's checks read.
func TestAcceptJSONListsWhatATreeMissesAndNothingOnceAccepted(t *testing.T) {
	f := newFixture(t, "")
	head := f.commit(map[string]string{"work.txt": "work"}, "Change work.txt")
	code, out, errs := f.run("accept", "--json", "--rev", head, "--worktree", f.root)
	var answer struct{ Refusals []string }
	if code != 0 || json.Unmarshal([]byte(out), &answer) != nil || len(answer.Refusals) != 2 ||
		!strings.HasPrefix(answer.Refusals[0], "suite: no verdict is recorded for commit "+head[:12]) {
		t.Fatalf("accept --json of an unchecked tree exits %d: %q%s", code, out, errs)
	}
	f.accepted(head)
	if code, out, _ := f.run("accept", "--json", "--rev", head, "--worktree", f.root); code != 0 || out != `{"refusals":[]}`+"\n" {
		t.Fatalf("accept --json of an accepted tree exits %d: %q", code, out)
	}
}

// `guard-push` refuses a push whose tree misses a verdict, naming it, and lets an accepted one
// through; with --integration, a landing without CI asks the integrator's status (verified.go).
func TestGuardPushRefusesAnUnacceptedTreeAndLetsAnAcceptedOneThrough(t *testing.T) {
	f := newFixture(t, "")
	head := f.commit(map[string]string{"work.txt": "work"}, "Change work.txt")
	code, _, errs := f.run("guard-push", "--worktree", f.root, head)
	if code != 1 || !strings.Contains(errs, "Refusing to push "+head) || !strings.Contains(errs, "suite: no verdict is recorded") {
		t.Fatalf("an unaccepted push exits %d: %s", code, errs)
	}

	f.accepted(head)
	for _, args := range [][]string{{"guard-push", "--worktree", f.root, head}, {"guard-push", "--integration", "--worktree", f.root, head}} {
		if code, out, errs := f.run(args...); code != 0 || out != "" {
			t.Fatalf("%v exits %d: %q%s", args, code, out, errs)
		}
	}
	if code, _, _ := f.run("guard-push", "--worktree", f.root); code != 2 {
		t.Fatalf("guard-push without a commit exits %d, want the usage error's 2", code)
	}
}

func TestPublicationNeedsPublicCheckButLandingNeedsSuite(t *testing.T) {
	f := newFixture(t, "")
	head := f.commit(map[string]string{"work.txt": "work"}, "Change work.txt")
	if code, _, errs := f.run("guard-push", "--publication", "--worktree", f.root, head); code != 1 || !strings.Contains(errs, "public-check: no verdict") {
		t.Fatalf("publication without public check exits %d: %s", code, errs)
	}
	f.record(delivery.PublicCheckVerdict, head, true)
	if code, _, errs := f.run("guard-push", "--publication", "--worktree", f.root, head); code != 0 {
		t.Fatalf("publication without suite exits %d: %s", code, errs)
	}
	for _, args := range [][]string{
		{"guard-push", "--worktree", f.root, head},
		{"accept", "--worktree", f.root},
		{"verified", "refs/heads/land/topic", head, "--worktree", f.root},
	} {
		if code, _, errs := f.run(args...); code != 1 || !strings.Contains(errs, "suite: no verdict") || !strings.Contains(errs, "docs/tests.md") {
			t.Fatalf("%v exits %d: %s", args, code, errs)
		}
	}
}

// `delivered-tip` records a branch's delivered tip, printing the record it replaced (null for
// none), and `--restore` puts that record back, removing the file where there was none.
func TestDeliveredTipRecordsAndRestores(t *testing.T) {
	root := t.TempDir()
	code, out, errs := run(t, "delivered-tip", "--worktree", root, "--branch", "topic", "--tip", "abc")
	if code != 0 || out != "null\n" {
		t.Fatalf("the first record exits %d: %q%s", code, out, errs)
	}
	code, out, _ = run(t, "delivered-tip", "--worktree", root, "--branch", "topic", "--tip", "def")
	if code != 0 || out != `{"branch":"topic","tip":"abc"}`+"\n" {
		t.Fatalf("the second record exits %d: %q", code, out)
	}
	work := filepath.Join(root, ".se", "work")
	if got := delivery.LoadDelivered(work); got == nil || got.Tip != "def" {
		t.Fatalf("the record holds %+v", got)
	}
	if code, _, errs := run(t, "delivered-tip", "--worktree", root, "--restore", strings.TrimSpace(out)); code != 0 || delivery.LoadDelivered(work).Tip != "abc" {
		t.Fatalf("a restore exits %d: %s", code, errs)
	}
	if code, _, _ := run(t, "delivered-tip", "--worktree", root, "--restore", "null"); code != 0 || delivery.LoadDelivered(work) != nil {
		t.Fatalf("restoring none leaves %+v", delivery.LoadDelivered(work))
	}
}

// tests/test_suite_resolved.py's test_a_changed_resolved_version_on_the_same_tree_finds_no_verdict,
// the Go half (main's no-committed-lock-files): the suite's verdict is keyed by the versions the
// local caches se.lock and uv.lock resolved beside the tree, by the digest verdicts.py `key`
// writes, so a dependency that moved on the same tree finds no verdict; the public check's is the
// tree's alone.
func TestASuiteVerdictIsKeyedByTheVersionsTheLocalCachesResolve(t *testing.T) {
	// The digests verdicts.py `key` gives the same versions (json.dumps(resolved, sort_keys=True)).
	for want, resolved := range map[string]map[string]string{
		"t-9d49cadd203a6327": {"python pytest": "9.2.0", "component lib": "1.3.0"},
		"t-0f74818e943a0bbe": {"python café": "1.0"},
		"t":                  nil,
	} {
		if got := delivery.VerdictKey("t", resolved); got != want {
			t.Fatalf("the key of %v is %q, not verdicts.py's %q", resolved, got, want)
		}
	}
	f := newFixture(t, "")
	head := f.commit(map[string]string{"work.txt": "work"}, "Change work.txt")
	caches := func(pytest string) {
		write(t, filepath.Join(f.root, "uv.lock"), "version = 1\n\n[[package]]\nname = \"pytest\"\nversion = \""+pytest+"\"\n")
		write(t, filepath.Join(f.root, "se.lock"), "[components.lib]\nversion = \"1.3.0\"\nref = \""+strings.Repeat("a", 40)+"\"\n")
	}
	caches("9.2.0")
	resolved, err := delivery.ResolvedVersions(f.root)
	if err != nil || len(resolved) != 2 || resolved["component lib"] != "1.3.0" || resolved["python pytest"] != "9.2.0" {
		t.Fatalf("resolved %v (%v)", resolved, err)
	}
	tree := f.git("rev-parse", head+"^{tree}")
	data, _ := json.Marshal(map[string]any{"check": "suite", "passed": true, "commit": head, "resolved": resolved})
	write(t, filepath.Join(f.checkout.gitDir, "se-verdicts", "suite", delivery.VerdictKey(tree, resolved)+".json"), string(data)+"\n")
	f.record(delivery.PublicCheckVerdict, head, true)
	if code, out, errs := f.run("accept", "--worktree", f.root); code != 0 {
		t.Fatalf("accept of the tree with its versions' verdict exits %d: %s%s", code, out, errs)
	}
	caches("9.3.0")
	code, _, errs := f.run("accept", "--worktree", f.root)
	if code != 1 || !strings.Contains(errs, "suite: no verdict is recorded for commit "+head[:12]) ||
		!strings.Contains(errs, "with the versions the local caches resolve now") || strings.Contains(errs, "public-check:") {
		t.Fatalf("accept after a dependency moved exits %d: %s", code, errs)
	}
	write(t, filepath.Join(f.root, "uv.lock"), "not = toml = at all\n")
	if code, _, errs := f.run("accept", "--worktree", f.root); code != 1 || !strings.Contains(errs, "uv.lock: unreadable") {
		t.Fatalf("an unreadable cache exits %d: %s", code, errs)
	}
}
