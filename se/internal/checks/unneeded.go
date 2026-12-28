package checks

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/items"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// What no requirement needs any more (story 3.2, F37.d). When an item goes, what served it stays behind: the design, then
// the code that names this design, then its tests. SE names them and why. It removes nothing: the agent asks the person.

// Unneeded is one thing that nothing needs any more.
type Unneeded struct {
	Node  Node
	Gone  []string // the IDs that it names and that nobody has
	On    []string // the things that it names, or stands under, and that nothing needs any more either
	Under bool     // it names nothing, and stands under the things of On
	Whole bool     // its file holds nothing else, so the file can go
}

// gone gives those of ids that were deleted: they are nowhere, a page of the history once defined them, and no text of the project begins a line
// with them. A page that got another name or another form still has its requirements, though SE does not read them there.
func (t *checkRun) gone(ids []string) []string {
	return slices.DeleteFunc(t.nowhere(ids), func(id string) bool {
		t.rests.git = true
		if !t.everWas(id) {
			return true
		}
		at := t.standsIn(id)
		if at != "" {
			t.rests.docs = append(t.rests.docs, at)
			t.ever.doubt(id, "it stands in "+at+", where SE reads no requirement; put it on a page of requirements, or take it out there too")
		}
		return at != ""
	})
}

// textFiles are the endings of the files that can hold a list of requirements.
func textFiles() []string { return []string{".md", ".txt", ".rst", ".adoc", ".org", ".csv"} }

// standsIn gives the first text file with a line, a row or a heading that begins with the ID; "" for none.
func (t *checkRun) standsIn(id string) string {
	line := regexp.MustCompile(`(?m)^[\s>|#*+-]*(?:[0-9]+[.)]\s+)?[*_` + "`" + `"]*` + regexp.QuoteMeta(id) + `(?:[^\w.-]|[.-](?:\W|$)|$)`)
	for _, p := range t.tree() {
		if slices.Contains(textFiles(), path.Ext(p)) {
			if b, err := t.read(p); err == nil && line.Match(b) {
				return p
			}
		}
	}
	return ""
}

// nowhere gives those of ids that name an item that is not there: they have the form of an ID, the index knows no such item,
// and no document of the process defines it. A part of an item without parts is the item (R1.a). With no
// index nothing is gone.
func (t *checkRun) nowhere(ids []string) []string {
	var out []string
	for _, id := range ids {
		if vc.ItemForm(id) && !contractUse.MatchString(id) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	asks := append(traceIDs(out), wholeIDs(out)...)
	t.rests.ids = append(t.rests.ids, asks...)
	if t.look(asks); t.index != nil {
		return nil
	}
	return slices.DeleteFunc(out, func(id string) bool {
		if slices.ContainsFunc(traceIDs([]string{id}), func(id string) bool { return t.known[id] }) {
			return true
		}
		if w := wholeIDs([]string{id}); len(w) > 0 && t.known[w[0]] && !t.known[w[1]] {
			return true
		}
		return wstate.Defines(t.outputs(), id, t.document)
	})
}

// marks notes in the nodes ns of the file p which of the things that they name are gone. Code that a document of the
// process names is needed, whatever its own line says.
func (t *checkRun) marks(p string, b []byte, ns []Node) {
	for i, n := range ns {
		if !canGo(n.Kind) {
			continue
		}
		gone := t.gone(n.names())
		if len(gone) > 0 && isCode(p) {
			if _, ok := t.shaped(p, b); ok {
				continue
			}
		}
		ns[i].Gone = gone
	}
}

// lookFor asks the index at once for what the nodes of the files name, so that marks asks it nothing.
func (t *checkRun) lookFor(of map[string][]Node) {
	var ids []string
	for _, ns := range of {
		for _, n := range ns {
			if canGo(n.Kind) {
				ids = append(ids, n.names()...)
			}
		}
	}
	t.look(append(traceIDs(ids), wholeIDs(ids)...))
}

// names gives the IDs that the node itself names.
func (n Node) names() []string {
	var out []string
	for _, l := range n.On {
		if l.Why == whyServes {
			out = append(out, l.ID)
		}
	}
	return out
}

// records are the kinds of the items that say what happened or was decided. They stay when what they are about goes.
func records() []string {
	return []string{"change-request", "change", "decision", "risk", "assumption", "bug", "note", "issue", "spike", "review", "lesson", "retro", "kickoff"}
}

// canGo says whether a thing of the kind can be one that nothing needs: a design item, code or a test. A story, a use case
// and a requirement are what a person wants, a plan has more than its list, and an item of no kind can be one of these.
func canGo(kind string) bool {
	return kind != "" && kind != kindPlan && !slices.Contains(records(), kind) && stage(kind) >= stage(items.KindDesign)
}

// unneeded gives what nothing needs any more, in the order of the graph: it names something, and all that it names is gone
// or is in the list itself. So the list grows down the chain from what is gone; two items that name only each other are
// not in it. One live link keeps a thing out: also one to a module, to a use of a contract or into the backlog.
func unneeded(g *graph) []Unneeded {
	in := map[int]*Unneeded{}
	for grew := true; grew; {
		grew = false
		for i, n := range g.nodes {
			if in[i] != nil || !canGo(n.Kind) {
				continue
			}
			u, live, names := Unneeded{Node: n}, false, 0
			var under []string
			for _, l := range n.On {
				to, _, ok := g.find(l.ID)
				dead := ok && in[to] != nil
				switch {
				case l.Why != whyServes:
					if dead {
						under = append(under, g.nodes[to].ID)
					}
					continue
				case dead:
					u.On = append(u.On, g.nodes[to].ID)
				case !ok && slices.Contains(n.Gone, l.ID):
					u.Gone = append(u.Gone, l.ID)
				default:
					live = true
				}
				names++
			}
			if names == 0 && len(under) > 0 {
				u.On, u.Under = under, true
			} else if live || names == 0 {
				continue
			}
			in[i], grew = &u, true
		}
	}
	listed, own := map[string]int{}, map[string]bool{} // of a page, the item that it is must be in the list too: a page has more than its rows
	for _, u := range in {
		listed[u.Node.Path]++
		own[u.Node.Path] = own[u.Node.Path] || u.Node.Own || isCode(u.Node.Path)
	}
	var out []Unneeded
	for i := range g.nodes {
		if u := in[i]; u != nil {
			u.Whole = own[u.Node.Path] && listed[u.Node.Path] == g.held[u.Node.Path]
			out = append(out, *u)
		}
	}
	return out
}

// why says what the thing names, and that it is gone.
func (u Unneeded) why() string {
	verb := "names "
	if u.Under {
		verb = "stands under "
	}
	var parts []string
	are := func(ids []string, one, more string) {
		switch len(ids) {
		case 0:
		case 1:
			parts = append(parts, ids[0]+", "+one)
		default:
			parts = append(parts, few(ids)+", "+more)
		}
	}
	are(u.Gone, "which is gone", "which are gone")
	are(u.On, "which nothing needs any more", "which nothing needs any more")
	return verb + strings.Join(parts, ", and ")
}

// unneededLines gives the list for se check --trace, whole, for the agent hands it in: each thing with its place and what it names that is gone. Only a line
// that does not say that the file stays is about the whole file, and such a file has one line.
func unneededLines(us []Unneeded) []string {
	var out []string
	done := map[string]bool{}
	for _, u := range us {
		n := u.Node
		if !u.Whole {
			name := n.ID
			if n.Kind == kindTest && n.Name != "" {
				name = n.Name
			}
			out = append(out, "  "+name+" ("+place(Finding{Path: n.Path, Line: n.Line})+") "+u.why()+"; the file stays")
			continue
		}
		if done[n.Path] {
			continue
		}
		done[n.Path] = true
		file, name := Unneeded{Under: true}, n.Path
		for _, o := range us { // the things of the file name it together
			if o.Node.Path == n.Path {
				file.Gone, file.On, file.Under = append(file.Gone, o.Gone...), append(file.On, o.On...), file.Under && o.Under
				if o.Node.Own {
					name = o.Node.ID + " (" + n.Path + ")"
				}
			}
		}
		file.Gone, file.On = once(file.Gone), once(file.On)
		out = append(out, "  "+name+" "+file.why())
	}
	if len(out) == 0 {
		return nil
	}
	return append([]string{"no requirement needs any more:"}, out...)
}

// once gives each of ids once, in their order.
func once(ids []string) []string {
	var out []string
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}
