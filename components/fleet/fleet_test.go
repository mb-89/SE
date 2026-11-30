package fleet_test

import (
	"testing"
	"time"

	"kern/v4/components/github"
	"kern/v4/kerntest"
	"se/components/fleet"
)

func issue(n int, title string, labels ...any) github.Snapshot {
	return github.Snapshot{Repo: "alice/demo", Number: n, Via: github.Relay,
		Data: map[string]any{"number": float64(n), "title": title, "state": "open", "labels": labels}}
}

// Against the fake core, the derivation reads the GitHub families whole and
// the lease from its config: nothing read is no verdict, in-progress work
// with a quiet branch is a finding, and the output says how much it read.
func TestTheFleetDerivesFromTheNamesAlone(t *testing.T) {
	nine := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
	fleet.Now = func() time.Time { return nine }
	f, err := kerntest.New(fleet.Component)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Derive("findings"); err != nil {
		t.Fatal(err)
	}
	v, _ := f.Out("findings")
	if got := v.V.(fleet.Findings); got.Healthy || got.Complete || got.Issues != 0 || len(got.Findings) != 0 {
		t.Fatalf("with nothing read the findings are %+v, and want no verdict over 0 issues", got)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(f.Seed("issues", map[string]github.Snapshot{"alice.demo.4": issue(4, "feat/x", "in-progress")}))
	must(f.Seed("branches", map[string]time.Time{"feat/x": nine.Add(-2 * time.Hour)}))
	must(f.Config("lease-hours", 1.5))
	must(f.Derive("findings"))
	v, _ = f.Out("findings")
	got := v.V.(fleet.Findings)
	if got.Healthy || len(got.Findings) != 1 || got.Findings[0].Kind != "quiet branch" ||
		got.Findings[0].What != "no push to feat/x for 2 hours, over the lease of 1.5" || !got.At.Equal(nine) {
		t.Fatalf("the findings are %+v, and want #4's quiet branch over the lease of 1.5", got)
	}
}

func TestBlockersReadTheBodyAndTheRoutedSection(t *testing.T) {
	body := "## Blocked by\n\n#3, a/#4, x#5, #6b <!-- #7 -->\n\n## Routing\n\n### Blocked by\n\n- #8\n"
	if got := fleet.Blockers(body); len(got) != 2 || got[0] != 3 || got[1] != 8 {
		t.Fatalf("the blockers are %v, and want [3 8]", got)
	}
}

// A partial view is not a verdict: single snapshots without the open lists
// are not healthy, and say how much was seen and since when; the open issue
// and pull-request lists, each read whole, make the same fleet healthy.
func TestOnlyACompleteReadOfTheOpenListsIsHealthy(t *testing.T) {
	nine := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
	fleet.Now = func() time.Time { return nine }
	f, err := kerntest.New(fleet.Component)
	if err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	seen := issue(4, "feat/x")
	seen.Read = nine.Add(-30 * time.Minute)
	must(f.Seed("issues", map[string]github.Snapshot{"alice.demo.4": seen}))
	must(f.Config("repository", "demo"))
	must(f.Derive("findings"))
	v, _ := f.Out("findings")
	if got := v.V.(fleet.Findings); got.Healthy || got.Complete || got.Issues != 1 || !got.Since.Equal(seen.Read) {
		t.Fatalf("on one issue read the findings are %+v, and want no verdict over 1 issue since %s", got, seen.Read)
	}
	// A labelled list, or another repository's, is no read of the open fleet.
	list := func(repo string, at time.Time, labels ...string) github.List {
		return github.List{Repo: repo, State: "open", Labels: labels, Read: at, Via: github.Relay, Data: []any{}}
	}
	must(f.Seed("issue-lists", map[string]github.List{"alice.demo.open.work": list("alice/demo", nine, "work"),
		"bob.other.open": list("bob/other", nine)}))
	must(f.Seed("pull-lists", map[string]github.List{"alice.demo.open": list("alice/demo", nine.Add(-time.Hour))}))
	must(f.Derive("findings"))
	v, _ = f.Out("findings")
	if got := v.V.(fleet.Findings); got.Healthy || got.Complete {
		t.Fatalf("without the open issues' whole list the findings are %+v, and want no verdict", got)
	}
	must(f.Seed("issue-lists", map[string]github.List{"alice.demo.open": list("alice/demo", nine.Add(-10*time.Minute))}))
	must(f.Derive("findings"))
	v, _ = f.Out("findings")
	if got := v.V.(fleet.Findings); !got.Healthy || !got.Complete || !got.Since.Equal(nine.Add(-time.Hour)) {
		t.Fatalf("on both open lists the findings are %+v, and want healthy since the older read", got)
	}
}

// A person ask says how long it has been open only with the config ages on,
// in whole UTC calendar days from its creation to the check's clock; with the
// config absent its text is as before.
func TestAPersonAskSaysHowLongItIsOpenOnlyWithAges(t *testing.T) {
	nine := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
	fleet.Now = func() time.Time { return nine }
	f, err := kerntest.New(fleet.Component)
	if err != nil {
		t.Fatal(err)
	}
	ask := issue(7, "Which name?", "se-person")
	ask.Data.(map[string]any)["created_at"] = "2026-10-31T23:30:00Z"
	if err := f.Seed("issues", map[string]github.Snapshot{"alice.demo.7": ask}); err != nil {
		t.Fatal(err)
	}
	what := func() string {
		t.Helper()
		if err := f.Derive("findings"); err != nil {
			t.Fatal(err)
		}
		v, _ := f.Out("findings")
		for _, finding := range v.V.(fleet.Findings).Findings {
			if finding.Kind == "waiting on the person" {
				return finding.What
			}
		}
		t.Fatal("no person finding")
		return ""
	}
	if got := what(); got != "waits for the person (se-person)" {
		t.Fatalf("without ages the finding reads %q", got)
	}
	if err := f.Config("ages", true); err != nil {
		t.Fatal(err)
	}
	if got := what(); got != "waits for the person (se-person), open 13 days" {
		t.Fatalf("with ages the finding reads %q", got)
	}
	for created, want := range map[string]string{"2026-11-13T00:01:00Z": ", opened today",
		"2026-11-12T23:59:00Z": ", open 1 day", "2026-11-13T01:00:00+02:00": ", open 1 day", "": ""} {
		if got := fleet.OpenFor(created, nine); got != want {
			t.Errorf("created %q is open %q at %v, and wants %q", created, got, nine, want)
		}
	}
}

// A whole open list the work queue asked makes the fleet's read complete: its issues and pull
// requests count as read, and the check finds in them what it finds in the snapshots.
func TestTheOpenListsMakeTheReadComplete(t *testing.T) {
	when := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	in := fleet.In{Repository: "SE", Base: "main", LeaseHours: 3, Branches: map[string]time.Time{},
		Open: map[string]github.Open{"alice.se": {Repo: "alice/SE", Checked: when,
			Issues: []any{map[string]any{"number": float64(1), "title": "feat/a", "state": "open",
				"labels": []any{map[string]any{"name": "in-progress"}}}},
			Pulls: []any{}}}}
	found := fleet.Check(fleet.WithOpen(in), when)
	if !found.Complete || found.Issues != 1 || len(found.Findings) != 1 || found.Findings[0].Kind != "no branch" {
		t.Fatalf("the check over the open lists is %+v", found)
	}
}

// The fleet's tests rely on what its expectation file states of the names it
// reads (expect.toml), which SE's wiring check holds to their writers
// (cmd/se/shared_test.go): answered from that file alone, it reads issue 1
// and origin's main.
func TestTheFleetReadsWhatItsExpectationsState(t *testing.T) {
	f, err := kerntest.Expecting(fleet.Component, "expect.toml")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Given("issue 1 is read", "origin is owner/repo with a branch main"); err != nil {
		t.Fatal(err)
	}
	if err := f.Derive("findings"); err != nil {
		t.Fatal(err)
	}
	v, _ := f.Out("findings")
	if got := v.V.(fleet.Findings); got.Issues != 1 || got.Branches != 1 {
		t.Fatalf("the findings are %+v, and want issue 1 and origin's main read", got)
	}
}

// The session tools' findings are listed in their place, after the core's
// own kinds: a session stopped on a limit, then an SE session waiting for
// input, whatever order the caller gives them in, and either is stuck.
func TestTheSessionFindingsAreListedInTheirPlace(t *testing.T) {
	nine := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
	waiting := fleet.Finding{Kind: fleet.WaitingKind, Issue: 0, What: "session s waits for input"}
	limited := fleet.Finding{Kind: fleet.LimitKind, Issue: 7, What: "session t stopped on a usage limit"}
	got := fleet.CheckWith(fleet.In{LeaseHours: 3, Repository: "demo"}, nine,
		fleet.Beside{Limits: []fleet.Finding{waiting, limited}})
	if len(got.Findings) != 2 || got.Findings[0].Kind != fleet.LimitKind ||
		got.Findings[1].Kind != fleet.WaitingKind || got.Healthy {
		t.Fatalf("the findings are %+v, and want the limit, then the waiting session, unhealthy", got.Findings)
	}
}
