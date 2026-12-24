package review

import (
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// ImportName is the request the person's command `se review import` sends (PG3.3 I7).
const ImportName = "pages/import"

// Importer answers pages/import: it reads the saved copies through the files door, finds the page they are of, takes
// today's page and gives both to Intake.Import. The module that builds it gives Today and Read.
type Importer struct {
	Intake *Intake
	// Today gives today's page by name: its items, its file, and its nodes in order (see TodayNodes). A name that is
	// no page is a refusal of the module.
	Today func(name string) (Page, error)
	// Read reads a file through the files door.
	Read func(path string) ([]byte, error)
	// Number gives the function that says the number of the open note with a text, "" for none that is open. nil: nobody knows.
	Number func() (func(note string) string, error)
}

// Serve answers pages/import on the port of the instance pages until stop.
func (m *Importer) Serve(p sio.HubPort) (stop func(), err error) {
	return p.Answer(ImportName, m.Answer)
}

var metaPage = regexp.MustCompile(`(?i)<meta\s+name="se-snapshot"\s+content="([^"]*)"`)

// CopyPage gives the page a saved copy names in the meta of its snapshot marker (D14), or "".
func CopyPage(b []byte) string {
	m := metaPage.FindSubmatch(b)
	if m == nil {
		return ""
	}
	for _, kv := range strings.Split(html.UnescapeString(string(m[1])), ";") {
		if k, v, ok := strings.Cut(strings.TrimSpace(kv), "="); ok && k == "page" {
			return v
		}
	}
	return ""
}

// TodayNodes gives the nodes of today's page, built as obs-html builds it, in the form a copy is read in: the same
// reader, so that a node id of a copy and of today's page match (I3).
func TodayNodes(built []byte) []Node { return snapshotNodes(built) }

// Answer is the answer of pages/import (I1, I6, I7), and of pages/form for a copy of a document: that one names its one file in
// file.
func (m *Importer) Answer(ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, fmt.Sprintf("%s got a %s message", ImportName, msg.NameOf(ask)),
			"a request message", "send a request on "+ImportName)
	}
	name, _ := r.Args["page"].(string)
	files, _ := r.Args["files"].(string)
	paths := strings.Fields(files)
	if one, _ := r.Args["file"].(string); one != "" {
		paths = []string{one} // a name can hold spaces, as a browser writes them
	}
	if len(paths) == 0 {
		return nil, msg.Refuse(errid.PagesCopies, "no copy is given", "one or more saved copies of one page",
			"name the saved copies of the page")
	}

	type copyFile struct {
		path, refusal string
		data          []byte
	}
	var all []*copyFile
	named := map[string]bool{}
	for _, p := range paths {
		c := &copyFile{path: p}
		all = append(all, c)
		b, err := m.Read(p)
		if err != nil {
			c.refusal = "cannot be read: " + err.Error()
			continue
		}
		c.data = b
		if pg := CopyPage(b); pg != "" {
			named[pg] = true
		}
	}
	if name == "" {
		switch len(named) {
		case 1:
			for pg := range named {
				name = pg
			}
		case 0:
			return nil, msg.Refuse(errid.PagesCopies, "no copy names its page", "a copy that SE made, or the page named",
				"name the page of the copies")
		default:
			return nil, msg.Refuse(errid.PagesCopies, "the copies name more than one page", "copies of one page",
				"name the page of the copies, or import the copies of each page apart")
		}
	}
	page, err := m.Today(name)
	if err != nil {
		return nil, err
	}
	var datas [][]byte
	var taken []*copyFile
	for _, c := range all {
		if c.refusal == "" {
			if pg := CopyPage(c.data); pg != "" && pg != name {
				c.refusal = "is a copy of " + pg + "; expected a copy of " + name
			}
		}
		if c.refusal == "" {
			datas = append(datas, c.data)
			taken = append(taken, c)
		}
	}
	rep, err := m.Intake.Import(page, datas)
	if err != nil {
		ref, ok := err.(*sio.Refused)
		if !ok { // a wrapped one is of the store: no copy that came is wrong
			return nil, err
		}
		var early []string
		for _, c := range all {
			if c.refusal != "" {
				early = append(early, c.path+": "+c.refusal)
			}
		}
		return nil, refusalOf(ref.Msg, early)
	}
	for i, cr := range rep.Copies {
		if cr.Refusal != "" {
			taken[i].refusal = cr.Refusal
		}
	}

	var lines, authors []string
	for _, c := range all {
		if c.refusal != "" {
			lines = append(lines, "refused "+c.path+": "+c.refusal)
		}
	}
	took := 0
	for i, cr := range rep.Copies {
		if cr.Refusal != "" {
			continue
		}
		took++
		lines = append(lines, "taken "+taken[i].path+": "+strings.Join(cr.Authors, ", "))
		for _, a := range cr.Authors {
			if !slices.Contains(authors, a) {
				authors = append(authors, a)
			}
		}
	}
	lines = append(lines, fmt.Sprintf("added %d, changed %d, same %d", rep.Added, rep.Changed, rep.Same))
	lines = append(lines, rep.Said...)
	for _, p := range rep.Moved {
		if p.Quote == p.Near {
			continue // the words are the same: there is nothing to look at
		}
		lines = append(lines, fmt.Sprintf("moved, the comment of %s on %q: it stands now at %q", p.Author, p.Quote, p.Near))
	}
	for _, p := range rep.Gone {
		near := "the top of the page"
		if p.Near != "" {
			near = strconv.Quote(p.Near)
		}
		lines = append(lines, fmt.Sprintf("place gone, of the comment of %s on %q; the nearest place is %s", p.Author, p.Quote, near))
	}
	waiting := len(rep.Said) > 0
	if m.Number != nil {
		number, err := m.Number()
		if err != nil {
			return nil, err
		}
		var open []Waiting
		if number != nil {
			if open, err = m.Intake.Open(page, number); err != nil {
				return nil, err
			}
		}
		said := strings.Join(lines, "\n")
		for _, o := range open {
			if !strings.Contains(said, o.ID) { // the ones of this copy stand above
				lines, waiting = append(lines, "still open, "+o.ID+": "+o.Text), true
			}
		}
	}
	if waiting {
		lines = append(lines, `Each number is an open note, also where a reader resolved the comment. Work the comment in, with the person's word where it needs one; then: se note done <number> --why "<what became of it>". The next copy shows it as resolved.`)
	}
	text := fmt.Sprintf("took %d of %d copies of %s; authors: %s", took, len(all), name, strings.Join(authors, ", "))
	return []msg.Message{&msg.Answer{Text: text, Lines: lines}}, nil
}

// refusalOf makes the module's refusal text, "cause; expected X; remedy: Y", the three parts of Q5. The copies that
// were refused before the import are added to the cause.
func refusalOf(text string, early []string) *msg.Refusal {
	cause, exp, remedy := text, "", ""
	if i := strings.LastIndex(text, "; expected "); i >= 0 { // the last one: the cause may hold the refusal of each copy, with its own
		cause = text[:i]
		exp, remedy, _ = strings.Cut(text[i+len("; expected "):], "; remedy: ")
	}
	if len(early) > 0 {
		cause += " (" + strings.Join(early, "; ") + ")"
	}
	if exp == "" {
		exp = "saved copies of the page"
	}
	if remedy == "" {
		remedy = "give the copies as the browser saved them"
	}
	return msg.Refuse(errid.PagesCopies, cause, exp, remedy)
}
