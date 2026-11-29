package timeline

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Snapshot is one read of GitHub: per repository, in the order se.toml names them, its issues,
// releases, integration branch and open pull requests, as read at ReadAt; and each repository
// GitHub refused, with its answer. The rows come from it alone.
type Snapshot struct {
	ReadAt       string
	Repositories []Repository
	Unreadable   []Gap
	// loaded is the JSON a snapshot file held, which SaveJSON writes again as Python would: its
	// keys in their order, those this package does not read among them.
	loaded any
}

// Repository is one repository's part of a snapshot, by its name <owner>/<repo>.
type Repository struct {
	Name     string
	Issues   []Issue
	Releases []Release
	// IntegrationBranch is the branch its se.toml names, "" in a snapshot saved before it was
	// read (main, as the work model's default).
	IntegrationBranch string
	PullRequests      []PullRequest
}

// Gap is a repository GitHub refused to the token, with its answer.
type Gap struct{ Name, Reason string }

// Issue is one issue as the snapshot keeps it; a time is GitHub's ISO time, "" where it has none.
type Issue struct {
	Number      int
	Title       string
	URL         string
	State       string // open or closed
	StateReason string // completed, not_planned, duplicate, reopened; "" for none
	CreatedAt   string
	ClosedAt    string
	Labels      []string
	Body        string
	// Aged is whether the snapshot keeps the issue's age ([timeline] ages): PersonSince is then
	// when it was last labelled se-person, "" where it never was.
	Aged        bool
	PersonSince string
}

// Release is a tag v<major>.<minor>.<patch>, with its release page and when it was tagged ("" where
// GitHub names no time).
type Release struct {
	Tag, URL, PublishedAt string
}

// PullRequest is an open pull request as the snapshot keeps it: the issue its description's first
// line names (WorkIssue, 0 for none) and whether it carries a field report.
type PullRequest struct {
	Number      int
	URL         string
	Base        string
	WorkIssue   int
	FieldReport bool
}

// Repository answers the snapshot's repository name.
func (s *Snapshot) Repository(name string) (*Repository, bool) {
	for i := range s.Repositories {
		if s.Repositories[i].Name == name {
			return &s.Repositories[i], true
		}
	}
	return nil, false
}

// JSON is the snapshot as timeline.py's --save-snapshot writes it, json.dumps(snapshot, indent=1):
// a snapshot read from a file as that file held it, one read from GitHub with Python's keys in
// Python's order.
func (s *Snapshot) JSON() []byte {
	if s.loaded != nil {
		return []byte(dumps(s.loaded, indented))
	}
	return []byte(dumps(s.object(), indented))
}

func nullable(text string) any {
	if text == "" {
		return nil
	}
	return text
}

// object is the snapshot as timeline.py's read builds it.
func (s *Snapshot) object() Object {
	repositories := Object{}
	for _, r := range s.Repositories {
		issues := []any{}
		for _, i := range r.Issues {
			issue := object("number", i.Number, "title", i.Title, "url", i.URL, "state", i.State,
				"state_reason", nullable(i.StateReason), "created_at", nullable(i.CreatedAt),
				"closed_at", nullable(i.ClosedAt), "labels", append([]string{}, i.Labels...), "body", i.Body)
			if i.Aged {
				issue = append(issue, Member{Key: "person_since", Value: nullable(i.PersonSince)})
			}
			issues = append(issues, issue)
		}
		releases := []any{}
		for _, rel := range r.Releases {
			releases = append(releases, object("tag", rel.Tag, "url", rel.URL, "published_at", nullable(rel.PublishedAt)))
		}
		pulls := []any{}
		for _, p := range r.PullRequests {
			var work any
			if p.WorkIssue != 0 {
				work = p.WorkIssue
			}
			pulls = append(pulls, object("number", p.Number, "url", p.URL, "base", p.Base, "work_issue", work,
				"field_report", p.FieldReport))
		}
		branch := r.IntegrationBranch
		if branch == "" {
			branch = DefaultIntegrationBranch
		}
		repositories = append(repositories, Member{Key: r.Name, Value: object("issues", issues, "releases", releases,
			"integration_branch", branch, "pull_requests", pulls)})
	}
	snapshot := object("read_at", s.ReadAt, "repositories", repositories)
	if len(s.Unreadable) > 0 {
		gaps := Object{}
		for _, g := range s.Unreadable {
			gaps = append(gaps, Member{Key: g.Name, Value: g.Reason})
		}
		snapshot = append(snapshot, Member{Key: "unreadable", Value: gaps})
	}
	return snapshot
}

// LoadSnapshot reads a snapshot file's JSON, saved by timeline.py or by this package. It refuses
// one that lacks what the rows read, naming where.
func LoadSnapshot(data []byte) (*Snapshot, error) {
	tree, err := loads(data)
	if err != nil {
		return nil, err
	}
	top, ok := tree.(Object)
	if !ok {
		return nil, fmt.Errorf("the snapshot is no JSON object")
	}
	s := &Snapshot{loaded: tree}
	if s.ReadAt, err = needString(top, "read_at", "the snapshot"); err != nil {
		return nil, err
	}
	if _, ok := parseTime(s.ReadAt); !ok {
		return nil, fmt.Errorf("the snapshot's read_at %q is no ISO time", s.ReadAt)
	}
	repositories, err := needObject(top, "repositories", "the snapshot")
	if err != nil {
		return nil, err
	}
	for _, m := range repositories {
		r, err := loadRepository(m.Key, m.Value)
		if err != nil {
			return nil, err
		}
		s.Repositories = append(s.Repositories, r)
	}
	if value, ok := top.Get("unreadable"); ok && value != nil {
		gaps, ok := value.(Object)
		if !ok {
			return nil, fmt.Errorf("the snapshot's unreadable is no object")
		}
		for _, m := range gaps {
			reason, ok := m.Value.(string)
			if !ok {
				return nil, fmt.Errorf("the snapshot's unreadable %s is no string", m.Key)
			}
			s.Unreadable = append(s.Unreadable, Gap{m.Key, reason})
		}
	}
	return s, nil
}

func loadRepository(name string, value any) (Repository, error) {
	r := Repository{Name: name}
	where := "repository " + name
	data, ok := value.(Object)
	if !ok {
		return r, fmt.Errorf("%s is no object", where)
	}
	issues, err := needList(data, "issues", where)
	if err != nil {
		return r, err
	}
	for n, item := range issues {
		issue, err := loadIssue(item, fmt.Sprintf("%s issue %d", where, n+1))
		if err != nil {
			return r, err
		}
		r.Issues = append(r.Issues, issue)
	}
	releases, err := needList(data, "releases", where)
	if err != nil {
		return r, err
	}
	for n, item := range releases {
		at := fmt.Sprintf("%s release %d", where, n+1)
		o, ok := item.(Object)
		if !ok {
			return r, fmt.Errorf("%s is no object", at)
		}
		var rel Release
		if rel.Tag, err = needString(o, "tag", at); err != nil {
			return r, err
		}
		if rel.PublishedAt, err = optionalTime(o, "published_at", at); err != nil {
			return r, err
		}
		if rel.PublishedAt != "" {
			if rel.URL, err = needString(o, "url", at); err != nil {
				return r, err
			}
		}
		r.Releases = append(r.Releases, rel)
	}
	if r.IntegrationBranch, err = optionalString(data, "integration_branch", where); err != nil {
		return r, err
	}
	if value, ok := data.Get("pull_requests"); ok && value != nil {
		pulls, ok := value.([]any)
		if !ok {
			return r, fmt.Errorf("%s's pull_requests is no list", where)
		}
		for n, item := range pulls {
			at := fmt.Sprintf("%s pull request %d", where, n+1)
			o, ok := item.(Object)
			if !ok {
				return r, fmt.Errorf("%s is no object", at)
			}
			var p PullRequest
			if p.Number, err = needInt(o, "number", at); err != nil {
				return r, err
			}
			if p.URL, err = needString(o, "url", at); err != nil {
				return r, err
			}
			if p.Base, err = needString(o, "base", at); err != nil {
				return r, err
			}
			if work, ok := o.Get("work_issue"); ok && work != nil {
				if p.WorkIssue, err = needInt(o, "work_issue", at); err != nil {
					return r, err
				}
			}
			report, ok := o.Get("field_report")
			if p.FieldReport, _ = report.(bool); !ok {
				return r, fmt.Errorf("%s has no field_report", at)
			}
			r.PullRequests = append(r.PullRequests, p)
		}
	}
	return r, nil
}

func loadIssue(item any, at string) (Issue, error) {
	var i Issue
	o, ok := item.(Object)
	if !ok {
		return i, fmt.Errorf("%s is no object", at)
	}
	var err error
	if i.Number, err = needInt(o, "number", at); err != nil {
		return i, err
	}
	for _, field := range []struct {
		key  string
		into *string
	}{{"title", &i.Title}, {"url", &i.URL}, {"state", &i.State}, {"body", &i.Body}} {
		if *field.into, err = needString(o, field.key, at); err != nil {
			return i, err
		}
	}
	if i.StateReason, err = optionalString(o, "state_reason", at); err != nil {
		return i, err
	}
	if i.CreatedAt, err = optionalTime(o, "created_at", at); err != nil {
		return i, err
	}
	if i.ClosedAt, err = optionalTime(o, "closed_at", at); err != nil {
		return i, err
	}
	labels, err := needList(o, "labels", at)
	if err != nil {
		return i, err
	}
	for _, label := range labels {
		name, ok := label.(string)
		if !ok {
			return i, fmt.Errorf("%s has a label that is no string", at)
		}
		i.Labels = append(i.Labels, name)
	}
	if _, ok := o.Get("person_since"); ok {
		i.Aged = true
		if i.PersonSince, err = optionalTime(o, "person_since", at); err != nil {
			return i, err
		}
	}
	return i, nil
}

func needString(o Object, key, at string) (string, error) {
	value, ok := o.Get(key)
	text, isText := value.(string)
	if !ok || !isText {
		return "", fmt.Errorf("%s has no string %s", at, key)
	}
	return text, nil
}

func optionalString(o Object, key, at string) (string, error) {
	value, ok := o.Get(key)
	if !ok || value == nil {
		return "", nil
	}
	text, isText := value.(string)
	if !isText {
		return "", fmt.Errorf("%s's %s is no string", at, key)
	}
	return text, nil
}

func optionalTime(o Object, key, at string) (string, error) {
	text, err := optionalString(o, key, at)
	if err == nil && text != "" {
		if _, ok := parseTime(text); !ok {
			return "", fmt.Errorf("%s's %s %q is no ISO time", at, key, text)
		}
	}
	return text, err
}

func needInt(o Object, key, at string) (int, error) {
	value, _ := o.Get(key)
	if n, ok := value.(json.Number); ok {
		if i, err := strconv.Atoi(string(n)); err == nil {
			return i, nil
		}
	}
	return 0, fmt.Errorf("%s has no integer %s", at, key)
}

func needList(o Object, key, at string) ([]any, error) {
	value, _ := o.Get(key)
	list, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%s has no list %s", at, key)
	}
	return list, nil
}

func needObject(o Object, key, at string) (Object, error) {
	value, _ := o.Get(key)
	obj, ok := value.(Object)
	if !ok {
		return nil, fmt.Errorf("%s has no object %s", at, key)
	}
	return obj, nil
}
