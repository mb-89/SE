package timeline_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/components/render/timeline"
)

// What shows where.

func TestACompletedIssueIsDoneOnTheDayItClosed(t *testing.T) {
	s := only(closed(issue(1, "work"), "completed", "2026-11-09T23:30:00Z"))
	same(t, "places", placed(s, false), map[string]string{"1": "Done"})
	same(t, "date", timeline.Rows(s, false)[0].Date, "2026-11-09")
}

func TestAnIssueClosedAsNotPlannedOrDuplicateIsHidden(t *testing.T) {
	for _, reason := range []string{"not_planned", "duplicate"} {
		if rows := timeline.Rows(only(closed(issue(1), reason, "2026-11-09T10:00:00Z")), false); len(rows) != 0 {
			t.Errorf("%s: %v", reason, rows)
		}
	}
}

func TestAnOpenIssueGoesToThePlaceItsLabelsGiveWithItsStatus(t *testing.T) {
	for _, c := range []struct {
		labels        []string
		where, status string
	}{
		{[]string{"work", "in-progress"}, "Today", "in progress"},
		{[]string{"work", "ready"}, "Next", "ready"},
		{[]string{"se-person"}, "Needs you", "needs you"},
		{[]string{"in-progress", "se-person"}, "Today", "needs you"},
		{[]string{"backlogged", "se-person"}, "Backlog", "waiting for your input"},
	} {
		row := timeline.Rows(only(issue(1, c.labels...)), false)[0]
		same(t, c.where, []string{row.Place, row.Status, row.Date}, []string{c.where, c.status, "2026-11-01"})
	}
}

func TestFieldReportsAndUnlabelledOpenIssuesAreLeftOut(t *testing.T) {
	s := only(closed(issue(1, "field-report"), "completed", "2026-11-09T10:00:00Z"),
		issue(2, "field-report", "in-progress"), issue(3))
	if rows := timeline.Rows(s, false); len(rows) != 0 {
		t.Fatalf("%v", rows)
	}
}

func TestAReleaseIsADoneRowOnTheDayItWasTagged(t *testing.T) {
	s := snapshot(nil, shape{releases: []timeline.Release{release("v1.0.0", "2026-11-08T09:00:00Z"),
		release("v1.10.0", "2026-11-08T09:00:00Z"), release("v1.2.0", "2026-11-08T09:00:00Z")}})
	var got [][]string
	for _, row := range timeline.Rows(s, false) {
		got = append(got, []string{row.Number.String(), row.Place, row.Date, row.Subject})
	}
	same(t, "rows", got, [][]string{{"v1.10.0", "Done", "2026-11-08", "Release v1.10.0"},
		{"v1.2.0", "Done", "2026-11-08", "Release v1.2.0"}, {"v1.0.0", "Done", "2026-11-08", "Release v1.0.0"}})
}

// Newest first in every place (requirement 1, acceptance "the newest entry of each place is the
// first row").

func TestTheNewestEntryOfEachPlaceIsTheFirstRowOfThatPlace(t *testing.T) {
	s := snapshot([]timeline.Issue{
		created(issue(1, "backlogged", "se-person"), "2026-10-01T09:00:00Z"),
		created(issue(2, "backlogged", "se-person"), "2026-11-05T09:00:00Z"),
		created(issue(3, "ready"), "2026-10-20T09:00:00Z"),
		created(issue(4, "ready"), "2026-11-02T09:00:00Z"),
		closed(issue(5), "completed", "2026-11-03T08:00:00Z"),
		closed(issue(6), "completed", "2026-11-09T08:00:00Z"),
		issue(7, "in-progress"),
	}, shape{releases: []timeline.Release{release("v1.0.0", "2026-11-04T09:00:00Z")},
		other: []timeline.Issue{created(issue(8, "backlogged", "se-person"), "2026-11-03T09:00:00Z"),
			closed(issue(9), "completed", "2026-11-10T08:00:00Z")}})
	same(t, "order", order(s), []string{"Today a 7", "Next a 4", "Next a 3", "Backlog a 2", "Backlog b 8",
		"Backlog a 1", "Done b 9", "Done a 6", "Done a v1.0.0", "Done a 5"})
}

func TestEntriesOfOneDayPutTheHigherNumberFirst(t *testing.T) {
	same(t, "order", order(only(issue(1, "ready"), issue(2, "ready"), issue(3, "ready"))),
		[]string{"Next a 3", "Next a 2", "Next a 1"})
}

// What waits for the integrator.

func TestAnInProgressIssueNamedByADeliveredPullRequestWaitsForTheIntegrator(t *testing.T) {
	s := snapshot([]timeline.Issue{issue(1, "work", "in-progress"), issue(2, "work", "in-progress")},
		shape{pulls: []timeline.PullRequest{pull(9, 1)}})
	same(t, "places", placed(s, false), map[string]string{"1": "Waiting for integrator", "2": "Today"})
	same(t, "order", order(s), []string{"Today a 2", "Waiting for integrator a 1"})
	files := timeline.Vault(s, false)
	same(t, "front", front(t, files["entries/a-1.md"]), decoded(t, `{"repository": "a", "place": "Waiting for integrator",
		"date": "2026-11-01", "number": 1, "subject": "issue 1", "status": "delivered, waiting for the integrator",
		"mark": "pull request #9", "state": "open", "labels": ["in-progress", "work"],
		"delivery": "https://github.com/o/a/pull/9", "rank": 1, "url": "https://github.com/o/a/issues/1"}`))
	if _, ok := front(t, files["entries/a-2.md"])["delivery"]; ok {
		t.Error("an issue in progress carries a delivery")
	}
	if !contains(files["manifest.md"], "waits for the integrator under Waiting for integrator.") {
		t.Error("the manifest does not say what waits for the integrator")
	}
}

func TestOnlyAFieldReportToTheIntegrationBranchNamingTheIssueDeliversIt(t *testing.T) {
	next := pull(9, 1)
	next.Base = "next"
	unreported := pull(9, 1)
	unreported.FieldReport = false
	for _, delivered := range []timeline.PullRequest{next, unreported, pull(9, 0), pull(9, 3)} {
		s := snapshot([]timeline.Issue{issue(1, "in-progress")}, shape{pulls: []timeline.PullRequest{delivered}})
		same(t, "places", placed(s, false), map[string]string{"1": "Today"})
	}
}

func TestAPullRequestDeliversToTheIntegrationBranchItsRepositoryNames(t *testing.T) {
	next := pull(9, 1)
	next.Base = "next"
	s := snapshot([]timeline.Issue{issue(1, "in-progress")}, shape{pulls: []timeline.PullRequest{next}, branch: "next"})
	same(t, "places", placed(s, false), map[string]string{"1": "Waiting for integrator"})
	s = snapshot([]timeline.Issue{issue(1, "in-progress")}, shape{pulls: []timeline.PullRequest{pull(9, 1)}, branch: "next"})
	same(t, "places", placed(s, false), map[string]string{"1": "Today"})
}

func TestAClosedBackloggedOrPersonIssueKeepsItsPlaceOrStatusBesideADelivery(t *testing.T) {
	s := snapshot([]timeline.Issue{closed(issue(1, "in-progress"), "completed", "2026-11-09T10:00:00Z"),
		issue(2, "backlogged", "se-person"), issue(3, "in-progress", "se-person")},
		shape{pulls: []timeline.PullRequest{pull(7, 1), pull(8, 2), pull(9, 3)}})
	rows := map[string]timeline.Row{}
	for _, row := range timeline.Rows(s, false) {
		rows[row.Number.String()] = row
	}
	same(t, "places", [][]string{{rows["1"].Place, rows["1"].Status}, {rows["2"].Place, rows["2"].Status},
		{rows["3"].Place, rows["3"].Status}}, [][]string{{"Done", "done"}, {"Backlog", "waiting for your input"},
		{"Waiting for integrator", "needs you"}})
	if rows["1"].Delivery != "" || rows["1"].Mark != "" {
		t.Errorf("a closed issue keeps %q, %q", rows["1"].Delivery, rows["1"].Mark)
	}
}

func TestTheLowestPullRequestNamingAnIssueIsItsDelivery(t *testing.T) {
	s := snapshot([]timeline.Issue{issue(1, "in-progress")}, shape{pulls: []timeline.PullRequest{pull(12, 1), pull(9, 1)}})
	same(t, "mark", timeline.Rows(s, false)[0].Mark, "pull request #9")
}

func TestASnapshotSavedBeforePullRequestsWereReadHasNoDelivery(t *testing.T) {
	loaded, err := timeline.LoadSnapshot([]byte(`{"read_at": "2026-11-11T15:00:00+00:00", "repositories": {
		"o/a": {"issues": [{"number": 1, "title": "issue 1", "url": "u", "state": "open", "labels": ["in-progress"],
		"body": ""}], "releases": []}}}`))
	if err != nil {
		t.Fatal(err)
	}
	same(t, "places", placed(loaded, false), map[string]string{"1": "Today"})
	if contains(timeline.Vault(loaded, false)["manifest.md"], "Waiting for integrator under") {
		t.Error("a snapshot without pull requests names a delivery")
	}
}

// Planned days.

func fixtureRows(t *testing.T) map[string]timeline.Row {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "timeline-planned.json"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := timeline.LoadSnapshot(data)
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]timeline.Row{}
	for _, row := range timeline.Rows(s, false) {
		rows[row.Repository+" "+row.Number.String()] = row
	}
	return rows
}

func TestThePlannedLineIsParsedInOnePlace(t *testing.T) {
	for body, want := range map[string]string{
		"Planned: 2026-11-13\n": "2026-11-13",
		"<!-- se:fleet -->\r\n\r\nPlanned:  2026-11-13  \r\n\r\n## Goal\r\n": "2026-11-13",
		"Planned: someday\n":                       "",
		"Planned: 2026-02-30\n":                    "",
		"Was Planned: 2026-11-13 in a sentence.\n": "",
		"Planned: 2026-11-13 maybe\n":              "",
		"":                                         "",
		"Planned: ２０２６-11-13\nPlanned: 2026-11-14\n": "",
		"Planned: ²⁰²⁶-11-13\nPlanned: 2026-11-14\n": "2026-11-14",
	} {
		same(t, body, timeline.Planned(body), want)
	}
}

func TestAPlannedOpenIssueStaysInItsPlaceAndItsMarkNamesTheDay(t *testing.T) {
	marked := map[string][2]string{}
	for key, row := range fixtureRows(t) {
		if row.Mark != "" {
			marked[key] = [2]string{row.Place, row.Mark}
		}
	}
	same(t, "marks", marked, map[string][2]string{
		"a 10": {"Next", "planned 2026-11-13"}, "a 11": {"Next", "planned 2026-11-13"},
		"a 21": {"Next", "planned 2027-01-05"}, "b 30": {"Next", "planned 2026-11-13"},
		"b 12": {"Needs you", "planned 2026-11-14"},
		"a 13": {"Next", "late, planned 2026-11-10"}, "a 14": {"Today", "planned 2026-11-12"}})
}

func TestUndatedReadyIssuesAndOtherPlacesHaveNoMark(t *testing.T) {
	rows := fixtureRows(t)
	for _, key := range []string{"a 15", "a 16", "a 19", "a 20"} {
		same(t, key, rows[key].Mark, "")
	}
	same(t, "a 17", [2]string{rows["a 17"].Place, rows["a 17"].Mark}, [2]string{"Backlog", ""})
	same(t, "a 18", [2]string{rows["a 18"].Place, rows["a 18"].Mark}, [2]string{"Done", ""})
}

// How long "needs you" has waited, [timeline] ages.

func TestTheAgeCountsWholeUTCCalendarDaysAndIsPure(t *testing.T) {
	read := "2026-11-11T15:00:00+00:00"
	if days, ok := timeline.WaitingDays("2026-10-29T23:59:00Z", read); days != 13 || !ok {
		t.Errorf("%d %v", days, ok)
	}
	if days, ok := timeline.WaitingDays("2026-11-10T23:59:00-02:00", read); days != 0 || !ok {
		t.Errorf("%d %v", days, ok)
	}
	if _, ok := timeline.WaitingDays("", read); ok {
		t.Error("no time has an age")
	}
	same(t, "marks", []string{timeline.NeedsYouMark(0, false), timeline.NeedsYouMark(0, true),
		timeline.NeedsYouMark(1, true), timeline.NeedsYouMark(2, true)},
		[]string{"needs you", "needs you, today", "needs you, 1 day", "needs you, 2 days"})
}

func TestAgesOnKeepNoAgeForASnapshotSavedWithoutPersonSince(t *testing.T) {
	var marks []string
	for _, row := range timeline.Rows(only(issue(1, "se-person"), issue(2, "backlogged", "se-person")), true) {
		marks = append(marks, row.Mark)
	}
	same(t, "marks", marks, []string{"", ""})
}

func TestWithoutAgesTheRowsCarryNoAge(t *testing.T) {
	aged := issue(1, "se-person")
	aged.Aged, aged.PersonSince = true, "2026-11-01T00:00:00Z"
	same(t, "without", timeline.Rows(only(aged), false)[0].Mark, "")
	same(t, "with", timeline.Rows(only(aged), true)[0].Mark, "needs you, 10 days")
}

// kern's rows and a repository that cannot be read (work issue "timeline-shows-kern").

func TestASnapshotOfThreeRepositoriesShowsEachWithKernsRelease(t *testing.T) {
	s := &timeline.Snapshot{ReadAt: readAt, Repositories: []timeline.Repository{
		{Name: "alice/SE", Issues: []timeline.Issue{issue(1, "ready")}},
		{Name: "alice/obs", Issues: []timeline.Issue{issue(2, "in-progress")}},
		{Name: "alice/kern", Issues: []timeline.Issue{closed(issue(3), "", "2026-11-10T09:00:00Z")},
			Releases: []timeline.Release{{Tag: "v0.14.0", URL: "https://github.com/alice/kern/releases/tag/v0.14.0",
				PublishedAt: "2026-11-10T12:00:00Z"}}},
	}}
	files := timeline.Vault(s, false)
	shown := map[string]bool{}
	for path, note := range files {
		if path != "manifest.md" {
			f := front(t, note)
			shown[f["repository"].(string)+" "+jsonText(f["number"])] = true
		}
	}
	same(t, "rows", shown, map[string]bool{"SE 1": true, "obs 2": true, "kern 3": true, "kern v0.14.0": true})
	if !contains(files["manifest.md"], "The issues and releases of SE\\, obs and kern, ") {
		t.Error(files["manifest.md"])
	}
	if !contains(files["entries/kern-v0.14.0.md"], "(<https://github.com/alice/kern/releases/tag/v0.14.0>)") {
		t.Error(files["entries/kern-v0.14.0.md"])
	}
	live := table(t, files)["obsHtml"].(map[string]any)["liveSource"].(map[string]any)
	var lanes []string
	for _, request := range live["changes"].([]any)[0].(map[string]any)["requests"].([]any) {
		lanes = append(lanes, request.(map[string]any)["set"].(map[string]any)["repository"].(string))
	}
	same(t, "requests", lanes, []string{"SE", "obs", "kern"})
}

func jsonText(value any) string {
	data, _ := json.Marshal(value)
	text := string(data)
	if s, ok := value.(string); ok {
		return s
	}
	return text
}

func contains(text, part string) bool { return strings.Contains(text, part) }
