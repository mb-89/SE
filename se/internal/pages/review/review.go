// Package review is SE's review mechanism (PG3.1), the same for every page. obs-html's Comments bar is on every page.
// The intake takes a reader's comment model in obs's own format, checks it, keeps it as the reader's overlay file
// and adds one note per new or changed entry (DEC-U64). Feed puts the stored comments into each build and each
// snapshot; View sets the snapshot's view (DEC-U56).
package review

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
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

// Notes adds a note: the request notes/add with its one argument, text (DEC-U64).
type Notes interface{ Add(text string) error }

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
		if err := in.Notes.Add(t); err != nil {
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

// diffEntries counts the entries of m against the author's stored set own (nil if none) and gives one note text
// for each added or changed entry. union holds every set, for the notes' items.
func diffEntries(p Page, own, m *overlay, union []*overlay) (Result, []string) {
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
	var texts []string
	for _, e := range m.entries {
		before, known := old[e.id]
		delete(old, e.id)
		switch {
		case !known:
			res.Added++
			texts = append(texts, noteText(p, e, false, comments))
		case !bytes.Equal(before.raw, e.raw):
			res.Changed++
			texts = append(texts, noteText(p, e, true, comments))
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

// Feed gives the stored comments as vault files beside the manifest, named as obs names a principal's overlay file:
// manifest.comments.<principal>.json (R11). Every build and every snapshot of the page gets them.
func Feed(s Store) (map[string]string, error) {
	names, err := s.List()
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, name := range names {
		if _, ok := principalOf(name); !ok {
			continue
		}
		b, err := s.Read(name)
		if err != nil {
			return nil, err
		}
		out["manifest."+name] = string(b)
	}
	return out, nil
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

// Served reads the comment files that obs-html serve writes beside a served page (R12, O8).
type Served struct {
	Dir   string
	Files interface {
		List(dir string) ([]string, error)
		Read(path string) ([]byte, error)
	}
	Intake *Intake
}

// Poll passes each comments.<principal>.json of Dir to the intake. It keeps no state: an unchanged file changes
// nothing in the intake (R7). A refused file does not stop the others; the errors come back together.
func (s Served) Poll(p Page) (Result, error) {
	names, err := s.Files.List(s.Dir)
	if err != nil {
		return Result{}, err
	}
	var sum Result
	var errs []error
	for _, name := range names {
		if _, ok := principalOf(path.Base(name)); !ok {
			continue
		}
		b, err := s.Files.Read(name)
		if err == nil {
			var r Result
			r, err = s.Intake.Take(p, b)
			sum.Added += r.Added
			sum.Changed += r.Changed
			sum.Deleted += r.Deleted
			sum.Same += r.Same
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
		}
	}
	return sum, errors.Join(errs...)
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
	switch e.kind {
	case "decisions":
		return fmt.Sprintf("%s%s %s a change on %s.", notePrefix, e.author, e.state, where)
	case "states":
		verb := map[string]string{"resolved": "resolved", "open": "reopened"}[e.state]
		return fmt.Sprintf("%s%s %s a comment on %s.", notePrefix, e.author, verb, where)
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
}

// Add asks notes/add to keep text as a note.
func (n HubNotes) Add(text string) error {
	_, err := n.Port.Call("notes/add", &msg.Request{Kind: "notes/add", Args: map[string]any{"text": text}, Actor: "agent", Session: n.Session})
	return err
}
