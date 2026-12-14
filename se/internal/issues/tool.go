package issues

import (
	"fmt"
	"strings"

	"se/internal/msg"
)

// Text gives the report as the tool's answer: the counts first, then what is for the person (DEC-U62: no count
// that is 0).
func (r Report) Text() string {
	type count struct {
		n          int
		dry, wrote string
	}
	counts := []count{
		{r.Created, "to create", "created"}, {r.Updated, "to update", "updated"}, {r.Linked, "to link", "linked"},
		{r.Unlinked, "to unlink", "unlinked"}, {r.Closed, "to close", "closed"}, {r.Made, "labels to make", "labels made"},
	}
	var parts []string
	for _, c := range counts {
		if c.n == 0 {
			continue
		}
		if r.Dry {
			parts = append(parts, fmt.Sprintf("%d %s", c.n, c.dry))
		} else {
			parts = append(parts, fmt.Sprintf("%d %s", c.n, c.wrote))
		}
	}
	head := fmt.Sprintf("%s, iteration %s: ", r.Repo, r.Iter)
	if r.Dry {
		head = "Dry run, nothing written. " + head
	}
	var b strings.Builder
	switch {
	case len(parts) == 0:
		b.WriteString(head + "in step with the plan, no write.")
	case r.Dry:
		fmt.Fprintf(&b, "%s%s; %d writes, about %d s at one write a second.", head, strings.Join(parts, ", "), r.Writes, r.Writes)
	default:
		fmt.Fprintf(&b, "%s%s; %d writes.", head, strings.Join(parts, ", "), r.Writes)
	}
	if r.Waited > 0 {
		fmt.Fprintf(&b, " Waited %s for GitHub's rate limit.", r.Waited)
	}
	if r.Stopped != "" {
		fmt.Fprintf(&b, "\nStopped for GitHub's rate limit. Run plan publish again from %s; it goes on where it stopped.", r.Stopped)
	}
	if len(r.Notes) > 0 {
		b.WriteString("\nFor the person:")
		for _, n := range r.Notes {
			ref := n.ID
			if n.Issue != "" {
				ref = n.Issue + " (" + n.ID + ")"
			}
			b.WriteString("\n- " + ref + ": " + n.Why)
		}
	}
	return b.String()
}

// Publish answers the agent tool `plan publish` (request plan/publish): a dry run unless args write is true.
// repos is the setting plan.repos. A refusal is a *msg.Refusal.
func Publish(d Deps, args map[string]any, repos []string) (*msg.Answer, error) {
	o := Options{Repos: repos}
	o.Write, _ = args["write"].(bool)
	o.Iter, _ = args["iter"].(string)
	o.Cut, _ = args["cut"].(string)
	r, err := Write(d, o)
	if err != nil {
		return nil, err
	}
	return &msg.Answer{Text: r.Text(), NeedsPerson: len(r.Notes) > 0}, nil
}
