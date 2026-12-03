package timeline_test

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"se/components/render/timeline"
)

// The notes obs builds (requirements 1, 2 and 4).

func TestTheTimelineIsOneObsTableWithANotePerRow(t *testing.T) {
	files := timeline.Vault(snapshot([]timeline.Issue{issue(1, "in-progress"), issue(2, "backlogged", "se-person")},
		shape{releases: []timeline.Release{release("v1.0.0", "2026-11-04T09:00:00Z")}}), false)
	var paths []string
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	same(t, "paths", paths, []string{"entries/a-1.md", "entries/a-2.md", "entries/a-v1.0.0.md", "manifest.md"})
	if !strings.HasPrefix(files["manifest.md"], "---\ntitle: \"Timeline\"\nobsHtml:\n  layout: scrolling\n") {
		t.Error(files["manifest.md"])
	}
	view := table(t, files)["views"].([]any)[0].(map[string]any)
	same(t, "order", view["order"], decoded(t, `["repository", "place", "date", "number", "subject", "status", "mark"]`))
	same(t, "groupBy", view["groupBy"], decoded(t, `{"property": "place", "direction": "ASC"}`))
	same(t, "groupOrder", view["obsHtml"].(map[string]any)["groupOrder"],
		decoded(t, `["Today", "Waiting for integrator", "Needs you", "Next", "Backlog", "Done"]`))
	same(t, "sort", view["sort"].([]any)[0], decoded(t, `{"property": "date", "direction": "DESC"}`))
	same(t, "front", front(t, files["entries/a-1.md"]), decoded(t, `{"repository": "a", "place": "Today",
		"date": "2026-11-01", "number": 1, "subject": "issue 1", "status": "in progress", "state": "open",
		"labels": ["in-progress"], "rank": 0, "url": "https://github.com/o/a/issues/1"}`))
	same(t, "release", front(t, files["entries/a-v1.0.0.md"])["number"], "v1.0.0")
}

func TestTheTablePagesItsRowsWithObs(t *testing.T) {
	view := table(t, timeline.Vault(only(issue(1, "ready")), false))["views"].([]any)[0].(map[string]any)
	if view["obsHtml"].(map[string]any)["pageSize"] != float64(20) || timeline.PageSize != 20 {
		t.Fatalf("%v", view["obsHtml"])
	}
}

func TestABacklogRowIsMarkedAsWaitingForYourInput(t *testing.T) {
	files := timeline.Vault(only(issue(1, "backlogged", "se-person"), issue(2, "ready")), false)
	same(t, "1", front(t, files["entries/a-1.md"])["status"], "waiting for your input")
	same(t, "2", front(t, files["entries/a-2.md"])["status"], "ready")
	if !strings.Contains(files["manifest.md"], "A backlog idea waits for your input before it is work.") {
		t.Error(files["manifest.md"])
	}
}

func TestARowOpensOnTheFirstParagraphOfItsGoalAndItsLink(t *testing.T) {
	text := "<!-- se:fleet -->\n## Goal\n\nA **timeline**\nof `SE`.\n\nMore.\n\n## Requirements\n\n1. x\n"
	note := timeline.Vault(only(body(issue(1, "ready"), text)), false)["entries/a-1.md"]
	if !strings.HasSuffix(note, "\nA timeline of `SE`\\.\n\n[Open \\#1 on GitHub](<https://github.com/o/a/issues/1>)\n") {
		t.Error(note)
	}
	same(t, "goal", timeline.Goal("No sections.\n\nSecond."), "No sections.")
}

// An obs issue's Goal quotes obs's block-link syntax in a code span; deleting the backticks made it a
// live link to a block the Timeline's note lacks, and obs refused the docs build.
const obs274Goal = "## Goal\n\nA block link such as `[[#^name]]` names a block id, and **obs** resolves it.\n"

func TestAGoalKeepsItsCodeSpansSoQuotedLinkSyntaxStaysCode(t *testing.T) {
	note := timeline.Vault(only(body(issue(274, "ready"), obs274Goal)), false)["entries/a-274.md"]
	if !strings.Contains(note, "\nA block link such as `[[#^name]]` names a block id\\, and obs resolves it\\.\n") {
		t.Error(note)
	}
}

func TestBoldMarkersAreRemovedOutsideCodeSpansOnly(t *testing.T) {
	same(t, "goal", timeline.Goal("## Goal\n\n**a** __b__ `**c**` ``d ` __e__``\n"), "a b `**c**` ``d ` __e__``")
}

func TestLinkSyntaxOutsideACodeSpanBecomesACodeSpan(t *testing.T) {
	note := timeline.Vault(only(body(issue(1, "ready"), "## Goal\n\nSee [[note]], ![[img.png]] and [[#^name]]`.\n")), false)
	if !strings.Contains(note["entries/a-1.md"], "\nSee `[[note]]`\\, `![[img.png]]` and `[[#^name]]`\\`\\.\n") {
		t.Error(note["entries/a-1.md"])
	}
}

func TestATitleQuotingLinkSyntaxKeepsItAsTextInTheFrontmatter(t *testing.T) {
	titled := issue(1, "ready")
	titled.Title = "Fix [[note]] and `[[#^name]]`"
	note := timeline.Vault(only(titled), false)["entries/a-1.md"]
	same(t, "subject", front(t, note)["subject"], "Fix `[[note]]` and `[[#^name]]`")
}

func TestTextFromIssuesShowsAsWrittenAndNeverAsMarkup(t *testing.T) {
	note := timeline.Vault(only(body(issue(1, "ready"), "## Goal\n\n<script>x</script> [[note]] *a*")), false)["entries/a-1.md"]
	if !strings.Contains(note, "\n\\<script\\>x\\<\\/script\\> `[[note]]` \\*a\\*\n") {
		t.Error(note)
	}
	same(t, "subject", front(t, note)["subject"], "issue 1")
}

// Code spans and wikilinks are read as CommonMark and obs read them, Python's regular expressions'
// answers kept.
func TestSpansCodeAndTextFollowCommonMarksCodeSpans(t *testing.T) {
	for value, want := range map[string]string{
		"a ``b`` c":         "a ``b`` c",
		"a ```b`` c":        "a \\`\\`\\`b\\`\\` c",
		"`a\nb`":            "`a b`",
		"x `[[y]]` [[z]]":   "x `[[y]]` `[[z]]`",
		"![[a]] ![b] [[c":   "`![[a]]` \\!\\[b\\] \\[\\[c",
		"`` ` ``":           "`` ` ``",
		"tab\there  spaced": "tab here spaced",
	} {
		same(t, value, timeline.Text(value), want)
	}
	same(t, "code", []string{timeline.Code("a"), timeline.Code("a`b"), timeline.Code("`a"), timeline.Code("a``")},
		[]string{"`a`", "``a`b``", "`` `a ``", "``` a`` ```"})
}

func TestTheLiveSourceReadsEachRepositoryWithARowFromGitHubsPublicIssueList(t *testing.T) {
	files := timeline.Vault(only(issue(1, "ready")), false)
	live := table(t, files)["obsHtml"].(map[string]any)["liveSource"].(map[string]any)
	same(t, "key", live["key"], decoded(t, `["repository", "number"]`))
	same(t, "notePath", live["notePath"], "entries/{repository}-{number}.md")
	same(t, "changes", live["changes"], decoded(t, `[{"provider": "web", "next": "link", "maxPages": 3, "requests": [
		{"set": {"repository": "a"},
		 "url": "https://api.github.com/repos/o/a/issues?state=all&since={since}&sort=updated&direction=asc&per_page=100"}]}]`))
	same(t, "exclude", live["exclude"], decoded(t, `[{"field": "pullRequest", "exists": true}]`))
	// A path no issue of GitHub's list has: the build's alone.
	same(t, "delivery", live["fields"].(map[string]any)["delivery"], "delivery")
	if !strings.Contains(files["manifest.md"], "the line under the table says it shows current data") {
		t.Error(files["manifest.md"])
	}
}

func TestASnapshotWithoutRowsDeclaresNoLiveSource(t *testing.T) {
	files := timeline.Vault(only(), false)
	if _, ok := table(t, files)["obsHtml"]; ok || strings.Contains(files["manifest.md"], "asks GitHub") {
		t.Error(files["manifest.md"])
	}
}

// derived is the value obs's derive gives fields: the first case whose conditions all match
// (equals ignores case).
func derived(cases []any, fields map[string]any) any {
	matches := func(condition map[string]any) bool {
		value := fields[condition["field"].(string)]
		if condition["exists"] == true {
			switch v := value.(type) {
			case nil:
				return false
			case string:
				return v != ""
			case []string:
				return len(v) > 0
			}
			return true
		}
		values, ok := value.([]string)
		if !ok {
			if value == nil {
				return false
			}
			values = []string{value.(string)}
		}
		for _, item := range values {
			if strings.EqualFold(item, condition["equals"].(string)) {
				return true
			}
		}
		return false
	}
	for _, c := range cases {
		entry := c.(map[string]any)
		all := true
		where, _ := entry["where"].([]any)
		for _, condition := range where {
			all = all && matches(condition.(map[string]any))
		}
		if all {
			if value, ok := entry["value"]; ok {
				return value
			}
			return entry["path"]
		}
	}
	return nil
}

func TestTheLiveDeriveGivesEveryIssueThePlaceAndStatusTheBuildGives(t *testing.T) {
	definition := decoded(t, string(mustJSON(t, timeline.LiveSource([]string{"o/a"})))).(map[string]any)
	derive := definition["derive"].(map[string]any)
	for _, labels := range [][]string{{}, {"ready"}, {"in-progress"}, {"se-person"}, {"backlogged", "se-person"},
		{"in-progress", "se-person"}, {"field-report"}, {"ready", "backlogged"}} {
		for _, state := range [][2]string{{"open", ""}, {"closed", "completed"}, {"closed", "not_planned"},
			{"closed", "duplicate"}, {"open", "reopened"}} {
			for _, delivered := range []bool{false, true} {
				entry := issue(1, labels...)
				entry.State, entry.StateReason = state[0], state[1]
				if state[0] == "closed" {
					entry.ClosedAt = "2026-11-09T10:00:00Z"
				}
				var pulls []timeline.PullRequest
				if delivered {
					pulls = []timeline.PullRequest{pull(9, 1)}
				}
				rows := timeline.Rows(snapshot([]timeline.Issue{entry}, shape{pulls: pulls}), false)
				var reason, delivery any
				if state[1] != "" {
					reason = state[1]
				}
				if len(rows) > 0 && rows[0].Delivery != "" {
					delivery = rows[0].Delivery
				}
				fields := map[string]any{"state": state[0], "state_reason": reason, "labels": entry.Labels, "delivery": delivery}
				name := fmt.Sprintf("%v %v %v", labels, state, delivered)
				want := "hidden"
				if len(rows) > 0 {
					want = rows[0].Place
					same(t, name+" status", derived(derive["status"].([]any), fields), rows[0].Status)
				}
				same(t, name+" place", derived(derive["place"].([]any), fields), want)
			}
		}
	}
}

func TestASnapshotWithEveryRepositoryReadNamesNoGap(t *testing.T) {
	if strings.Contains(timeline.Vault(only(issue(1, "ready")), false)["manifest.md"], "Not shown:") {
		t.Error("a snapshot read whole names a gap")
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// The Goal section is read as timeline.py's expressions read it, their answers recorded from it:
// a heading's whitespace may span lines, a heading of seven # is none, a line `#tag` is text.
func TestTheGoalIsReadAsPythonsExpressionsReadIt(t *testing.T) {
	for body, want := range map[string]string{
		"##\nGoal\n\n\n  x\n# h\n":                             "x",
		"## Goal\n## Next\nbody":                               "",
		"#######Goal\nx\n\ny":                                  "#######Goal x",
		"# Goal  \n  \n  para one\n#tag line\n#  head\n\nnext": "para one #tag line",
	} {
		same(t, body, timeline.Goal(body), want)
	}
}
