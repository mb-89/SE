package delegation

import (
	"context"
	"fmt"
	"sort"

	"se/components/template"
)

// refresh: the work issue read again and compared with the last read, its changes reported and its
// snapshot saved; each new or edited comment with its author, and each change comment SE wrote
// (a scope change, a planned split, a re-scope, a reopen) with what it asks of the worker.

func init() { handlers["refresh"] = runRefresh }

// changeTemplates are the interface templates of a change comment, in the order they are tried.
var changeTemplates = []string{"scope-change", "planned-split", "re-scope", "reopen"}

func runRefresh(ctx context.Context, env Env, a Args) (int, error) {
	changes, err := refresh(ctx, env, a.Int("issue"), a.Given("issue"), a.Str("repo"))
	if err != nil {
		return 0, err
	}
	if a.On("json") {
		fmt.Fprintln(env.Stdout, Dumps(changes, true))
	} else {
		printChanges(env, changes)
	}
	return 0, nil
}

func commentList(comments []Comment) []any {
	list := []any{}
	for _, c := range comments {
		list = append(list, c.Record())
	}
	return list
}

func intList(n []int) []any {
	list := []any{}
	for _, x := range n {
		list = append(list, x)
	}
	return list
}

// issueChanges are what changed between the last read and this one.
func issueChanges(previous *Issue, issue Issue) (*Obj, []Comment, []Comment) {
	old := map[string]Comment{}
	if previous != nil {
		for _, c := range previous.Comments {
			old[c.ID] = c
		}
	}
	var added, edited []Comment
	for _, c := range issue.Comments {
		was, ok := old[c.ID]
		if !ok {
			added = append(added, c)
		} else if was.Body != c.Body {
			edited = append(edited, c)
		}
	}
	changes := O("issue", issue.URL, "number", issue.Number, "updatedAt", issue.UpdatedAt,
		"first_read", previous == nil, "title", nil, "body_diff", []any{},
		"requirements_changed", []any{}, "requirements_added", []any{}, "requirements_removed", []any{},
		"new_comments", commentList(added), "edited_comments", commentList(edited))
	titleChanged, bodyChanged := false, false
	if previous != nil {
		if previous.Title != issue.Title {
			changes.Set("title", []any{previous.Title, issue.Title})
			titleChanged = true
		}
		diff := unifiedDiff(splitLines(withoutBeat(previous.Body)), splitLines(withoutBeat(issue.Body)), "before", "now", 1)
		list := []any{}
		for _, line := range diff {
			list = append(list, line)
		}
		changes.Set("body_diff", list)
		bodyChanged = len(diff) > 0
		oldItems, newItems := requirementItems(previous.Body), requirementItems(issue.Body)
		var changed, addedNumbers, removed []int
		for n, item := range newItems {
			if was, ok := oldItems[n]; ok && was != item {
				changed = append(changed, n)
			} else if !ok {
				addedNumbers = append(addedNumbers, n)
			}
		}
		for n := range oldItems {
			if _, ok := newItems[n]; !ok {
				removed = append(removed, n)
			}
		}
		sort.Ints(changed)
		sort.Ints(addedNumbers)
		sort.Ints(removed)
		changes.Set("requirements_changed", intList(changed)).Set("requirements_added", intList(addedNumbers)).
			Set("requirements_removed", intList(removed))
	}
	changes.Set("changed", previous == nil || titleChanged || bodyChanged || len(added) > 0 || len(edited) > 0)
	return changes, added, edited
}

// refresh reads the work issue again: number, else the recorded one; its repository named, else the
// recorded one's, else origin's.
func refresh(ctx context.Context, env Env, number int, given bool, explicit string) (*Obj, error) {
	snapshot, err := loadSnapshot(env.Root)
	if err != nil {
		return nil, err
	}
	var previous *Issue
	if snapshot != nil {
		p := IssueFromRecord(snapshot)
		previous = &p
	}
	if !given {
		if previous == nil {
			return nil, refuse("No work issue recorded; pass --issue N")
		}
		number = previous.Number
	}
	repo := Repo(explicit)
	if repo == "" && previous != nil && previous.Number == number {
		repo = Repo(previous.Repo)
	}
	if repo == "" {
		repo = Repo(RemoteRepo(ctx, env.Root))
		if repo == "" {
			return nil, refuse("No repository: pass --repo [HOST/]OWNER/REPO or add a git remote origin")
		}
	}
	inside, err := outsideSwitch(env.Root)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(env.Stderr, "Phase: read work issue #%d\n", number)
	issue, err := readIssue(ctx, env, number, repo, inside != nil)
	if err != nil {
		return nil, err
	}
	warning, err := CheckKind(issue, Work, "work_tickets.py refresh")
	if err != nil {
		return nil, err
	}
	if warning != "" {
		fmt.Fprintln(env.Stderr, warning)
	}
	if previous != nil && previous.Number != number {
		previous = nil
	}
	fmt.Fprintln(env.Stderr, "Phase: compare it with the last read")
	changes, added, edited := issueChanges(previous, issue)
	if err := saveSnapshot(env.Root, issue); err != nil {
		return nil, err
	}
	if inside != nil {
		for i := range added {
			added[i] = outsideComment(added[i], inside)
		}
		for i := range edited {
			edited[i] = outsideComment(edited[i], inside)
		}
		changes.Set("new_comments", commentList(added)).Set("edited_comments", commentList(edited))
	}
	var plain []Comment
	for _, c := range append(append([]Comment{}, added...), edited...) {
		if !c.Outside {
			plain = append(plain, c)
		}
	}
	found, err := changeComments(env.SE, plain)
	if err != nil {
		return nil, err
	}
	changes.Set("change_comments", found)
	return changes, nil
}

// outsideComment is a comment as a role reads it with the [outside-text] switch on: unchanged from
// an inside author, else its body inside the envelope.
func outsideComment(c Comment, inside []string) Comment {
	association := ""
	if c.Association != nil {
		association = *c.Association
	}
	if Inside(association, inside) {
		return c
	}
	c.Body, _ = Envelope(c.Body, "a comment by "+c.Author+" at "+c.CreatedAt, association)
	c.Outside = true
	return c
}

// fromTemplate is a template engine value as JSON: each Object an Obj.
func fromTemplate(v any) any {
	switch v := v.(type) {
	case template.Object:
		o := O()
		for _, p := range v {
			o.Set(p.Key, fromTemplate(p.Value))
		}
		return o
	case []any:
		list := []any{}
		for _, x := range v {
			list = append(list, fromTemplate(x))
		}
		return list
	}
	return v
}

// changeComments are each comment that holds one of changeTemplates, in their order: its URL, the
// template and its fields.
func changeComments(se string, comments []Comment) ([]any, error) {
	found := []any{}
	for _, c := range comments {
		for _, name := range changeTemplates {
			t, err := seTemplate(se, name)
			if err != nil {
				return nil, err
			}
			if fields, ok := template.Find(t, c.Body); ok {
				found = append(found, O("url", c.URL, "template", name, "fields", fromTemplate(fields)))
				break
			}
		}
	}
	return found, nil
}

func field(fields *Obj, name string) string { return Str(fields.Get(name)) }

func rows(fields *Obj, name string) []*Obj {
	list, _ := fields.Get(name).([]any)
	var out []*Obj
	for _, x := range list {
		if o, ok := x.(*Obj); ok {
			out = append(out, o)
		}
	}
	return out
}

// changeLines are what a change comment asks of the worker, a line each.
func changeLines(change *Obj) []string {
	fields, _ := change.Get("fields").(*Obj)
	name := Str(change.Get("template"))
	summary := field(fields, "summary")
	if summary == "" {
		summary = field(fields, "follow_up")
	}
	lines := []string{fmt.Sprintf("%s (%s): %s", name, Str(change.Get("url")), summary)}
	switch name {
	case "scope-change":
		lines = append(lines, fmt.Sprintf("  the person, %s: \"%s\"", field(fields, "said"), field(fields, "quote")))
		for _, r := range rows(fields, "added") {
			lines = append(lines, fmt.Sprintf("  requirement %s added: %s", field(r, "number"), field(r, "text")))
		}
		for _, r := range rows(fields, "replaced") {
			lines = append(lines, fmt.Sprintf("  requirement %s replaced: %s", field(r, "number"), field(r, "text")))
		}
		for _, r := range rows(fields, "acceptance") {
			lines = append(lines, "  acceptance added: "+field(r, "text"))
		}
		if len(rows(fields, "added"))+len(rows(fields, "replaced"))+len(rows(fields, "acceptance")) > 0 {
			lines = append(lines, "  add or edit a ticket for each (work_tickets.py create --acceptance <text>)")
		}
	case "planned-split":
		for _, r := range rows(fields, "pieces") {
			lines = append(lines, fmt.Sprintf("  piece %s: #%s on %s: %s", field(r, "order"), field(r, "issue"), field(r, "branch"), field(r, "what")))
		}
	case "re-scope":
		lines = append(lines, "  landed: "+field(fields, "landed"))
		for _, r := range rows(fields, "moved") {
			lines = append(lines, fmt.Sprintf("  moved to #%s: %s", field(r, "issue"), field(r, "what")))
		}
		for _, r := range rows(fields, "dropped") {
			lines = append(lines, fmt.Sprintf("  dropped: %s: %s", field(r, "what"), field(r, "why")))
		}
	default:
		lines = append(lines, "  closes when: "+field(fields, "closes"))
	}
	return lines
}

func printChanges(env Env, changes *Obj) {
	header := fmt.Sprintf("Work issue #%d (%s)", Int(changes.Get("number")), Str(changes.Get("issue")))
	if !changes.Get("changed").(bool) {
		fmt.Fprintf(env.Stdout, "%s: unchanged since the last read (updated %s)\n", header, Str(changes.Get("updatedAt")))
		return
	}
	state := "CHANGED since the last read"
	if changes.Get("first_read").(bool) {
		state = "first read"
	}
	fmt.Fprintf(env.Stdout, "%s: %s\n", header, state)
	if title, ok := changes.Get("title").([]any); ok {
		fmt.Fprintf(env.Stdout, "title: %s -> %s\n", template.ReprString(Str(title[0])), template.ReprString(Str(title[1])))
	}
	if diff, _ := changes.Get("body_diff").([]any); len(diff) > 0 {
		fmt.Fprintln(env.Stdout, "body:")
		for _, line := range diff {
			fmt.Fprintf(env.Stdout, "  %s\n", Str(line))
		}
	}
	for _, kv := range [][2]string{{"requirements_changed", "changed"}, {"requirements_added", "added"}, {"requirements_removed", "removed"}} {
		list, _ := changes.Get(kv[0]).([]any)
		for _, n := range list {
			fmt.Fprintf(env.Stdout, "requirement %d %s\n", Int(n), kv[1])
		}
	}
	if list, _ := changes.Get("requirements_added").([]any); len(list) > 0 {
		fmt.Fprintln(env.Stdout, "run intake again to add tickets for added requirements")
	}
	if list, _ := changes.Get("change_comments").([]any); len(list) > 0 {
		for _, c := range list {
			for _, line := range changeLines(c.(*Obj)) {
				fmt.Fprintln(env.Stdout, line)
			}
		}
	}
	for _, kv := range [][2]string{{"new_comments", "comment"}, {"edited_comments", "edited comment"}} {
		list, _ := changes.Get(kv[0]).([]any)
		for _, x := range list {
			c := x.(*Obj)
			var by *bool
			if b, ok := c.Get("byOwner").(bool); ok {
				by = &b
			}
			fmt.Fprintf(env.Stdout, "%s by %s at %s (%s):%s\n", kv[1], Str(c.Get("author")), Str(c.Get("createdAt")), Str(c.Get("url")), Mark(by))
			for _, line := range splitLines(Str(c.Get("body"))) {
				fmt.Fprintf(env.Stdout, "  %s\n", line)
			}
		}
	}
}
