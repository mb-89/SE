package checks

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
)

// The ripple of a change (stories 3 and 3.2). When the text of a node changed, each node that rests on it is open: look
// again. Only what rests on it directly is open: when a requirement follows its use case, its own text changed, and that
// opens the look at its design, its code and its tests. When it still fits, the ripple ends there.
//
// Only a change since the last push counts, so the history of a project is quiet. Nothing is stored: Git tells what the
// texts were, and the word "it still fits" is a commit. An agent gives it too, with a reason for each place that it read. A
// place that does not fit goes into an issue for the person, and the commit names the issue.

// lookRule is the rule of an open look.
const lookRule = string(errid.TraceLook)

// FitsTrailer is the commit trailer of a node that still fits a changed text: "<node> <what it rests on> <hash of the
// text>". The message of the commit gives the reason.
const FitsTrailer = "SE-Fits"

// IssueTrailer is the commit trailer of a node that does not fit a changed text, and whose new text waits in an issue: the
// value of FitsTrailer, then the number of the issue.
const IssueTrailer = "SE-Fits-Issue"

// SaidBy is the commit trailer that says who gave the word of FitsTrailer or IssueTrailer: "agent" or "person". Only the word
// of the person closes a look. The one of an agent prepares it, and the look stays open.
const SaidBy = "SE-Fits-By"

// Look is one open look: At rests on On, whose text was Was when At got its present form.
type Look struct {
	At  Node   `json:"at"`
	On  Node   `json:"on"`
	Was string `json:"was"`
	Why string `json:"why"`
	Via string `json:"via,omitempty"` // what At rests on, when that still fits On
	// Prepared is what an agent says of the look, with its reason: the answer that waits for the yes of the person. Issue is the
	// number of the issue in which the new text waits, where the agent says that At does not fit.
	Prepared string `json:"prepared,omitempty"`
	Issue    string `json:"issue,omitempty"`
	// Values are the value propositions that At is for, the nearest ones: "Tools: Need: ...". A place that fits the changed text
	// can still miss them.
	Values []string `json:"values,omitempty"`
}

// Seen is what one kept run of se test saw (E7.seen): the text of each requirement that a test serves, and the hash of
// each of these tests. The runs come newest first.
type Seen struct {
	Time  time.Time
	Texts map[string]string
	Tests map[string]string
}

// textHash is the short hash of a text, as the trailer names it.
func textHash(text string) string { return hashOf(plain(text))[:12] }

func itoa(n int) string { return strconv.Itoa(n) }

// Looks gives the open looks of the project now, in the order of work; none outside an SE project (C13).
func Looks(x sio.IO) ([]Look, error) {
	_, ls, err := looksIn(x)
	return ls, err
}

// looksIn is Looks with the trace that they are in.
func looksIn(x sio.IO) (*graph, []Look, error) {
	t := newRun(x)
	if !t.se() {
		return nil, nil, nil
	}
	g := t.graph()
	if t.broken != nil {
		return nil, nil, t.broken
	}
	ls, _, err := looks(t, g)
	return g, ls, err
}

// graph gives the trace of the project from the owner of the findings, which has read each file. While none answers, or its
// first check of the tree still runs, this process reads the files: that is quicker than the check.
func (t *checkRun) graph() *graph {
	if t.x.Hub != nil {
		if res, ok := askOwner(t.x, "", map[string]any{"trace": true}); ok {
			return newGraph(res.Nodes)
		}
	}
	var all []Node
	of := map[string][]Node{}
	for _, p := range t.tree() {
		if !hasNodes(p) {
			continue
		}
		if b, err := t.read(p); err == nil {
			of[p] = nodesOf(p, b, t.needs())
			t.texts[p] = b
		}
	}
	t.lookFor(of)
	for p, ns := range of {
		t.marks(p, t.texts[p], ns)
		all = append(all, ns...)
	}
	return newGraph(all)
}

// past reads what the project was: at the base, the state of the last push, and at each commit since.
type past struct {
	x       sio.IO
	needs   func() []string // the places of the requirements, as the process of today has them (checkRun.needs)
	base    string
	changed []string // the files that differ from the base now
	log     []sio.Commit
	logRead bool
	seen    []Seen
	files   map[string][]Node // "<commit>:<file>" -> its nodes then
	place   map[string]string // an ID -> the page that changed since and held it at the base

	versions map[[2]string]string   // the answers of version, by commit and file
	holders  map[[2]string][]string // the answers of places, by file and, for a text, its ID
	births   map[[3]string]int      // the answers of born, by ID, file and hash

	agents func() bool     // the word of an agent closes a look (agentCloses), read once and only where it matters
	valued map[string]bool // the nodes that rest on a value proposition whose text changed: there only the person answers
}

// lastPush gives the commit up to which everything is settled: the newest commit of the work that the dev branch has, at
// the remote or, without one, here. On the dev branch itself with no remote it is the last merge of se push, else the
// commit that made the repository an SE project. "" with no commit. A remote with no dev branch yet got no push: the dev
// branch here counts then, and not the merge that se push is about to send. sure is false where Git did not answer on the way:
// the commit can then be too new.
func lastPush(g sio.VersionControl) (id string, sure bool, err error) {
	head, err := g.Tip("HEAD")
	if errors.Is(err, sio.ErrNotFound) {
		return "", true, nil
	}
	if err != nil {
		return "", false, err
	}
	branch, noBranch := g.Branch()
	main, remote, noMain := g.DefaultBranch()
	sure = noMain == nil
	var devs []string
	if noMain == nil && remote != "" {
		devs = append(devs, "refs/remotes/"+remote+"/"+main)
	}
	if noMain == nil && branch != main {
		devs = append(devs, "refs/heads/"+main)
	}
	for _, dev := range devs {
		far, err := g.Tip(dev)
		if err != nil {
			sure = sure && errors.Is(err, sio.ErrNotFound)
			continue
		}
		if noBranch != nil && far == head && dev == "refs/heads/"+main {
			sure = false // no branch is checked out, as while se push checks its merge, or this is the dev branch and Git did not say so
		}
		_, from, err := g.Trailed(far+"..HEAD", FitsTrailer)
		if err != nil {
			return "", false, err
		}
		if len(from) == 0 {
			return head, sure, nil // the dev branch has it all
		}
		id, err := newest(g, from)
		return id, sure, err
	}
	log, err := g.Log("HEAD")
	if err != nil {
		return "", false, err
	}
	for i, c := range log {
		if c.Trailers.Get("SE-Push-Dev") != "" {
			return c.ID, sure, nil
		}
		if !slices.Contains(c.Files, sio.ProjectFile) {
			continue
		}
		is, err := had(g, c.ID)
		was := false
		if is && err == nil && i+1 < len(log) {
			was, err = had(g, log[i+1].ID)
		}
		if err != nil || is && !was {
			return c.ID, sure, err
		}
	}
	return head, sure, nil // se.yaml is not committed yet
}

// newest gives the commit of ids that has the others behind it: where a branch began, and what it merged since.
func newest(g sio.VersionControl, ids []string) (string, error) {
	best := ids[0]
	for _, id := range ids[1:] {
		more, err := g.Log(best + ".." + id)
		if err != nil {
			return "", err
		}
		less, err := g.Log(id + ".." + best)
		if err != nil {
			return "", err
		}
		if len(more) > len(less) {
			best = id
		}
	}
	return best, nil
}

// lineFile keeps the line on this machine until a push records it in the history: the commit at which SE first looked.
const lineFile = ".se/results/looks-from.txt"

// Line gives the commit from which the project looks again: what changed before it opens nothing. The oldest commit that
// names it holds, so nobody moves it with a new one. While none does, it is the commit at which SE first looked here.
func Line(x sio.IO) (id string, recorded bool, err error) {
	cs, _, err := x.VCS.Trailed("HEAD", state.LookLine)
	if err != nil {
		return "", false, err
	}
	if len(cs) > 0 {
		first := cs[len(cs)-1]
		if v := first.Trailers.Get(state.LookLine); v != state.Here {
			return v, true, nil
		}
		return first.ID, true, nil
	}
	if b, err := x.Files.Read(lineFile); err == nil {
		return strings.TrimSpace(string(b)), false, nil
	}
	head, err := x.VCS.Tip("HEAD")
	if err != nil {
		return "", false, err
	}
	return head, false, x.Files.Write(lineFile, []byte(head+"\n"), owner)
}

// settled gives the commit up to which nothing is open: the last push, or the line where that is newer. "" with no commit.
func settled(x sio.IO) (string, error) {
	if _, err := x.VCS.Tip("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return "", nil
	}
	line, _, err := Line(x) // first: it reads the whole history, which then tells where the work leaves the dev branch
	if err != nil {
		return "", err
	}
	base, _, err := lastPush(x.VCS)
	if err != nil || base == "" || line == base {
		return base, err
	}
	since, err := x.VCS.Log(base + "..HEAD")
	if slices.ContainsFunc(since, func(c sio.Commit) bool { return c.ID == line }) {
		base = line
	}
	return base, err
}

// had says whether the project was an SE project at the commit.
func had(g sio.VersionControl, rev string) (bool, error) {
	b, err := g.Show(rev, sio.ProjectFile)
	if errors.Is(err, sio.ErrNotFound) {
		return false, nil
	}
	return err == nil && sio.MarkOf(b) != sio.Foreign, err
}

// looks gives the open looks of the graph g. still says that no text of the graph is another one than before: then no
// change of a test or of code can open a look. Where nothing has a text, it asks Git only for the line, and that once.
func looks(t *checkRun, g *graph) (open []Look, still bool, err error) {
	x := t.x
	if !slices.ContainsFunc(g.nodes, Node.wants) {
		if _, err := x.Files.Read(lineFile); err != nil {
			if _, err := x.VCS.Tip("HEAD"); err != nil { // no commit yet
				return nil, false, nil
			}
			if _, _, err := Line(x); err != nil {
				return nil, false, err
			}
		}
		return nil, true, nil
	}
	base, err := settled(x)
	if err != nil || base == "" {
		return nil, false, err
	}
	h := &past{x: x, needs: t.needs, base: base, files: map[string][]Node{}, place: map[string]string{},
		versions: map[[2]string]string{}, holders: map[[2]string][]string{}, births: map[[3]string]int{}}
	if h.changed, err = x.VCS.Changed(base); err != nil {
		return nil, false, err
	}
	was, held := map[string]string{}, map[string]Node{} // the texts of the pages that changed, at the base
	for _, p := range h.changed {
		if path.Ext(p) != ".md" {
			continue
		}
		for _, n := range h.at(base, p) {
			if o, ok := held[n.ID]; !ok || n.beats(o) {
				held[n.ID], was[n.ID], h.place[n.ID] = n, n.Text, p
			}
		}
	}
	moved := map[int]bool{} // the nodes whose text changed since the base, or that came since
	still = true
	for i, n := range g.nodes {
		if !n.wants() {
			continue
		}
		other := h.ran(n)
		if slices.Contains(h.changed, n.Path) {
			text, ok := was[n.ID]
			other = other || !ok || plain(text) != plain(n.Text)
		}
		moved[i] = other && len(g.below[i]) > 0
		still = still && !other
	}
	h.agents, h.valued = sync.OnceValue(func() bool { return agentCloses(x) }), g.valued(moved)
	open, err = h.open(g, moved)
	for i, l := range open {
		open[i].Values = g.valuesOf(l.At.ID)
	}
	return open, still, err
}

// looksKey is the setting that says what the word of an agent does to a look: "prepares" keeps it open until the yes of the person,
// "closes" is enough. Only the value of the project counts. Where a value proposition changed, the word prepares, whatever it says.
const looksKey = "looks.agent"

// closesTrailer stands in a commit of se fits that an agent made while looksKey was "closes". An older word of an agent has none: it
// was given to a person who would read it, and still waits for them.
const closesTrailer = "SE-Fits-Closes"

func agentCloses(x sio.IO) bool {
	v, _ := state.Read(x, state.Schema{looksKey: "prepares"}, "").Get(looksKey)
	return v.Value == "closes"
}

// valued gives the IDs of what rests on a value proposition that moved, over every step of the chain.
func (g *graph) valued(moved map[int]bool) map[string]bool {
	out := map[string]bool{}
	var q []int
	for i, n := range g.nodes {
		if n.Kind == kindValue && moved[i] {
			q = append(q, i)
		}
	}
	for ; len(q) > 0; q = q[1:] {
		if id := g.nodes[q[0]].ID; !out[id] {
			out[id] = true
			for _, e := range g.below[q[0]] {
				q = append(q, e.to)
			}
		}
	}
	return out
}

// valuesOf gives the value propositions that the node is for, each with its text: those that it names, else those of the nearest
// step above it that names one.
func (g *graph) valuesOf(id string) (out []string) {
	at, ok := g.at[id]
	seen := map[int]bool{at: true}
	for level := []int{at}; ok && len(level) > 0 && len(out) == 0; {
		var next []int
		for _, i := range level {
			for _, e := range g.above[i] {
				if n := g.nodes[e.to]; seen[e.to] {
					continue
				} else if n.Kind == kindValue {
					out = append(out, n.ID+": "+strings.ReplaceAll(n.Text, "<br>", " "))
				} else {
					next = append(next, e.to)
				}
				seen[e.to] = true
			}
		}
		level = next
	}
	slices.Sort(out)
	return out
}

// wants says whether the node is a text that others can rest on, and no code or test.
func (n Node) wants() bool { return stage(n.Kind) < stage(kindCode) }

// open gives the open looks at what rests on the nodes that moved. A story and a use case say what a person wants in their own
// words, so a use case that still fits its changed story opens what rests on the use case. A requirement and a design are
// what the work rests on: when one still fits, nothing below it changes, and the ripple ends.
func (h *past) open(g *graph, moved map[int]bool) ([]Look, error) {
	var out []Look
	for on := range g.nodes {
		if !moved[on] {
			continue
		}
		itself, err := h.said(g.nodes[on], g.nodes[on], -1)
		if err != nil {
			return nil, err
		}
		if itself.what != "" && itself.prepared == "" { // the words changed, and not what they mean
			continue
		}
		var mine []Look
		done := map[int]bool{on: true}
		for q := []int{on}; len(q) > 0; q = q[1:] {
			ls, fit, err := h.step(g, on, q[0], done)
			if err != nil {
				return nil, err
			}
			mine, q = append(mine, ls...), append(q, fit...)
		}
		waits := func(l Look) bool { // something between the change and it is open
			return l.Via != "" && slices.ContainsFunc(g.above[g.at[l.At.ID]], func(e edge) bool {
				return slices.ContainsFunc(mine, func(m Look) bool { return m.At.ID == g.nodes[e.to].ID && (m.Prepared == "" || m.Issue != "") })
			})
		}
		for _, l := range mine {
			if l.Prepared == "" {
				l.Prepared = itself.prepared
			}
			if !waits(l) {
				out = append(out, l)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Look) int { return g.at[a.At.ID] - g.at[b.At.ID] })
	return out, nil
}

// step gives the open looks at what rests on the node from, for the change of on, and the stories and use cases that still
// fit it by somebody's word. What waits in an issue is not open, and it opens nothing before its text changes. A requirement can have tests of a part that did not change, so one test that follows is
// enough, and it stands for the code. When the tests only still fit, none checks what changed: then the code is open.
func (h *past) step(g *graph, on, from int, done map[int]bool) (open []Look, fit []int, err error) {
	var tests, code []Look
	tested, followed, kept := false, false, false
	for _, e := range g.below[from] {
		at := g.nodes[e.to]
		tested = tested || at.Kind == kindTest
		if done[e.to] {
			continue
		}
		done[e.to] = true
		to := g.nodes[on]
		if from == on {
			to = to.as(e)
		}
		was, said, err := h.fits(at, to)
		if err != nil {
			return nil, nil, err
		}
		l := Look{At: at, On: to, Was: was, Why: e.why}
		if from != on {
			l.Via = g.nodes[from].ID
		}
		if said.prepared != "" { // open until the person says yes; what comes after it opens now, so that it is prepared too
			l.Prepared, l.Issue = said.prepared, said.issue
			open = append(open, l)
			was = ""
		}
		switch {
		case said.what == inIssue:
		case at.Kind == kindTest && was == "":
			followed, kept = followed || said.what == "", kept || said.what == stillFits
		case at.Kind == kindTest:
			tests = append(tests, l)
		case at.Kind == kindCode && was != "":
			code = append(code, l)
		case was != "":
			open = append(open, l)
		case said.what == stillFits && stage(at.Kind) < stage(items.KindRequirement):
			fit = append(fit, e.to)
		}
	}
	switch {
	case followed:
	case len(tests) > 0: // the word about one test says nothing of the others
		open = append(open, tests...)
	case !tested || kept:
		open = append(open, code...)
	}
	return open, fit, nil
}

// ran says whether a kept run of se test saw the node with another text: the change of a text that is not committed yet.
func (h *past) ran(on Node) bool {
	return slices.ContainsFunc(h.runs(), func(s Seen) bool {
		was, ok := s.Texts[on.ID]
		return ok && plain(was) != plain(on.Text)
	})
}

// runs gives the kept runs of se test, read once.
func (h *past) runs() []Seen {
	if h.seen == nil {
		got, _ := api.Call(h.x, "E7.seen", nil) // none: Git alone tells
		h.seen, _ = got.([]Seen)
		if h.seen == nil {
			h.seen = []Seen{}
		}
	}
	return h.seen
}

// at gives the nodes of the file p at the commit rev.
func (h *past) at(rev, p string) []Node {
	k := rev + ":" + p
	ns, ok := h.files[k]
	if !ok {
		if b, err := h.x.VCS.Show(rev, p); err == nil {
			ns = nodesOf(p, b, h.needs())
		}
		h.files[k] = ns
	}
	return ns
}

// then gives the node n as it was at the commit rev: on its file of today, or on another that changed since the base.
// exact reads its file of today at rev itself, for a commit that two lines of work can disagree on.
func (h *past) then(rev string, n Node, exact bool) (Node, bool) {
	for i, p := range h.places(n) {
		rev := rev
		if !exact || i > 0 {
			rev = h.version(rev, p)
		}
		for _, o := range h.at(rev, p) {
			if o.ID == n.ID || n.Kind == kindTest && o.Kind == kindTest && o.Name == n.Name || n.Kind == kindCode && o.Kind == kindCode && o.Hash == n.Hash {
				return o, true
			}
		}
	}
	return Node{}, false
}

// version gives the commit that made the file p what it is at rev, so that one version of a file is read once.
func (h *past) version(rev, p string) string {
	k := [2]string{rev, p}
	v, ok := h.versions[k]
	if !ok {
		v = h.lastChange(rev, p)
		h.versions[k] = v
	}
	return v
}

func (h *past) lastChange(rev, p string) string {
	i := slices.IndexFunc(h.log, func(c sio.Commit) bool { return c.ID == rev })
	if i < 0 {
		return rev
	}
	for _, c := range h.log[i:] {
		if slices.Contains(c.Files, p) {
			return c.ID
		}
	}
	return h.base
}

// places gives the files that can hold the node n at a commit since the base, its file of today first.
func (h *past) places(n Node) []string {
	k, more := [2]string{n.Path, n.ID}, []string{h.place[n.ID]}
	if n.Kind == kindTest || n.Kind == kindCode {
		k[1], more = "", h.changed // the same for all of its file
	}
	if ps, ok := h.holders[k]; ok {
		return ps
	}
	ps := []string{n.Path}
	for _, p := range more {
		if p != "" && p != n.Path && path.Ext(p) == path.Ext(n.Path) && IsTest(p) == IsTest(n.Path) {
			ps = append(ps, p)
		}
	}
	h.holders[k] = ps
	return ps
}

// commits gives the commits since the base, the newest first, read once.
func (h *past) commits() ([]sio.Commit, error) {
	if !h.logRead {
		var err error
		if h.log, err = h.x.VCS.Log(h.base + "..HEAD"); err != nil {
			return nil, err
		}
		h.logRead = true
	}
	return h.log, nil
}

// lookWord is what somebody said of a node and the changed text that it rests on; "" for nothing.
type lookWord string

const (
	stillFits lookWord = "fits"
	inIssue   lookWord = "issue"
)

// lookSaid is what somebody said about a place and a changed text. prepared is empty for the word of the person; for the one of an
// agent it is that word with its reason.
type lookSaid struct {
	what            lookWord
	prepared, issue string
	closes          bool // the agent gave its word while the project let it close a look
}

// fits says whether the node at was last changed for the text that on has now: was is "" when it was, or when somebody said
// that it still fits or waits in an issue; else the text that it was written for, also while an agent only prepared the word.
func (h *past) fits(at, on Node) (was string, said lookSaid, err error) {
	log, err := h.commits()
	if err != nil {
		return "", lookSaid{}, err
	}
	born := h.born(at, log)
	if born >= 0 {
		rev := h.base
		if born < len(log) {
			rev = log[born].ID
		}
		if old, ok := h.then(rev, on, true); ok && plain(old.as(edge{part: on.part}).says()) != plain(on.says()) {
			was = old.as(edge{part: on.part}).says()
		}
	}
	if was == "" && at.Kind == kindTest {
		if was = h.tested(at, on); was != "" {
			born = len(log)
		}
	}
	if was == "" {
		return "", lookSaid{}, nil
	}
	if said, err = h.said(at, on, born); said.what != "" && said.prepared == "" {
		was = ""
	}
	return was, said, err
}

// said gives the newest word about at and the text that on has now, in the first n commits of the log: a word from before
// the last change of at is about another form of it. n under 0 stands for every commit. The word of the person counts before the
// one of an agent, whichever is newer.
func (h *past) said(at, on Node, n int) (lookSaid, error) {
	log, err := h.commits()
	if err != nil {
		return lookSaid{}, err
	}
	if n >= 0 {
		log = log[:n]
	}
	want := fitsValue(at.ID, on)
	var agents lookSaid
	for _, c := range log {
		for _, t := range c.Trailers {
			w := lookSaid{}
			if t.Key == FitsTrailer && t.Value == want {
				w.what = stillFits
			} else if issue, ok := strings.CutPrefix(t.Value, want+" "); ok && t.Key == IssueTrailer {
				w.what, w.issue = inIssue, issue
			}
			if w.what == "" {
				continue
			}
			if c.Trailers.Get(SaidBy) != "agent" {
				return w, nil
			}
			if agents.what == "" {
				w.prepared, w.closes = reasonIn(c.Message, at), c.Trailers.Get(closesTrailer) == "yes"
				agents = w
			}
		}
	}
	if agents.closes && !h.valued[at.ID] && h.agents() {
		agents.prepared, agents.issue = "", "" // its word is enough here
	}
	return agents, nil
}

// reasonIn gives what the message of a commit of se fits says of the place at: its line, or for a commit of an older SE the
// place and then the reason.
func reasonIn(message string, at Node) string {
	what, rest, _ := strings.Cut(message, "\n")
	for l := range strings.Lines(rest) {
		if row, ok := strings.CutPrefix(strings.TrimSpace(l), rowMark); ok && (strings.HasPrefix(row, at.ID+" ") || at.Name != "" && strings.HasPrefix(row, at.Name+" ")) {
			return row
		}
	}
	why, _, _ := strings.Cut(strings.TrimSpace(rest), "\n")
	return strings.TrimSuffix(what+": "+strings.TrimPrefix(why, rowMark), ": ")
}

// fitsValue is the value of FitsTrailer for the node with the ID at, and the text that on has now.
func fitsValue(at string, on Node) string { return at + " " + on.ID + " " + textHash(on.says()) }

// born gives the place in log of the commit that gave the node its present form: len(log) is the base, and -1 stands for a
// form that is not committed. Only a commit that names a file of the node can be it, so the others are not read. The
// newest of these can be of a side branch that has another form: the search begins at the first with this one. It is the same
// for each text that the node rests on, so it is looked for once.
func (h *past) born(n Node, log []sio.Commit) int {
	k := [3]string{n.ID, n.Path, n.Hash}
	i, ok := h.births[k]
	if !ok {
		i = h.birth(n, log)
		h.births[k] = i
	}
	return i
}

func (h *past) birth(n Node, log []sio.Commit) int {
	head := h.base
	if len(log) > 0 {
		head = log[0].ID
	}
	if now, ok := h.then(head, n, true); !ok || now.Hash != n.Hash {
		return -1
	}
	ps, born := h.places(n), -1
	for i := 0; i <= len(log); i++ {
		rev := h.base
		if i < len(log) {
			if rev = log[i].ID; !slices.ContainsFunc(log[i].Files, func(p string) bool { return slices.Contains(ps, p) }) {
				continue
			}
		}
		if old, ok := h.then(rev, n, false); ok && old.Hash == n.Hash {
			born = i
		} else if born >= 0 {
			break
		}
	}
	return max(born, 0)
}

// tested gives the text of on that the kept runs of se test saw first with the test in its present form, when it is not
// the text now. They tell the order of two changes that are not committed.
func (h *past) tested(at, on Node) string {
	was := ""
	for _, s := range h.runs() {
		sum, ok := s.Tests[at.ID]
		if ok && sum != at.Hash {
			break
		}
		if text, ok2 := s.Texts[on.ID]; ok && ok2 {
			was = on.facetsOf(text)
		}
	}
	if plain(was) == plain(on.says()) {
		return ""
	}
	return was
}

// apart gives the words in which two texts differ, each with the few words around it.
func apart(was, now string) (string, string) {
	split := func(s string) []string { return strings.Fields(strings.ReplaceAll(s, "<br>", " ")) }
	a, b := split(was), split(now)
	i := 0
	for i < len(a) && i < len(b) && plain(a[i]) == plain(b[i]) {
		i++
	}
	j := 0
	for j < len(a)-i && j < len(b)-i && plain(a[len(a)-1-j]) == plain(b[len(b)-1-j]) {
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

// quoted gives the ID as a person types it in a shell.
func quoted(id string) string {
	if !strings.ContainsAny(id, " '\"$`") {
		return id
	}
	return "'" + strings.ReplaceAll(id, "'", `'\''`) + "'"
}

// finding is the open finding of the look.
func (l Look) finding() Finding {
	was, now := apart(l.Was, l.On.says())
	name := l.At.ID
	if l.At.Kind == kindTest {
		name = l.At.Name
	}
	why := "serves"
	if l.Why != "serves" {
		why = l.Why
	}
	on := l.On.name()
	if l.Via != "" {
		on = l.Via + ", which rests on " + on
	}
	if l.Prepared != "" {
		return Finding{Rule: lookRule, Path: l.At.Path, Line: l.At.Line, Severity: "info",
			Cause:  fmt.Sprintf("%s waits for the yes of the person: %s %s, whose text changed from %q to %q; the agent says: %s", name, why, on, was, now, l.Prepared),
			Remedy: "the person says yes with " + yesUsage(l.At.ID) + ", or with the bless of the work; or change " + name}
	}
	return Finding{Rule: lookRule, Path: l.At.Path, Line: l.At.Line, Severity: levels()[lookRule],
		Cause:  fmt.Sprintf("look again at %s: it %s %s, whose text changed from %q to %q", name, why, on, was, now),
		Remedy: fmt.Sprintf(`change %s, or say that it still fits: se fits %s --why "<reason>"`, name, quoted(l.At.ID))}
}

// Trace is `se trace <id>`: what the item, the code file or the test rests on, and what hangs on it, over every step of
// the chain. A question before a change. The change itself opens the looks (Looks).
func Trace(x sio.IO, args []string) cli.Answer {
	if len(args) != 1 {
		return cli.Refuse(errid.CliUsage, "name one item, code file or test", "se trace <id>")
	}
	t := newRun(x)
	g := t.graph()
	if t.broken != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot read the trace ("+t.broken.Error()+")", "se trace "+args[0])
	}
	if g.inBacklog(args[0]) {
		says := args[0] + " is in the backlog, and out of the trace"
		if with := g.hangs[args[0]]; len(with) > 0 {
			says += "; with it: " + strings.Join(with, ", ")
		}
		return cli.Result(says)
	}
	i, part, near := g.named(args[0])
	if i < 0 {
		if len(near) == 0 {
			return cli.Refuse(errid.ChecksTraceUnknown, "nothing has the ID "+args[0], fmt.Sprintf("give the item its ID: a line of its own (- %[1]s: <text>), or the front matter of a Markdown file (id: %[1]s)", args[0]))
		}
		return cli.Refuse(errid.ChecksTraceUnknown, "nothing has the ID "+args[0], "se trace "+strings.Join(near, " or se trace "))
	}
	if n := g.nodes[i]; part != "" {
		if _, ok := n.facet(part); !ok {
			return cli.Refuse(errid.ChecksTraceUnknown, n.ID+" has no facet "+part, "se trace "+n.ID)
		}
	}
	return cli.Result(g.told(i, part))
}

// named gives the node that a person means: by its ID, by its path, or by the name of a test, and the letter of the facet
// where the ID is one (F31.a). near are the IDs that are close when there is none.
func (g *graph) named(id string) (i int, part string, near []string) {
	if i, part, ok := g.find(id); ok {
		return i, part, nil
	}
	var all, tests []string
	for _, n := range g.nodes {
		all = append(all, n.ID)
		if n.Kind == kindTest && (n.Name == id || strings.HasSuffix(n.Name, "::"+id) || n.Path == id) {
			tests = append(tests, n.ID)
		}
	}
	if len(tests) == 1 {
		return g.at[tests[0]], "", nil
	}
	if len(tests) > 1 {
		return -1, "", tests[:min(len(tests), 3)]
	}
	return -1, "", cli.Closest(id, all)
}

// told is the answer about the node i, or about its facet part: what names another facet of it does not hang on this one, and
// what only another facet names is nothing that this one rests on.
func (g *graph) told(i int, part string) string {
	n := g.nodes[i]
	head := n.label()
	if n.ID == n.Path || n.Kind == kindTest {
		head += " (" + kindName(n.Kind) + ")"
	} else {
		head = strings.Replace(head, "("+n.Path, "("+kindName(n.Kind)+", "+n.Path, 1)
	}
	above, below := g.above, g.below
	if part != "" {
		head = n.ID + "." + part + " of " + head
		below = slices.Clone(below)
		below[i] = slices.DeleteFunc(slices.Clone(below[i]), func(e edge) bool { return e.part != "" && !strings.Contains(e.part, part) })
		if f, _ := n.facet(part); len(n.Facets) > 0 {
			above = slices.Clone(above)
			above[i] = slices.DeleteFunc(slices.Clone(above[i]), func(e edge) bool {
				return e.why == "serves" && !slices.ContainsFunc(f.On, func(id string) bool { to, _, ok := g.find(id); return ok && to == e.to })
			})
		}
	}
	lines := []string{head}
	up := g.reach(i, above)
	slices.Reverse(up)
	if len(up) == 0 {
		lines = append(lines, "rests on: nothing")
	} else {
		slices.SortStableFunc(up, func(a, b int) int { return stage(g.nodes[b].Kind) - stage(g.nodes[a].Kind) })
		slices.SortStableFunc(up, func(a, b int) int {
			if d := stage(g.nodes[b].Kind) - stage(g.nodes[a].Kind); d != 0 {
				return d
			}
			return a - b
		})
		lines = append(lines, fmt.Sprintf("rests on %d, the nearest first:", len(up)))
		in := append(slices.Clone(up), i)
		for _, u := range up {
			lines = append(lines, g.row(u)+": "+g.because(g.below[u], in, u, true))
		}
	}
	down := g.reach(i, below)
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
		kind := g.nodes[down[0]].Kind
		n := slices.IndexFunc(down, func(d int) bool { return stage(g.nodes[d].Kind) != stage(kind) })
		if n < 0 {
			n = len(down)
		}
		for k, d := range down[:n] {
			if k == shownRows && n > shownRows+1 {
				lines = append(lines, fmt.Sprintf("  %-11s %d more: %s", kindName(kind), n-k, g.shorts(down[k:n])))
				break
			}
			lines = append(lines, g.row(d)+": "+g.because(g.above[d], in, d, false))
		}
		down = down[n:]
	}
	switch alone := g.alone(i, in[:len(in)-1]); {
	case part != "": // the other facets stay
	case len(alone) == len(in)-1:
		lines = append(lines, "without "+g.short(i)+" nothing needs them")
	case len(alone) > 0:
		lines = append(lines, "without "+g.short(i)+" nothing needs: "+g.shorts(alone))
	}
	return strings.Join(lines, "\n")
}

// row is the start of the line of a node: its kind and its label.
func (g *graph) row(i int) string {
	return fmt.Sprintf("  %-11s %s", kindName(g.nodes[i].Kind), g.nodes[i].label())
}

// shownRows is the number of nodes of one step of the work that se trace tells with their reason; it names the others.
const shownRows = 8

// shorts names the nodes, the first 30 of them.
func (g *graph) shorts(is []int) string {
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
func (g *graph) short(i int) string {
	if n := g.nodes[i]; n.Kind == kindTest {
		return n.Name
	}
	return g.nodes[i].ID
}

// because gives the reason of the links es of a line, of those that stay among the nodes in: "serves R1, R2", or from the
// other side "R1, R2 serve it".
func (g *graph) because(es []edge, in []int, _ int, other bool) string {
	by := map[string][]string{}
	var whys []string
	for _, e := range es {
		if !slices.Contains(in, e.to) {
			continue
		}
		if by[e.why] == nil {
			whys = append(whys, e.why)
		}
		name := g.short(e.to)
		if !other {
			name = g.nodes[e.to].as(e).name()
		}
		by[e.why] = append(by[e.why], name)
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

// fitsUsage is how se fits is typed: a reason for each place that fits, and an issue for each place that does not.
const fitsUsage = `se fits <id> --why "<reason>" [<id> --why "<reason>"]... or se fits <id> --issue <number>; the person: se fits --yes [<id>...]`

// fitsPart is one part of se fits: the places that it names, and the reason or the issue that stands for them.
type fitsPart struct {
	names      []string
	why, issue string
}

// fitsArgs reads the places of se fits, each with the --why or the --issue that comes after it.
func fitsArgs(args []string) (parts []fitsPart, no *cli.Answer) {
	refuse := func(id errid.ID, cause, remedy string) ([]fitsPart, *cli.Answer) {
		a := cli.Refuse(id, cause, remedy)
		return nil, &a
	}
	var p fitsPart
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			p.names = append(p.names, strings.TrimSuffix(a, ","))
			continue
		}
		if a != "--why" && a != "--issue" {
			return refuse(errid.CliUsage, "unknown option "+a, fitsUsage)
		}
		if len(p.names) == 0 {
			return refuse(errid.CliUsage, "no place stands before "+a, fitsUsage)
		}
		value := ""
		if i++; i < len(args) {
			value = strings.Join(strings.Fields(args[i]), " ")
		}
		if a == "--why" {
			if value == "" {
				return refuse(errid.ChecksFitsNoReason, "no reason for "+strings.Join(p.names, ", "), fitsUsage)
			}
			p.why = value
		} else {
			n, err := strconv.Atoi(strings.TrimPrefix(value, "#"))
			if err != nil || n < 1 {
				return refuse(errid.CliUsage, fmt.Sprintf("%q is no number of an issue", value), "se fits "+quoted(p.names[0])+" --issue <number>")
			}
			p.issue = itoa(n)
		}
		parts, p = append(parts, p), fitsPart{}
	}
	if len(p.names) > 0 {
		return refuse(errid.ChecksFitsNoReason, "no reason for "+strings.Join(p.names, ", "),
			"se fits "+quoted(p.names[0])+` --why "<reason>": why it still fits the text that changed`)
	}
	if len(parts) == 0 {
		return refuse(errid.CliUsage, "se fits names nothing", fitsUsage)
	}
	return parts, nil
}

// eachPlace is the command that gives each of the places its own reason.
func eachPlace(ids []string) string {
	out := "se fits"
	for i, id := range ids {
		if i == shownRows {
			return out + " ..."
		}
		out += " " + quoted(id) + ` --why "<reason>"`
	}
	return out
}

// Fits is `se fits <id> --why <reason>`: the word that a named item, code file or test still fits the changed text that it
// rests on. `--issue <number>` says that it does not, and that its new text waits in the issue. It closes the looks with one
// commit that has no file. An agent gives each place a reason of its own, and its word only prepares the answer: the look stays
// open until the person says yes (sayYes). A person can give one for several, and can name the
// changed item itself: its words changed, and not what they mean, so nothing that rests on it is open.
func Fits(x sio.IO, args []string) cli.Answer {
	if slices.Contains(args, yesOption) && state.Mode(x) == "SE" {
		return sayYes(x, slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == yesOption }))
	}
	parts, no := fitsArgs(args)
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE keeps no trace here", "")
	}
	if no != nil {
		return *no
	}
	open, err := Looks(x)
	if err != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot read the open looks ("+err.Error()+")", fitsUsage)
	}
	by := x.Harness.Caller(x.Env).Said()
	var tr sio.Trailers
	var said, rows []string
	for _, p := range parts {
		if by == "agent" && p.why != "" && len(p.names) > 1 {
			return cli.Refuse(errid.ChecksFitsNoReason, fmt.Sprintf("one reason for %d places: %s", len(p.names), strings.Join(p.names, ", ")),
				"read each place and give each its own reason: "+eachPlace(p.names))
		}
		for _, n := range p.names {
			what, ts, no := p.close(n, open, by)
			if no != nil {
				return *no
			}
			for _, t := range ts {
				if !slices.Contains(tr, t) {
					tr = append(tr, t)
				}
			}
			said = append(said, what)
			if p.why != "" {
				what += ": " + p.why
			}
			rows = append(rows, rowMark+what)
		}
	}
	tr = append(tr, sio.Trailer{Key: SaidBy, Value: by})
	closes := by == "agent" && agentCloses(x)
	if closes {
		tr = append(tr, sio.Trailer{Key: closesTrailer, Value: "yes"})
	}
	what := strings.Join(said, ", ")
	head := what
	if len(said) > 2 {
		head = fmt.Sprintf("%d places looked at", len(said))
	}
	if _, err := x.VCS.CommitEmpty(head+"\n\n"+strings.Join(rows, "\n"), tr); err != nil {
		return cli.Fail(errid.VcGit, "cannot commit it ("+err.Error()+")", fitsUsage)
	}
	g, left, err := looksIn(x)
	if err == nil {
		err = publishTrace(x, g, left) // the status counts them: a commit with no file wakes nobody
	}
	if err != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot read the open looks ("+err.Error()+")", "se check --trace")
	}
	if by == "agent" && !closes {
		return cli.Result(what + ": prepared for the person; " + openLine(left)).Report(lookFindings(left, slices.Concat(open, left))...)
	}
	return cli.Result(what + ": " + looksOf(closedOf(open, left)) + " closed; " + openLine(left)).Report(lookFindings(left, slices.Concat(open, left))...)
}

// closedOf gives how many looks of open are not in left.
func closedOf(open, left []Look) int {
	return len(slices.DeleteFunc(slices.Clone(open), func(o Look) bool {
		return slices.ContainsFunc(left, func(l Look) bool { return l.At.ID == o.At.ID && l.On.ID == o.On.ID })
	}))
}

// yesOption is the option of se fits with which the person takes what an agent prepared.
const yesOption = "--yes"

// yesUsage is the command of the person for the place.
func yesUsage(id string) string { return "se fits " + yesOption + " " + quoted(id) }

// sayYes is `se fits --yes [<id>...]`: the person takes the answers that an agent prepared, of the named places or of all. Each
// keeps the reason of the agent. No agent can say it.
func sayYes(x sio.IO, names []string) cli.Answer {
	if by := x.Harness.Caller(x.Env).Said(); by == "agent" {
		return cli.Refuse(errid.ProcessPersonOnly, "only the person says yes to a prepared look", "the person runs se fits "+yesOption+" in a terminal of their own; se check --trace lists what waits")
	}
	open, err := Looks(x)
	if err != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot read the open looks ("+err.Error()+")", fitsUsage)
	}
	var tr sio.Trailers
	var rows, met []string
	for _, l := range preparedOf(open) {
		i := slices.IndexFunc(names, func(n string) bool { return n == l.At.ID || n == l.At.Name })
		if i < 0 && len(names) > 0 {
			continue
		}
		if i >= 0 {
			met = append(met, names[i])
		}
		t := sio.Trailer{Key: FitsTrailer, Value: fitsValue(l.At.ID, l.On)}
		if l.Issue != "" {
			t = sio.Trailer{Key: IssueTrailer, Value: t.Value + " " + l.Issue}
		}
		if !slices.Contains(tr, t) {
			tr, rows = append(tr, t), append(rows, rowMark+l.Prepared)
		}
	}
	for _, n := range names {
		if !slices.Contains(met, n) {
			return cli.Refuse(errid.ChecksFitsNothingOpen, "nothing is prepared for "+n, "se check --trace names what waits for your yes")
		}
	}
	if len(tr) == 0 {
		return cli.Refuse(errid.ChecksFitsNothingOpen, "nothing waits for your yes", "se check --trace names the open looks")
	}
	head := "the person says yes to " + looksOf(len(tr))
	if _, err := x.VCS.CommitEmpty(head+"\n\n"+strings.Join(slices.Compact(rows), "\n"), append(tr, sio.Trailer{Key: SaidBy, Value: "person"})); err != nil {
		return cli.Fail(errid.VcGit, "cannot commit it ("+err.Error()+")", "se fits "+yesOption+" again")
	}
	g, left, err := looksIn(x)
	if err == nil {
		err = publishTrace(x, g, left)
	}
	if err != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot read the open looks ("+err.Error()+")", "se check --trace")
	}
	return cli.Result(head + ": " + looksOf(closedOf(open, left)) + " closed; " + openLine(left)).Report(lookFindings(left, slices.Concat(open, left))...)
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
	switch n := len(preparedOf(ls)); n {
	case 0:
		return ""
	case 1:
		return "1 look waits for the yes of the person"
	default:
		return fmt.Sprintf("%d looks wait for the yes of the person", n)
	}
}

// close gives what the part says of the place n, and the trailers that close the open looks at it.
func (p fitsPart) close(n string, open []Look, by string) (what string, tr sio.Trailers, no *cli.Answer) {
	var on, below []string
	itself := false
	for _, l := range open {
		at := l.At.ID
		switch n {
		case l.At.ID, l.At.Name:
		case l.On.ID: // the changed item itself, whole
			if below = append(below, l.At.ID); by == "agent" || p.issue != "" {
				continue
			}
			at, itself, l.On.part = n, true, ""
		default:
			continue
		}
		t := sio.Trailer{Key: FitsTrailer, Value: fitsValue(at, l.On)}
		if p.issue != "" {
			t = sio.Trailer{Key: IssueTrailer, Value: t.Value + " " + p.issue}
		}
		if !slices.Contains(tr, t) {
			tr, on = append(tr, t), append(on, l.On.name())
		}
	}
	switch {
	case len(on) == 0 && len(below) > 0:
		a := cli.Refuse(errid.ChecksFitsNoReason, n+" is the text that changed: name each place that rests on it", eachPlace(below))
		if p.issue != "" {
			a = cli.Refuse(errid.ChecksFitsNoReason, n+" is the text that changed: name the place that does not fit it", "se fits "+quoted(below[0])+" --issue "+p.issue)
		}
		return "", nil, &a
	case len(on) == 0:
		a := cli.Refuse(errid.ChecksFitsNothingOpen, n+" has no open look", "se check --trace names the open ones")
		return "", nil, &a
	case p.issue != "":
		return n + " does not fit " + strings.Join(on, ", ") + ", see issue #" + p.issue, tr, nil
	case itself:
		return n + " means what it did", tr, nil
	}
	return n + " still fits " + strings.Join(on, ", "), tr, nil
}

// rowMark begins the line of one place in the message of the commit.
const rowMark = "- "

func looksOf(n int) string {
	if n == 1 {
		return "1 look"
	}
	return fmt.Sprintf("%d looks", n)
}

// preparedLines gives the looks that wait for the yes of the person: how many, and what the agent says of each, with its reason or
// its issue. No line for none.
func preparedLines(ls []Look) (head string, rows []string) {
	for _, l := range preparedOf(ls) {
		if !slices.Contains(rows, l.Prepared) {
			rows = append(rows, l.Prepared)
		}
	}
	return waitLine(ls), rows
}

// AgentFits gives the looks that an agent closed since the last push. An agent's word is kept as its own, for the person to
// walk over: head says how many, and names each place that does not fit with its issue.
// rows has a line for each place with its reason or its issue. Both empty for none.
func AgentFits(x sio.IO) (head string, rows []string, err error) {
	base, err := settled(x)
	if err != nil || base == "" {
		return "", nil, err
	}
	log, err := x.VCS.Log(base + "..HEAD")
	if err != nil {
		return "", nil, err
	}
	n := 0
	var misfits []string
	for _, c := range slices.Backward(log) {
		if c.Trailers.Get(SaidBy) != "agent" || c.Trailers.Get(closesTrailer) != "yes" {
			continue
		}
		for _, t := range c.Trailers {
			if t.Key == FitsTrailer || t.Key == IssueTrailer {
				n++
			}
		}
		what, rest, _ := strings.Cut(c.Message, "\n")
		was := len(rows)
		for l := range strings.Lines(rest) {
			if row, ok := strings.CutPrefix(strings.TrimSpace(l), rowMark); ok {
				rows = append(rows, row)
			}
		}
		if len(rows) == was { // a commit of an older SE: the place, then the reason
			why, _, _ := strings.Cut(strings.TrimSpace(rest), "\n")
			rows = append(rows, what+": "+why)
		}
		for _, row := range rows[was:] {
			if strings.Contains(row, " does not fit ") {
				misfits = append(misfits, row)
			}
		}
	}
	switch {
	case n == 0:
		return "", nil, nil
	case n == 1:
		head = "1 look by an agent, with its reason"
	default:
		head = looksOf(n) + " by an agent, each with its reason"
	}
	if len(misfits) > 0 {
		head += "; for the person: " + strings.Join(misfits, "; ")
	}
	return head, rows, nil
}

// openLine says how many looks are open, and names the next one.
func openLine(all []Look) string {
	ls, waits := todo(all), waitLine(all)
	if waits != "" {
		waits = "; " + waits
	}
	if len(ls) == 0 {
		return "nothing is open" + waits
	}
	f := ls[0].finding()
	return fmt.Sprintf("%d open, next: %s; remedy: %s", len(ls), f.Cause, f.Remedy) + waits
}

// lookFindings closes the rule on each file of was, and opens a finding for each look of now.
func lookFindings(now, was []Look) []Finding {
	var out []Finding
	for _, l := range was {
		if !slices.ContainsFunc(out, func(f Finding) bool { return f.Path == l.At.Path }) {
			out = append(out, api.Closed(lookRule, l.At.Path))
		}
	}
	return append(out, lookFound(now)...)
}

// lookFound gives the finding of each look.
func lookFound(ls []Look) []Finding {
	out := []Finding{}
	for _, l := range ls {
		out = append(out, l.finding())
	}
	return out
}
