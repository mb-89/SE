// Package pagespike is the throw-away code of spike SP5: one self-contained page whose person's changes live in
// the old obs-html comment island, and a Go reader that takes them back with no browser and no HTML parser.
package pagespike

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// Version is the island's version, the obs core's comment model (comment-model-script VERSION).
const Version = 1

// Island is the obs core's comment model, version 1 (obs-html comment-model-script, toCore),
// with one added key: Edits (SP5 B1).
type Island struct {
	Version   int               `json:"version"`
	Files     []json.RawMessage `json:"files"`
	Names     []string          `json:"names,omitempty"`
	Comments  []Comment         `json:"comments"`
	Decisions []Decision        `json:"decisions"`
	States    []State           `json:"states,omitempty"`
	Edits     []Edit            `json:"edits,omitempty"`
}

// Body is a comment's text and its media type.
type Body struct {
	MediaType string  `json:"mediaType,omitempty"`
	Text      *string `json:"text"`
}

// Comment is one comment or reply; a reply names its parent in InReplyTo.
type Comment struct {
	ID        string         `json:"id"`
	Author    string         `json:"author,omitempty"`
	Created   string         `json:"created,omitempty"`
	State     string         `json:"state"`
	Target    map[string]any `json:"target,omitempty"`
	Body      Body           `json:"body"`
	InReplyTo string         `json:"inReplyTo,omitempty"`
}

// Decision is a reviewer's accept or reject of a target: the bless.
type Decision struct {
	ID       string         `json:"id"`
	Reviewer string         `json:"reviewer"`
	Created  string         `json:"created,omitempty"`
	Target   map[string]any `json:"target"`
	State    string         `json:"state"`
}

// State is a later state of a comment: open or resolved.
type State struct {
	ID      string `json:"id"`
	Author  string `json:"author,omitempty"`
	Created string `json:"created,omitempty"`
	Target  string `json:"target"`
	State   string `json:"state"`
}

// Edit is one field edit of the person (SP5 B1). The latest edit of a note and field wins.
type Edit struct {
	ID      string `json:"id"`
	Author  string `json:"author,omitempty"`
	Created string `json:"created,omitempty"`
	Note    string `json:"note"`
	Field   string `json:"field"`
	Value   any    `json:"value"`
}

// Read takes the island out of a page and checks it as the old fromCore does.
// It refuses a page without exactly one island, as the old importFiles does.
func Read(page []byte) (*Island, error) {
	raw, err := islandText(page)
	if err != nil {
		return nil, err
	}
	var is Island
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		return nil, fmt.Errorf("the comment island is not JSON: %w", err)
	}
	if keys["comments"] == nil || keys["decisions"] == nil {
		return nil, fmt.Errorf("the comment island is not version %d of the core's comments", Version)
	}
	if err := json.Unmarshal(raw, &is); err != nil {
		return nil, fmt.Errorf("the comment island does not fit the core's comments: %w", err)
	}
	return &is, is.check()
}

// islandText finds the island by text. It walks the page's script elements only: after an opening
// <script tag it jumps to the next </script, so code inside a script is never taken for a tag.
func islandText(page []byte) ([]byte, error) {
	var found [][]byte
	lower := bytes.ToLower(page)
	for at := 0; ; {
		start := bytes.Index(lower[at:], []byte("<script"))
		if start < 0 {
			break
		}
		start += at
		end := bytes.IndexByte(page[start:], '>')
		if end < 0 {
			break
		}
		tag := page[start : start+end]
		body := start + end + 1
		close := bytes.Index(lower[body:], []byte("</script"))
		if close < 0 {
			break
		}
		if bytes.Contains(tag, []byte(`id="obs-comments"`)) && bytes.Contains(tag, []byte("data-comment-island")) {
			found = append(found, page[body:body+close])
		}
		at = body + close
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("Expected one comment island, found %d", len(found))
	}
	raw := bytes.TrimSpace(found[0])
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	return raw, nil
}

func (is *Island) check() error {
	if is.Version != Version {
		return fmt.Errorf("the comment island is not version %d of the core's comments", Version)
	}
	ids := map[string]bool{}
	for _, c := range is.Comments {
		if c.ID == "" || c.Body.Text == nil || !openOrResolved(c.State) || ids[c.ID] {
			return fmt.Errorf("the comment island holds an invalid comment %q", c.ID)
		}
		ids[c.ID] = true
	}
	parent := map[string]string{}
	for _, c := range is.Comments {
		if c.InReplyTo != "" {
			if !ids[c.InReplyTo] {
				return fmt.Errorf("the reply %s answers no comment of the island", c.ID)
			}
			parent[c.ID] = c.InReplyTo
		}
	}
	for id := range parent {
		seen := map[string]bool{}
		for at := id; parent[at] != ""; at = parent[at] {
			if seen[at] {
				return fmt.Errorf("the comment island holds a chain of replies that reaches no root")
			}
			seen[at] = true
		}
	}
	for _, d := range is.Decisions {
		if d.ID == "" || d.Reviewer == "" || d.Target == nil || (d.State != "accepted" && d.State != "rejected") {
			return fmt.Errorf("the comment island holds an invalid decision %q", d.ID)
		}
	}
	for _, s := range is.States {
		if s.ID == "" || !ids[s.Target] || !openOrResolved(s.State) {
			return fmt.Errorf("the comment island holds an invalid state entry %q", s.ID)
		}
	}
	edits := map[string]bool{}
	for _, e := range is.Edits {
		if e.ID == "" || e.Note == "" || e.Field == "" || edits[e.ID] {
			return fmt.Errorf("the comment island holds an invalid edit %q", e.ID)
		}
		edits[e.ID] = true
	}
	return nil
}

func openOrResolved(s string) bool { return s == "open" || s == "resolved" }

func created(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

// CommentState is the comment's latest state entry's state, as the old commentState: of one time,
// the entry whose author, then id, sorts first; without an entry, the state it was created with.
func (is *Island) CommentState(c Comment) string {
	var best *State
	for i := range is.States {
		s := &is.States[i]
		if s.Target != c.ID {
			continue
		}
		if best == nil {
			best = s
			continue
		}
		a, b := created(s.Created), created(best.Created)
		if a.After(b) || (a.Equal(b) && (s.Author < best.Author || (s.Author == best.Author && s.ID < best.ID))) {
			best = s
		}
	}
	if best == nil {
		return c.State
	}
	return best.State
}

// Values gives each note's fields as the person left them: the latest edit per note and field,
// by time and then by id.
func (is *Island) Values() map[string]map[string]any {
	edits := append([]Edit(nil), is.Edits...)
	sort.SliceStable(edits, func(i, j int) bool {
		a, b := created(edits[i].Created), created(edits[j].Created)
		if !a.Equal(b) {
			return a.Before(b)
		}
		return edits[i].ID < edits[j].ID
	})
	out := map[string]map[string]any{}
	for _, e := range edits {
		if out[e.Note] == nil {
			out[e.Note] = map[string]any{}
		}
		out[e.Note][e.Field] = e.Value
	}
	return out
}
