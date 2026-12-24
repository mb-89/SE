package data

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"slices"
	"strings"
	"time"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/pages/frame"
)

// ReviewDir is the folder of the snapshot files at the project top. SE keeps it out of Git (D16, DEC-U55).
const ReviewDir = "review/"

// Excluder is the version control door's Exclude: it adds a pattern to .git/info/exclude once; a pattern there
// already is kept.
type Excluder interface{ Exclude(pattern string) error }

// Doors are what the snapshot mechanism reaches through the hub: the frame's sealed build, the files door to write
// the declared output, the version control door, and the clock.
type Doors struct {
	Build func(p frame.Page) ([]byte, error)
	Write func(path string, data []byte) error
	VCS   Excluder
	Clock interface{ Now() time.Time }
}

// Result is the answer of a snapshot: the path of the file in review/, or the rule's questions that wait for the
// person's choices (D13).
type Result struct {
	Path      string
	Questions []Question
}

// Snapshot makes the snapshot of the page name (D11): it asks the page's rule what the snapshot holds, places the
// marker, builds one static file, checks it offline, and writes it into review/, out of Git. A page with no rule is
// refused (D12). A rule's question without a choice gives the questions and builds nothing (D13).
func Snapshot(l *List, d Doors, ask Ask, name string, choices map[string]string) (Result, error) {
	p, ok := l.pages[name]
	if !ok {
		return Result{}, msg.Refuse(errid.PagesUnknown, "no page "+name, "a page of SE's page list",
			"ask for one of: "+fmt.Sprint(slices.Sorted(maps.Keys(l.pages))))
	}
	if p.Rule == nil {
		return Result{}, msg.Refuse(errid.PagesSnapshotNone, "the page "+name+" has no snapshot rule",
			"a page gives the rule of what its snapshot holds",
			"snapshot another page, or give the page "+name+" a rule in its page package")
	}
	var open []Question
	for _, q := range p.Rule.Questions() {
		v, given := choices[q.Key]
		switch {
		case !given:
			open = append(open, q)
		case len(q.Options) > 0 && !slices.Contains(q.Options, v):
			return Result{}, msg.Refuse(errid.PagesChoice, fmt.Sprintf("the choice %s=%s is not an option of %s", q.Key, v, name),
				q.Key+" is one of "+strings.Join(q.Options, ", "),
				"ask again with "+q.Key+"="+strings.Join(q.Options, " or "))
		}
	}
	if len(open) > 0 {
		return Result{Questions: open}, nil
	}
	m := Marker{Page: name, Rule: p.Rule.Name(), Made: d.Clock.Now()}
	if p.Kind == Ready {
		b, err := p.Bytes(ask, choices)
		if err != nil {
			return Result{}, err
		}
		m.ID = id(m.Made, b)
		return keep(d, m, before(b, "</main", `<p class="marker">`+html.EscapeString(m.Line())+"</p>\n"))
	}
	content, err := p.Content(ask)
	if err != nil {
		return Result{}, err
	}
	held, err := p.Rule.Holds(content, choices)
	if err != nil {
		return Result{}, err
	}
	js, err := json.Marshal(held)
	if err != nil {
		return Result{}, err
	}
	m.ID = id(m.Made, js)
	b, err := d.Build(Place(m, held))
	if err != nil {
		return Result{}, err
	}
	return keep(d, m, b)
}

// keep checks the page b of the snapshot m and writes it, with its dictation, into the review folder, out of Git.
func keep(d Doors, m Marker, b []byte) (Result, error) {
	name, page := m.Page, Dictate(stamp(m, b))
	if loads := frame.Offline(page); len(loads) > 0 {
		return Result{}, msg.Refuse(errid.PagesSnapshotLoads, "the snapshot of "+name+" loads from outside its file: "+
			strings.Join(loads, "; "), "a snapshot opens offline",
			"embed the resource or remove it from the page")
	}
	path := ReviewDir + strings.ReplaceAll(strings.TrimSuffix(name, ".md"), "/", "-") + "-" + m.ID + ".html" // a document has its path as its name
	if err := d.VCS.Exclude(ReviewDir); err != nil {
		return Result{}, err
	}
	if err := d.Write(path, page); err != nil {
		return Result{}, err
	}
	return Result{Path: path}, nil
}

// id is a snapshot's ID: the time it was made and the start of the hash of its content.
func id(made time.Time, content []byte) string {
	h := sha256.Sum256(content)
	return fmt.Sprintf("%s-%x", made.UTC().Format("20060102T150405Z"), h[:3])
}
