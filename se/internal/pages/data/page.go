// Package data is the Pages module's way to serve a page and to make its snapshot (PG1.2, DEC-U54). Every page is
// served first: pages/open starts its server and opens it in the browser. To keep or send a page, the person makes a
// snapshot through pages/snapshot. All pages share one snapshot mechanism; each page gives the rule of what its
// snapshot holds. The comments of a returned snapshot come back as private notes (ReadBack, DEC-U64).
package data

import (
	"fmt"
	"maps"
	"slices"

	"se/internal/api"
	"se/internal/msg"
	"se/internal/pages/frame"
)

// Kind is how a page is served: today only a vault that obs-html serves live. The cockpit is no page of SE: it is
// se-flow's page, and pages/open gives its link (CockpitLink).
type Kind int

const (
	// Vault is a page that SE gives as an obs vault; obs-html serves it live (D2).
	Vault Kind = iota + 1
	// Ready is a page that its package draws whole, such as a form (PG2.3): Bytes gives the finished file. Nothing draws
	// it again while it is open, for a person types into it.
	Ready
)

// Ask is what a page's content gets: the workspace that asks.
type Ask struct {
	Workspace string
	Served    bool   // SE serves the page now; else it goes into a file
	Item      string // which one the page is about, such as the number of a retro; "" is the newest
}

// Page is one page of the page list (D7). A Vault page gives Content, a Ready page Bytes.
type Page struct {
	Name     string
	Kind     Kind
	Document bool
	Content  func(Ask) (frame.Page, error)
	Bytes    func(ask Ask, choices map[string]string) ([]byte, error)
	Rule     Rule // what a snapshot holds; nil: the page cannot be snapshotted (D12)

	// Of a page of decisions (PG4): its title and the first words of its bottom line. Decisions gives what it asks the person
	// to decide, and is read again at each press. Decide takes the answers of one press: it does the good ones, and gives an
	// outcome for each.
	Title, Lead string
	Decisions   func(Ask) ([]Decision, error)
	Decide      func(Who, []Answer) ([]Outcome, error)
}

// Question is one question a rule asks the person before a snapshot (D13).
type Question struct {
	Key, Text string
	Options   []string
}

// Rule is a page's rule of what its snapshot holds (D12). Holds gives the content the snapshot keeps; a File
// page's rule gets the page's content and gives what the snapshot keeps, or refuses.
type Rule interface {
	Name() string
	Questions() []Question
	Holds(p frame.Page, choices map[string]string) (frame.Page, error)
}

// List is the page list of the Pages module: pure code, filled by the page packages (D7).
type List struct{ pages map[string]Page }

// Register adds the page p. It refuses a duplicate name, an empty name, and a page with no content.
func (l *List) Register(p Page) error {
	if l.pages == nil {
		l.pages = map[string]Page{}
	}
	switch {
	case p.Name == "":
		return fmt.Errorf("a page without a name")
	case l.pages[p.Name].Name != "":
		return fmt.Errorf("the page %s is registered twice", p.Name)
	case (p.Kind != Vault || p.Content == nil) && (p.Kind != Ready || p.Bytes == nil):
		return fmt.Errorf("the page %s has no content", p.Name)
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

// CockpitLink gives the cockpit's link for the repository owner/name, which stands after # (repos); with none, the bare
// page, which shows the person's stored list.
func CockpitLink(repo string) string {
	if repo == "" {
		return api.Cockpit
	}
	return api.Cockpit + "#repos=" + repo
}

// HoldsAll keeps the whole page: every view and item with all its fields. Documents use it (DEC-U54).
type HoldsAll struct{}

func (HoldsAll) Name() string                                                { return "holds-all" }
func (HoldsAll) Questions() []Question                                       { return nil }
func (HoldsAll) Holds(p frame.Page, _ map[string]string) (frame.Page, error) { return p, nil }
