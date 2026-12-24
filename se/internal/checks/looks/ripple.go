// Package looks tells what to look at again after a text changed, and what each requirement stands at: which test serves it, did that test
// pass, and does it still fit. It holds se fits, the word that something still does.
package looks

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"sync"

	"se/internal/api"
	"se/internal/checks/say"
	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/checks/worktree"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
)

// The ripple of a change (stories 3 and 3.2). When the text of a node changed, each node that rests on it is open: look
// again. Only what rests on it directly is open: when a requirement follows its use case, its own text changed, and that
// opens the look at its tests. When it still fits, the ripple ends there. The looks are for what a person wants and for its
// tests: a story, a use case, a requirement, a test. A design, a work package and code get none, for there a look was seldom right.
//
// Two states count, and none between them: the last push, and now. A place that rests on a changed text is open while the place
// itself is what it was at the last push. So a place that changed before the text did, in the same work, counts as looked at. Nothing
// is stored: Git has both states, and the word "it still fits" is a commit. An agent gives it too, with a reason for each place that
// it read. A place that does not fit goes into an issue for the person, and the commit names the issue.

// LookRule is the rule of an open look.
const LookRule = string(errid.TraceLook)

// IssueTrailer is the commit trailer of a node that does not fit a changed text, and whose new text waits in an issue: the
// value of FitsTrailer, then the number of the issue.
const IssueTrailer = "SE-Fits-Issue"

// SaidBy is the commit trailer that says who gave the word of FitsTrailer or IssueTrailer: "agent" or "person". Only the word
// of the person closes a look. The one of an agent prepares it, and the look stays open.
const SaidBy = "SE-Fits-By"

// Look is one open look: At rests on On, whose text was Was at the last push.
type Look struct {
	At  trace.Node `json:"at"`
	On  trace.Node `json:"on"`
	Was string     `json:"was"`
	Why string     `json:"why"`
	// Prepared is what an agent says of the look, with its reason: the answer that waits for the yes of the person. Issue is the
	// number of the issue in which the new text waits, where the agent says that At does not fit.
	Prepared string `json:"prepared,omitempty"`
	Issue    string `json:"issue,omitempty"`
}

// textHash is the short hash of a text, as the trailer names it.
func textHash(text string) string { return trace.HashOf(trace.Plain(text))[:12] }

// Looks gives the open looks of the project now, in the order of work; none outside an SE project (C13).
func Looks(x sio.IO) ([]Look, error) {
	_, ls, err := looksIn(x)
	return ls, err
}

// looksIn is Looks with the trace that they are in.
func looksIn(x sio.IO) (*trace.Graph, []Look, error) {
	t := worktree.NewRun(x)
	if !t.IsSE() {
		return nil, nil, nil
	}
	base, _, err := t.LastPush()
	if err != nil || base == "" {
		return nil, nil, err
	}
	changed, err := t.Since(base)
	if err != nil || !slices.ContainsFunc(changed, func(p string) bool { return path.Ext(p) == ".md" }) {
		return nil, nil, err // no text changed since the last push: no file is opened
	}
	g := t.Graph()
	if t.Broken != nil {
		return nil, nil, t.Broken
	}
	ls, _, err := LooksIn(t, g)
	return g, ls, err
}

// past is the project as it was at the base, the state of the last push.
type past struct {
	x       sio.IO
	base    string
	changed map[string]bool              // the files that differ from the base now
	texts   map[string]trace.Node        // the texts of these files at the base, by ID
	tests   func() map[string]bool       // their tests at the base (sameTest), read when a look asks for them
	words   func() ([]sio.Commit, error) // what somebody said of the looks since the base
}

// LooksIn gives the open looks of the graph g. still says that no text of the graph is another one than before: then no
// change of a test or of code can open a look. Where nothing has a text, nothing can be open.
func LooksIn(t *worktree.Run, g *trace.Graph) (open []Look, still bool, err error) {
	texts := slices.ContainsFunc(g.Nodes, trace.Node.Wants)
	base, _, err := t.LastPush() // also with no text: a project that SE did not make gets its line at the first look
	if err != nil || base == "" || !texts {
		return nil, err == nil && base != "", err
	}
	h, err := at(t, base)
	if err != nil {
		return nil, false, err
	}
	moved := map[int]bool{} // the nodes whose text changed since the base, or that came since
	still = true
	for i, n := range g.Nodes {
		if !n.Wants() || !h.changed[n.Path] {
			continue
		}
		was, ok := h.texts[n.ID]
		other := !ok || !sameWords(was.Text, n)
		moved[i] = other && len(g.Below[i]) > 0
		still = still && !other
	}
	open, err = h.open(g, moved)
	return open, still, err
}

// at gives the project as it was at the commit base. Only the files that changed since are read there.
func at(t *worktree.Run, base string) (*past, error) {
	ps, err := t.Since(base)
	if err != nil {
		return nil, err
	}
	h := &past{x: t.X, base: base, changed: map[string]bool{}, texts: map[string]trace.Node{}}
	nodes := func(p string) []trace.Node {
		b, err := t.X.VCS.Show(base, p)
		if err != nil { // the file came since
			if !errors.Is(err, sio.ErrNotFound) {
				t.Miss("", err)
			}
			return nil
		}
		return trace.NodesOf(p, b, t.Needs())
	}
	for _, p := range ps {
		h.changed[p] = true
		if path.Ext(p) != ".md" {
			continue
		}
		for _, n := range nodes(p) {
			if o, ok := h.texts[n.ID]; !ok || n.Beats(o) {
				h.texts[n.ID] = n
			}
		}
	}
	if t.Broken != nil {
		return nil, t.Broken
	}
	h.tests = sync.OnceValue(func() map[string]bool {
		out := map[string]bool{}
		for _, p := range ps {
			if path.Ext(p) == ".md" {
				continue
			}
			for _, n := range nodes(p) {
				out[n.SameTest()] = true
			}
		}
		return out
	})
	h.words = sync.OnceValues(func() ([]sio.Commit, error) { return sio.WithTrailer(t.X.VCS, base+"..HEAD", worktree.FitsTrailer, 0) })
	return h, nil
}

// open gives the open looks at what rests on the nodes that moved. A requirement can have tests of a part that did not change, so
// one test that follows is enough.
func (h *past) open(g *trace.Graph, moved map[int]bool) ([]Look, error) {
	var out []Look
	for on, n := range g.Nodes {
		if !moved[on] || !n.Looked() {
			continue
		}
		var mine, tests []Look
		followed := false
		for _, e := range g.Below[on] {
			at, to := g.Nodes[e.To], n.As(e)
			if !at.Looked() || h.before(to) == "" { // no part of the looks, or it names a facet that did not change
				continue
			}
			was, said, err := h.fits(at, to)
			if err != nil {
				return nil, err
			}
			l := Look{At: at, On: to, Was: was, Why: e.Why, Prepared: said.prepared, Issue: said.issue}
			switch {
			case was == "":
				followed = followed || at.Kind == trace.KindTest && !said.any
			case at.Kind == trace.KindTest:
				tests = append(tests, l)
			default:
				mine = append(mine, l)
			}
		}
		if !followed {
			mine = append(mine, tests...)
		}
		if len(mine) == 0 {
			continue // each place changed with it: nobody has to say a word
		}
		itself, err := h.said(n, n)
		if err != nil {
			return nil, err
		}
		if itself.any && itself.prepared == "" { // the words changed, and not what they mean
			continue
		}
		for _, l := range mine {
			l.Prepared = cmp.Or(l.Prepared, itself.prepared)
			out = append(out, l)
		}
	}
	slices.SortStableFunc(out, func(a, b Look) int { return g.At[a.At.ID] - g.At[b.At.ID] })
	return out, nil
}

// same says whether the node is what it was at the base, also in another file.
func (h *past) same(n trace.Node) bool {
	if !h.changed[n.Path] {
		return true
	}
	if n.Wants() {
		was, ok := h.texts[n.ID]
		return ok && was.Hash == n.Hash
	}
	return h.tests()[n.SameTest()]
}

// sameWords says whether the text was says what the node says now. The title in front of it, which a row of a table has and a page
// keeps apart, is form.
func sameWords(was string, now trace.Node) bool {
	bare := func(s string) string { return strings.TrimPrefix(trace.Plain(s)+" ", trace.Plain(now.Title)+" ") }
	return bare(was) == bare(now.Says())
}

// before gives the text that on had at the base, of the facets that it names alone, when it says something else now; else "".
func (h *past) before(on trace.Node) string {
	old, ok := h.texts[on.ID]
	if !ok || !h.changed[on.Path] {
		return ""
	}
	if was := old.As(trace.Edge{Part: on.Part}).Says(); !sameWords(was, on) {
		return was
	}
	return ""
}

// lookSaid is what somebody said about a place and a changed text: that it still fits, or that its new text waits in issue; any is false
// for nothing. prepared is empty for the word of the person; for the one of an agent it is that word with its reason.
type lookSaid struct {
	any             bool
	prepared, issue string
}

// fits says whether the node at fits the text that on has now: was is "" when nothing asks for a look, or when somebody said that it
// still fits or waits in an issue; else the text of on at the last push, also while an agent only prepared the word.
func (h *past) fits(at, on trace.Node) (was string, said lookSaid, err error) {
	if was = h.before(on); was == "" || !h.same(at) {
		return "", lookSaid{}, nil
	}
	if said, err = h.said(at, on); said.any && said.prepared == "" {
		was = ""
	}
	return was, said, err
}

// said gives the newest word about at and the text that on has now. The word of the person counts before the one of an agent,
// whichever is newer.
func (h *past) said(at, on trace.Node) (lookSaid, error) {
	log, err := h.words()
	if err != nil {
		return lookSaid{}, err
	}
	want := FitsValue(at.ID, on)
	var agents lookSaid
	for _, c := range log {
		for _, t := range c.Trailers {
			issue, waits := strings.CutPrefix(t.Value, want+" ")
			w := lookSaid{any: true}
			switch {
			case t.Key == worktree.FitsTrailer && t.Value == want:
			case t.Key == IssueTrailer && waits:
				w.issue = issue
			default:
				continue
			}
			if c.Trailers.Get(SaidBy) == "person" { // only a record that says so is the person's
				return w, nil
			}
			if !agents.any {
				w.prepared = reasonIn(c.Message, at)
				agents = w
			}
		}
	}
	return agents, nil
}

// reasonIn gives what the message of a commit of se fits says of the place at: its line, or for a commit of an older SE the
// place and then the reason.
func reasonIn(message string, at trace.Node) string {
	what, rest, _ := strings.Cut(message, "\n")
	for l := range strings.Lines(rest) {
		if row, ok := strings.CutPrefix(strings.TrimSpace(l), rowMark); ok && (strings.HasPrefix(row, at.ID+" ") || at.Name != "" && strings.HasPrefix(row, at.Name+" ")) {
			return row
		}
	}
	why, _, _ := strings.Cut(strings.TrimSpace(rest), "\n")
	return strings.TrimSuffix(what+": "+strings.TrimPrefix(why, rowMark), ": ")
}

// FitsValue is the value of FitsTrailer for the node with the ID at, and the text that on has now.
func FitsValue(at string, on trace.Node) string { return at + " " + on.ID + " " + textHash(on.Says()) }

// trailerOf is the trailer that says it: that the node with the ID at still fits the text that on has now, or that its new text waits in
// the issue.
func trailerOf(at string, on trace.Node, issue string) sio.Trailer {
	if issue != "" {
		return sio.Trailer{Key: IssueTrailer, Value: FitsValue(at, on) + " " + issue}
	}
	return sio.Trailer{Key: worktree.FitsTrailer, Value: FitsValue(at, on)}
}

// apart gives the words in which two texts differ, each with the few words around it.
func apart(was, now string) (string, string) {
	split := func(s string) []string { return strings.Fields(strings.ReplaceAll(s, "<br>", " ")) }
	a, b := split(was), split(now)
	i := 0
	for i < len(a) && i < len(b) && trace.Plain(a[i]) == trace.Plain(b[i]) {
		i++
	}
	j := 0
	for j < len(a)-i && j < len(b)-i && trace.Plain(a[len(a)-1-j]) == trace.Plain(b[len(b)-1-j]) {
		j++
	}
	const around, most = 3, 14
	cut := func(w []string) string {
		from, to := max(i-around, 0), min(len(w)-j+around, len(w))
		mid := w[from:to]
		if len(mid) > most {
			return strings.Join(mid[:most], " ") + " ..."
		}
		return strings.Join(mid, " ")
	}
	return cut(a), cut(b)
}

// Finding is the open finding of the look.
func (l Look) Finding() store.Finding {
	was, now := apart(l.Was, l.On.Says())
	name := l.At.ID
	if l.At.Kind == trace.KindTest {
		name = l.At.Name
	}
	why, on := l.Why, l.On.FacetName()
	if l.Prepared != "" {
		return store.Finding{Rule: LookRule, Path: l.At.Path, Line: l.At.Line, Severity: "info",
			Cause:  fmt.Sprintf("%s waits for the yes of the person: %s %s, whose text changed from %q to %q; the agent says: %s", name, why, on, was, now, l.Prepared),
			Remedy: "the person says yes with " + yesUsage(l.At.ID) + ", or with the bless of the work; or change " + name}
	}
	return store.Finding{Rule: LookRule, Path: l.At.Path, Line: l.At.Line, Severity: store.Levels()[LookRule],
		Cause:  fmt.Sprintf("look again at %s: it %s %s, whose text changed from %q to %q", name, why, on, was, now),
		Remedy: fmt.Sprintf(`change %s, or say that it still fits: se fits %s --why "<reason>"`, name, quote.Word(l.At.ID))}
}

// preparedOf gives the looks that wait for the yes of the person; todo gives the others.
func preparedOf(ls []Look) []Look {
	return slices.DeleteFunc(slices.Clone(ls), func(l Look) bool { return l.Prepared == "" })
}

func todo(ls []Look) []Look {
	return slices.DeleteFunc(slices.Clone(ls), func(l Look) bool { return l.Prepared != "" })
}

// waitLine says how many looks wait for the yes of the person; "" for none.
func waitLine(ls []Look) string {
	n := len(preparedOf(ls))
	if n == 0 {
		return ""
	}
	return say.Counted(n, "look waits", "looks wait") + " for the yes of the person"
}

// PreparedLines gives the looks that wait for the yes of the person: how many, and what the agent says of each, with its reason or
// its issue. No line for none.
func PreparedLines(ls []Look) (head string, rows []string) {
	for _, l := range preparedOf(ls) {
		if !slices.Contains(rows, l.Prepared) {
			rows = append(rows, l.Prepared)
		}
	}
	return waitLine(ls), rows
}

// lookFindings gives what to report so that the rule has the looks now and no other: it closes the rule on each file of these and of the
// findings was, and opens a finding for each look.
func lookFindings(now []Look, was []store.Finding) []store.Finding {
	var out []store.Finding
	found := LookFound(now)
	for _, f := range slices.Concat(was, found) {
		if f.Rule == LookRule && !slices.ContainsFunc(out, func(o store.Finding) bool { return o.Path == f.Path }) {
			out = append(out, api.Closed(LookRule, f.Path))
		}
	}
	return append(out, found...)
}

// LookFound gives the finding of each look.
func LookFound(ls []Look) []store.Finding {
	out := []store.Finding{}
	for _, l := range ls {
		out = append(out, l.Finding())
	}
	return out
}
