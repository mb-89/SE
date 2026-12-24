package items

import (
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/vc"
)

// The mark of the backlog (F53.a): the front matter of an item says state: backlogged, and why in reason.

// IsItem says whether the page with the text b is an item: its front matter names its ID.
func IsItem(b []byte) bool { return vc.ItemID(b) != "" }

// Mark reads the mark of the page with the text b: whether it is an item, whether that is in the backlog, and why.
func Mark(b []byte) (item bool, reason string, parked bool) {
	reason, parked = Backlog(b)
	return IsItem(b), reason, parked
}

// Backlog says whether the item with the text b is in the backlog, and why; false for a text that is no item.
func Backlog(b []byte) (reason string, in bool) {
	id, _, state, _, _ := itemHead(b)
	if id == "" || state != backlogged {
		return "", false
	}
	head, _, _ := fenced(string(b))
	for l := range strings.Lines(head) {
		if k, v, _ := strings.Cut(l, ":"); k == "reason" {
			_ = yaml.Unmarshal([]byte(v), &reason)
		}
	}
	return reason, true
}

// Waiting is one thing in the backlog: an item, a facet of one ("F64.b"), or a line of a list.
type Waiting struct{ ID, Title, Reason string }

// Waits gives what the page p with the text b holds of the backlog: the item that it is, with all that stands in it, else its facets
// and its lines that wait.
func Waits(p string, b []byte) (out []Waiting) {
	if Planted(p) || !anyBacklog.Match(b) {
		return nil
	}
	id, _, _, title, _ := itemHead(b)
	if reason, in := Backlog(b); in {
		return []Waiting{{id, title, reason}}
	}
	_, fs := unitsOf(headOf(b))
	for _, f := range fs {
		if f.State == backlogged {
			out = append(out, Waiting{id + "." + f.Letter, f.Name, ""})
		}
	}
	for _, d := range Definitions(p, b) {
		if d.Later && !d.Own {
			out = append(out, Waiting{d.ID, d.Title, strings.TrimSpace(later.ReplaceAllString(d.Text, ""))})
		}
	}
	return out
}

// anyBacklog is a quick look for a page that holds none of the backlog, as most do.
var anyBacklog = regexp.MustCompile(`(?i)backlogged`)
