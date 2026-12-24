package trace

import (
	"fmt"
	"se/internal/items"
	"se/internal/resolve/spelling"
	"slices"
	"strings"
)

// named gives the node that a person means: by its ID, by its path, or by the name of a test, and the letter of the facet
// where the ID is one (F31.a). near are the IDs that are close when there is none.
func (g *Graph) Named(id string) (i int, part string, near []string) {
	if i, part, ok := g.Find(id); ok {
		return i, part, nil
	}
	var all, tests []string
	for _, n := range g.Nodes {
		all = append(all, n.ID)
		if n.Kind == KindTest && (n.Name == id || strings.HasSuffix(n.Name, "::"+id) || n.Path == id) {
			tests = append(tests, n.ID)
		}
	}
	if len(tests) == 1 {
		return g.At[tests[0]], "", nil
	}
	if len(tests) > 1 {
		return -1, "", tests[:min(len(tests), 3)]
	}
	return -1, "", spelling.Closest(id, all)
}

// told is the answer about the node i, or about its facet part: what names another facet of it does not hang on this one, and
// what only another facet names is nothing that this one rests on.
func (g *Graph) Told(i int, part string) string {
	n := g.Nodes[i]
	head := n.label()
	if n.ID == n.Path || n.Kind == KindTest {
		head += " (" + KindName(n.Kind) + ")"
	} else {
		head = strings.Replace(head, "("+n.Path, "("+KindName(n.Kind)+", "+n.Path, 1)
	}
	above, below := g.Above, g.Below
	if part != "" {
		head = n.ID + "." + part + " of " + head
		below = slices.Clone(below)
		below[i] = slices.DeleteFunc(slices.Clone(below[i]), func(e Edge) bool { return e.Part != "" && !strings.Contains(e.Part, part) })
		if f, _ := n.Facet(part); len(n.Facets) > 0 {
			above = slices.Clone(above)
			above[i] = slices.DeleteFunc(slices.Clone(above[i]), func(e Edge) bool {
				return e.Why == "serves" && !slices.ContainsFunc(f.On, func(id string) bool { to, _, ok := g.Find(id); return ok && to == e.To })
			})
		}
	}
	lines := []string{head}
	up := g.Reach(i, above)
	slices.Reverse(up)
	if len(up) == 0 {
		lines = append(lines, "rests on: nothing")
	} else {
		slices.SortStableFunc(up, func(a, b int) int { return Stage(g.Nodes[b].Kind) - Stage(g.Nodes[a].Kind) })
		slices.SortStableFunc(up, func(a, b int) int {
			if d := Stage(g.Nodes[b].Kind) - Stage(g.Nodes[a].Kind); d != 0 {
				return d
			}
			return a - b
		})
		lines = append(lines, fmt.Sprintf("rests on %d, the nearest first:", len(up)))
		in := append(slices.Clone(up), i)
		for _, u := range up {
			lines = append(lines, g.row(u)+": "+g.because(g.Below[u], in, u, true))
		}
	}
	down := g.Reach(i, below)
	if len(down) == 0 {
		gap := ""
		if n.Kind == items.KindRequirement || n.Kind == items.KindUseCase || n.Kind == items.KindStory {
			gap = " (a gap: nothing serves it)"
		}
		return strings.Join(append(lines, "a change touches: nothing"+gap), "\n")
	}
	lines = append(lines, fmt.Sprintf("a change touches %d, in the order of work:", len(down)))
	in := append(slices.Clone(down), i)
	for len(down) > 0 { // the nodes of one step of the work stand together
		kind := g.Nodes[down[0]].Kind
		n := slices.IndexFunc(down, func(d int) bool { return Stage(g.Nodes[d].Kind) != Stage(kind) })
		if n < 0 {
			n = len(down)
		}
		for k, d := range down[:n] {
			if k == ShownRows && n > ShownRows+1 {
				lines = append(lines, fmt.Sprintf("  %-11s %d more: %s", KindName(kind), n-k, g.Shorts(down[k:n])))
				break
			}
			lines = append(lines, g.row(d)+": "+g.because(g.Above[d], in, d, false))
		}
		down = down[n:]
	}
	switch alone := g.Alone(i, in[:len(in)-1]); {
	case part != "": // the other facets stay
	case len(alone) == len(in)-1:
		lines = append(lines, "without "+g.short(i)+" nothing needs them")
	case len(alone) > 0:
		lines = append(lines, "without "+g.short(i)+" nothing needs: "+g.Shorts(alone))
	}
	return strings.Join(lines, "\n")
}

// row is the start of the line of a node: its kind and its label.
func (g *Graph) row(i int) string {
	return fmt.Sprintf("  %-11s %s", KindName(g.Nodes[i].Kind), g.Nodes[i].label())
}

// shownRows is the number of nodes of one step of the work that se trace tells with their reason; it names the others.
const ShownRows = 8

// shorts names the nodes, the first 30 of them.
func (g *Graph) Shorts(is []int) string {
	var names []string
	for k, i := range is {
		if k == 30 {
			names = append(names, fmt.Sprintf("and %d more", len(is)-k))
			break
		}
		names = append(names, g.short(i))
	}
	return strings.Join(names, ", ")
}

// short is the name of a node inside a line.
func (g *Graph) short(i int) string {
	if n := g.Nodes[i]; n.Kind == KindTest {
		return n.Name
	}
	return g.Nodes[i].ID
}

// because gives the reason of the links es of a line, of those that stay among the nodes in: "serves R1, R2", or from the
// other side "R1, R2 serve it".
func (g *Graph) because(es []Edge, in []int, _ int, other bool) string {
	by := map[string][]string{}
	var whys []string
	for _, e := range es {
		if !slices.Contains(in, e.To) {
			continue
		}
		if by[e.Why] == nil {
			whys = append(whys, e.Why)
		}
		name := g.short(e.To)
		if !other {
			name = g.Nodes[e.To].As(e).NameOf()
		}
		by[e.Why] = append(by[e.Why], name)
	}
	var parts []string
	for _, w := range whys {
		names := strings.Join(by[w], ", ")
		switch {
		case !other:
			parts = append(parts, w+" "+names)
		case len(by[w]) == 1:
			parts = append(parts, names+" "+w+" it")
		default:
			first, rest, _ := strings.Cut(w, " ")
			parts = append(parts, strings.TrimRight(names+" "+strings.TrimSuffix(first, "s")+" "+rest, " ")+" it")
		}
	}
	return strings.Join(parts, "; ")
}
