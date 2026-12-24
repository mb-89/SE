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
	Result
	Copies      []CopyResult
	Moved, Gone []Placed
	Said        []string            // each added or changed entry in words, with the number of its note
	sets        map[string]*overlay // the store after the import, by principal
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
	if err := in.checker(); err != nil {
		return rep, err
	}
	var order, refused []string // the ids, first seen first; and why a copy is not taken
	merged := map[string]item{}
	differ := map[string]bool{} // the ids that two copies hold in two versions
	for i, c := range copies {
		es, authors, err := readCopy(in.Check, p, c)
		cr := CopyResult{Authors: authors}
		var r *sio.Refused
		if errors.As(err, &r) {
			cr.Refusal = r.Msg
			refused = append(refused, fmt.Sprintf("copy %d: %s", i+1, r.Msg))
		} else if err != nil {
			return rep, err
		}
		rep.Copies = append(rep.Copies, cr)
		var snapshot []Node
		if len(es) > 0 {
			snapshot = snapshotNodes(c)
		}
		for _, e := range es {
			old, ok := merged[e.id]
			if !ok {
				order = append(order, e.id)
			}
			differ[e.id] = differ[e.id] || ok && !bytes.Equal(old.e.raw, e.raw)
			if !ok || !e.at.Before(old.e.at) {
				merged[e.id] = item{e, snapshot}
			}
		}
	}
	if len(refused) == len(copies) {
		return rep, refuse("no copy was taken (%s); expected saved copies of %s; remedy: give the copies of this page, as the browser saved them",
			strings.Join(refused, "; "), p.Name)
	}

	sets, err := in.read()
	if err != nil {
		return rep, err
	}
	rep.sets = sets
	places, oldPlaces, err := in.readPlaces()
	if err != nil {
		return rep, err
	}
	owner, known, before := map[string]string{}, map[string]entry{}, map[string][]byte{} // each stored entry by id, and each file
	for pr, o := range sets {
		before[pr] = o.file()
		for _, e := range o.entries {
			owner[e.id], known[e.id] = pr, e
		}
	}

	// Place each comment, then add the entries to their authors' sets.
	came, touched := map[string]bool{}, map[string]bool{} // the authors of the copies, and those with an entry that is taken
	for _, id := range order {
		e, pr := merged[id].e, fileNameForm(merged[id].e.author)
		if o, ok := owner[id]; ok && o != pr {
			return rep, refuse("the entry %s is %s's; expected only entries of %s; remedy: give a new entry a new id", id, o, pr)
		}
		if came[pr] = true; sets[pr] == nil {
			sets[pr] = &overlay{principal: pr}
		}
		o := sets[pr]
		o.names = add(o.names, e.author)
		if old, ok := known[id]; ok && old.at.After(e.at) {
			continue // the stored version is later
		}
		touched[pr] = true
		e, moved := placeEntry(p, merged[id])
		delete(places, id)
		if moved != nil && moved.Gone {
			rep.Gone = append(rep.Gone, *moved)
			places[id] = place{Gone: true, Nearest: moved.To}
		} else if moved != nil {
			rep.Moved = append(rep.Moved, *moved)
		}
		if at := slices.IndexFunc(o.entries, func(e entry) bool { return e.id == id }); at >= 0 {
			o.entries[at] = e
		} else {
			o.entries = append(o.entries, e)
		}
	}
	var files [][]byte
	for _, pr := range slices.Sorted(maps.Keys(sets)) {
		slices.SortStableFunc(sets[pr].entries, func(a, b entry) int { return slices.Index(kinds(), a.kind) - slices.Index(kinds(), b.kind) }) // as the model has them
		files = append(files, sets[pr].file())
	}
	if err := in.Check.CheckSets(files); err != nil { // the sets of all authors together, as obs does at the build
		return rep, err
	}

	comments, principals := commentsOf(sets), slices.Sorted(maps.Keys(came))
	for _, pr := range principals {
		for _, e := range sets[pr].entries {
			old, was := known[e.id]
			if was && same(old, e) {
				rep.Same++
				continue
			}
			if was {
				rep.Changed++
			} else {
				rep.Added++
			}
			text, id := noteText(p, e, was, comments), ""
			if was || e.kind != "states" || e.state != "resolved" { // a comment that its reader resolved waits for nobody: no note
				if id, err = in.Notes.Add(text); err != nil {
					return rep, fmt.Errorf("a comment on %s is not kept as a note, and the store is unchanged: %w", p.Name, err)
				}
			}
			rep.Said = append(rep.Said, strings.TrimPrefix(id+": ", ": ")+strings.TrimPrefix(text, notePrefix))
		}
	}
	for id, two := range differ { // two copies disagree: the later version is a change, as the stored set sees it
		if two && owner[id] == "" && rep.Added > 0 {
			rep.Added--
			rep.Changed++
		}
	}
	for _, pr := range principals {
		if b := sets[pr].file(); touched[pr] && !bytes.Equal(b, before[pr]) {
			if err := in.Store.Write(fileName(pr), b); err != nil {
				return rep, err
			}
		}
	}
	b, err := json.Marshal(places)
	if b = append(b, '\n'); err != nil || bytes.Equal(b, oldPlaces) || len(places) == 0 && oldPlaces == nil {
		return rep, err
	}
	return rep, in.Store.Write(placesFile, b)
}

// readCopy reads one saved copy: it must be of the page, and every author needs a file name. It gives the entries
// and the authors, first seen first.
func readCopy(c *comments.Checker, p Page, page []byte) (es []entry, authors []string, err error) {
	is, err := c.Read(page)
	if err != nil {
		return nil, nil, err
	}
	if p.File != "" && !slices.Contains(is.Files, p.File) {
		return nil, nil, refuse("the copy is of %s; expected a copy of %s; remedy: give the copy of %s",
			cmp.Or(strings.Join(is.Files, ", "), "no page file"), p.File, p.File)
	}
	var cs []json.RawMessage
	for _, cm := range is.Comments {
		cs = append(cs, cm.Raw)
	}
	if es, err = decode(cs, is.Decisions, is.States); err != nil {
		return nil, nil, err
	}
	for _, e := range es {
		if !principalRE.MatchString(fileNameForm(e.author)) {
			return nil, nil, refuse("the name %q gives no file name; expected a name with a letter or digit%s", e.author, remedy)
		}
		authors = add(authors, e.author)
	}
	return es, authors, nil
}

// add gives the list with s, once.
func add(list []string, s string) []string {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// placeEntry puts a comment on today's page. It gives the entry as it is stored and, when the comment moved or lost
// its place, the record for the report (nil otherwise). Only a comment with a node is placed (I3, I4, I5).
func placeEntry(p Page, it item) (entry, *Placed) {
	e := it.e
	if e.kind != "comments" || e.target == nil || e.target.Node == "" || len(p.Nodes) == 0 && p.File == "" || has(p.Nodes, e.target.Node) {
		return e, nil
	}
	quote := cmp.Or(e.target.Quote, textOf(it.snapshot, e.target.Node))
	rec := Placed{ID: e.id, Author: e.author, Quote: shorten(quote), From: e.target.Node}
	if q := squeeze(quote); q != "" {
		if i := slices.IndexFunc(p.Nodes, func(n Node) bool { return strings.Contains(squeeze(n.Text), q) }); i >= 0 {
			rec.To = p.Nodes[i].ID
		}
	}
	if rec.To = cmp.Or(rec.To, reworded(p.Nodes, quote)); rec.To == "" {
		rec.Gone, rec.To = true, nearest(p, it.snapshot, rec.From)
	}
	rec.Near = shorten(textOf(p.Nodes, rec.To))
	return e.with(func(m map[string]any) {
		t, _ := m["target"].(map[string]any)
		t["node"] = rec.To
		if rec.To == "" {
			delete(t, "node")
			delete(t, "field")
		}
		delete(t, "start")
		delete(t, "end")
	}), &rec
}

func has(ns []Node, id string) bool {
	return slices.ContainsFunc(ns, func(n Node) bool { return n.ID == id })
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
		has := 0
		for w := range wordsOf(n.Text) {
			if words[w] {
				has++
			}
		}
		if has > most || has == most && best != "" && len(n.Text) < size {
			best, most, size = n.ID, has, len(n.Text)
		}
	}
	return best
}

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
	at := slices.IndexFunc(snap, func(n Node) bool { return n.ID == from })
	if at < 0 {
		return ""
	}
	near := slices.Clone(snap[:at])
	slices.Reverse(near)
	for _, n := range append(near, snap[at+1:]...) {
		if has(p.Nodes, n.ID) {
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
	var v any
	data, err := io.ReadAll(zr) // to its end, where the checksum stands
	if err != nil || json.Unmarshal(data, &v) != nil {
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

// readPlaces reads places.json: the comments whose place is gone, by id, and its bytes, nil for no file.
func (in *Intake) readPlaces() (map[string]place, []byte, error) {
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
