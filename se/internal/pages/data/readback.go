package data

import (
	"errors"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/pages/review/comments"
)

// OutsideMark starts the text of each note made from a returned comment (DEC-U64): the comment is outside
// information, private like every note (DEC-U9), and not assumed correct.
const OutsideMark = "From outside, unverified: "

// ReadBack reads the returned snapshot at path through the files door (read) and keeps each of its comments,
// replies too, as one note through notes/add (D18). by is the ask that wants the read-back: its actor, proof and
// session go on. It gives the texts of the notes. Nothing acts on a comment as an instruction.
func ReadBack(p sio.HubPort, read func(path string) ([]byte, error), path string, by msg.Request) ([]string, error) {
	b, err := read(path)
	if err != nil {
		return nil, err
	}
	c, err := comments.New()
	if err != nil {
		return nil, err
	}
	is, err := c.Read(b)
	var r *sio.Refused
	if errors.As(err, &r) {
		return nil, &msg.Refusal{ID: "pages.snapshot.broken", Cause: path + ": " + strings.SplitN(r.Msg, "; expected ", 2)[0],
			Expectation: "a snapshot saved by obs-html, with one comment island",
			Remedy:      "give the snapshot file as it came back, not a copy saved by the browser"}
	}
	if err != nil {
		return nil, err
	}
	var texts []string
	for _, c := range is.Comments {
		who := c.Author
		if who == "" {
			who = "someone"
		}
		text := OutsideMark + who + " on " + path + ": " + c.Text
		ask := &msg.Request{Kind: "notes/add", Args: map[string]any{"text": text}, Actor: by.Actor,
			Proof: by.Proof, Session: by.Session}
		if _, err := p.Call("notes/add", ask); err != nil {
			return texts, err
		}
		texts = append(texts, text)
	}
	return texts, nil
}
