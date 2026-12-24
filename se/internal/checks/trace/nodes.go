// Package trace holds the trace of a project as a graph: its items, its code and its tests, and what each rests on. It reads no file and asks
// nobody.
package trace

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/items"
	"se/internal/keep"
	wstate "se/internal/work/state"
)

// The trace as one graph: a story, a use case, a requirement, an element of the design, a code file and a test are nodes,
// and each node names what it rests on. Nobody writes a table of links (DEC-8e). The owner of the findings reads each
// file once and keeps its nodes, so a question reads no file.

// Node is one thing of the trace.
type Node struct {
	ID    string   `json:"id"` // of a code file its path, of a test "<file>::<name>"
	Kind  string   `json:"kind"`
	Path  string   `json:"path"`
	Line  int      `json:"line,omitempty"`
	Title string   `json:"title,omitempty"`
	Text  string   `json:"text,omitempty"` // of an item: what it says, on one line
	Hash  string   `json:"hash"`           // of its text and its links, or of the lines of a test
	On    []Link   `json:"on,omitempty"`
	Name  string   `json:"name,omitempty"` // of a test: its name in its file
	Gone  []string `json:"gone,omitempty"` // those of the IDs that it names that nobody has (marks)
	// Changes are the items that an open change request names. They are no links: a change request is nothing to look at
	// again.
	Changes []string `json:"changes,omitempty"`
	Own     bool     `json:"own,omitempty"`   // of an item: it is the page itself
	Later   bool     `json:"later,omitempty"` // it is in the backlog
	List    bool     `json:"list,omitempty"`  // its place says what it is: it wins from another place that names its ID
	// Facets are those of a requirement in front matter. Any other item has its facets in its text alone.
	Facets []items.Facet `json:"facets,omitempty"`
	Part   string        // of a node that another rests on: the facets that this one names (R1.a), "" for the whole
}

// Says is what the text of the node says, of the named facets alone.
func (n Node) Says() string { return facets(n.Text, n.Part, n.Facets) }

// As gives the node as the edge names it.
func (n Node) As(e Edge) Node {
	n.Part = e.Part
	return n
}

// FacetName is the ID with the named facets: R1.a, R1.c.
func (n Node) FacetName() string {
	if n.Part == "" {
		return n.ID
	}
	return n.ID + "." + strings.Join(strings.Split(n.Part, ""), ", "+n.ID+".")
}

// facetMark is the start of a facet in the text of an item: "a. Merge: ...".
var facetMark = regexp.MustCompile(`(^|[^\w'’])([a-z])[.:)]\s`)

// facets gives of the text what stands before its facets, and the facets that part names; the whole text when part is ""
// or names one that it does not have. known are the facets that the front matter of the item names; with none, or where the
// text is from a time before them, the text itself tells.
func facets(text, part string, known []items.Facet) string {
	if part == "" {
		return text
	}
	letters, begin := knownAt(text, known)
	if len(begin) == 0 {
		letters, begin = facetsAt(text)
	}
	if len(begin) == 0 {
		return text
	}
	out := text[:begin[0]]
	begin = append(begin, len(text))
	for _, c := range part {
		i := strings.IndexRune(letters, c)
		if i < 0 {
			return text
		}
		out += text[begin[i]:begin[i+1]]
	}
	return out
}

// knownAt gives the letters of the known facets and where each begins in the text; none when one of them is not in it.
func knownAt(text string, known []items.Facet) (letters string, begin []int) {
	at := 0
	for _, f := range known {
		i := strings.Index(text[at:], f.Begins)
		if i < 0 {
			return "", nil
		}
		letters, begin = letters+f.Letter, append(begin, at+i)
		at += i + len(f.Begins)
	}
	return letters, begin
}

// facetsAt gives the letters of the facets of the text and where each begins. They follow each other, so the "e. g." of a
// sentence is none.
func facetsAt(text string) (letters string, begin []int) {
	next := byte('a')
	for _, m := range facetMark.FindAllStringSubmatchIndex(text, -1) {
		if text[m[4]] == next {
			letters, next, begin = letters+string(next), next+1, append(begin, m[4])
		}
	}
	return letters, begin
}

// letters gives the letters of the facets of the item: those of its front matter, else those of its text.
func (n Node) letters() string {
	if len(n.Facets) == 0 {
		l, _ := facetsAt(n.Text)
		return l
	}
	out := ""
	for _, f := range n.Facets {
		out += f.Letter
	}
	return out
}

// Facet gives the facet of the letter part; ok is false for a letter that the item does not have. One that the text alone
// names has no On.
func (n Node) Facet(part string) (f items.Facet, ok bool) {
	if len(n.Facets) > 0 {
		i := slices.IndexFunc(n.Facets, func(f items.Facet) bool { return f.Letter == part })
		if i < 0 {
			return f, false
		}
		return n.Facets[i], true
	}
	return f, strings.Contains(n.letters(), part)
}

// noWord are the marks around a word that say nothing of a value.
const noWord = ".,;:!?()[]{}\"'`*_|–—-…"

// Plain gives the words of the text: a comma, a wrap, a capital or a mark-up that changes is no change of what it says.
func Plain(text string) string {
	var out []string
	for _, w := range strings.Fields(strings.ReplaceAll(text, "<br>", " ")) {
		end := strings.TrimRight(w, noWord)
		start := strings.TrimLeft(end, noWord)
		if len(end) > len(start) && start != "" && start[0] >= '0' && start[0] <= '9' && end[len(end)-len(start)-1] == '-' {
			start = "-" + start // a number under zero
		}
		if start != "" {
			out = append(out, strings.ToLower(start))
		}
	}
	return strings.Join(out, " ")
}

// Link names what a node rests on, and why.
type Link struct {
	ID  string `json:"id"`
	Why string `json:"why"` // whyServes: it says so; "stands under": the section it is in
}

const (
	KindCode = "code"
	KindTest = "test"
	kindPlan = "plan"
)

// PlanFile is the name of a plan of work packages. Its list cross_cutting names the requirements that every package meets, so
// no single one names them.
const PlanFile = "packages.yaml"

// HasNodes says whether the file p can give nodes to the trace.
func HasNodes(p string) bool {
	return path.Ext(p) == ".md" || keep.IsCode(p) || HoldsCases(p) || path.Base(p) == PlanFile
}

// planOf gives the plan at p as a node that serves the requirements that every package meets; none for a file with no such
// list, or one that is no YAML.
func planOf(p string, b []byte) []Node {
	var plan struct {
		Every []string `yaml:"cross_cutting"`
	}
	if yaml.Unmarshal(b, &plan) != nil || len(plan.Every) == 0 {
		return nil
	}
	n := Node{ID: p, Kind: kindPlan, Path: p, Line: LineOf(b, "cross_cutting:"), Title: "every package", Hash: HashOf(strings.Join(plan.Every, ","))}
	n.serves(plan.Every)
	return []Node{n}
}

// changedBy gives the items that the change request id at p changes while it is open, else none.
func changedBy(p, id string, b []byte) []string {
	if !wstate.IsRequest(p) {
		return nil
	}
	if c, _ := wstate.ParseRequest(id, b); c.State == "open" {
		return c.Changes
	}
	return nil
}

// WhyServes is the Why of a link that the node itself names.
const WhyServes = "serves"

// Stage is the place of a kind in the order of work: what a person wants first, then what says how, then what does it.
func Stage(kind string) int {
	switch kind {
	case items.KindStory:
		return 0
	case items.KindUseCase:
		return 1
	case items.KindRequirement:
		return 2
	case KindCode:
		return 4
	case KindTest:
		return 5
	}
	return 3
}

// KindName is the kind as a person reads it.
func KindName(kind string) string {
	switch kind {
	case items.KindUseCase:
		return "use case"
	case "":
		return "item"
	}
	return kind
}

// NodesOf gives the nodes of the file p. needs are the places of the requirements (Run.Needs).
func NodesOf(p string, b []byte, needs []string) []Node {
	if items.Planted(p) {
		return nil
	}
	if path.Ext(p) == ".md" {
		var out []Node
		for _, r := range items.Definitions(p, b, needs...) {
			n := Node{ID: r.ID, Kind: r.Kind, Later: r.Later, Path: p, Line: r.Line, Title: r.Title, Text: r.Text, List: r.Listed || r.Own,
				Own: r.Own, Facets: r.Facets}
			n.serves(r.On)
			n.Rests(r.Under, "stands under")
			n.Hash = HashOf(Plain(r.Text) + "\n" + strings.Join(r.On, ","))
			if r.Own {
				n.Changes = changedBy(p, r.ID, b)
			}
			out = append(out, n)
		}
		return out
	}
	if HoldsCases(p) {
		return casesIn(p, b)
	}
	if path.Base(p) == PlanFile {
		return planOf(p, b)
	}
	if !keep.IsCode(p) {
		return nil
	}
	named := Named(b)
	if named == nil {
		return nil
	}
	var out []Node
	for _, n := range TestsIn(p, b) {
		if len(n.On) > 0 || n.Name != "" || TestAt(p) == nil { // a file with no test in it, such as a helper, is none
			out = append(out, n)
		}
	}
	n := Node{ID: p, Kind: KindCode, Path: p, Hash: HashOf(string(b))} // of a test file: what no test of it names
	for _, id := range named {
		if !slices.ContainsFunc(out, func(t Node) bool { return slices.ContainsFunc(t.On, func(l Link) bool { return l.ID == id }) }) {
			n.Rests(id, WhyServes)
		}
	}
	if len(n.On) > 0 {
		out = append(out, n)
	}
	return out
}

// Rests adds what the node rests on, once.
func (n *Node) Rests(id, why string) {
	if id != "" && id != n.ID && !slices.ContainsFunc(n.On, func(l Link) bool { return l.ID == id }) {
		n.On = append(n.On, Link{id, why})
	}
}

// serves adds what the node itself names.
func (n *Node) serves(ids []string) {
	for _, id := range ids {
		n.Rests(id, WhyServes)
	}
}

// label is the node with its title or the start of its text, and its place.
func (n Node) label() string {
	at := n.Path
	if n.Line > 0 {
		at += ":" + strconv.Itoa(n.Line)
	}
	if n.ID == n.Path || n.Kind == KindTest {
		return n.ID
	}
	return strings.TrimSpace(n.ID+" "+n.Called()) + " (" + at + ")"
}

// called is what a person calls the node: its title, else the start of its text.
func (n Node) Called() string {
	s := strings.Join(strings.Fields(strings.ReplaceAll(cmp.Or(n.Title, n.Text), "<br>", " ")), " ")
	if r := []rune(s); len(r) > 70 {
		s = strings.TrimRight(string(r[:67]), " ,;:") + "..."
	}
	return s
}

// Graph is the nodes of a project, with the links in both directions.
type Graph struct {
	Nodes []Node
	held  map[string]int // the number of nodes of each file, also of those that another place defines
	At    map[string]int
	Above [][]Edge // of a node: what it rests on
	Below [][]Edge // of a node: what rests on it

	InModule func(p string) bool // whether a module holds the file p, which is then the trace of its tests; nil: no module
	// clipped are the IDs of what is in the backlog, and of what hangs on it alone: they are no nodes (F53.b)
	Clipped []string
	// hangs gives, for each of them with a mark of its own, those that left with it
	Hangs map[string][]string
}

// Edge is a link that reaches a node.
type Edge struct {
	To        int
	Why, Part string
}

// Beats says whether the node is the one that its ID means, and not o, which has the same ID at another place.
func (n Node) Beats(o Node) bool { return n.Own && !o.Own || n.Own == o.Own && n.List && !o.List }

// NewGraph gives the graph of the nodes. An ID that stands at two places is the item of a page of its own, then the one whose
// place says what it is, then the first by its path. A link to a facet that is no node of its own (R1.a) reaches the whole; one that reaches nothing is
// left out: chk-028 tells it.
// What is in the backlog is clipped before the links are drawn, so nothing that asks the graph meets it.
func NewGraph(all []Node) *Graph {
	all = slices.Clone(all)
	slices.SortStableFunc(all, func(a, b Node) int { return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line)) })
	g := &Graph{At: map[string]int{}, held: map[string]int{}}
	for _, n := range all {
		g.held[n.Path]++
		i, ok := g.At[n.ID]
		switch {
		case !ok:
			g.At[n.ID], g.Nodes = len(g.Nodes), append(g.Nodes, n)
		case n.Beats(g.Nodes[i]):
			g.Nodes[i] = n
		}
	}
	slices.SortStableFunc(g.Nodes, func(a, b Node) int {
		return cmp.Or(cmp.Compare(Stage(a.Kind), Stage(b.Kind)), strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line))
	})
	g.clip()
	g.Above, g.Below = make([][]Edge, len(g.Nodes)), make([][]Edge, len(g.Nodes))
	for i, n := range g.Nodes {
		for _, l := range n.On {
			to, part, ok := g.Find(l.ID)
			if !ok || to == i {
				continue
			}
			k := slices.IndexFunc(g.Above[i], func(e Edge) bool { return e.To == to })
			if k < 0 {
				g.Above[i] = append(g.Above[i], Edge{to, l.Why, part})
				continue
			}
			switch e := &g.Above[i][k]; { // two facets of one item, or a facet and the whole
			case part == "" || e.Part == "":
				e.Part = ""
			case !strings.Contains(e.Part, part):
				e.Part += part
			}
		}
	}
	for i := range g.Nodes {
		for _, e := range g.Above[i] {
			g.Below[e.To] = append(g.Below[e.To], Edge{i, e.Why, e.Part})
		}
	}
	return g
}

// clip takes the nodes in the backlog out of the graph, and each node whose links all go to one that is out (F53.b).
func (g *Graph) clip() {
	index := func() {
		clear(g.At)
		for i, n := range g.Nodes {
			g.At[n.ID] = i
		}
	}
	index()
	out := make([]bool, len(g.Nodes))
	rests := map[int][]int{} // of a node that left: the nodes that it hangs on
	some := false
	for i, n := range g.Nodes {
		out[i], some = n.Later, some || n.Later
	}
	for grew := some; grew; {
		grew = false
		for i, n := range g.Nodes {
			if out[i] {
				continue
			}
			var on []int
			all := true
			for _, l := range n.On {
				if to, _, ok := g.Find(l.ID); ok && to != i {
					on, all = append(on, to), all && out[to]
				}
			}
			if len(on) > 0 && all {
				out[i], grew = true, true
				rests[i] = on
			}
		}
	}
	if !some {
		return
	}
	g.Hangs = map[string][]string{}
	for i, n := range g.Nodes {
		if n.Later {
			g.Hangs[n.ID] = g.leaves(i, rests)
		}
	}
	var stay []Node
	for i, n := range g.Nodes {
		if out[i] {
			g.Clipped = append(g.Clipped, n.ID)
		} else {
			stay = append(stay, n)
		}
	}
	g.Nodes = stay
	slices.Sort(g.Clipped)
	index()
}

// leaves gives the IDs of what left because the node with the mark did: what hangs on it, step by step, sorted.
func (g *Graph) leaves(marked int, rests map[int][]int) []string {
	with := map[int]bool{marked: true}
	var ids []string
	for grew := true; grew; {
		grew = false
		for i, on := range rests {
			if !with[i] && slices.ContainsFunc(on, func(to int) bool { return with[to] }) {
				with[i], grew = true, true
				ids = append(ids, g.Nodes[i].ID)
			}
		}
	}
	slices.Sort(ids)
	return ids
}

// InBacklog says whether the ID names something that is clipped, or a facet of it.
func (g *Graph) InBacklog(id string) bool {
	if slices.Contains(g.Clipped, id) {
		return true
	}
	m := facetOf.FindStringSubmatch(id)
	return m != nil && (slices.Contains(g.Clipped, m[1]+"."+m[2]) || slices.Contains(g.Clipped, m[1]))
}

// Find gives the node that the ID names: its own, or the whole of a facet and the letter of the facet.
func (g *Graph) Find(id string) (i int, part string, ok bool) {
	if i, ok = g.At[id]; ok {
		return i, "", true
	}
	if m := facetOf.FindStringSubmatch(id); m != nil {
		if i, ok = g.At[m[1]+"."+m[2]]; ok {
			return i, "", true
		}
		i, ok = g.At[m[1]]
		return i, m[2], ok
	}
	return 0, "", false
}

// Reach gives every node from i along the links next, each once, in the order of the graph; i is not in it.
func (g *Graph) Reach(i int, next [][]Edge) []int {
	seen := map[int]bool{i: true}
	var out []int
	for q := []int{i}; len(q) > 0; q = q[1:] {
		for _, e := range next[q[0]] {
			if !seen[e.To] {
				seen[e.To] = true
				out, q = append(out, e.To), append(q, e.To)
			}
		}
	}
	slices.Sort(out)
	return out
}

// Alone gives those of below, what hangs on i, that hang on nothing else: without i, nothing needs them.
func (g *Graph) Alone(i int, below []int) []int {
	in := map[int]bool{i: true}
	for _, b := range below {
		in[b] = true
	}
	for grew := true; grew; { // take out what also hangs on something outside
		grew = false
		for _, b := range below {
			if in[b] && slices.ContainsFunc(g.Above[b], func(e Edge) bool { return !in[e.To] }) {
				in[b], grew = false, true
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(below), func(b int) bool { return !in[b] })
}

// Wants says whether the node says what a person wants: a story, a use case or a requirement.
func (n Node) Wants() bool { return Stage(n.Kind) < Stage(items.KindDesign) }

// Looked says whether the node takes part in the looks: what a person wants, in each form of it, and its tests.
func (n Node) Looked() bool { return n.Wants() || n.Kind == KindTest }

// SameTest is what a test keeps when it moves to another file: its name and its lines.
func (n Node) SameTest() string { return n.Name + "\n" + n.Hash }
