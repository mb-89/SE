package review

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/pages/review/comments"
)

// The import (PG3.3) brings the comments of several saved copies of one page back onto today's page. Each copy's
// island is split by author, the copies are merged by entry id, and each comment is placed on today's page: at its
// node, else by its quoted text, else at the nearest node that is left.

// placesFile is SE's own store file of the comments whose place is gone. It is no overlay file: obs's schema allows
// no field beyond its own on a comment, so the place cannot go into comments.<principal>.json.
const placesFile = "places.json"

// CopyResult is what became of one copy: its authors, or why it was refused.
type CopyResult struct {
	Index   int
	Authors []string
	Refusal string
}

// Placed is a comment that is not at its old node: moved to To by its quote, or gone (To is the nearest node left;
// empty for the top of the page).
type Placed struct {
	ID, Author, Quote, From, To string
	Near                        string // the words of To
	Gone                        bool
}

// Report is the answer of Import: each copy, the counts of entries, and each comment that moved or lost its place.
type Report struct {
	Copies []CopyResult
	Result
	Moved, Gone []Placed
	Said        []string // each added or changed entry in words, with the number of its note
}

// place is the record of a lost place, as places.json keeps it.
type place struct {
	Gone    bool   `json:"gone"`
	Nearest string `json:"nearest"`
}

// item is one entry of a copy on its way into the store.
type item struct {
	entry
	snapshot []Node // the nodes of the copy it came from, in its order
}

// Import takes the comments of the saved copies of the page p. A copy that is of another page or that SE cannot read
// is refused with its reason, and the others are taken. Entries with one id are one entry: the later version wins. A
// set stored before keeps its other entries. Each added or changed entry gives one note; nothing is written before
// every note is added (R9).
func (in *Intake) Import(p Page, copies [][]byte) (rep Report, err error) {
	if len(copies) == 0 {
		return rep, refuse("no copy is given; expected one or more saved copies of %s; remedy: give the files as the browser saved them", p.Name)
	}
	check, err := in.checker()
	if err != nil {
		return rep, err
	}
	var order, why []string // the ids, first seen first; and why a copy was refused
	merged := map[string]*item{}
	conflicts := map[string]bool{}
	for i, c := range copies {
		items, authors, err := readCopy(check, p, c)
		cr := CopyResult{Index: i, Authors: authors}
		if err != nil {
			var r *sio.Refused
			if !errors.As(err, &r) {
				return rep, err
			}
			cr.Refusal = r.Msg
			why = append(why, fmt.Sprintf("copy %d: %s", i+1, r.Msg))
		}
		rep.Copies = append(rep.Copies, cr)
		for _, it := range items {
			old, twice := merged[it.id]
			if !twice {
				order = append(order, it.id)
			} else if !bytes.Equal(old.raw, it.raw) {
				conflicts[it.id] = true
			}
			if !twice || !entryTime(it.raw).Before(entryTime(old.raw)) {
				merged[it.id] = it
			}
		}
	}
	if len(why) == len(copies) {
		return rep, refuse("no copy was taken (%s); expected saved copies of %s; remedy: give the copies of this page, as the browser saved them",
			strings.Join(why, "; "), p.Name)
	}
	stored, err := in.stored()
	if err != nil {
		return rep, err
	}
	places, kept, err := in.places()
	if err != nil {
		return rep, err
	}
	owner := map[string]string{}
	for pr, o := range stored {
		for _, e := range o.entries {
			owner[e.id] = pr
		}
	}

	// Place each comment, then add the entries to their authors' stored sets.
	final := map[string]*overlay{}
	for _, id := range order {
		it := merged[id]
		pr := fileNameForm(it.author)
		if o, ok := owner[id]; ok && o != pr {
			return rep, refuse("the entry %s is %s's; expected only entries of %s; remedy: give a new entry a new id", id, o, pr)
		}
		o := final[pr]
		if o == nil {
			o = &overlay{principal: pr}
			if s := stored[pr]; s != nil {
				o.names, o.entries = slices.Clone(s.names), slices.Clone(s.entries)
			}
			final[pr] = o
		}
		at := slices.IndexFunc(o.entries, func(e entry) bool { return e.id == id })
		if at >= 0 && entryTime(o.entries[at].raw).After(entryTime(it.raw)) {
			continue // the stored version is later
		}
		e, moved, err := placeEntry(p, it)
		if err != nil {
			return rep, err
		}
		if !slices.Contains(o.names, it.author) {
			o.names = append(o.names, it.author)
		}
		delete(places, id)
		if moved != nil && moved.Gone {
			rep.Gone = append(rep.Gone, *moved)
			places[id] = place{Gone: true, Nearest: moved.To}
		} else if moved != nil {
			rep.Moved = append(rep.Moved, *moved)
		}
		if at >= 0 {
			o.entries[at] = e
		} else {
			o.entries = append(o.entries, e)
		}
	}
	all := maps.Clone(stored)
	maps.Copy(all, final)
	var files [][]byte
	for _, o := range all {
		o.sort()
		files = append(files, o.file())
	}
	if err := check.CheckSets(files); err != nil {
		return rep, err
	}

	comments, principals := commentsOf(all), slices.Sorted(maps.Keys(final))
	for _, pr := range principals {
		old := map[string]entry{}
		if stored[pr] != nil {
			for _, e := range stored[pr].entries {
				old[e.id] = e
			}
		}
		for _, e := range final[pr].entries {
			before, known := old[e.id]
			if known && same(before, e) {
				rep.Same++
				continue
			}
			if known || conflicts[e.id] { // two copies disagree: the later version is a change
				rep.Changed++
			} else {
				rep.Added++
			}
			text := noteText(p, e, known, comments)
			says := strings.TrimPrefix(text, notePrefix)
			if known || e.kind != "states" || e.state != "resolved" { // a comment that its reader resolved waits for nobody
				id, err := in.Notes.Add(text)
				if err != nil {
					return rep, fmt.Errorf("a comment on %s is not kept as a note, and the store is unchanged: %w", p.Name, err)
				}
				says = strings.TrimPrefix(id+": ", ": ") + says
			}
			rep.Said = append(rep.Said, says)
		}
	}
	for _, pr := range principals {
		if b := final[pr].file(); !bytes.Equal(b, stored[pr].file()) {
			if err := in.Store.Write(fileName(pr), b); err != nil {
				return rep, err
			}
		}
	}
	b, _ := json.Marshal(places)
	if b = append(b, '\n'); len(places) == 0 && kept == nil || bytes.Equal(b, kept) {
		return rep, nil
	}
	return rep, in.Store.Write(placesFile, b)
}

// entryTime is the time of an entry's last version: its modified time, else its created time.
func entryTime(raw []byte) time.Time {
	var t struct{ Created, Modified string }
	_ = json.Unmarshal(raw, &t)
	at, _ := time.Parse(time.RFC3339Nano, cmp.Or(t.Modified, t.Created))
	return at
}

// readCopy reads one saved copy: it must be of the page, and every author needs a file name. It gives the entries
// and the authors, first seen first.
func readCopy(c *comments.Checker, p Page, page []byte) ([]*item, []string, error) {
	is, err := c.Read(page)
	if err != nil {
		return nil, nil, err
	}
	if p.File != "" && !slices.Contains(is.Files, p.File) {
		return nil, nil, refuse("the copy is of %s; expected a copy of %s; remedy: give the copy of %s",
			cmp.Or(strings.Join(is.Files, ", "), "no page file"), p.File, p.File)
	}
	raws := make([]json.RawMessage, len(is.Comments))
	for i, c := range is.Comments {
		raws[i] = c.Raw
	}
	es, err := decode(raws, is.Decisions, is.States)
	if err != nil {
		return nil, nil, err
	}
	var items []*item
	var authors []string
	snap := snapshotNodes(page)
	for _, e := range es {
		if fileNameForm(e.author) == "" {
			return nil, nil, refuse("the name %q gives no file name; expected a name with a letter or digit; remedy: send the comments "+
				"as obs-html writes them (obs's comments.schema.json)", e.author)
		}
		if !slices.Contains(authors, e.author) {
			authors = append(authors, e.author)
		}
		items = append(items, &item{e, snap})
	}
	return items, authors, nil
}

// placeEntry puts a comment on today's page. It gives the entry as it is stored and, when the comment moved or lost
// its place, the record for the report (nil otherwise). Only a comment with a node is placed (I3, I4, I5).
func placeEntry(p Page, it *item) (entry, *Placed, error) {
	e := it.entry
	if e.kind != "comments" || e.target == nil || e.target.Node == "" || len(p.Nodes) == 0 && p.File == "" || at(p.Nodes, e.target.Node) >= 0 {
		return e, nil, nil
	}
	from := e.target.Node
	quote := cmp.Or(e.target.Quote, textOf(it.snapshot, from))
	to := ""
	if q := squeeze(quote); q != "" {
		if i := slices.IndexFunc(p.Nodes, func(n Node) bool { return strings.Contains(squeeze(n.Text), q) }); i >= 0 {
			to = p.Nodes[i].ID
		}
	}
	to = cmp.Or(to, reworded(p.Nodes, quote))
	rec := &Placed{ID: e.id, Author: e.author, Quote: shorten(quote), From: from, Gone: to == ""}
	rec.To = cmp.Or(to, nearest(p, it.snapshot, from))
	rec.Near = shorten(textOf(p.Nodes, rec.To))
	var m map[string]any
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return e, nil, err
	}
	t, _ := m["target"].(map[string]any)
	delete(t, "start")
	delete(t, "end")
	if t["node"] = rec.To; rec.To == "" {
		delete(t, "node")
		delete(t, "field")
	}
	raw, _ := json.Marshal(m)
	e, err := decodeEntry("comments", raw)
	return e, rec, err
}

// reworded gives the node that has most of the words of quote, where it has at least half of them: the paragraph was written anew.
// Of a list and its item, the shorter one counts.
func reworded(ns []Node, quote string) string {
	words := wordsOf(quote)
	if len(words) < 4 { // too few to know it again
		return ""
	}
	best, most, size := "", len(words)/2, 0
	for _, n := range ns {
		has := wordsOf(n.Text)
		maps.DeleteFunc(has, func(w string, _ bool) bool { return !words[w] })
		if len(has) > most || len(has) == most && best != "" && len(n.Text) < size {
			best, most, size = n.ID, len(has), len(n.Text)
		}
	}
	return best
}

// wordsOf gives the words of s, without their case and their signs.
func wordsOf(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(s)) {
		out[strings.Trim(w, ".,;:!?()\"'")] = true
	}
	return out
}

// nearest is the closest earlier node of the snapshot that today's page still has, else the closest later one, else
// "" for the top of the page (I4).
func nearest(p Page, snap []Node, from string) string {
	i := at(snap, from)
	if i < 0 {
		return ""
	}
	near := slices.Clone(snap[:i])
	slices.Reverse(near)
	for _, n := range append(near, snap[i:]...) {
		if at(p.Nodes, n.ID) >= 0 {
			return n.ID
		}
	}
	return ""
}

func squeeze(s string) string { return strings.Join(strings.Fields(s), " ") }

func shorten(s string) string {
	s = squeeze(s)
	if r := []rune(s); len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return s
}

var (
	idTag   = regexp.MustCompile(`(?is)<([a-z][a-z0-9]*)\b[^>]*?\sid="([A-Za-z0-9-]+(?::[a-z][a-z0-9-]*)?)"[^>]*>`)
	nodeTag = regexp.MustCompile(`(?is)<([a-z][a-z0-9]*)\b[^>]*?\sdata-node-id="([A-Za-z0-9:_-]+)"[^>]*>`)
	anyTag  = regexp.MustCompile(`(?s)<[^>]*>`)
)

// snapshotNodes reads the nodes of a saved copy in its order, each with its text. A copy that obs-html wrote names
// each block in data-node-id, which is what a comment's target.node holds; a page without any such attribute is
// read by the elements with an id. A copy is the page as it was when the comments were made, so its order is the
// old order (I4).
func snapshotNodes(page []byte) []Node {
	s := string(page)
	ms := nodeTag.FindAllStringSubmatchIndex(s, -1)
	if len(ms) == 0 { // obs-html keeps the chapters' HTML in its gzipped data and draws them at run time
		h := artifactHTML(page)
		if ms = nodeTag.FindAllStringSubmatchIndex(h, -1); len(ms) > 0 {
			s = h
		} else {
			ms = idTag.FindAllStringSubmatchIndex(s, -1)
		}
	}
	var out []Node
	for _, m := range ms {
		tag := strings.ToLower(s[m[2]:m[3]])
		id := s[m[4]:m[5]]
		if tag == "script" || tag == "style" || id == "obs-comments" {
			continue
		}
		rest := s[m[1]:]
		end := strings.Index(strings.ToLower(rest), "</"+tag)
		if end < 0 {
			end = len(rest)
		}
		out = append(out, Node{ID: id, Text: squeeze(html.UnescapeString(anyTag.ReplaceAllString(rest[:end], " ")))})
	}
	return out
}

var artifactData = regexp.MustCompile(`(?is)<script\b[^>]*\sid="artifact-data"[^>]*>(.*?)</script>`)

// artifactHTML gives the HTML of the chapters of a page that obs-html wrote: its artifact data is gzipped JSON in
// base64, and each chapter holds its HTML in a string. It gives "" for a page with none.
func artifactHTML(page []byte) string {
	m := artifactData.FindSubmatch(page)
	if m == nil {
		return ""
	}
	zr, err := gzip.NewReader(base64.NewDecoder(base64.StdEncoding, bytes.NewReader(bytes.TrimSpace(m[1]))))
	if err != nil {
		return ""
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		return ""
	}
	var v any
	if json.Unmarshal(data, &v) != nil {
		return ""
	}
	var b strings.Builder
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case string:
			if strings.Contains(x, "data-node-id=") {
				b.WriteString(x)
				b.WriteByte('\n')
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(x)) {
				walk(x[k])
			}
		}
	}
	walk(v)
	return b.String()
}

// places reads places.json: the comments whose place is gone, by id; and the file as it is, nil for none.
func (in *Intake) places() (map[string]place, []byte, error) {
	out := map[string]place{}
	b, err := in.Store.Read(placesFile)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, nil, fmt.Errorf("the stored places %s: %w", placesFile, err)
	}
	return out, b, nil
}
