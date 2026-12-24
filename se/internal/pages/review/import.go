package review

import (
	"bytes"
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
	"sort"
	"strings"
	"time"

	sio "se/internal/io/port"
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
	Copies               []CopyResult
	Added, Changed, Same int
	Moved, Gone          []Placed
	Said                 []string // each added or changed entry in words, with the number of its note
}

// place is the record of a lost place, as places.json keeps it.
type place struct {
	Gone    bool   `json:"gone"`
	Nearest string `json:"nearest"`
}

// item is one entry of a copy on its way into the store.
type item struct {
	e        entry
	snapshot []Node // the nodes of the copy it came from, in its order
}

// Import takes the comments of the saved copies of the page p. A copy that is of another page or that SE cannot read
// is refused with its reason, and the others are taken. Entries with one id are one entry: the later version wins. A
// set stored before keeps its other entries. Each added or changed entry gives one note; nothing is written before
// every note is added (R9).
func (in *Intake) Import(p Page, copies [][]byte) (Report, error) {
	var rep Report
	if len(copies) == 0 {
		return rep, refuse("no copy is given; expected one or more saved copies of %s; remedy: give the files as the browser saved them", p.Name)
	}
	if in.Check == nil {
		c, err := comments.New()
		if err != nil {
			return rep, err
		}
		in.Check = c
	}
	var order []string // ids, first seen first
	merged := map[string]*item{}
	conflicts := map[string]bool{}
	for i, c := range copies {
		items, authors, err := readCopy(in.Check, p, c)
		cr := CopyResult{Index: i, Authors: authors}
		if err != nil {
			var r *sio.Refused
			if !errors.As(err, &r) {
				return rep, err
			}
			cr.Authors, cr.Refusal = nil, r.Msg
			rep.Copies = append(rep.Copies, cr)
			continue
		}
		rep.Copies = append(rep.Copies, cr)
		for _, it := range items {
			old, ok := merged[it.e.id]
			switch {
			case !ok:
				order = append(order, it.e.id)
			case !bytes.Equal(old.e.raw, it.e.raw):
				conflicts[it.e.id] = true
			}
			if !ok || !entryTime(it.e.raw).Before(entryTime(old.e.raw)) {
				merged[it.e.id] = it
			}
		}
	}
	if len(order) == 0 && !slices.ContainsFunc(rep.Copies, func(c CopyResult) bool { return c.Refusal == "" }) {
		var why []string
		for _, c := range rep.Copies {
			why = append(why, fmt.Sprintf("copy %d: %s", c.Index+1, c.Refusal))
		}
		return rep, refuse("no copy was taken (%s); expected saved copies of %s; remedy: give the copies of this page, as the browser saved them",
			strings.Join(why, "; "), p.Name)
	}

	stored, err := in.read()
	if err != nil {
		return rep, err
	}
	places, err := in.readPlaces()
	if err != nil {
		return rep, err
	}
	owner := map[string]string{}
	for pr, o := range stored {
		for _, e := range o.entries {
			owner[e.id] = pr
		}
	}
	inStore := map[string]bool{}
	for id := range owner {
		inStore[id] = true
	}

	// Place each comment, then add the entries to their authors' stored sets.
	final := map[string]*overlay{}
	touched := map[string]bool{}
	for _, id := range order {
		it := merged[id]
		pr := fileNameForm(it.e.author)
		if o, ok := owner[id]; ok && o != pr {
			return rep, refuse("the entry %s is %s's; expected only entries of %s; remedy: give a new entry a new id", id, o, pr)
		}
		if _, ok := final[pr]; !ok {
			final[pr] = &overlay{principal: pr, names: []string{it.e.author}}
			if o := stored[pr]; o != nil {
				final[pr] = &overlay{principal: pr, names: slices.Clone(o.names), entries: slices.Clone(o.entries)}
			}
		}
		o := final[pr]
		if !slices.Contains(o.names, it.e.author) {
			o.names = append(o.names, it.e.author)
		}
		at := slices.IndexFunc(o.entries, func(e entry) bool { return e.id == id })
		if at >= 0 && entryTime(o.entries[at].raw).After(entryTime(it.e.raw)) {
			continue // the stored version is later
		}
		e, moved, err := placeEntry(p, it)
		if err != nil {
			return rep, err
		}
		if moved != nil {
			if moved.Gone {
				rep.Gone = append(rep.Gone, *moved)
				places[id] = place{Gone: true, Nearest: moved.To}
			} else {
				rep.Moved = append(rep.Moved, *moved)
				delete(places, id)
			}
		} else if e.kind == "comments" {
			delete(places, id)
		}
		if at >= 0 {
			o.entries[at] = e
		} else {
			o.entries = append(o.entries, e)
		}
		touched[pr] = true
	}
	for _, o := range final {
		sortEntries(o)
	}

	all := make([]*overlay, 0, len(stored)+len(final))
	for pr, o := range stored {
		if final[pr] == nil {
			all = append(all, o)
		}
	}
	principals := make([]string, 0, len(final))
	for pr, o := range final {
		all = append(all, o)
		principals = append(principals, pr)
	}
	sort.Strings(principals)
	if err := checkUnion(in.Check, all); err != nil {
		return rep, err
	}

	var texts []told
	for _, pr := range principals {
		res, t := diffEntries(p, stored[pr], final[pr], all)
		rep.Added += res.Added
		rep.Changed += res.Changed
		rep.Same += res.Same
		texts = append(texts, t...)
	}
	for id := range conflicts { // two copies disagree: the later version is a change, as the stored set sees it
		if !inStore[id] && rep.Added > 0 {
			rep.Added--
			rep.Changed++
		}
	}
	for _, t := range texts {
		says := strings.TrimPrefix(t.text, notePrefix)
		if t.note {
			id, err := in.Notes.Add(t.text)
			if err != nil {
				return rep, fmt.Errorf("a comment on %s is not kept as a note, and the store is unchanged: %w", p.Name, err)
			}
			says = strings.TrimPrefix(id+": ", ": ") + says
		}
		rep.Said = append(rep.Said, says)
	}
	for _, pr := range principals {
		if !touched[pr] || bytes.Equal(mustFile(final[pr]), mustFile(stored[pr])) {
			continue
		}
		if err := in.Store.Write(fileName(pr), mustFile(final[pr])); err != nil {
			return rep, err
		}
	}
	return rep, in.writePlaces(places)
}

// mustFile gives the overlay's file; a nil overlay gives nothing.
func mustFile(o *overlay) []byte {
	if o == nil {
		return nil
	}
	b, _ := o.file() // the entries are checked JSON, so the marshal cannot fail
	return b
}

// sortEntries keeps comments, then decisions, then states, each in the order it came, as the model does.
func sortEntries(o *overlay) {
	rank := map[string]int{"comments": 0, "decisions": 1, "states": 2}
	sort.SliceStable(o.entries, func(i, j int) bool { return rank[o.entries[i].kind] < rank[o.entries[j].kind] })
}

// entryTime is the time of an entry's last version: its modified time, else its created time.
func entryTime(raw []byte) time.Time {
	var t struct{ Created, Modified string }
	_ = json.Unmarshal(raw, &t)
	s := t.Modified
	if s == "" {
		s = t.Created
	}
	at, _ := time.Parse(time.RFC3339Nano, s)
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
			listFiles(is.Files), p.File, p.File)
	}
	snap := snapshotNodes(page)
	var items []*item
	var authors []string
	add := func(kind string, raw []byte, author string) error {
		if !principalRE.MatchString(fileNameForm(author)) {
			return refuse("the name %q gives no file name; expected a name with a letter or digit%s", author, remedy)
		}
		if !slices.Contains(authors, author) {
			authors = append(authors, author)
		}
		e, err := decodeEntry(kind, raw)
		if err != nil {
			return err
		}
		e.author = author
		items = append(items, &item{e: e, snapshot: snap})
		return nil
	}
	for _, cm := range is.Comments {
		if err := add("comments", cm.Raw, cm.Author); err != nil {
			return nil, nil, err
		}
	}
	for _, d := range is.Decisions {
		var r struct{ Reviewer string }
		if err := json.Unmarshal(d, &r); err != nil {
			return nil, nil, err
		}
		if err := add("decisions", d, r.Reviewer); err != nil {
			return nil, nil, err
		}
	}
	for _, s := range is.States {
		var r struct{ Author string }
		if err := json.Unmarshal(s, &r); err != nil {
			return nil, nil, err
		}
		if err := add("states", s, r.Author); err != nil {
			return nil, nil, err
		}
	}
	return items, authors, nil
}

func listFiles(files []string) string {
	if len(files) == 0 {
		return "no page file"
	}
	return strings.Join(files, ", ")
}

// placeEntry puts a comment on today's page. It gives the entry as it is stored and, when the comment moved or lost
// its place, the record for the report (nil otherwise). Only a comment with a node is placed (I3, I4, I5).
func placeEntry(p Page, it *item) (entry, *Placed, error) {
	e := it.e
	if e.kind != "comments" || e.target == nil || e.target.Node == "" || len(p.Nodes) == 0 && p.File == "" {
		return e, nil, nil
	}
	today := map[string]bool{}
	for _, n := range p.Nodes {
		today[n.ID] = true
	}
	if today[e.target.Node] {
		return e, nil, nil
	}
	from := e.target.Node
	quote := e.target.Quote
	if quote == "" {
		for _, n := range it.snapshot {
			if n.ID == from {
				quote = n.Text
			}
		}
	}
	rec := Placed{ID: e.id, Author: e.author, Quote: shorten(quote), From: from}
	to := ""
	if q := squeeze(quote); q != "" {
		for _, n := range p.Nodes {
			if strings.Contains(squeeze(n.Text), q) {
				to = n.ID
				break
			}
		}
	}
	if to == "" {
		to = reworded(p.Nodes, quote)
	}
	if to == "" {
		rec.Gone, to = true, nearest(p, it.snapshot, from)
	}
	rec.To, rec.Near = to, shorten(textOf(p.Nodes, to))
	var m map[string]any
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return e, nil, err
	}
	t, _ := m["target"].(map[string]any)
	if to == "" {
		delete(t, "node")
		delete(t, "field")
	} else {
		t["node"] = to
	}
	delete(t, "start")
	delete(t, "end")
	raw, err := json.Marshal(m)
	if err != nil {
		return e, nil, err
	}
	moved, err := decodeEntry("comments", raw)
	if err != nil {
		return e, nil, err
	}
	moved.author = e.author
	return moved, &rec, nil
}

// reworded gives the node that has most of the words of quote, where it has at least half of them: the paragraph was written anew.
// Of a list and its item, the shorter one counts.
func reworded(ns []Node, quote string) string {
	words := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(quote)) {
		words[strings.Trim(w, ".,;:!?()\"'")] = true
	}
	if len(words) < 4 { // too few to know it again
		return ""
	}
	best, most, size := "", len(words)/2, 0
	for _, n := range ns {
		has := map[string]bool{}
		for _, w := range strings.Fields(strings.ToLower(n.Text)) {
			if w = strings.Trim(w, ".,;:!?()\"'"); words[w] {
				has[w] = true
			}
		}
		if len(has) > most || len(has) == most && best != "" && len(n.Text) < size {
			best, most, size = n.ID, len(has), len(n.Text)
		}
	}
	return best
}

// nearest is the closest earlier node of the snapshot that today's page still has, else the closest later one, else
// "" for the top of the page (I4).
func nearest(p Page, snap []Node, from string) string {
	today := map[string]bool{}
	for _, n := range p.Nodes {
		today[n.ID] = true
	}
	at := slices.IndexFunc(snap, func(n Node) bool { return n.ID == from })
	if at < 0 {
		return ""
	}
	for i := at - 1; i >= 0; i-- {
		if today[snap[i].ID] {
			return snap[i].ID
		}
	}
	for i := at + 1; i < len(snap); i++ {
		if today[snap[i].ID] {
			return snap[i].ID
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
		if h := artifactHTML(page); nodeTag.MatchString(h) {
			s = h
			ms = nodeTag.FindAllStringSubmatchIndex(s, -1)
		}
	}
	if len(ms) == 0 {
		ms = idTag.FindAllStringSubmatchIndex(s, -1)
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
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(m[1])))
	if err != nil {
		return ""
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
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

// readPlaces reads places.json: the comments whose place is gone, by id.
func (in *Intake) readPlaces() (map[string]place, error) {
	out := map[string]place{}
	b, err := in.Store.Read(placesFile)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("the stored places %s: %w", placesFile, err)
	}
	return out, nil
}

// writePlaces writes places.json when it changed.
func (in *Intake) writePlaces(places map[string]place) error {
	old, err := in.Store.Read(placesFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(places) == 0 && old == nil {
		return nil
	}
	b, err := json.Marshal(places)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if bytes.Equal(b, old) {
		return nil
	}
	return in.Store.Write(placesFile, b)
}
