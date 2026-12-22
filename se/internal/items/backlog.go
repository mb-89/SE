package items

import (
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/vc"
)

// The mark of the backlog (F53.a): the front matter of an item says state: backlogged, and why in reason.

// IsItem says whether the page with the text b is an item: its front matter names its ID.
func IsItem(b []byte) bool { return vc.ItemID(b) != "" }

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

// SetBacklog gives the text b of an item with the mark and the reason, or without both for an empty reason. Nothing else of
// it changes, but another state gives way to the mark.
func SetBacklog(b []byte, reason string) ([]byte, error) {
	lines := strings.SplitAfter(string(b), "\n")
	out := []string{lines[0]}
	end := strings.TrimLeft(lines[0], "-") // the line break of the file
	i, ours := 1, false                    // ours: the line goes on with a value that is gone
	for ; i < len(lines) && !strings.HasPrefix(lines[i], "---"); i++ {
		if k, _, _ := strings.Cut(lines[i], ":"); k == "state" || k == "reason" {
			ours = true
		} else if ours = ours && strings.HasPrefix(k, " "); !ours {
			out = append(out, lines[i])
		}
	}
	if reason != "" {
		v, err := yaml.Marshal(strings.Join(strings.Fields(reason), " "))
		if err != nil {
			return nil, err
		}
		out = append(out, "state: "+backlogged+end, "reason: "+strings.TrimSpace(string(v))+end)
	}
	return []byte(strings.Join(append(out, lines[i:]...), "")), nil
}
