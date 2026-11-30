package timeline_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"kern/v4/git"
	"kern/v4/git/gitfake"
	"kern/v4/home"

	"se/components/render/timeline"
)

// One read, then pure (requirement 1).

func TestTheReadIsOneBatchedRequestPerRepository(t *testing.T) {
	github := newGitHub(map[string]map[string]any{
		"o/a": {"issues": nodes(1, 60), "tags": []any{
			map[string]any{"name": "v1.0.0", "target": map[string]any{"committedDate": "2026-11-01T10:00:00Z"}},
			map[string]any{"name": "v1", "target": map[string]any{"committedDate": "2026-11-01T10:00:00Z"}}}},
		"o/b": {"issues": []any{node(1, map[string]any{"state": "CLOSED", "stateReason": "NOT_PLANNED",
			"closedAt": "2026-11-02T10:00:00Z", "labels": labelled("work")})},
			"tags": []any{map[string]any{"name": "v2.0.0", "target": map[string]any{
				"tagger": map[string]any{"date": "2026-11-03T10:00:00Z"},
				"target": map[string]any{"committedDate": "2026-10-01T10:00:00Z"}}}}},
	})
	s, err := timeline.Read(context.Background(), []string{"o/a", "o/b"}, github.post, now, false)
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	for _, call := range github.calls {
		asked = append(asked, call["owner"].(string)+"/"+call["name"].(string))
		if call["withIssues"] != true || call["withTags"] != true || call["withPulls"] != true || call["withConfig"] != true {
			t.Errorf("a first call leaves a connection out: %v", call)
		}
	}
	same(t, "calls", asked, []string{"o/a", "o/b"})
	a, _ := s.Repository("o/a")
	b, _ := s.Repository("o/b")
	same(t, "issues", len(a.Issues), 60)
	same(t, "releases", a.Releases, []timeline.Release{{Tag: "v1.0.0", URL: "https://github.com/o/a/releases/tag/v1.0.0",
		PublishedAt: "2026-11-01T10:00:00Z"}})
	same(t, "tagged", b.Releases[0].PublishedAt, "2026-11-03T10:00:00Z")
	same(t, "issue", b.Issues[0], timeline.Issue{Number: 1, Title: "t1", URL: "https://github.com/o/a/issues/1",
		State: "closed", StateReason: "not_planned", CreatedAt: "2026-10-02T10:00:00Z", ClosedAt: "2026-11-02T10:00:00Z",
		Labels: []string{"work"}, Body: ""})
}

func TestMoreIssuesThanAPageContinueTheSamePassWithoutTheTagsRead(t *testing.T) {
	github := newGitHub(map[string]map[string]any{"o/a": {"issues": nodes(1, 250), "tags": []any{}}})
	s, err := timeline.Read(context.Background(), []string{"o/a"}, github.post, now, false)
	if err != nil {
		t.Fatal(err)
	}
	var got [][]any
	for _, call := range github.calls {
		got = append(got, []any{call["issues"], call["withIssues"], call["withTags"], call["withPulls"], call["withConfig"]})
	}
	same(t, "calls", got, [][]any{{nil, true, true, true, true}, {"100", true, false, false, false},
		{"200", true, false, false, false}})
	a, _ := s.Repository("o/a")
	for n, i := range a.Issues {
		if i.Number != n+1 {
			t.Fatalf("issue %d is %d", n, i.Number)
		}
	}
	same(t, "issues", len(a.Issues), 250)
}

func TestTheQueryNamesEveryFieldTheSnapshotReads(t *testing.T) {
	for _, field := range []string{"issues(first: 100", `refs(refPrefix: "refs/tags/", first: 100`, "stateReason",
		"createdAt", "closedAt", "labels(first: 30)", "tagger { date }", "committedDate",
		"pullRequests(states: OPEN, first: 100", "baseRefName", `object(expression: "HEAD:se.toml")`} {
		if !strings.Contains(timeline.Query(false), field) {
			t.Errorf("the query lacks %s", field)
		}
	}
}

const report = "<!-- se:field-report -->\nThe report.\n<!-- se:field-report:end -->\n"

func pullNode(number int, body, base string) any {
	return map[string]any{"number": number, "url": "https://github.com/o/a/pull/" + strconv.Itoa(number), "baseRefName": base, "body": body}
}

func TestTheReadKeepsEachOpenPullRequestWithTheIssueItNamesAndItsFieldReport(t *testing.T) {
	github := newGitHub(map[string]map[string]any{
		"o/a": {"issues": []any{}, "tags": []any{}, "config": "[project]\nintegration_branch = \"next\"\n",
			"pulls": []any{pullNode(5, "Refs https://github.com/o/a/issues/1\n\n"+report, "next"),
				pullNode(6, "Refs #2\n\nNo report.", "main"),
				pullNode(7, "A body naming no issue.\n"+report, "main"),
				pullNode(8, "Refs #3\n<!-- se:field-report -->\nunfinished", "main")}},
		"o/b": {"issues": []any{}, "tags": []any{}},
	})
	s, err := timeline.Read(context.Background(), []string{"o/a", "o/b"}, github.post, now, false)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := s.Repository("o/a")
	b, _ := s.Repository("o/b")
	same(t, "branch", a.IntegrationBranch, "next")
	same(t, "pulls", a.PullRequests, []timeline.PullRequest{
		{Number: 5, URL: "https://github.com/o/a/pull/5", Base: "next", WorkIssue: 1, FieldReport: true},
		{Number: 6, URL: "https://github.com/o/a/pull/6", Base: "main", WorkIssue: 2},
		{Number: 7, URL: "https://github.com/o/a/pull/7", Base: "main", FieldReport: true},
		{Number: 8, URL: "https://github.com/o/a/pull/8", Base: "main", WorkIssue: 3}})
	same(t, "no se.toml", b.IntegrationBranch, "main")
	same(t, "no pulls", len(b.PullRequests), 0)
}

func TestTheIntegrationBranchComesFromTheRepositorysSeToml(t *testing.T) {
	for config, branch := range map[string]string{"": "main", "[project]\nname = 'x'\n": "main",
		"[project]\nintegration_branch = 'next'\n": "next", "[project]\nintegration_branch = ''\n": "main",
		"not = [toml": "main", "project = 1\n": "main", "[project]\nintegration_branch = ' '\n": "main"} {
		same(t, config, timeline.IntegrationBranch(config), branch)
	}
}

func TestMorePullRequestsThanAPageContinueTheSamePass(t *testing.T) {
	var pulls []any
	for n := 1; n <= 150; n++ {
		pulls = append(pulls, pullNode(n, "Refs #"+strconv.Itoa(n)+"\n"+report, "main"))
	}
	github := newGitHub(map[string]map[string]any{"o/a": {"issues": []any{}, "tags": []any{}, "pulls": pulls}})
	s, err := timeline.Read(context.Background(), []string{"o/a"}, github.post, now, false)
	if err != nil {
		t.Fatal(err)
	}
	var got [][]any
	for _, call := range github.calls {
		got = append(got, []any{call["pulls"], call["withPulls"], call["withIssues"]})
	}
	same(t, "calls", got, [][]any{{nil, true, true}, {"100", true, false}})
	a, _ := s.Repository("o/a")
	same(t, "pulls", len(a.PullRequests), 150)
}

// The work issue is read as pr_issues.py's references read it: a keyword in any case, then #<n> or
// the repository's issue or pull request URL, each a word of its own, as Python's Unicode \b reads
// a word.
func TestTheWorkIssueIsTheFirstReferenceOfTheFirstLine(t *testing.T) {
	for body, want := range map[string]int{
		"Refs #12\n":                            12,
		"FIXES https://github.com/O/A/pull/7 x": 7,
		"Lands\t#3 and Refs #4":                 3,
		"Refs #4x":                              0,
		"éRefs #4":                              0,
		"Refs #4é":                              0,
		"(Closes #5)":                           5,
		"Refs https://github.com/o/other/issues/9": 0,
		"\nRefs #6": 0,
		"Refs #٣":   3,
		"Refs #8":   8,
	} {
		got, ok := timeline.WorkIssue(body, "o/a")
		if got != want || ok != (want != 0) {
			t.Errorf("%q answers %d, %v; want %d", body, got, ok, want)
		}
	}
	same(t, "references", timeline.References("Refs #1, refs #1, Closes #2", "o/a", ""),
		[]timeline.Reference{{"refs", 1}, {"closes", 2}})
}

func TestAPersonSinceIsTheNewestSePersonLabelEvent(t *testing.T) {
	events := map[string]any{"timelineItems": map[string]any{"nodes": []any{
		map[string]any{"createdAt": "2026-10-01T10:00:00Z", "label": map[string]any{"name": "se-person"}},
		map[string]any{"createdAt": "2026-11-11T09:00:00Z", "label": map[string]any{"name": "work"}},
		nil,
		map[string]any{"createdAt": "2026-11-11T00:01:00Z", "label": map[string]any{"name": "se-person"}},
		map[string]any{"createdAt": "2026-11-10T23:01:00-02:00", "label": map[string]any{"name": "se-person"}},
	}}}
	// 23:01 two hours behind UTC is 01:01 UTC of the 11th: the newest instant, not the greatest text.
	same(t, "since", timeline.PersonSince(events), "2026-11-10T23:01:00-02:00")
	same(t, "none", timeline.PersonSince(map[string]any{}), "")
}

// The repositories.

func TestTheRepositoriesComeFromSeTomlBesideTheHome(t *testing.T) {
	names, err := timeline.Repositories(context.Background(), filepath.Join("..", "..", "..", "se.toml"),
		&home.Home{Host: "example.com", Owner: "alice", Repository: "project"})
	if err != nil {
		t.Fatal(err)
	}
	same(t, "names", names, []string{"alice/SE", "alice/obs", "alice/kern", "alice/obs-html"})
}

func project(t *testing.T, config string) string {
	t.Helper()
	root := t.TempDir()
	if _, err := git.Run(context.Background(), root, "init", "-q", "-b", "main"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "se.toml")
	if err := os.WriteFile(path, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestABareRepositoryTakesTheOwnerOfTheConfigCheckoutOrigin(t *testing.T) {
	defer git.Use(gitfake.New())()
	config := project(t, "[timeline]\nrepositories = [\"project\", \"bob/tool\"]\n")
	if _, err := git.Run(context.Background(), filepath.Dir(config), "config", "remote.origin.url", "git@example.com:alice/project.git"); err != nil {
		t.Fatal(err)
	}
	names, err := timeline.Repositories(context.Background(), config, nil)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "names", names, []string{"alice/project", "bob/tool"})
}

func TestABareRepositoryWithoutAnOriginIsASetupError(t *testing.T) {
	defer git.Use(gitfake.New())()
	config := project(t, "[timeline]\nrepositories = [\"project\"]\n")
	_, err := timeline.Repositories(context.Background(), config, nil)
	want := "timeline: [timeline] repositories in " + config + " names a bare repository: " + filepath.Dir(config) +
		" has no origin remote, so SE's home cannot be known"
	if err == nil || err.Error() != want {
		t.Fatalf("%v", err)
	}
}

func TestRepositoriesThatAreNoNamesAreRefused(t *testing.T) {
	for _, config := range []string{"[timeline]\nrepositories = []\n", "[timeline]\nrepositories = [\"a b\"]\n",
		"[timeline]\nrepositories = [1]\n", "[timeline]\nrepositories = [\"o/a/b\"]\n"} {
		path := filepath.Join(t.TempDir(), "se.toml")
		os.WriteFile(path, []byte(config), 0o644)
		_, err := timeline.Repositories(context.Background(), path, nil)
		want := "timeline: [timeline] repositories in " + path + " must be <repo> or <owner>/<repo> strings"
		if err == nil || err.Error() != want {
			t.Errorf("%q: %v", config, err)
		}
	}
	path := filepath.Join(t.TempDir(), "se.toml")
	os.WriteFile(path, []byte("[project]\n"), 0o644)
	if _, err := timeline.Repositories(context.Background(), path, nil); err == nil ||
		err.Error() != "timeline: "+path+" has no [timeline] repositories ('timeline')" {
		t.Errorf("%v", err)
	}
}
