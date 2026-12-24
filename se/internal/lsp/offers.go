package lsp

import (
	"strings"
	"sync"

	"se/internal/msg/wiring"
	"se/internal/resolve"
)

// The offers of the server in se.yaml: the values of a port of components.se.connect in se.yaml (MOD1.14).

// offers holds the catalog, which every editor shares.
type offers struct {
	// catalog gives the standard names and the modules of SE. It is asked at the first completion.
	catalog func() (wiring.Names, []*resolve.Manifest, error)
	mu      sync.Mutex
	names   wiring.Names
	modules []*resolve.Manifest
}

type edit struct {
	Range   span   `json:"range"`
	NewText string `json:"newText"`
}

type item struct {
	Label    string `json:"label"`
	Kind     int    `json:"kind"`
	Detail   string `json:"detail"`
	Doc      string `json:"documentation,omitempty"`
	Sort     string `json:"sortText,omitempty"`   // what an editor sorts by in place of the label
	Filter   string `json:"filterText,omitempty"` // what an editor compares with the typed text in place of the label
	TextEdit edit   `json:"textEdit"`
}

// The kinds of a completion item: a value, and one of the values that a list names.
const (
	kindValue      = 12
	kindEnumMember = 20
)

// projectFile is the file whose connect values the server offers.
const projectFile = "se.yaml"

// complete gives the items for the place at in the document uri: what resolve.Complete offers for the port whose value
// is there. Any other place has none.
func (o *offers) complete(uri, text string, at position) ([]item, error) {
	none := []item{}
	if uri[strings.LastIndexAny(uri, "/\\")+1:] != projectFile {
		return none, nil
	}
	key, from, to, ok := connectAt(text, at)
	if !ok || o.catalog == nil {
		return none, nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.names == nil {
		names, modules, err := o.catalog()
		if err != nil {
			return nil, err
		}
		o.names, o.modules = names, modules
	}
	out := none
	for _, v := range resolve.Complete(o.others(text, key), o.names, o.modules, key) {
		detail := "a standard name"
		if !strings.Contains(v, "/") {
			detail = "a direct link to the port of another module"
		}
		out = append(out, item{Label: v, Kind: kindValue, Detail: detail,
			TextEdit: edit{span{position{at.Line, from}, position{at.Line, to}}, v}})
	}
	return out, nil
}

// others gives the project of text without its value for key, which the person writes now. A text that does not read, or
// that has a fault elsewhere, counts as a project with no change: the fault is no reason to offer nothing here.
func (o *offers) others(text, key string) resolve.Project {
	p, err := resolve.ReadProject([]byte(text))
	if err != nil {
		return resolve.Project{}
	}
	delete(p.Connect, key)
	if _, errs := resolve.Check(p, o.names, o.modules); len(errs) > 0 {
		return resolve.Project{}
	}
	return p
}
