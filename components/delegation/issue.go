package delegation

import (
	"fmt"
	"regexp"
	"strings"
)

// Issue is a work issue as intake's snapshot keeps it (work_tickets.py issue_record): its repository
// `host/owner/name`, number, page address, title, body, last update, labels and comments.
type Issue struct {
	Repo      string
	Number    int
	URL       string
	Title     string
	Body      string
	UpdatedAt string
	Labels    []string
	Comments  []Comment
}

// Comment is one comment as the snapshot keeps it, with whether the repository's owner account wrote
// it (nil for one recorded before the flag existed) and, with the [outside-text] switch on, its
// author's association.
type Comment struct {
	ID          string
	Author      string
	ByOwner     *bool
	CreatedAt   string
	URL         string
	Body        string
	Association *string
	Outside     bool
}

// Refusal is a command's refusal: work_tickets.py's QueueError, printed `error: <text>`, exit code 1.
type Refusal struct{ Text string }

func (r *Refusal) Error() string { return r.Text }

func refuse(format string, args ...any) error { return &Refusal{fmt.Sprintf(format, args...)} }

var issueURLPattern = regexp.MustCompile(`^https?://([^/]+)/([^/]+)/([^/]+)/issues/\d+$`)

// LabelSet is the issue's labels as a set.
func (i Issue) LabelSet() map[string]bool {
	set := map[string]bool{}
	for _, l := range i.Labels {
		set[l] = true
	}
	return set
}

// Record is the issue as the snapshot file holds it, in its keys' order.
func (i Issue) Record() *Obj {
	labels := []any{}
	for _, l := range i.Labels {
		labels = append(labels, O("name", l))
	}
	comments := []any{}
	for _, c := range i.Comments {
		comments = append(comments, c.Record())
	}
	return O("repo", i.Repo, "number", i.Number, "url", i.URL, "title", i.Title, "body", i.Body,
		"updatedAt", i.UpdatedAt, "labels", labels, "comments", comments)
}

// Record is the comment as the snapshot holds it.
func (c Comment) Record() *Obj {
	o := O("id", c.ID, "author", c.Author)
	if c.ByOwner != nil {
		o.Set("byOwner", *c.ByOwner)
	}
	o.Set("createdAt", c.CreatedAt).Set("url", c.URL).Set("body", c.Body)
	if c.Association != nil {
		o.Set("association", *c.Association)
	}
	if c.Outside {
		o.Set("outside", true)
	}
	return o
}

// firstOf is the first of keys item holds a value for that is neither nil nor "": gh's camelCase
// name, or the REST API's and the GitHub tools' snake_case one.
func firstOf(item *Obj, keys ...string) any {
	for _, k := range keys {
		if v := item.Get(k); v != nil && v != "" {
			return v
		}
	}
	return ""
}

// webURL is the page address of an issue or comment: `html_url`, else `url`.
func webURL(item *Obj) string { return Str(firstOf(item, "html_url", "url")) }

func crlf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// labelNames are an answer's label names, from objects or the GitHub tools' strings.
func labelNames(item *Obj) []string {
	var names []string
	list, _ := item.Get("labels").([]any)
	for _, l := range list {
		if o, ok := l.(*Obj); ok {
			names = append(names, Str(o.Get("name")))
		} else {
			names = append(names, Str(l))
		}
	}
	return names
}

// associationOf is the author association a read carries; "" where it carries none.
func associationOf(item *Obj) string {
	return Str(firstOf(item, "authorAssociation", "author_association"))
}

// commentOf is one comment of an issue of repo from the REST API's or the GitHub tools' form
// (work_tickets.py comment_record).
func commentOf(item *Obj, repo string, associations bool) Comment {
	author := firstOf(item, "author", "user")
	login := Str(author)
	if o, ok := author.(*Obj); ok {
		login = Str(o.Get("login"))
	}
	by := ByOwner(login, repo)
	c := Comment{ID: Str(item.Get("id")), Author: login, ByOwner: &by,
		CreatedAt: Str(firstOf(item, "createdAt", "created_at")), URL: webURL(item), Body: crlf(Str(item.Get("body")))}
	if associations {
		a := associationOf(item)
		c.Association = &a
	}
	return c
}

// IssueOf is the work issue from the REST API's or the GitHub tools' answer, with comments read apart
// (nil: the answer's own list, or none where it counts none) (work_tickets.py issue_record).
func IssueOf(data *Obj, comments []*Obj, associations bool) (Issue, error) {
	url := webURL(data)
	m := issueURLPattern.FindStringSubmatch(url)
	if m == nil {
		return Issue{}, refuse("Unexpected issue URL: %s; the work issue's page address (`html_url` or `url`) is needed", pyRepr(url))
	}
	if comments == nil {
		switch inline := data.Get("comments").(type) {
		case []any:
			for _, c := range inline {
				if o, ok := c.(*Obj); ok {
					comments = append(comments, o)
				}
			}
		default:
			if truthy(inline) {
				return Issue{}, refuse("The work issue has %s comment(s) and none were given: save them as your GitHub tools read them and pass --comments-file <file>", Str(inline))
			}
		}
	}
	repo := m[1] + "/" + m[2] + "/" + m[3]
	issue := Issue{Repo: repo, Number: Int(data.Get("number")), URL: url, Title: Str(data.Get("title")),
		Body: crlf(Str(data.Get("body"))), UpdatedAt: Str(firstOf(data, "updatedAt", "updated_at")), Labels: labelNames(data)}
	for _, c := range comments {
		issue.Comments = append(issue.Comments, commentOf(c, repo, associations))
	}
	return issue, nil
}

// IssueFromRecord reads a snapshot's record back.
func IssueFromRecord(o *Obj) Issue {
	issue := Issue{Repo: Str(o.Get("repo")), Number: Int(o.Get("number")), URL: Str(o.Get("url")),
		Title: Str(o.Get("title")), Body: Str(o.Get("body")), UpdatedAt: Str(o.Get("updatedAt")), Labels: labelNames(o)}
	list, _ := o.Get("comments").([]any)
	for _, c := range list {
		co, ok := c.(*Obj)
		if !ok {
			continue
		}
		comment := Comment{ID: Str(co.Get("id")), Author: Str(co.Get("author")), CreatedAt: Str(co.Get("createdAt")),
			URL: Str(co.Get("url")), Body: Str(co.Get("body"))}
		if b, ok := co.Get("byOwner").(bool); ok {
			comment.ByOwner = &b
		}
		if co.Has("association") {
			a := Str(co.Get("association"))
			comment.Association = &a
		}
		issue.Comments = append(issue.Comments, comment)
	}
	return issue
}

// pyRepr is Python's repr of a string, as a refusal quotes a value.
func pyRepr(s string) string {
	q := "'"
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		q = `"`
	}
	var b strings.Builder
	b.WriteString(q)
	for _, r := range s {
		switch {
		case r == '\\':
			b.WriteString(`\\`)
		case string(r) == q:
			b.WriteString(`\` + q)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteString(q)
	return b.String()
}
