package timeline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	toml "github.com/pelletier/go-toml/v2"
)

// API is GitHub's API, whose GraphQL endpoint the read posts to.
const API = "https://api.github.com"

// A field report sits in a pull request's description between these markers (work_tickets.py
// REPORT_BEGIN and REPORT_END, which write it).
const (
	ReportBegin = "<!-- se:field-report -->"
	ReportEnd   = "<!-- se:field-report:end -->"
)

// ReadError is GitHub refusing the read, with its answer.
type ReadError struct{ Reason string }

func (e *ReadError) Error() string { return e.Reason }

// query is the one query per page and repository: a page of its issues, of its tags and of its
// open pull requests, each with what the page needs, so the read never asks per issue, tag or pull
// request; the first page also brings the repository's se.toml. A connection already read to its
// end is left out of the next page's query.
const query = `
query($owner: String!, $name: String!, $issues: String, $tags: String, $pulls: String,
      $withIssues: Boolean!, $withTags: Boolean!, $withPulls: Boolean!, $withConfig: Boolean!) {
  repository(owner: $owner, name: $name) {
    config: object(expression: "HEAD:se.toml") @include(if: $withConfig) { ... on Blob { text } }
    issues(first: 100, after: $issues) @include(if: $withIssues) {
      pageInfo { hasNextPage endCursor }
      nodes { number title url state stateReason createdAt closedAt body labels(first: 30) { nodes { name } } }
    }
    refs(refPrefix: "refs/tags/", first: 100, after: $tags) @include(if: $withTags) {
      pageInfo { hasNextPage endCursor }
      nodes {
        name
        target {
          ... on Commit { committedDate }
          ... on Tag { tagger { date } target { ... on Commit { committedDate } } }
        }
      }
    }
    pullRequests(states: OPEN, first: 100, after: $pulls) @include(if: $withPulls) {
      pageInfo { hasNextPage endCursor }
      nodes { number url baseRefName body }
    }
  }
}
`

// labelEvents are what each issue also brings with [timeline] ages on: its last label events, in
// the same request.
const labelEvents = " timelineItems(itemTypes: [LABELED_EVENT], last: 10)" +
	" { nodes { ... on LabeledEvent { createdAt label { name } } } }"

var agesQuery = strings.Replace(query, "labels(first: 30) { nodes { name } } }",
	"labels(first: 30) { nodes { name } }"+labelEvents+" }", -1)

// Query is the query one page and repository sends: without ages today's, with ages each issue's
// label events too.
func Query(ages bool) string {
	if ages {
		return agesQuery
	}
	return query
}

// Poster sends one GraphQL query with its variables and answers the response's `data`; a
// *ReadError where GitHub refuses.
type Poster func(ctx context.Context, query string, variables map[string]any) (map[string]any, error)

// HTTPPoster posts to GitHub's GraphQL API with token (in the workflow, its own).
func HTTPPoster(token string) Poster {
	client := &http.Client{Timeout: 120 * time.Second}
	return func(ctx context.Context, q string, variables map[string]any) (map[string]any, error) {
		body, err := json.Marshal(map[string]any{"query": q, "variables": variables})
		if err != nil {
			return nil, err
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, API+"/graphql", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("User-Agent", "se-timeline")
		response, err := client.Do(request)
		if err != nil {
			var failed *url.Error
			if errors.As(err, &failed) {
				err = failed.Err
			}
			return nil, &ReadError{fmt.Sprintf("GitHub could not be reached: %v", err)}
		}
		defer response.Body.Close()
		if response.StatusCode >= 400 {
			return nil, &ReadError{fmt.Sprintf("GitHub answered %d to the GraphQL read", response.StatusCode)}
		}
		decoder := json.NewDecoder(response.Body)
		decoder.UseNumber()
		var answer struct {
			Data   map[string]any `json:"data"`
			Errors []any          `json:"errors"`
		}
		if err := decoder.Decode(&answer); err != nil {
			return nil, &ReadError{fmt.Sprintf("GitHub answered no JSON to the GraphQL read: %v", err)}
		}
		if len(answer.Errors) > 0 {
			var messages []string
			for _, e := range answer.Errors {
				message := "?"
				if m, ok := e.(map[string]any); ok {
					if text, ok := m["message"]; ok {
						message = fmt.Sprint(text)
					}
				}
				messages = append(messages, message)
			}
			return nil, &ReadError{"GitHub refused the read: " + strings.Join(messages, "; ")}
		}
		if answer.Data == nil {
			return nil, &ReadError{"GitHub answered no data to the GraphQL read"}
		}
		return answer.Data, nil
	}
}

// node reading: GitHub's answer as encoding/json decodes it, or as a test's fake gives it.

func field(node any, key string) any {
	if m, ok := node.(map[string]any); ok {
		return m[key]
	}
	return nil
}

func str(value any) string {
	text, _ := value.(string)
	return text
}

func integer(value any) (int, bool) {
	switch n := value.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		if n == float64(int(n)) {
			return int(n), true
		}
	case json.Number:
		i, err := strconv.Atoi(string(n))
		return i, err == nil
	}
	return 0, false
}

func list(value any) []any {
	items, _ := value.([]any)
	if items == nil {
		if maps, ok := value.([]map[string]any); ok {
			for _, m := range maps {
				items = append(items, m)
			}
		}
	}
	return items
}

// TagDate is when a tag was made: an annotated tag's tagger date, else its commit's date.
func TagDate(target any) string {
	if date := str(field(field(target, "tagger"), "date")); date != "" {
		return date
	}
	if date := str(field(target, "committedDate")); date != "" {
		return date
	}
	return str(field(field(target, "target"), "committedDate"))
}

// PersonSince is when an issue node was last labelled se-person: its newest such label event's
// createdAt, or "".
func PersonSince(issue any) string {
	newest, at := "", time.Time{}
	for _, event := range list(field(field(issue, "timelineItems"), "nodes")) {
		stamp := str(field(event, "createdAt"))
		if str(field(field(event, "label"), "name")) != Person || stamp == "" {
			continue
		}
		when, ok := parseTime(stamp)
		if ok && (newest == "" || when.After(at)) {
			newest, at = stamp, when
		}
	}
	return newest
}

// IntegrationBranch is the integration branch a repository's se.toml names (`[project]
// integration_branch`), main where it has none, names none or does not parse.
func IntegrationBranch(config string) string {
	var data map[string]any
	if err := toml.Unmarshal([]byte(config), &data); err != nil {
		return DefaultIntegrationBranch
	}
	project, _ := data["project"].(map[string]any)
	branch, _ := project["integration_branch"].(string)
	if strip(branch) == "" {
		return DefaultIntegrationBranch
	}
	return branch
}

// CarriesFieldReport is whether a pull request's description holds a field report: its begin
// marker, then its end.
func CarriesFieldReport(body string) bool {
	begin := strings.Index(body, ReportBegin)
	return begin >= 0 && strings.Contains(body[begin:], ReportEnd)
}

// readRepository is one repository's issues, releases, integration branch and open pull requests,
// in one batched pass.
func readRepository(ctx context.Context, name string, post Poster, ages bool) (Repository, error) {
	owner, repo, _ := strings.Cut(name, "/")
	r := Repository{Name: name}
	var issues, tags, pulls []any
	config := ""
	cursors := map[string]any{"issues": nil, "tags": nil, "pulls": nil}
	more := map[string]bool{"issues": true, "tags": true, "pulls": true}
	first := true
	for more["issues"] || more["tags"] || more["pulls"] {
		data, err := post(ctx, Query(ages), map[string]any{"owner": owner, "name": repo,
			"issues": cursors["issues"], "tags": cursors["tags"], "pulls": cursors["pulls"],
			"withIssues": more["issues"], "withTags": more["tags"], "withPulls": more["pulls"], "withConfig": first})
		if err != nil {
			return r, err
		}
		repository, ok := data["repository"].(map[string]any)
		if !ok {
			return r, &ReadError{fmt.Sprintf("GitHub returned no repository %s; check [timeline] in se.toml", name)}
		}
		if first {
			config = str(field(repository["config"], "text"))
			first = false
		}
		for _, c := range []struct {
			key, field string
			into       *[]any
		}{{"issues", "issues", &issues}, {"tags", "refs", &tags}, {"pulls", "pullRequests", &pulls}} {
			if !more[c.key] {
				continue
			}
			connection, ok := repository[c.field].(map[string]any)
			if !ok {
				return r, &ReadError{fmt.Sprintf("GitHub returned no %s of %s", c.field, name)}
			}
			*c.into = append(*c.into, list(connection["nodes"])...)
			info := field(connection, "pageInfo")
			more[c.key], _ = field(info, "hasNextPage").(bool)
			cursors[c.key] = field(info, "endCursor")
		}
	}
	for _, node := range issues {
		number, _ := integer(field(node, "number"))
		var labels []string
		for _, label := range list(field(field(node, "labels"), "nodes")) {
			labels = append(labels, str(field(label, "name")))
		}
		sort.Strings(labels)
		issue := Issue{Number: number, Title: str(field(node, "title")), URL: str(field(node, "url")),
			State: strings.ToLower(str(field(node, "state"))), StateReason: strings.ToLower(str(field(node, "stateReason"))),
			CreatedAt: str(field(node, "createdAt")), ClosedAt: str(field(node, "closedAt")), Labels: labels,
			Body: str(field(node, "body")), Aged: ages}
		if issue.Labels == nil {
			issue.Labels = []string{}
		}
		if ages {
			issue.PersonSince = PersonSince(node)
		}
		r.Issues = append(r.Issues, issue)
	}
	for _, tag := range tags {
		tagName := str(field(tag, "name"))
		if !releaseTag(tagName) {
			continue
		}
		r.Releases = append(r.Releases, Release{Tag: tagName,
			URL: fmt.Sprintf("https://github.com/%s/releases/tag/%s", name, tagName), PublishedAt: TagDate(field(tag, "target"))})
	}
	r.IntegrationBranch = IntegrationBranch(config)
	for _, node := range pulls {
		number, _ := integer(field(node, "number"))
		body := str(field(node, "body"))
		work, _ := WorkIssue(body, name)
		r.PullRequests = append(r.PullRequests, PullRequest{Number: number, URL: str(field(node, "url")),
			Base: str(field(node, "baseRefName")), WorkIssue: work, FieldReport: CarriesFieldReport(body)})
	}
	return r, nil
}

// releaseTag is whether a tag is a release, v<major>.<minor>.<patch> (docs/settings.md "Release
// tags"); the moving v<major> is none. Its digits are re's \d, of any script.
func releaseTag(tag string) bool {
	rest, ok := strings.CutPrefix(tag, "v")
	if !ok {
		return false
	}
	parts := strings.Split(rest, ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, r := range part {
			if !isDigit(r) {
				return false
			}
		}
	}
	return true
}

// Read is the snapshot: per repository, its issues and its releases, as read at now.
//
// GraphQL's issues are issues only; pull requests are never read as issues. With ages each issue
// also keeps its PersonSince ([timeline] ages); without it the snapshot is the same as before the
// setting. A repository whose read GitHub refuses goes under Unreadable with the refusal; where
// every one is refused, the read fails with a *ReadError naming each.
func Read(ctx context.Context, names []string, post Poster, now time.Time, ages bool) (*Snapshot, error) {
	s := &Snapshot{ReadAt: now.UTC().Format("2006-01-02T15:04:05") + "+00:00"}
	for _, name := range names {
		r, err := readRepository(ctx, name, post, ages)
		if err != nil {
			s.Unreadable = append(s.Unreadable, Gap{name, err.Error()})
			continue
		}
		s.Repositories = append(s.Repositories, r)
	}
	if len(s.Unreadable) > 0 && len(s.Repositories) == 0 {
		var reasons []string
		for _, g := range s.Unreadable {
			reasons = append(reasons, g.Name+": "+g.Reason)
		}
		return nil, &ReadError{strings.Join(reasons, "; ")}
	}
	return s, nil
}

// Reference is one reference of a pull request's description: its keyword, lower case, and the
// number it names.
type Reference struct {
	Keyword string
	Number  int
}

// keywords are the words a reference starts with (pr_issues.py KEYWORDS).
var keywords = []string{"refs", "closes", "fixes", "lands"}

// References are the references body names in repository on host (github.com where ""), in order,
// without repeats, as pr_issues.py's `references` reads them: `Refs`, `Closes`, `Fixes` or `Lands`
// in any case, whitespace, then `#<n>` or `https://<host>/<repository>/issues/<n>` (or `/pull/<n>`),
// each a word of its own.
func References(body, repository, host string) []Reference {
	if host == "" {
		host = "github.com"
	}
	runes := []rune(body)
	var found []Reference
	for i := 0; i < len(runes); {
		ref, end, ok := referenceAt(runes, i, repository, host)
		if !ok {
			i++
			continue
		}
		seen := false
		for _, f := range found {
			seen = seen || f == ref
		}
		if !seen {
			found = append(found, ref)
		}
		i = end
	}
	return found
}

// referenceAt reads a reference starting at i of runes: it, where it ends, and whether one starts
// there.
func referenceAt(runes []rune, i int, repository, host string) (Reference, int, bool) {
	if !atWordBoundary(runes, i) {
		return Reference{}, 0, false
	}
	for _, keyword := range keywords {
		j, ok := foldPrefix(runes, i, keyword)
		if !ok {
			continue
		}
		k := j
		for k < len(runes) && isSpace(runes[k]) {
			k++
		}
		if k == j {
			return Reference{}, 0, false
		}
		start := -1
		if k < len(runes) && runes[k] == '#' {
			start = k + 1
		} else if at, ok := foldPrefix(runes, k, "https://"+host+"/"+repository+"/"); ok {
			if end, ok := foldPrefix(runes, at, "issues/"); ok {
				start = end
			} else if end, ok := foldPrefix(runes, at, "pull/"); ok {
				start = end
			}
		}
		if start < 0 {
			return Reference{}, 0, false
		}
		end := start
		for end < len(runes) && isDigit(runes[end]) {
			end++
		}
		if end == start || !atWordBoundary(runes, end) {
			return Reference{}, 0, false
		}
		number, err := strconv.Atoi(asciiDigits(runes[start:end]))
		if err != nil {
			return Reference{}, 0, false
		}
		return Reference{keyword, number}, end, true
	}
	return Reference{}, 0, false
}

// WorkIssue is the number of the issue the first line of body names in repository (pr_issues.py's
// `work_issue`, the one parser of how a pull request names its issue); ok is false without one.
func WorkIssue(body, repository string) (int, bool) {
	line, _, _ := strings.Cut(body, "\n")
	found := References(line, repository, "")
	if len(found) == 0 {
		return 0, false
	}
	return found[0].Number, true
}
