package checks

import (
	"bytes"
	"path"
	"slices"
	"strings"
	"sync"

	"se/internal/atonce"
	"se/internal/checks/errshape"
	"se/internal/checks/issuerefs"
	"se/internal/checks/prose"
	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/msg"
)

// early is what the text alone of one file says to the dear rules, and to the trace. Each part is worked out when somebody asks, and once.
type early struct {
	path  string
	text  []byte
	prose func() []store.Finding
	refs  func() []msg.Finding
	doors func() map[string]errshape.Door
	ahead bool     // nodes is worked out
	needs []string // the places of the requirements, which nodes rests on
	nodes []trace.Node
}

func readEarly(p string, b []byte) *early {
	return &early{path: p, text: b, prose: sync.OnceValue(func() []store.Finding { return prose.Find(b) }),
		refs:  sync.OnceValue(func() []msg.Finding { return issuerefs.Check(p, b) }),
		doors: sync.OnceValue(func() map[string]errshape.Door { return errshape.Doors(p, b) })}
}

// ahead reads the files ps with the rules that need the text alone, on all processors: they are most of the work of a first check of a
// project. The rules take their part from there, one file after the other as before. It leaves out a file that does not read. A rule that
// breaks on a file does so again in its turn, and whoever runs the rule says so. needs are the places of the requirements. It asks
// nothing of the project of t, so it can work beside another run.
func (t *checkRun) ahead(ps, needs []string) map[string]*early {
	got := make([]*early, len(ps))
	atonce.Each(len(ps), func(i int) {
		p := ps[i]
		b, err := t.Read(p)
		if err != nil {
			return
		}
		a := readEarly(p, b)
		got[i] = a
		defer func() { _ = recover() }()
		if isProse(t.X, p) {
			a.prose()
		}
		if path.Ext(p) == ".md" {
			a.refs()
		}
		if strings.HasPrefix(p, "se/") && isGo(p) {
			a.doors()
		}
		a.nodes, a.needs, a.ahead = trace.NodesOf(p, b, needs), needs, true
	})
	out := make(map[string]*early, len(ps))
	for i, a := range got {
		if a != nil {
			out[ps[i]] = a
		}
	}
	return out
}

// told gives what the text b of the file p says: from ahead where that read this text, else worked out for the rules that ask one after the
// other.
func (t *checkRun) told(p string, b []byte) *early {
	if a := t.early[p]; a != nil && bytes.Equal(a.text, b) {
		return a
	}
	if t.last == nil || t.last.path != p || !bytes.Equal(t.last.text, b) {
		t.last = readEarly(p, b)
	}
	return t.last
}

// nodesIn gives what the file p with the text b gives to the trace.
func (t *checkRun) nodesIn(p string, b []byte) []trace.Node {
	if a := t.told(p, b); a.ahead && slices.Equal(a.needs, t.Needs()) {
		return a.nodes
	}
	return trace.NodesOf(p, b, t.Needs())
}
