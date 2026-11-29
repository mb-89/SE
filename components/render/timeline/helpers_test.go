package timeline_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/components/render/timeline"
)

// now is the read's time of every snapshot here, as test_timeline.py's NOW.
var now = time.Date(2026, 11, 11, 15, 0, 0, 0, time.UTC)

const readAt = "2026-11-11T15:00:00+00:00"

// issue is an open issue of lane a with labels, opened on 1 Nov, its body a Goal.
func issue(number int, labels ...string) timeline.Issue {
	sorted := append([]string{}, labels...)
	sort.Strings(sorted)
	return timeline.Issue{Number: number, Title: fmt.Sprintf("issue %d", number),
		URL: fmt.Sprintf("https://github.com/o/a/issues/%d", number), State: "open",
		CreatedAt: "2026-11-01T09:00:00Z", Labels: sorted, Body: "## Goal\n\nThe goal.\n"}
}

// closed is i closed for reason at the time at.
func closed(i timeline.Issue, reason, at string) timeline.Issue {
	i.State, i.StateReason, i.ClosedAt = "closed", reason, at
	return i
}

// created is i opened at the time at.
func created(i timeline.Issue, at string) timeline.Issue {
	i.CreatedAt = at
	return i
}

// body is i with its body.
func body(i timeline.Issue, text string) timeline.Issue {
	i.Body = text
	return i
}

// shape is what snapshot builds besides lane a's issues: its releases and pull requests, lane b's
// issues and lane a's integration branch.
type shape struct {
	releases []timeline.Release
	other    []timeline.Issue
	pulls    []timeline.PullRequest
	branch   string
}

// snapshot is lanes a and b read at now, as test_timeline.py's snapshot builds them.
func snapshot(issues []timeline.Issue, s shape) *timeline.Snapshot {
	if s.branch == "" {
		s.branch = "main"
	}
	return &timeline.Snapshot{ReadAt: readAt, Repositories: []timeline.Repository{
		{Name: "o/a", Issues: issues, Releases: s.releases, IntegrationBranch: s.branch, PullRequests: s.pulls},
		{Name: "o/b", Issues: s.other},
	}}
}

func only(issues ...timeline.Issue) *timeline.Snapshot { return snapshot(issues, shape{}) }

// pull is an open pull request of lane a as the snapshot keeps it, naming the issue names (0: none).
func pull(number, names int) timeline.PullRequest {
	return timeline.PullRequest{Number: number, URL: fmt.Sprintf("https://github.com/o/a/pull/%d", number),
		Base: "main", WorkIssue: names, FieldReport: true}
}

func release(tag, at string) timeline.Release {
	return timeline.Release{Tag: tag, URL: "u", PublishedAt: at}
}

// placed is each row's number or tag of lane a, with its place.
func placed(s *timeline.Snapshot, ages bool) map[string]string {
	found := map[string]string{}
	for _, row := range timeline.Rows(s, ages) {
		if row.Repository == "a" {
			found[row.Number.String()] = row.Place
		}
	}
	return found
}

// order is each row's place, lane and number or tag.
func order(s *timeline.Snapshot) []string {
	var found []string
	for _, row := range timeline.Rows(s, false) {
		found = append(found, row.Place+" "+row.Repository+" "+row.Number.String())
	}
	return found
}

// table is the manifest's base fence, as JSON decodes it.
func table(t *testing.T, files map[string]string) map[string]any {
	t.Helper()
	manifest := files["manifest.md"]
	start := strings.Index(manifest, "```base\n") + 8
	end := strings.Index(manifest, "\n```\n")
	var definition map[string]any
	if err := json.Unmarshal([]byte(manifest[start:end]), &definition); err != nil {
		t.Fatalf("the base fence does not parse: %v", err)
	}
	return definition
}

// front is a note's frontmatter, each line `key: <json>`.
func front(t *testing.T, note string) map[string]any {
	t.Helper()
	found := map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(strings.Split(note, "---\n")[1]), "\n") {
		key, value, _ := strings.Cut(line, ": ")
		var decoded any
		if err := json.Unmarshal([]byte(value), &decoded); err != nil {
			t.Fatalf("frontmatter line %q: %v", line, err)
		}
		found[key] = decoded
	}
	return found
}

// decoded is JSON text as encoding/json decodes it, to compare with what front and table answer.
func decoded(t *testing.T, text string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func same(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got  %#v\n want %#v", what, got, want)
	}
}

// fakeGitHub is GraphQL on fake repositories: it answers each query with the pages its cursors
// ask for, recording the variables of each call and the query.
type fakeGitHub struct {
	repositories map[string]map[string]any
	pageSize     int
	calls        []map[string]any
	queries      []string
	refuse       map[string]error
}

func newGitHub(repositories map[string]map[string]any) *fakeGitHub {
	return &fakeGitHub{repositories: repositories, pageSize: 100}
}

func (f *fakeGitHub) page(items any, cursor any) map[string]any {
	nodes, _ := items.([]any)
	start := 0
	if text, ok := cursor.(string); ok {
		start, _ = strconv.Atoi(text)
	}
	end := start + f.pageSize
	if end > len(nodes) {
		end = len(nodes)
	}
	if start > len(nodes) {
		start = len(nodes)
	}
	return map[string]any{"nodes": nodes[start:end], "pageInfo": map[string]any{
		"hasNextPage": start+f.pageSize < len(nodes), "endCursor": strconv.Itoa(start + f.pageSize)}}
}

func (f *fakeGitHub) post(_ context.Context, query string, variables map[string]any) (map[string]any, error) {
	f.queries = append(f.queries, query)
	f.calls = append(f.calls, variables)
	name := fmt.Sprintf("%s/%s", variables["owner"], variables["name"])
	if err := f.refuse[name]; err != nil {
		return nil, err
	}
	data, ok := f.repositories[name]
	if !ok {
		return map[string]any{"repository": nil}, nil
	}
	repository := map[string]any{}
	if variables["withConfig"] == true {
		if config, ok := data["config"]; ok {
			repository["config"] = map[string]any{"text": config}
		} else {
			repository["config"] = nil
		}
	}
	if variables["withIssues"] == true {
		repository["issues"] = f.page(data["issues"], variables["issues"])
	}
	if variables["withTags"] == true {
		repository["refs"] = f.page(data["tags"], variables["tags"])
	}
	if variables["withPulls"] == true {
		repository["pullRequests"] = f.page(data["pulls"], variables["pulls"])
	}
	return map[string]any{"repository": repository}, nil
}

// node is an issue node as GraphQL answers it, with fields laid over.
func node(number int, fields map[string]any) any {
	n := map[string]any{"number": number, "title": fmt.Sprintf("t%d", number),
		"url": fmt.Sprintf("https://github.com/o/a/issues/%d", number), "state": "OPEN", "stateReason": nil,
		"createdAt": fmt.Sprintf("2026-10-%02dT10:00:00Z", number%28+1), "closedAt": nil, "body": "",
		"labels": map[string]any{"nodes": []any{}}}
	for key, value := range fields {
		n[key] = value
	}
	return n
}

func labelled(names ...string) map[string]any {
	nodes := []any{}
	for _, name := range names {
		nodes = append(nodes, map[string]any{"name": name})
	}
	return map[string]any{"nodes": nodes}
}

func nodes(from, to int) []any {
	var found []any
	for n := from; n <= to; n++ {
		found = append(found, node(n, nil))
	}
	return found
}
