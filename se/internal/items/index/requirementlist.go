package index

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	"se/internal/items"
	"se/internal/msg"
)

// RequirementsName is the request that lists the requirements a filter matches, for a person: se requirements.
const RequirementsName = "items/requirements"

// requirements answers items/requirements: the pages with the template requirement that the filter matches, by the one
// filter language (IF4.e). A line names a requirement; json gives every field of it.
func (s *Server) requirements(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, nil, []string{"filter", "json"}); err != nil {
		return nil, err
	}
	filter, isText := r.Args["filter"].(string)
	if v, given := r.Args["filter"]; given && !isText {
		return nil, msg.Refuse(errid.ItemsAsk, fmt.Sprintf("%s has the filter %v, which is no text", RequirementsName, v), "the contract of "+RequirementsName+" takes filter as a text", "give filter as a text")
	}
	all, err := s.matches(items.KindRequirement, "")
	if err != nil {
		return nil, err
	}
	found, err := s.matches(items.KindRequirement, filter)
	if err != nil {
		return nil, err
	}
	planted := func(e items.Entry) bool { return items.Planted(e.Path) }
	all, found = slices.DeleteFunc(all, planted), slices.DeleteFunc(found, planted)
	slices.SortStableFunc(found, func(a, b items.Entry) int { return byID(a.ID, b.ID) })
	if full, _ := r.Args["json"].(bool); full {
		out := make([]map[string]any, 0, len(found))
		for _, e := range found {
			out = append(out, map[string]any{"path": e.Path, "fields": e.Fields, "body": e.Body})
		}
		b, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			return nil, err
		}
		return []msg.Message{&msg.Answer{Text: string(b)}}, nil
	}
	return []msg.Message{listed(all, found, strings.TrimSpace(filter) != "")}, nil
}

// listed gives the count and one line for each requirement found. Where none matches, it names the fields that the pages
// have, as a wrong name matches nothing.
func listed(all, found []items.Entry, filtered bool) *msg.Answer {
	if len(all) == 0 {
		return &msg.Answer{Text: "no page has the template requirement; se trace <id> reads the requirements of a list or a table"}
	}
	a := &msg.Answer{Text: fmt.Sprintf("%d requirements", len(all))}
	if filtered {
		a.Text = fmt.Sprintf("%d of %s", len(found), a.Text)
	}
	if len(found) == 0 {
		names := map[string]bool{}
		for _, e := range all {
			for n := range e.Fields {
				names[n] = true
			}
		}
		a.Text += "; a filter names a field of the page: " + strings.Join(slices.Sorted(maps.Keys(names)), ", ")
	}
	for _, e := range found {
		title, _ := e.Fields["title"].(string)
		l := strings.TrimSpace(e.ID + " " + title)
		if e.Fields["state"] == items.Backlogged {
			l += " (in the backlog)"
		}
		a.Lines = append(a.Lines, l)
	}
	return a
}

// byID orders two IDs by their letters, then by their number, then by the rest.
func byID(a, b string) int {
	parts := func(s string) (string, int, string) {
		i := strings.IndexAny(s, "0123456789")
		if i < 0 {
			return s, 0, ""
		}
		rest := strings.TrimLeft(s[i:], "0123456789")
		n, _ := strconv.Atoi(s[i : len(s)-len(rest)])
		return s[:i], n, rest
	}
	la, na, ra := parts(a)
	lb, nb, rb := parts(b)
	return cmp.Or(cmp.Compare(la, lb), cmp.Compare(na, nb), cmp.Compare(ra, rb))
}
