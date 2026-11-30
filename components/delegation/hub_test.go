package delegation

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

// fakeHub is a small GitHub that keeps its state: labels, issues with their labels, comments and
// native blockers, and git refs with the commits they point at, so the tests of parts, filing,
// leases and boxes read back what they wrote. Every call is one REST path below
// repos/alice/se/, as the Door makes it; a refusal names its HTTP status as gh does.
type fakeHub struct {
	mu        sync.Mutex
	now       func() time.Time
	labels    map[string]string // name → description
	issues    map[int]*hubIssue
	refs      map[string]string // refs/... → commit sha
	commits   map[string]hubCommit
	next      int
	commitN   int
	calls     []string
	mainSHA   string
	beforeRef func(ref string) // a hook run before a ref is created, for the race test
}

type hubIssue struct {
	number   int
	title    string
	body     string
	labels   []string
	state    string
	created  time.Time
	comments []string
	blockers []int
}

type hubCommit struct {
	message string
	date    time.Time
}

func newFakeHub(now func() time.Time) *fakeHub {
	h := &fakeHub{now: now, labels: map[string]string{"work": "", "ready": "", "in-progress": "", "repo:se": ""},
		issues: map[int]*hubIssue{}, refs: map[string]string{}, commits: map[string]hubCommit{}, next: 1, mainSHA: "a0"}
	h.commits["a0"] = hubCommit{"main", now()}
	h.refs["refs/heads/main"] = "a0"
	return h
}

// issue adds an open work issue on part (none for ""), created at minutes after the epoch of the
// test, ready unless labelled otherwise.
func (h *fakeHub) issue(number int, title, part string, minutes int, labels ...string) *hubIssue {
	all := []string{"work", "repo:se"}
	if len(labels) == 0 {
		labels = []string{"ready"}
	}
	all = append(all, labels...)
	if part != "" {
		all = append(all, PartLabel(part))
		if _, ok := h.labels[PartLabel(part)]; !ok {
			h.labels[PartLabel(part)] = "the " + part
		}
	}
	i := &hubIssue{number: number, title: title, body: "<!-- se:fleet -->\n## Goal\n\nIt works.\n", labels: all, state: "open",
		created: time.Date(2026, 11, 1, 0, minutes, 0, 0, time.UTC)}
	h.issues[number] = i
	if number >= h.next {
		h.next = number + 1
	}
	return i
}

func (h *fakeHub) Usable() error { return nil }

func status(code int, text string) error {
	return refuse("gh api failed: gh: %s (HTTP %d)", text, code)
}

func (i *hubIssue) record(h *fakeHub) *Obj {
	labels := []any{}
	for _, l := range i.labels {
		labels = append(labels, O("name", l))
	}
	open := 0
	for _, b := range i.blockers {
		if bi := h.issues[b]; bi != nil && bi.state == "open" {
			open++
		}
	}
	return O("number", i.number, "id", 1000+i.number, "title", i.title, "body", i.body, "state", i.state,
		"labels", labels, "comments", len(i.comments), "created_at", i.created.Format(time.RFC3339),
		"html_url", fmt.Sprintf("https://github.com/alice/se/issues/%d", i.number),
		"issue_dependencies_summary", O("blocked_by", open))
}

func (i *hubIssue) has(label string) bool {
	for _, l := range i.labels {
		if l == label {
			return true
		}
	}
	return false
}

func (h *fakeHub) Call(_ context.Context, method, path string, body any, _ string) (any, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.calls = append(h.calls, method+" "+path)
	if strings.HasPrefix(path, "search/issues") {
		return O("items", []any{}), nil
	}
	rest, ok := strings.CutPrefix(path, "repos/alice/se/")
	if !ok {
		return nil, status(404, "Not Found")
	}
	p, q, _ := strings.Cut(rest, "?")
	values, _ := url.ParseQuery(q)
	b, _ := body.(*Obj)
	switch {
	case method == "GET" && p == "labels":
		if values.Get("page") != "" && values.Get("page") != "1" {
			return []any{}, nil
		}
		list := []any{}
		for _, name := range sortedNames(h.labels) {
			list = append(list, O("name", name, "description", h.labels[name]))
		}
		return list, nil
	case method == "GET" && strings.HasPrefix(p, "labels/"):
		name, _ := url.PathUnescape(strings.TrimPrefix(p, "labels/"))
		if d, ok := h.labels[name]; ok {
			return O("name", name, "description", d), nil
		}
		return nil, status(404, "Not Found")
	case method == "POST" && p == "labels":
		name := Str(b.Get("name"))
		if _, ok := h.labels[name]; ok {
			return nil, status(422, "Validation Failed")
		}
		h.labels[name] = Str(b.Get("description"))
		return O("name", name), nil
	case method == "GET" && p == "issues":
		if values.Get("page") != "" && values.Get("page") != "1" {
			return []any{}, nil
		}
		want := []string{}
		if l := values.Get("labels"); l != "" {
			want = strings.Split(l, ",")
		}
		list := []any{}
		for _, n := range sortedIssues(h.issues) {
			i := h.issues[n]
			if values.Get("state") != "all" && i.state != values.Get("state") {
				continue
			}
			all := true
			for _, w := range want {
				all = all && i.has(w)
			}
			if all {
				list = append(list, i.record(h))
			}
		}
		return list, nil
	case method == "GET" && p == "pulls":
		return []any{}, nil
	case method == "POST" && p == "issues":
		n := h.next
		h.next++
		i := &hubIssue{number: n, title: Str(b.Get("title")), body: Str(b.Get("body")), state: "open", created: h.now()}
		if list, ok := b.Get("labels").([]any); ok {
			for _, l := range list {
				i.labels = append(i.labels, Str(l))
			}
		}
		h.issues[n] = i
		return i.record(h), nil
	}
	parts := strings.Split(p, "/")
	if parts[0] == "issues" && len(parts) >= 2 {
		n := Int(parts[1])
		i := h.issues[n]
		if i == nil {
			return nil, status(404, "Not Found")
		}
		switch {
		case len(parts) == 2 && method == "GET":
			return i.record(h), nil
		case len(parts) == 2 && method == "PATCH":
			if b.Has("labels") {
				i.labels = nil
				for _, l := range b.Get("labels").([]any) {
					i.labels = append(i.labels, Str(l))
				}
			}
			if b.Has("body") {
				i.body = Str(b.Get("body"))
			}
			if b.Has("state") {
				i.state = Str(b.Get("state"))
			}
			return i.record(h), nil
		case len(parts) == 3 && parts[2] == "comments" && method == "POST":
			i.comments = append(i.comments, Str(b.Get("body")))
			return O("id", 500+len(i.comments)), nil
		case len(parts) == 3 && parts[2] == "comments" && method == "GET":
			list := []any{}
			for k, c := range i.comments {
				list = append(list, O("id", 500+k, "body", c))
			}
			return list, nil
		case len(parts) == 4 && parts[2] == "dependencies" && method == "POST":
			id := Int(b.Get("issue_id"))
			i.blockers = append(i.blockers, id-1000)
			return O(), nil
		case len(parts) == 4 && parts[3] == "blocked_by" && method == "GET":
			list := []any{}
			for _, bn := range i.blockers {
				list = append(list, h.issues[bn].record(h))
			}
			return list, nil
		case len(parts) == 4 && parts[3] == "blocking" && method == "GET":
			list := []any{}
			for _, n := range sortedIssues(h.issues) {
				for _, bn := range h.issues[n].blockers {
					if bn == i.number {
						list = append(list, h.issues[n].record(h))
					}
				}
			}
			return list, nil
		case len(parts) == 3 && parts[2] == "assignees":
			return O(), nil
		}
	}
	if parts[0] == "git" {
		switch {
		case method == "GET" && parts[1] == "ref":
			ref := "refs/" + strings.Join(parts[2:], "/")
			sha, ok := h.refs[ref]
			if !ok {
				return nil, status(404, "Not Found")
			}
			return O("ref", ref, "object", O("sha", sha)), nil
		case method == "GET" && parts[1] == "matching-refs":
			if strings.HasSuffix(p, "/") {
				return nil, status(400, "Request path could not be canonicalized.")
			}
			prefix := "refs/" + strings.Join(parts[2:], "/")
			list := []any{}
			for _, ref := range sortedNames(h.refs) {
				if strings.HasPrefix(ref, prefix) {
					list = append(list, O("ref", ref, "object", O("sha", h.refs[ref])))
				}
			}
			return list, nil
		case method == "GET" && parts[1] == "commits":
			c, ok := h.commits[parts[2]]
			if !ok {
				return nil, status(404, "Not Found")
			}
			return O("sha", parts[2], "message", c.message, "tree", O("sha", "t-"+parts[2]),
				"committer", O("date", c.date.UTC().Format(time.RFC3339))), nil
		case method == "POST" && parts[1] == "commits":
			h.commitN++
			sha := fmt.Sprintf("c%d", h.commitN)
			h.commits[sha] = hubCommit{Str(b.Get("message")), h.now()}
			return O("sha", sha), nil
		case method == "POST" && parts[1] == "refs":
			ref := Str(b.Get("ref"))
			if h.beforeRef != nil {
				hook := h.beforeRef
				h.beforeRef = nil
				h.mu.Unlock()
				hook(ref)
				h.mu.Lock()
			}
			if _, ok := h.refs[ref]; ok {
				return nil, status(422, "Reference already exists")
			}
			h.refs[ref] = Str(b.Get("sha"))
			return O("ref", ref), nil
		case method == "PATCH" && parts[1] == "refs":
			ref := "refs/" + strings.Join(parts[2:], "/")
			if _, ok := h.refs[ref]; !ok {
				return nil, status(422, "Reference does not exist")
			}
			h.refs[ref] = Str(b.Get("sha"))
			return O("ref", ref), nil
		case method == "DELETE" && parts[1] == "refs":
			ref := "refs/" + strings.Join(parts[2:], "/")
			if _, ok := h.refs[ref]; !ok {
				return nil, status(422, "Reference does not exist")
			}
			delete(h.refs, ref)
			return O(), nil
		}
	}
	return nil, status(404, "Not Found: "+method+" "+p)
}

func sortedNames[V any](m map[string]V) []string {
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func sortedIssues(m map[int]*hubIssue) []int {
	numbers := make([]int, 0, len(m))
	for k := range m {
		numbers = append(numbers, k)
	}
	sort.Ints(numbers)
	return numbers
}
