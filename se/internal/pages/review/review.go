// Package review is SE's review mechanism (PG3.1), the same for every page. obs-html's Comments bar is on every page.
// The intake takes a reader's comment model in obs's own format, checks it, keeps it as the reader's overlay file
// and adds one note per new or changed entry (DEC-U64). Shown puts the stored comments into each build and each
// snapshot; View sets the snapshot's view (DEC-U56).
package review

import (
	"bytes"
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
	"se/internal/pages/frame"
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
type Result struct{ Added, Changed, Deleted, Same int }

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

// Intake takes comment models into the store and the notes. Check is the comment format's check (PG3.2); Take
// builds it at its first use when it is nil.
type Intake struct {
	Store Store
	Notes Notes
	Check *comments.Checker
}

// notePrefix starts every note of an outside comment: it is outside information and not assumed correct (DEC-U64).
const notePrefix = "Outside comment, not checked. "

func refuse(format string, a ...any) error { return &sio.Refused{Msg: fmt.Sprintf(format, a...)} }

// Take takes one author's whole set of comments, decisions and states in obs's returned form (R5). The set replaces
// the author's stored set (R7). Each added or changed entry gives one note; the store is written only after every
// note is added (R9). A model obs would refuse is refused, and nothing is written.
func (in *Intake) Take(p Page, model []byte) (Result, error) {
	if in.Check == nil {
		c, err := comments.New()
		if err != nil {
			return Result{}, err
		}
		in.Check = c
	}
	m, err := parse(in.Check, model)
	if err != nil {
		return Result{}, err
	}
	stored, err := in.read()
	if err != nil {
		return Result{}, err
	}
	own := stored[m.principal]
	delete(stored, m.principal)
	owner := map[string]string{} // id to principal, of the other authors
	for pr, o := range stored {
		for _, e := range o.entries {
			owner[e.id] = pr
		}
	}
	for _, e := range m.entries {
		if pr, ok := owner[e.id]; ok {
			return Result{}, refuse("the entry %s is %s's; expected only entries of %s; remedy: give a new entry a new id",
				e.id, pr, m.principal)
		}
	}
	union := []*overlay{m}
	for _, o := range stored {
		union = append(union, o)
	}
	if err := checkUnion(in.Check, union); err != nil {
		return Result{}, err
	}

	res, texts := diffEntries(p, own, m, union)
	if res.Added+res.Changed+res.Deleted == 0 {
		return res, nil
	}
	for _, t := range texts {
		if !t.note {
			continue
		}
		if _, err := in.Notes.Add(t.text); err != nil {
			return Result{}, fmt.Errorf("a comment of %s on %s is not kept as a note, and the store is unchanged: %w",
				m.names[0], p.Name, err)
		}
	}
	b, err := m.file()
	if err != nil {
		return Result{}, err
	}
	return res, in.Store.Write(fileName(m.principal), b)
}

// told is what a reader did, in words. It is a note too, but for a comment that they resolved: that one waits for nobody.
type told struct {
	text string
	note bool
}

// same says whether nobody changed the entry: a comment with the words of before is the same one, also at a new place and where the
// copy that went out showed it as resolved.
func same(before, now entry) bool {
	return bytes.Equal(before.raw, now.raw) || now.kind == "comments" && before.kind == now.kind && before.text == now.text && before.inReplyTo == now.inReplyTo
}

// diffEntries counts the entries of m against the author's stored set own (nil if none) and gives the words for each added or
// changed entry. union holds every set, for the notes' items.
func diffEntries(p Page, own, m *overlay, union []*overlay) (Result, []told) {
	old := map[string]entry{}
	if own != nil {
		for _, e := range own.entries {
			old[e.id] = e
		}
	}
	comments := map[string]entry{}
	for _, o := range union {
		for _, e := range o.entries {
			if e.kind == "comments" {
				comments[e.id] = e
			}
		}
	}
	var res Result
	var texts []told
	for _, e := range m.entries {
		before, known := old[e.id]
		delete(old, e.id)
		switch {
		case !known:
			res.Added++
			texts = append(texts, told{noteText(p, e, false, comments), e.kind != "states" || e.state != "resolved"})
		case !same(before, e):
			res.Changed++
			texts = append(texts, told{noteText(p, e, true, comments), true})
		default:
			res.Same++
		}
	}
	res.Deleted = len(old)
	return res, texts
}

// read gives every stored overlay by principal.
func (in *Intake) read() (map[string]*overlay, error) {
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
		o, err := parseStored(in.Check, b)
		if err != nil {
			return nil, fmt.Errorf("the stored comments %s: %w", name, err)
		}
		out[pr] = o
	}
	return out, nil
}

// fileName is the store's file of a principal; Feed adds the manifest's stem.
func fileName(principal string) string { return "comments." + principal + ".json" }

func principalOf(name string) (string, bool) {
	if !strings.HasPrefix(name, "comments.") || !strings.HasSuffix(name, ".json") {
		return "", false
	}
	pr := strings.TrimSuffix(strings.TrimPrefix(name, "comments."), ".json")
	return pr, principalRE.MatchString(pr)
}

// View sets the view a snapshot opens in (R3): "page" (or "") keeps the page's own layout, "document" is obs-html's
// paged layout.
func View(p frame.Page, view string) (frame.Page, error) {
	switch view {
	case "", "page":
		return p, nil
	case "document":
		p.Layout = "paged"
		return p, nil
	}
	return p, refuse("the view %q is not known; expected page or document; remedy: choose view=page or view=document", view)
}

// fileNameForm is an author's principal, as obs-html forms it: no accents, lower case, other characters runs of "-".
func fileNameForm(author string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFKD.String(author) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		r = unicode.ToLower(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

var principalRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// noteText is the note of an added or changed entry: who did what on which page and item, and the comment's text.
func noteText(p Page, e entry, changed bool, comments map[string]entry) string {
	where := p.Name
	if item := itemOf(p, e, comments); item != "" {
		where += ", item " + item
	}
	of := e
	if e.kind == "states" {
		of = comments[e.stateOf]
	}
	if of.target != nil {
		quote := of.target.Quote
		if quote == "" {
			quote = textOf(p.Nodes, of.target.Node)
		}
		if quote != "" {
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
	case e.inReplyTo != "":
		verb = "replied on"
	}
	return fmt.Sprintf("%s%s %s %s: %s", notePrefix, e.author, verb, where, e.text)
}

// textOf gives the words of the node id, "" for none.
func textOf(ns []Node, id string) string {
	if i := slices.IndexFunc(ns, func(n Node) bool { return n.ID == id }); i >= 0 {
		return ns[i].Text
	}
	return ""
}

// Waiting is a comment whose note is still open: the number of the note and its words.
type Waiting struct{ ID, Text string }

// Open gives the stored comments of the page that still wait, in the order of their numbers. number says the number of the open note
// with a text, "" for none.
func (in *Intake) Open(p Page, number func(note string) string) ([]Waiting, error) {
	stored, all, err := in.stored()
	if err != nil {
		return nil, err
	}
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

// stored gives every stored overlay by principal, and the comments of them all by id.
func (in *Intake) stored() (map[string]*overlay, map[string]entry, error) {
	if in.Check == nil {
		c, err := comments.New()
		if err != nil {
			return nil, nil, err
		}
		in.Check = c
	}
	stored, err := in.read()
	all := map[string]entry{}
	for _, o := range stored {
		for _, e := range o.entries {
			if e.kind == "comments" {
				all[e.id] = e
			}
		}
	}
	return stored, all, err
}

// Shown gives the stored comments as vault files beside the manifest, named as obs names a principal's overlay file:
// manifest.comments.<principal>.json (R11). Every build and every snapshot of the page gets them. A comment that nobody waits for any
// more goes out as resolved: waits says it of the text of its note.
func (in *Intake) Shown(p Page, waits func(note string) bool) (map[string]string, error) {
	stored, all, err := in.stored()
	if err != nil {
		return nil, err
	}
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
		b, err := o.file()
		if err != nil {
			return nil, err
		}
		out["manifest."+fileName(pr)] = string(b)
	}
	return out, nil
}

// itemOf gives the item an entry is on (R10): its target's chapter or row, or the comment it answers or changes.
func itemOf(p Page, e entry, comments map[string]entry) string {
	seen := map[string]bool{}
	for e.target == nil {
		next := e.inReplyTo
		if e.kind == "states" {
			next = e.stateOf
		}
		c, ok := comments[next]
		if !ok || seen[next] {
			return ""
		}
		seen[next] = true
		e = c
	}
	if i := strings.IndexByte(e.target.Node, ':'); i >= 0 {
		if item, ok := p.Items[e.target.Node[i+1:]]; ok {
			return item
		}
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
