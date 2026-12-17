// Package data is the Pages module's way to serve a page and to make its snapshot (PG1.2, DEC-U54). Every page is
// served first: pages/open starts its server and opens it in the browser. To keep or send a page, the person makes a
// snapshot through pages/snapshot. All pages share one snapshot mechanism; each page gives the rule of what its
// snapshot holds. The comments of a returned snapshot come back as private notes (ReadBack, DEC-U64).
package data

import (
	"fmt"
	"maps"
	"slices"

	"se/internal/msg"
	"se/internal/pages/frame"
)

// Kind is how a page is served: a vault that obs-html serves live, or one finished file that SE serves as it is.
type Kind int

const (
	// Vault is a page that SE gives as an obs vault; obs-html serves it live (D2).
	Vault Kind = iota + 1
	// File is a page that is one finished HTML file, such as CP1's cockpit (D8).
	File
)

// Ask is what a page's content gets: the workspace that asks.
type Ask struct{ Workspace string }

// Page is one page of the page list (D7). A Vault page gives Content; a File page gives File.
type Page struct {
	Name     string
	Kind     Kind
	Document bool
	Content  func(Ask) (frame.Page, error)
	File     string // the path of the finished file of a File page
	Rule     Rule   // what a snapshot holds; nil: the page cannot be snapshotted (D12)
}

// Question is one question a rule asks the person before a snapshot (D13).
type Question struct {
	Key, Text string
	Options   []string
}

// Rule is a page's rule of what its snapshot holds (D12). Holds gives the content the snapshot keeps; a File
// page's rule gets an empty page and gives it back, or refuses.
type Rule interface {
	Name() string
	Questions() []Question
	Holds(p frame.Page, choices map[string]string) (frame.Page, error)
}

// List is the page list of the Pages module: pure code, filled by the page packages (D7).
type List struct{ pages map[string]Page }

// Register adds the page p. It refuses a duplicate name, an empty name, and a page with neither content nor file.
func (l *List) Register(p Page) error {
	if l.pages == nil {
		l.pages = map[string]Page{}
	}
	switch {
	case p.Name == "":
		return fmt.Errorf("a page without a name")
	case l.pages[p.Name].Name != "":
		return fmt.Errorf("the page %s is registered twice", p.Name)
	case p.Kind == Vault && p.Content == nil, p.Kind == File && p.File == "", p.Kind != Vault && p.Kind != File:
		return fmt.Errorf("the page %s has neither content nor a file", p.Name)
	}
	l.pages[p.Name] = p
	return nil
}

// Get gives the page name.
func (l *List) Get(name string) (Page, bool) {
	p, ok := l.pages[name]
	return p, ok
}

// Names gives the names of the registered pages, sorted.
func (l *List) Names() []string { return slices.Sorted(maps.Keys(l.pages)) }

// unknown is the refusal of a page that is not in the list.
func (l *List) unknown(name string) error {
	return &msg.Refusal{Cause: "no page " + name, Expectation: "a page of SE's page list",
		Remedy: "ask for one of: " + fmt.Sprint(l.Names())}
}

// Cockpit is CP1's cockpit as a page: one finished file, served as it is, whose snapshot holds no data (D8).
func Cockpit(file string) Page {
	return Page{Name: "cockpit", Kind: File, File: file, Rule: HoldsNoData{}}
}

// HoldsAll keeps the whole page: every view and item with all its fields. Documents use it (DEC-U54).
type HoldsAll struct{}

func (HoldsAll) Name() string                                                { return "holds-all" }
func (HoldsAll) Questions() []Question                                       { return nil }
func (HoldsAll) Holds(p frame.Page, _ map[string]string) (frame.Page, error) { return p, nil }

// HoldsNoData keeps the page without its data: the views without their items and without fields other than the
// title. The cockpit uses it (DEC-U54).
type HoldsNoData struct{}

func (HoldsNoData) Name() string          { return "holds-no-data" }
func (HoldsNoData) Questions() []Question { return nil }
func (HoldsNoData) Holds(p frame.Page, _ map[string]string) (frame.Page, error) {
	out := frame.Page{Title: p.Title}
	for _, v := range p.Views {
		out.Views = append(out.Views, frame.View{Note: frame.Note{Slug: v.Slug, Title: v.Title, Body: v.Body}})
	}
	return out, nil
}
