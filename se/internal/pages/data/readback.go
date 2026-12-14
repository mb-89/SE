package data

import (
	"bytes"
	"encoding/json"
	"fmt"

	sio "se/internal/io"
	"se/internal/msg"
)

// OutsideMark starts the text of each note made from a returned comment (DEC-U64): the comment is outside
// information, private like every note (DEC-U9), and not assumed correct.
const OutsideMark = "From outside, unverified: "

// comment is one comment or reply of obs-html's comment island, version 1 (SP5's reader, comments only).
type comment struct {
	ID     string `json:"id"`
	Author string `json:"author"`
	Body   struct {
		Text *string `json:"text"`
	} `json:"body"`
}

// ReadBack reads the returned snapshot at path through the files door (read) and keeps each of its comments,
// replies too, as one note through notes/add (D18). by is the ask that wants the read-back: its actor, proof and
// session go on. It gives the texts of the notes. Nothing acts on a comment as an instruction.
func ReadBack(p sio.HubPort, read func(path string) ([]byte, error), path string, by msg.Request) ([]string, error) {
	b, err := read(path)
	if err != nil {
		return nil, err
	}
	cs, err := comments(b)
	if err != nil {
		return nil, &msg.Refusal{Cause: path + ": " + err.Error(),
			Expectation: "a snapshot saved by obs-html, with one comment island",
			Remedy:      "give the snapshot file as it came back, not a copy saved by the browser"}
	}
	var texts []string
	for _, c := range cs {
		who := c.Author
		if who == "" {
			who = "someone"
		}
		text := OutsideMark + who + " on " + path + ": " + *c.Body.Text
		ask := &msg.Request{Kind: "notes/add", Args: map[string]any{"text": text}, Actor: by.Actor,
			Proof: by.Proof, Session: by.Session}
		if _, err := p.Call("notes/add", ask); err != nil {
			return texts, err
		}
		texts = append(texts, text)
	}
	return texts, nil
}

// comments takes the comments out of the page's one comment island, as SP5's reader does: it walks the script
// elements only, so code inside a script is never taken for the island.
func comments(page []byte) ([]comment, error) {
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
		tag, body := page[start:start+end], start+end+1
		stop := bytes.Index(lower[body:], []byte("</script"))
		if stop < 0 {
			break
		}
		if bytes.Contains(tag, []byte(`id="obs-comments"`)) && bytes.Contains(tag, []byte("data-comment-island")) {
			found = append(found, page[body:body+stop])
		}
		at = body + stop
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("expected one comment island, found %d", len(found))
	}
	var is struct {
		Version  int       `json:"version"`
		Comments []comment `json:"comments"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(found[0]), &is); err != nil {
		return nil, fmt.Errorf("the comment island is not JSON: %w", err)
	}
	if is.Version != 1 {
		return nil, fmt.Errorf("the comment island is version %d, not 1", is.Version)
	}
	for _, c := range is.Comments {
		if c.ID == "" || c.Body.Text == nil {
			return nil, fmt.Errorf("the comment island holds an invalid comment %q", c.ID)
		}
	}
	return is.Comments, nil
}
