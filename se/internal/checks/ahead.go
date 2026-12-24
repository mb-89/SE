package checks

import (
	"bytes"
	"path"
	"slices"
	"strings"

	"se/internal/atonce"
	"se/internal/checks/errshape"
	"se/internal/checks/finds"
	"se/internal/checks/issuerefs"
	"se/internal/checks/trace"
	"se/internal/checks/wording"
	"se/internal/msg"
)

// early is what the text alone of one file says to the dear rules, and to the trace.
type early struct {
	text  []byte
	prose []finds.Finding
	refs  []msg.Finding
	doors map[string]errshape.Door
	needs []string // the places of the requirements, which nodes rests on
	nodes []trace.Node
}

// ahead reads the files ps with the rules that need the text alone, on all processors: they are most of the work of a first check of a
// project. The rules take their part from there, one file after the other as before. It leaves out a file that does not read, and one on
// which a rule breaks: that happens again in its turn, and whoever runs the rule says so. needs are the places of the requirements. It asks
// nothing of the project of t, so it can work beside another run.
func (t *checkRun) ahead(ps, needs []string) map[string]*early {
	got := make([]*early, len(ps))
	atonce.Each(len(ps), func(i int) {
		p := ps[i]
		b, ok := t.Texts[p]
		if !ok {
			var err error
			if b, err = t.X.Files.Read(p); err != nil {
				return
			}
		}
		a := &early{text: b, needs: needs}
		defer func() {
			if recover() == nil {
				got[i] = a
			}
		}()
		if isProse(t.X, p) {
			a.prose = wording.Check(b)
		}
		if path.Ext(p) == ".md" {
			a.refs = issuerefs.Check(p, b)
		}
		if strings.HasPrefix(p, "se/") && isGo(p) {
			a.doors = errshape.Doors(p, b)
		}
		a.nodes = trace.NodesOf(p, b, needs)
	})
	out := make(map[string]*early, len(ps))
	for i, a := range got {
		if a != nil {
			out[ps[i]] = a
		}
	}
	return out
}

// told gives what ahead found in the text b of the file p; nil: it did not read this text.
func (t *checkRun) told(p string, b []byte) *early {
	if a := t.early[p]; a != nil && bytes.Equal(a.text, b) {
		return a
	}
	return nil
}

// nodesIn gives what the file p with the text b gives to the trace.
func (t *checkRun) nodesIn(p string, b []byte) []trace.Node {
	if a := t.told(p, b); a != nil && slices.Equal(a.needs, t.Needs()) {
		return a.nodes
	}
	return trace.NodesOf(p, b, t.Needs())
}
