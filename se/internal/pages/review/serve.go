package review

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"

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
}

// Serve answers pages/import on the port of the instance pages until stop.
func (m *Importer) Serve(p sio.HubPort) (stop func(), err error) {
	return p.Answer(ImportName, m.answer)
}

var metaPage = regexp.MustCompile(`(?i)<meta\s+name="se-snapshot"\s+content="([^"]*)"`)

// copyPage gives the page a saved copy names in the meta of its snapshot marker (D14), or "".
func copyPage(b []byte) string {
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

// answer is the answer of pages/import (I1, I6, I7).
func (m *Importer) answer(ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, &msg.Refusal{ID: "msg.type", Cause: fmt.Sprintf("%s got a %s message", ImportName, msg.NameOf(ask)),
			Expectation: "a request message", Remedy: "send a request on " + ImportName}
	}
	name, _ := r.Args["page"].(string)
	files, _ := r.Args["files"].(string)
	paths := strings.Fields(files)
	if len(paths) == 0 {
		return nil, &msg.Refusal{ID: "pages.copies", Cause: "no copy is given", Expectation: "one or more saved copies of one page",
			Remedy: "name the saved copies of the page"}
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
		if pg := copyPage(b); pg != "" {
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
			return nil, &msg.Refusal{ID: "pages.copies", Cause: "no copy names its page", Expectation: "a copy that SE made, or the page named",
				Remedy: "name the page of the copies"}
		default:
			return nil, &msg.Refusal{ID: "pages.copies", Cause: "the copies name more than one page", Expectation: "copies of one page",
				Remedy: "name the page of the copies, or import the copies of each page apart"}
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
			if pg := copyPage(c.data); pg != "" && pg != name {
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
		var ref *sio.Refused
		if !errors.As(err, &ref) {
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
	for _, p := range rep.Moved {
		lines = append(lines, fmt.Sprintf("moved %s of %s: %q from %s to %s", p.ID, p.Author, p.Quote, p.From, p.To))
	}
	for _, p := range rep.Gone {
		near := "the top of the page"
		if p.To != "" {
			near = p.To
		}
		lines = append(lines, fmt.Sprintf("place gone %s of %s: %q was at %s; nearest place is %s", p.ID, p.Author, p.Quote, p.From, near))
	}
	text := fmt.Sprintf("took %d of %d copies of %s; authors: %s", took, len(all), name, strings.Join(authors, ", "))
	return []msg.Message{&msg.Answer{Text: text, Lines: lines}}, nil
}

// refusalOf makes the module's refusal text, "cause; expected X; remedy: Y", the three parts of Q5. The copies that
// were refused before the import are added to the cause.
func refusalOf(text string, early []string) *msg.Refusal {
	cause, rest, _ := strings.Cut(text, "; expected ")
	exp, remedy, _ := strings.Cut(rest, "; remedy: ")
	if len(early) > 0 {
		cause += " (" + strings.Join(early, "; ") + ")"
	}
	if exp == "" {
		exp = "saved copies of the page"
	}
	if remedy == "" {
		remedy = "give the copies as the browser saved them"
	}
	return &msg.Refusal{ID: "pages.copies", Cause: cause, Expectation: exp, Remedy: remedy}
}
