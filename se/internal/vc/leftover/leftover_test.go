package leftover

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// facts joins fact lines: a field ends at a bar here, at a tab in the real lines.
func facts(ls ...string) string {
	return strings.ReplaceAll(strings.Join(ls, "\n"), "|", "\t") + "\n"
}

func plan(t *testing.T, ls ...string) []string {
	t.Helper()
	f, err := Read(strings.NewReader(facts(ls...)))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range f.Plan() {
		out = append(out, strings.ReplaceAll(l, "\t", "|"))
	}
	return out
}

// F22.f: a branch with content that main lacks, and with no pull request and no open issue, is work that nobody sees.
func TestPlanMarksWorkWithoutPullRequestOrIssue(t *testing.T) {
	issues := []string{"issue|2911|VC2.8", "issue|50|CP1.17", "issue|51|Runner:", "issue|52|PS2.5a", "issue|53|ER1.7", "issue|54|-"}
	for name, c := range map[string]struct {
		branch string
		more   []string
		want   []string
	}{
		"no pull request, no issue":               {"branch|fix/obs-html|a1|2|0|0|8 days ago", nil, []string{"unseen|fix/obs-html"}},
		"its issue is closed":                     {"branch|work/AB1.4|a1|2|0|0|8 days ago", nil, []string{"unseen|work/AB1.4"}},
		"its issue is open, by the ID":            {"branch|work/VC2.8|a1|2|0|0|8 days ago", nil, nil},
		"its issue is open, by the number":        {"branch|work/2911|a1|2|0|0|8 days ago", nil, nil},
		"an ID with a letter at its end":          {"branch|work/PS2.5a|a1|2|0|0|8 days ago", nil, nil},
		"a second branch of the same issue":       {"branch|work/ER1.7-join|a1|2|0|0|8 days ago", nil, nil},
		"the ID in the words of a session":        {"branch|claude/cp1-17-whole-cards|a1|2|0|0|8 days ago", nil, nil},
		"a first word that is no ID":              {"branch|claude/runner-fix|a1|2|0|0|8 days ago", nil, []string{"unseen|claude/runner-fix"}},
		"a number that no work/ branch names":     {"branch|claude/fix-2911|a1|2|0|0|8 days ago", nil, []string{"unseen|claude/fix-2911"}},
		"an open pull request":                    {"branch|claude/x|a1|2|0|0|8 days ago", []string{"pull|7|claude/x|main|-"}, nil},
		"at main's tip: a session just made it":   {"branch|new|a1|0|1|1|2 minutes ago", nil, nil},
		"main has its content, no merged request": {"branch|copy|a1|2|0|1|8 days ago", nil, nil},
	} {
		if got := plan(t, slices.Concat([]string{c.branch}, c.more, issues)...); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q; want %q", name, got, c.want)
		}
	}
}

// F22.f: a leftover branch of pushed work goes, also after a merge by squash; a later commit on it is new work.
func TestPlanDeletesAMergedBranch(t *testing.T) {
	const merged = "merged|a1"
	for name, c := range map[string]struct{ lines, want []string }{
		"its last commit was merged":              {[]string{"branch|claude/x|a1|3|0|0|1 day ago", merged}, []string{"delete|claude/x|a1"}},
		"merged, and its issue is open":           {[]string{"branch|work/AB1|a1|3|0|1|1 day ago", merged, "issue|5|AB1"}, []string{"delete|work/AB1|a1"}},
		"one more commit after the merge":         {[]string{"branch|claude/x|a2|4|0|0|1 day ago", merged}, []string{"unseen|claude/x"}},
		"main holds every commit":                 {[]string{"branch|old|b1|0|0|1|1 day ago"}, []string{"delete|old|b1"}},
		"merged, and a new pull request is open":  {[]string{"branch|claude/x|a1|3|0|0|1 day ago", merged, "pull|8|claude/x|main|-"}, nil},
		"merged, and a pull request goes into it": {[]string{"branch|claude/x|a1|3|0|0|1 day ago", merged, "pull|8|claude/y|claude/x|-"}, nil},
		"in the order of the names": {[]string{"branch|z|z1|0|0|1|1 day ago", "branch|m|m1|1|0|0|1 day ago", "branch|a|a1|1|0|0|1 day ago", merged},
			[]string{"delete|a|a1", "unseen|m", "delete|z|z1"}},
	} {
		if got := plan(t, c.lines...); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q; want %q", name, got, c.want)
		}
	}
}

// F22.f: an open pull request whose issue is closed is named; it may hold work, so nothing closes it.
func TestPlanNamesOrphanPullRequests(t *testing.T) {
	got := plan(t, "pull|30|work/A1|main|3", "pull|9|work/A2|main|4", "pull|11|work/A3|main|5", "pull|12|claude/x|main|-", "issue|5|A3")
	if want := []string{"orphan|9", "orphan|30"}; !slices.Equal(got, want) {
		t.Errorf("%q; want %q", got, want)
	}
}

// page is a run with one branch of each kind.
var page = facts(
	"branch|fix/obs-html|c1|2|0|0|8 days ago", "branch|gone|c2|0|0|1|9 days ago", "branch|held|c3|0|0|1|9 days ago",
	"branch|copy|c4|1|0|1|3 days ago", "branch|new|c5|0|1|1|1 minute ago", "branch|work/A3|c6|4|0|0|1 day ago",
	"branch|claude/x|c7|4|0|0|1 day ago", "branch|base|c8|4|0|0|1 day ago",
	"pull|9|claude/x|main|4", "pull|10|claude/y|base|-", "issue|5|A3", "refused|held")

const pageText = `## Branch cleanup

**Work without a pull request or an issue: 1**

- fix/obs-html (2 commits not in main; last commit 8 days ago)

Open a pull request for each, or run this cleanup by hand with the branch in ` + "`archive`" + `.

**Open pull requests whose issue is closed: 1**

- [#9](https://example.test/o/r/pull/9) from claude/x, for issue [#4](https://example.test/o/r/issues/4)

**Deleted, the work is in main: 1**

- gone

**Kept: 6**

- base (open pull request into it)
- claude/x (open pull request)
- copy (its content is in main, but no merged pull request keeps its 1 commit; last commit 3 days ago)
- held (delete refused; it moved or is protected)
- new (at main's tip)
- work/A3 (open issue; 4 commits not in main; last commit 1 day ago)
`

// F22.f: the page starts with the work that nobody sees, then the pull requests without an issue; each branch is there once.
func TestSummaryListsUnseenFirst(t *testing.T) {
	f, err := Read(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Summary("https://example.test/o/r"); got != pageText {
		t.Errorf("got\n%s\nwant\n%s", got, pageText)
	}
	if f, err = Read(strings.NewReader("")); err != nil {
		t.Fatal(err)
	}
	if got := f.Summary("u"); strings.Contains(got, "archive") || !strings.Contains(got, "issue: 0**") {
		t.Errorf("a run with nothing to do says what to do:\n%s", got)
	}
}

// F22.f: both calls read the lines of the step and write theirs; a line that is no fact stops the run, so no branch goes.
func TestMainReadsLinesAndWritesThem(t *testing.T) {
	for name, c := range map[string]struct {
		args     []string
		in, out  string
		code     int
		complain string
	}{
		"plan":           {[]string{"plan"}, page, "unseen\tfix/obs-html\ndelete\tgone\tc2\ndelete\theld\tc3\norphan\t9\n", 0, ""},
		"summary":        {[]string{"summary", "https://example.test/o/r"}, page, pageText, 0, ""},
		"no call":        {nil, "", "", 2, "usage"},
		"no address":     {[]string{"summary"}, "", "", 2, "usage"},
		"unknown fact":   {[]string{"plan"}, facts("merged|a1", "brunch|x"), "", 1, "line 2"},
		"a lost field":   {[]string{"plan"}, facts("branch|x|a1|2|0|0"), "", 1, "line 1"},
		"no number":      {[]string{"plan"}, facts("branch|x|a1|many|0|0|1 day ago"), "", 1, "line 1"},
		"no yes or no":   {[]string{"plan"}, facts("branch|x|a1|1|0|yes|1 day ago"), "", 1, "line 1"},
		"no commit":      {[]string{"plan"}, facts("branch|x||1|0|0|1 day ago"), "", 1, "line 1"},
		"no pull number": {[]string{"plan"}, facts("pull|x|b|main|-"), "", 1, "line 1"},
	} {
		var out, errs bytes.Buffer
		code := Main(c.args, strings.NewReader(c.in), &out, &errs)
		if code != c.code || out.String() != c.out || !strings.Contains(errs.String(), c.complain) || (c.complain == "") != (errs.Len() == 0) {
			t.Errorf("%s: exit %d, %q, %q; want exit %d, %q, %q", name, code, out.String(), errs.String(), c.code, c.out, c.complain)
		}
	}
}
