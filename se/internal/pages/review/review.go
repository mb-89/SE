// Package review is SE's review mechanism (PG3.1), the same for every page. obs-html's Comments bar is on every page.
// The intake takes a reader's comment model in obs's own format, checks it, keeps it as the reader's overlay file
// and adds one note per new or changed entry (DEC-U64). Shown puts the stored comments into each build and each
// snapshot; View sets the snapshot's view (DEC-U56).
package review

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/pages/review/comments"
)

// Page is what the review needs of a page: its name and the map from note slug to item ID (PG1.4). The import (PG3.3)
// also needs the page's file name, as a saved copy lists it in its files, and today's nodes in the page's order.
type Page struct {
	Name  string
	Items map[string]string
	File  string
	Nodes []Node
}

// Node is one block of today's page: its id, as a comment's target names it, and its text.
type Node struct{ ID, Text string }

// Result counts the entries of one model: new, changed, removed by the author, and the same as stored.
type Result struct{ Added, Changed, Same int }

// Store keeps the overlay files of a page, by file name, in the page's private state folder (R8). Read of a
// missing file gives an error that is fs.ErrNotExist.
type Store interface {
	Read(name string) ([]byte, error)
	Write(name string, data []byte) error
	List() ([]string, error)
}

// Notes adds a note: the request notes/add with its one argument, text (DEC-U64). It gives the number of the note, "" where it is
// not known.
type Notes interface {
	Add(text string) (id string, err error)
}

// Intake takes comment models into the store and the notes. Check is the comment format's check (PG3.2); nil: it
// is made at the first use.
type Intake struct {
	Store Store
	Notes Notes
	Check *comments.Checker
}

// notePrefix starts every note of an outside comment: it is outside information and not assumed correct (DEC-U64).
const notePrefix = "Outside comment, not checked. "

func refuse(format string, a ...any) error { return &sio.Refused{Msg: fmt.Sprintf(format, a...)} }

// same says whether nobody changed the entry: a comment with the words of before is the same one, also at a new place and where the
// copy that went out showed it as resolved.
func same(before, now entry) bool {
	return bytes.Equal(before.raw, now.raw) || now.kind == "comments" && before.kind == now.kind && before.text == now.text && before.about == now.about
}

// checker gives the check of the format, made at the first use.
func (in *Intake) checker() (_ *comments.Checker, err error) {
	if in.Check == nil {
		in.Check, err = comments.New()
	}
	return in.Check, err
}

// stored gives every stored overlay by principal.
func (in *Intake) stored() (map[string]*overlay, error) {
	check, err := in.checker()
	if err != nil {
		return nil, err
	}
	names, err := in.Store.List()
	if err != nil {
		return nil, err
	}
	out := map[string]*overlay{}
	for _, name := range names {
		pr, ok := principalOf(name)
		if !ok {
			continue
		}
		b, err := in.Store.Read(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if out[pr], err = parseStored(check, b); err != nil {
			return nil, fmt.Errorf("the stored comments %s: %w", name, err)
		}
	}
	return out, nil
}

// commentsOf gives the comments of all the sets by id.
func commentsOf(sets map[string]*overlay) map[string]entry {
	all := map[string]entry{}
	for _, o := range sets {
		for _, e := range o.entries {
			if e.kind == "comments" {
				all[e.id] = e
			}
		}
	}
	return all
}

// fileName is the store's file of a principal; Feed adds the manifest's stem.
func fileName(principal string) string { return "comments." + principal + ".json" }

func principalOf(name string) (string, bool) {
	pr, ok := strings.CutPrefix(name, "comments.")
	pr, json := strings.CutSuffix(pr, ".json")
	return pr, ok && json && principalRE.MatchString(pr)
}

// fileNameForm is an author's principal, as obs-html forms it: no accents, lower case, other characters runs of "-".
func fileNameForm(author string) string {
	plain := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFKD.String(author))
	return strings.Trim(notName.ReplaceAllString(plain, "-"), "-")
}

var (
	notName     = regexp.MustCompile(`[^a-z0-9]+`)
	principalRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
)

// noteText is the note of an added or changed entry: who did what on which page and item, and the comment's text.
func noteText(p Page, e entry, changed bool, comments map[string]entry) string {
	where := p.Name
	if item := itemOf(p, e, comments); item != "" {
		where += ", item " + item
	}
	of := e
	if e.kind == "states" {
		of = comments[e.about]
	}
	if of.target != nil {
		if quote := cmp.Or(of.target.Quote, textOf(p.Nodes, of.target.Node)); quote != "" {
			where += `, at "` + shorten(quote) + `"`
		}
	}
	switch e.kind {
	case "decisions":
		return fmt.Sprintf("%s%s %s what stands on %s.", notePrefix, e.author, e.state, where)
	case "states":
		verb := map[string]string{"resolved": "resolved", "open": "reopened"}[e.state]
		return fmt.Sprintf("%s%s %s a comment on %s: %s", notePrefix, e.author, verb, where, of.text)
	}
	verb := "on"
	switch {
	case changed:
		verb = "changed a comment on"
	case e.about != "":
		verb = "replied on"
	}
	return fmt.Sprintf("%s%s %s %s: %s", notePrefix, e.author, verb, where, e.text)
}

// textOf gives the words of the node id, "" for none.
func textOf(ns []Node, id string) string {
	if i := at(ns, id); i >= 0 {
		return ns[i].Text
	}
	return ""
}

// at gives the place of the node id in ns, -1 for none.
func at(ns []Node, id string) int {
	return slices.IndexFunc(ns, func(n Node) bool { return n.ID == id })
}

// Waiting is a comment whose note is still open: the number of the note and its words.
type Waiting struct{ ID, Text string }

// Open gives the stored comments of the page that still wait, in the order of their numbers. number says the number of the open note
// with a text, "" for none.
func (in *Intake) Open(p Page, number func(note string) string) ([]Waiting, error) {
	stored, err := in.stored()
	if err != nil {
		return nil, err
	}
	all := commentsOf(stored)
	var out []Waiting
	for _, o := range stored {
		for _, e := range o.entries {
			for _, changed := range []bool{false, true} {
				text := noteText(p, e, changed, all)
				if id := number(text); id != "" {
					out = append(out, Waiting{id, strings.TrimPrefix(text, notePrefix)})
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b Waiting) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

// Shown gives the stored comments as vault files beside the manifest, named as obs names a principal's overlay file:
// manifest.comments.<principal>.json (R11). Every build and every snapshot of the page gets them. A comment that nobody waits for any
// more goes out as resolved: waits says it of the text of its note.
func (in *Intake) Shown(p Page, waits func(note string) bool) (map[string]string, error) {
	stored, err := in.stored()
	if err != nil {
		return nil, err
	}
	all := commentsOf(stored)
	out := map[string]string{}
	for pr, o := range stored {
		for i, e := range o.entries {
			if e.kind != "comments" || waits(noteText(p, e, false, all)) || waits(noteText(p, e, true, all)) {
				continue
			}
			var m map[string]any
			if err := json.Unmarshal(e.raw, &m); err != nil {
				return nil, err
			}
			m["state"] = "resolved"
			if o.entries[i].raw, err = json.Marshal(m); err != nil {
				return nil, err
			}
		}
		out["manifest."+fileName(pr)] = string(o.file())
	}
	return out, nil
}

// itemOf gives the item an entry is on (R10): its target's chapter or row, or the comment it answers or changes.
func itemOf(p Page, e entry, comments map[string]entry) string {
	seen := map[string]bool{}
	for e.target == nil {
		c, ok := comments[e.about]
		if !ok || seen[c.id] {
			return ""
		}
		seen[c.id], e = true, c
	}
	if _, row, ok := strings.Cut(e.target.Node, ":"); ok && p.Items[row] != "" {
		return p.Items[row]
	}
	return p.Items[e.target.Chapter]
}

// HubNotes is Notes through the hub: Pages calls the request notes/add on its port add (R9).
type HubNotes struct {
	Port    sio.HubPort
	Session string
	Path    string // the document that the comments are on; "" for a page of SE
}

var noteID = regexp.MustCompile(`\bn-[0-9a-f]+\b`)

// Add asks notes/add to keep text as a note.
func (n HubNotes) Add(text string) (string, error) {
	args := map[string]any{"text": text}
	if n.Path != "" {
		args["path"] = n.Path
	}
	ms, err := n.Port.Call("notes/add", &msg.Request{Kind: "notes/add", Args: args, Actor: "agent", Session: n.Session})
	for _, m := range ms {
		if a, ok := m.(*msg.Answer); ok {
			return noteID.FindString(a.Text), err
		}
	}
	return "", err
}
