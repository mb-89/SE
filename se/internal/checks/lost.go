package checks

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
)

// A join can lose work without a word: both sides build, the conflict is solved by hand, and an item, a test or a rule of one
// side is not there any more. The tests go with it, so nothing is red. This rule asks Git what the hand took out of each join.

// A deletion loses more than its lines. The second half of this file says from the trace what it was for (LostByDeletion).

// LostRule is the rule of a join that lost something, and GoneRule that of a deletion that somebody still counts on.
const (
	LostRule = string(errid.JoinLost)
	GoneRule = string(errid.TraceLost)
)

// Span are the commits of a push: those of To that From lacks. New leaves out what a branch of the remote has already: the push
// that brought it there compared it.
type Span struct {
	Remote, From, To string
	New              bool
}

// LostInJoins gives what the joins of the span lost. A join says that a loss is on purpose when its message, or that of a later commit
// of the span, has the name of the thing. In a shallow clone it brings the missing commits from the remote ("" for none); left is the
// number of the joins for which it could not, and which are not compared.
func LostInJoins(x sio.IO, s Span) (found []Finding, left int, err error) {
	but := ""
	if s.New {
		but = s.Remote
	}
	var joins []sio.Join
	err = sio.Deepened(x.VCS, s.Remote, func() (cut []string, err error) { // with no way to the remote, the joins that are whole here are compared
		joins, err = x.VCS.Joins(s.From, s.To, but, thingAt)
		for _, j := range joins {
			cut = append(cut, j.Cut...)
		}
		slices.Sort(cut)
		return slices.Compact(cut), err
	})
	if err != nil {
		return nil, 0, err
	}
	for _, j := range joins {
		if len(j.Cut) > 0 {
			left++
		}
		if len(j.Lost) == 0 {
			continue
		}
		cs, err := x.VCS.Log(j.ID + ".." + s.To) // not the commits before: the one that added the thing names it too
		if err != nil {
			return nil, 0, err
		}
		said := j.Message
		for _, c := range cs {
			said += "\n" + c.Message
		}
		for _, l := range j.Lost {
			_, name, _ := strings.Cut(l.Name, " ")
			item, _, _ := strings.Cut(name, ".")
			whole := strings.HasPrefix(l.Name, "facet ") && slices.ContainsFunc(j.Lost, func(o sio.Loss) bool { return o.Name == "item "+item })
			if whole || names(said, name) { // an item that went took its facets with it
				continue
			}
			title, _, _ := strings.Cut(j.Message, "\n")
			found = append(found, Finding{Rule: LostRule, Path: l.Path, Severity: "error",
				Cause:  fmt.Sprintf("the join %.7s (%s) lost the %s, which its parent %.7s has", j.ID, title, l.Name, l.Parent),
				Remedy: fmt.Sprintf("bring it back from %.7s; or say why it goes, with its name, in the message of a commit", l.Parent)})
		}
	}
	return InForce(x, found), left, nil
}

// Lost gives all that a push loses: what its joins lost (LostInJoins, with left), and what it deletes (LostByDeletion). What a branch of
// work deletes is told and stops nothing: it stops where the work goes to everybody.
func Lost(x sio.IO, s Span) (found []Finding, left int, err error) {
	if found, left, err = LostInJoins(x, s); err != nil {
		return nil, 0, err
	}
	base, err := x.VCS.Meet(s.From, s.To) // what the remote got since is nothing that this push deletes
	if errors.Is(err, sio.ErrNotFound) {  // a shallow clone, or two histories
		return append(found, Finding{Rule: GoneRule, Severity: "info", Cause: "not compared what this push deletes: this clone lacks the commit where the work began",
			Remedy: "git fetch --unshallow " + cmp.Or(s.Remote, "<remote>") + ", then push again"}), left, nil
	}
	if err != nil {
		return nil, 0, err
	}
	gone, err := LostByDeletion(x, base, s.To)
	if err != nil {
		return nil, 0, err
	}
	for i := range gone {
		if s.New && gone[i].Severity == "error" {
			gone[i].Severity = "warning"
		}
	}
	return append(found, gone...), left, nil
}

// LostSincePush gives a line for each thing that the work since the last push took away (LostByDeletion), committed or not.
func LostSincePush(x sio.IO) (lines []string, err error) {
	base, _, err := lastPush(x)
	if err != nil {
		return nil, err
	}
	fs, err := LostByDeletion(x, base, "")
	for _, f := range fs {
		lines = append(lines, "  "+f.Cause)
	}
	return lines, err
}

// NotCompared says how many joins a push did not compare, and what helps.
func NotCompared(left int, remote string) (cause, remedy string) {
	joins := "1 join"
	if left > 1 {
		joins = fmt.Sprintf("%d joins", left)
	}
	return joins + " of this push not compared with what they join: this clone lacks the commits before", "git fetch --unshallow " + cmp.Or(remote, "<remote>") + ", then push again"
}

var (
	itemAt  = regexp.MustCompile(`^(?:- )?(id|letter): ["']?([\w.-]+)["']?(?:\s|$)`) // an ID has no slash; the case of a contract, which SE writes, has one
	entryAt = regexp.MustCompile(`(?:^|[\s{])(name|key|topic): ["']?([^,"'}#]+)`)
)

// thingAt gives the thing that a line of the file p defines (sio.Names): a test, an item, a facet of it, a case, or an entry of a module
// manifest.
func thingAt(p, line string) (name, words string) {
	switch {
	case items.Planted(p):
	case path.Base(p) == manifestName:
		if m := entryAt.FindStringSubmatch(line); m != nil {
			n := strings.TrimSpace(m[2])
			return map[string]string{"name": "entry ", "key": "setting ", "topic": "help entry "}[m[1]] + n, n
		}
	case IsTest(p):
		if at := testAt(p); at != nil {
			if m := at.FindStringSubmatch(line); m != nil {
				n := strings.Join(m[2:], "")
				return "test " + n, n
			}
		}
	case path.Ext(p) == ".md" || holdsCases(p):
		m := itemAt.FindStringSubmatch(strings.TrimSpace(line))
		switch {
		case m == nil:
		case m[1] == "letter":
			return "facet " + strings.TrimSuffix(path.Base(p), ".md") + "." + m[2], "letter:"
		case holdsCases(p):
			return "case " + m[2], m[2]
		default:
			return "item " + m[2], m[2]
		}
	}
	return "", ""
}

// names says whether the text names the thing as a word of its own.
func names(text, name string) bool {
	const word = `[A-Za-z0-9_]`
	for _, m := range regexp.MustCompile(regexp.QuoteMeta(name)).FindAllStringIndex(text, -1) {
		before, after := text[:m[0]], text[m[1]:]
		if !regexp.MustCompile(word+`$`).MatchString(before) && !regexp.MustCompile(`^`+word+`|^\.[a-z0-9]`).MatchString(after) {
			return true
		}
	}
	return false
}

// side is the project at one end of a change: its trace, and the parts of its plan.
type side struct {
	t     *checkRun
	names []string // its files
	g     *graph
	parts []part
	says  map[string]manifest // the manifest of each module, by its path
}

// part is a package of the plan (planFile): what it does, the folders and files where it stands, and what it serves.
type part struct {
	ID     string
	Title  string
	Do     string
	Serves []string
	Where  []string
	Names  []string // the outputs of the contracts that it writes or answers
}

// at says whether the file stands where the part does.
func (p part) at(file string) bool {
	return slices.ContainsFunc(p.Where, func(w string) bool { return file == w || strings.HasPrefix(file, strings.TrimSuffix(w, "/")+"/") })
}

// manifest is what a module.yaml says that a deletion can take from somebody.
type manifest struct {
	Element, Title string
	Commands       []struct{ Name, Purpose, Request string }
	Ports          map[string]struct{ Port, Name string }
}

func (m manifest) called() string { return cmp.Or(m.Title, m.Element) }

// asAt gives the project as it was at the commit rev, from which the files changed differ now; with "" the files as they are now.
func (t *checkRun) asAt(rev string, changed []string) (*side, error) {
	x := t.x
	x.Hub = nil // the hub knows the files of now alone
	s := &side{says: map[string]manifest{}}
	if rev != "" {
		x.Files = before{Files: x.Files, git: x.VCS, rev: rev, changed: changed}
	}
	s.t = newRun(x)
	if rev != "" {
		var err error
		if s.t.listed, err = x.VCS.Files(rev); err != nil {
			return nil, err
		}
	}
	for _, p := range s.t.tree() {
		if rev == "" && slices.Contains(changed, p) { // Git lists a file until its deletion is committed
			if _, ok := s.text(p); !ok {
				continue
			}
		}
		s.names = append(s.names, p)
	}
	return s, s.t.broken
}

// text gives the file; ok is false for one that is not there. One that does not read ends the run (checkRun.miss).
func (s *side) text(p string) (b []byte, ok bool) {
	b, err := s.t.read(p)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, false
	}
	s.t.miss("", err)
	return b, true
}

// load reads the trace, the plan and the manifests.
func (s *side) load() error {
	s.g = s.t.graph()
	for _, p := range s.names {
		if b := path.Base(p); b != planFile && b != manifestName {
			continue
		}
		b, _ := s.text(p)
		if path.Base(p) == planFile {
			var plan yaml.Node
			if yaml.Unmarshal(b, &plan) == nil { // YAML that does not read is the finding of another rule
				s.parts = append(s.parts, partsIn(&plan)...)
			}
			continue
		}
		var m manifest
		if yaml.Unmarshal(b, &m) == nil {
			s.says[p] = m
		}
	}
	return s.t.broken
}

// partsIn gives the parts of the plan, whatever groups hold them: each entry that says where it stands and what it serves.
func partsIn(n *yaml.Node) (out []part) {
	for i, c := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 1 && c.Kind == yaml.MappingNode {
			p := part{}
			if c.Decode(&p) == nil && len(p.Where) > 0 && len(p.Serves) > 0 {
				p.ID = n.Content[i-1].Value
				out = append(out, p)
				continue
			}
		}
		out = append(out, partsIn(c)...)
	}
	return out
}

// program says whether the file is code that is no test.
func program(p string) bool { return isCode(p) && !IsTest(p) }

// stands says whether the part has a program.
func (s *side) stands(p part) bool {
	return slices.ContainsFunc(s.names, func(f string) bool { return program(f) && p.at(f) })
}

// support is what still serves an item, or one of its facets.
type support struct{ tests, code, parts []string }

func (u support) none() bool { return len(u.tests)+len(u.code)+len(u.parts) == 0 }

// of gives the support of the item or the facet id: what names it whole counts for each of its facets.
func (s *side) of(id string) (u support) {
	i, letter, ok := s.g.find(id)
	if !ok {
		return u
	}
	for _, e := range s.g.below[i] {
		if letter != "" && e.part != "" && !strings.Contains(e.part, letter) {
			continue
		}
		switch n := s.g.nodes[e.to]; n.Kind {
		case kindTest:
			u.tests = append(u.tests, cmp.Or(n.Name, n.Path))
		case kindCode:
			u.code = append(u.code, n.Path)
		}
	}
	for _, p := range s.parts {
		if slices.ContainsFunc(p.Serves, func(o string) bool {
			to, l, ok := s.g.find(o)
			return ok && to == i && (l == "" || letter == "" || l == letter)
		}) && s.stands(p) {
			u.parts = append(u.parts, p.ID)
		}
	}
	return u
}

// held says whether something serves the item, itself or through what rests on it.
func (s *side) held(id string) bool {
	i, _, ok := s.g.find(id)
	if !ok {
		return false
	}
	for _, b := range append([]int{i}, s.g.reach(i, s.g.below)...) {
		if n := s.g.nodes[b]; n.wants() && !s.of(n.ID).none() {
			return true
		}
	}
	return false
}

// deletion is one thing that a change took away.
type deletion struct {
	what, path string
	names      []string // a message that has one of them says that it goes on purpose
	served     []string // the items and the facets that it was for
	piece      bool     // the rest of the thing stays
	still      string   // who counts on it now
}

// bare gives those of the wanted items that the thing was for that nothing serves any more.
func (d deletion) bare(was, now *side) []string {
	return slices.DeleteFunc(wantedOf(was.g, d.served), func(id string) bool { return was.of(id).none() || !now.of(id).none() })
}

// wantedOf gives those of the ids that name what a person wants: no decision and no other design.
func wantedOf(g *graph, ids []string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool {
		i, _, ok := g.find(id)
		return !ok || !g.nodes[i].wants()
	})
}

// wholeOf gives the ID of the item of which id is a facet, or id.
func wholeOf(g *graph, id string) string {
	if i, _, ok := g.find(id); ok {
		return g.nodes[i].ID
	}
	return id
}

// LostByDeletion says what the change from the commit from to the commit to takes from the people that the work is for: a part of the
// plan, a command, the last supplier or the last customer of an output, a wanted item, or the last test of one. With to "" the change goes up to
// the files as they are now. Each finding names what the thing was for, up to the story and its value. A thing that a message of the
// change names goes on purpose: it is told, and stops nothing. So is a piece of a part whose rest stays.
func LostByDeletion(x sio.IO, from, to string) ([]Finding, error) {
	t := newRun(x)
	if from == "" || !t.se() {
		return nil, nil
	}
	span, end := from+".."+to, to
	if to == "" {
		span, end = from, "HEAD"
	}
	changed, err := x.VCS.Changed(span)
	if err != nil || len(changed) == 0 {
		return nil, err
	}
	if gone, err := t.took(from, to, changed); err != nil || !gone {
		return nil, err
	}
	since := changed // the files that are another one now
	if to != "" {
		if since, err = x.VCS.Changed(to); err != nil {
			return nil, err
		}
	}
	was, err := t.asAt(from, slices.Concat(changed, since))
	if err != nil {
		return nil, err
	}
	now, err := t.asAt(to, since)
	if err != nil {
		return nil, err
	}
	if err := cmp.Or(was.load(), now.load()); err != nil {
		return nil, err
	}
	stays := moved(was, now, changed)
	ds := slices.Concat(goneItems(was, now, changed), goneParts(was, now, changed, stays))
	ds = append(ds, goneCode(was, now, changed, stays, ds)...)
	ds = slices.Concat(ds, goneCommands(was, now), goneOutputs(was, now), goneTests(was, now, changed, ds))
	ds = slices.Concat(ds, goneFunctions(was, now, changed, ds), fewer(was, now, changed, ds))
	if err := cmp.Or(was.t.broken, now.t.broken); err != nil || len(ds) == 0 {
		return nil, err
	}
	cs, err := x.VCS.Log(from + ".." + end)
	if err != nil {
		return nil, err
	}
	var out []Finding
	for _, d := range ds {
		f := Finding{Rule: GoneRule, Path: d.path, Severity: "error", Cause: d.what + serving(was, now, d.served) + d.still,
			Remedy: "bring it back; or, where it goes on purpose, say so with its name (" + d.names[0] + ") in the message of a commit: then the push goes on, and still tells the person what is lost"}
		bare := d.bare(was, now)
		fs := InForce(x, []Finding{f})
		for i := range fs {
			for _, c := range cs {
				said := func(id string) bool { return names(c.Message, id) }
				if slices.ContainsFunc(d.names, said) || len(bare) > 0 && !slices.ContainsFunc(bare, func(id string) bool { return !said(id) && !said(wholeOf(was.g, id)) }) {
					title, _, _ := strings.Cut(c.Message, "\n")
					fs[i].Severity, fs[i].Cause = "info", f.Cause+fmt.Sprintf(". It goes on purpose: %.7s (%s)", c.ID, title)
					break
				}
			}
			if d.piece {
				fs[i].Severity = "info"
			}
		}
		out = append(out, fs...)
	}
	return out, nil
}

// took says whether the change took a file away, or a line that defines something: with neither, nothing is lost. It reads the changed files
// alone, for nearly each push ends here.
func (t *checkRun) took(from, to string, changed []string) (bool, error) {
	at := func(rev string) *side {
		x := t.x
		if x.Hub = nil; rev != "" {
			x.Files = before{Files: x.Files, git: x.VCS, rev: rev, changed: changed}
		}
		return &side{t: newRun(x)}
	}
	was, now := at(from), at(to)
	for _, p := range changed {
		a, ok := was.text(p)
		if !ok || items.Planted(p) {
			continue
		}
		b, ok := now.text(p)
		if !ok {
			return true, nil
		}
		if !hasNodes(p) && path.Base(p) != manifestName {
			continue
		}
		left := map[string]bool{}
		for l := range strings.Lines(string(b)) {
			left[strings.TrimSpace(l)] = true
		}
		for l := range strings.Lines(string(a)) {
			if l = strings.TrimSpace(l); l == "" || left[l] {
				continue
			}
			if n, _ := thingAt(p, l); n != "" || strings.Contains(l, "serves") || path.Base(p) == manifestName || publicAt.MatchString(l+"\n") {
				return true, nil
			}
		}
	}
	return false, cmp.Or(was.t.broken, now.t.broken)
}

// goneItems are the stories, the use cases and the requirements that nobody defines any more, and the facets.
func goneItems(was, now *side, changed []string) (out []deletion) {
	for i, n := range was.g.nodes {
		if !n.wants() || !slices.Contains(changed, n.Path) || now.g.inBacklog(n.ID) {
			continue
		}
		o, _, ok := now.g.find(n.ID)
		if !ok {
			out = append(out, deletion{what: "the " + kindName(n.Kind) + " " + strings.TrimSpace(strings.TrimPrefix(n.ID, "Story ")+" "+n.called()) + " is gone", path: n.Path, names: []string{n.ID}, served: aboveOf(was.g, i)})
			continue
		}
		for _, c := range n.letters() {
			if _, ok := now.g.nodes[o].facet(string(c)); !ok && len(n.Facets) > 0 {
				id := n.ID + "." + string(c)
				out = append(out, deletion{what: "the part " + titled(was.g, id) + " of the " + kindName(n.Kind) + " " + n.ID + " is gone", path: n.Path, names: []string{id, n.ID}, served: aboveOf(was.g, i)})
			}
		}
	}
	return out
}

// aboveOf gives the IDs that the node rests on.
func aboveOf(g *graph, i int) (out []string) {
	for _, e := range g.above[i] {
		out = append(out, g.nodes[e.to].ID)
	}
	return out
}

// goneParts are the parts of the plan that lost a program.
// The rest of a part can do all that it did: a piece is told only where a test of what the part serves went with it.
func goneParts(was, now *side, changed []string, stays func(string) bool) (out []deletion) {
	gone := gonePrograms(was, now, changed, stays)
	for _, p := range was.parts {
		mine := slices.DeleteFunc(slices.Clone(gone), func(f string) bool { return !p.at(f) })
		if len(mine) == 0 {
			continue
		}
		d := deletion{what: "the part " + p.ID + " " + quote(p.Title, p.Do) + " is gone", path: mine[0], names: []string{p.ID}, served: p.Serves}
		if now.stands(p) {
			d.piece, d.what = true, "a piece of the part "+p.ID+" "+quote(p.Title, p.Do)+" is gone ("+few(mine)+")"
			d.served = slices.DeleteFunc(wantedOf(was.g, p.Serves), func(id string) bool { return len(now.of(id).tests) >= len(was.of(id).tests) })
			if len(d.served) == 0 {
				continue
			}
		}
		out = append(out, d)
	}
	return out
}

// gonePrograms gives the programs that the change took away, without those whose lines stand somewhere else now.
func gonePrograms(was, now *side, changed []string, stays func(string) bool) (gone []string) {
	for _, p := range changed {
		if program(p) && slices.Contains(was.names, p) && !slices.Contains(now.names, p) && !stays(p) {
			gone = append(gone, p)
		}
	}
	return gone
}

// goneCode are the modules and the folders whose last program went and that no part of told names. What they were for is what their tests
// and their comments name; where these name nothing, that is what is told.
func goneCode(was, now *side, changed []string, stays func(string) bool, told []deletion) (out []deletion) {
	ends := func(n map[string]manifest, element string) bool {
		return !slices.ContainsFunc(slices.Collect(maps.Values(n)), func(m manifest) bool { return m.Element == element })
	}
	gone := gonePrograms(was, now, changed, stays)
	emptied := func(dir string) bool { // its last program went
		in := func(f string) bool { return strings.HasPrefix(f, dir+"/") }
		return slices.ContainsFunc(gone, in) && !slices.ContainsFunc(now.names, func(f string) bool { return program(f) && in(f) })
	}
	var dirs, titles []string
	for _, p := range slices.Sorted(maps.Keys(was.says)) {
		if m := was.says[p]; m.Element != "" && ends(now.says, m.Element) && emptied(path.Dir(p)) {
			dirs, titles = append(dirs, path.Dir(p)), append(titles, "the module "+m.called())
		}
	}
	for _, p := range gone {
		dir := path.Dir(p)
		part := slices.ContainsFunc(told, func(d deletion) bool { return !d.piece && path.Dir(d.path) == dir })
		if emptied(dir) && !part && !slices.ContainsFunc(dirs, func(d string) bool { return dir == d || strings.HasPrefix(dir, d+"/") }) {
			dirs, titles = append(dirs, dir), append(titles, "the code of "+dir)
		}
	}
	for i, dir := range dirs {
		d := deletion{what: titles[i] + " is gone", path: dir, names: []string{dir, path.Join(path.Base(path.Dir(dir)), path.Base(dir))}}
		says := ""
		for _, p := range was.names {
			if !strings.HasPrefix(p, dir+"/") || !isCode(p) {
				continue
			}
			b, _ := was.text(p)
			if m := packageAt.FindSubmatch(b); m != nil && says == "" && !IsTest(p) {
				says = brief(strings.ReplaceAll(string(m[1]), "\n//", " "))
			}
			for l := range strings.Lines(string(b)) {
				if l = strings.TrimSpace(l); strings.HasPrefix(l, "//") || strings.HasPrefix(l, "#") {
					d.served = append(d.served, wantedOf(was.g, namedID.FindAllString(l, -1))...)
				}
			}
		}
		if says != "" {
			d.what += " (\"" + says + "\")"
		}
		if d.served = once(d.served); len(d.served) == 0 {
			d.still = noReason + "no part of the plan, no test and no comment of it names a requirement"
			if asks := was.asking(dir, `\w+`); len(asks) > 0 {
				d.what += ", which " + few(asks) + " asked for"
			}
		}
		out = append(out, d)
	}
	return out
}

// noReason begins what is told of a thing that had a use, and of which nothing says why it was there.
const noReason = ". The trace does not say what it was for: "

var (
	packageAt = regexp.MustCompile(`(?m)^// Package (\w+ (?:.*\n//)*.*)\npackage `)
	namedID   = regexp.MustCompile(`\b[A-Z]+[0-9]+(?:\.[a-z])?\b`)
)

// quote gives a title, and the sentence that says what the thing does.
func quote(title, does string) string {
	if does == "" {
		return title
	}
	return title + ", \"" + strings.TrimSuffix(does, ".") + "\","
}

// moved says of a program that is gone whether most of its lines stand in the other changed files now.
func moved(was, now *side, changed []string) func(string) bool {
	lines := func(s *side, p string) (out []string) {
		b, _ := s.text(p)
		for l := range strings.Lines(string(b)) {
			if l = strings.TrimSpace(l); len(l) > 12 { // a shorter one stands in every file
				out = append(out, l)
			}
		}
		return out
	}
	var had, has map[string]bool
	return func(p string) bool {
		if has == nil {
			had, has = map[string]bool{}, map[string]bool{}
			for _, q := range changed {
				if !isCode(q) || !slices.Contains(now.names, q) {
					continue
				}
				if slices.Contains(was.names, q) {
					for _, l := range lines(was, q) {
						had[l] = true
					}
				}
				for _, l := range lines(now, q) {
					has[l] = true
				}
			}
		}
		n, all := 0, lines(was, p)
		for _, l := range all {
			if has[l] && !had[l] {
				n++
			}
		}
		return 2*n > len(all)
	}
}

// goneCommands are the commands that no module registers any more, each with the wanted items that still name it.
func goneCommands(was, now *side) (out []deletion) {
	left := map[string]bool{}
	for _, m := range now.says {
		for _, c := range m.Commands {
			left[c.Name] = true
		}
	}
	for _, p := range slices.Sorted(maps.Keys(was.says)) {
		for _, c := range was.says[p].Commands {
			if left[c.Name] {
				continue
			}
			asks := now.typed(c.Name)
			had := once(append(was.typed(c.Name), asks...))
			d := deletion{what: "the command se " + c.Name + " is gone: a person used it to " + strings.TrimSuffix(c.Purpose, "."), path: p, names: []string{"se " + c.Name}, served: had}
			if len(asks) > 0 {
				d.still = ". The text of " + few(asks) + " still names it"
			}
			if len(had) == 0 {
				d.still = noReason + "no story, use case or requirement names it"
			}
			out = append(out, d)
		}
	}
	return out
}

// typed gives the wanted items whose page has the command name as a person types it.
func (s *side) typed(name string) (out []string) {
	use := regexp.MustCompile(`(?:\bse |/se:)` + regexp.QuoteMeta(name) + `(?:$|[^\w-])`)
	for _, n := range s.g.nodes {
		if !n.Own || !n.wants() {
			continue
		}
		if b, _ := s.text(n.Path); use.Match(b) {
			out = append(out, n.ID)
		}
	}
	return out
}

// goneOutputs are the outputs that lost their last supplier or their last customer. The parts of the plan that name an output say what it was
// for; of one that somebody asked for and that no part names, that is told.
func goneOutputs(was, now *side) (out []deletion) {
	type ends struct{ gives, takes []string }
	of := func(s *side) map[string]*ends {
		m := map[string]*ends{}
		for _, p := range slices.Sorted(maps.Keys(s.says)) {
			for _, k := range slices.Sorted(maps.Keys(s.says[p].Ports)) {
				port := s.says[p].Ports[k]
				e := m[port.Name]
				if e == nil {
					e = &ends{}
					m[port.Name] = e
				}
				switch way, _, _ := strings.Cut(port.Port, " "); way {
				case "answer", "out":
					e.gives = append(e.gives, s.says[p].called())
				case "call", "in":
					e.takes = append(e.takes, s.says[p].called())
				}
			}
		}
		return m
	}
	had, has := of(was), of(now)
	for _, name := range slices.Sorted(maps.Keys(had)) {
		h, n := had[name], cmp.Or(has[name], &ends{})
		if strings.Contains(name, "*") || has[name] == nil && slices.ContainsFunc(slices.Collect(maps.Keys(has)), func(o string) bool { return had[o] == nil && path.Base(o) == path.Base(name) }) {
			continue // a family, or it got the name of another module
		}
		d := deletion{names: []string{name}}
		for _, p := range was.parts {
			if slices.Contains(p.Names, name) {
				d.served = once(append(d.served, p.Serves...))
			}
		}
		switch {
		case len(h.gives) == 0 || len(h.takes) == 0:
			continue // the core of SE gives or takes it
		case len(n.gives) == 0 && len(n.takes) > 0:
			d.what = "nobody gives " + name + " any more, which came from " + few(once(h.gives))
			d.still = "; left with nothing: " + few(once(n.takes))
		case len(n.gives) == 0 && was.commands(name) > 0 && now.commands(name) == 0:
			continue // the command that sent it went, and says it
		case len(n.gives) == 0:
			d.what = name + " is gone: " + few(once(h.gives)) + " gave it, and " + few(once(h.takes)) + " asked for it"
		case len(n.takes) == 0:
			d.what = "nobody takes " + name + " any more, which was for " + few(once(h.takes))
			d.still = "; it is still made by " + few(once(n.gives))
			d.piece = true
		default:
			continue
		}
		if len(d.served) == 0 {
			d.still = noReason + "no part of the plan names it" + d.still
		}
		for _, p := range slices.Sorted(maps.Keys(was.says)) {
			for _, q := range was.says[p].Ports {
				if q.Name == name && d.path == "" {
					d.path = p
				}
			}
		}
		out = append(out, d)
	}
	return out
}

// commands gives how many commands send the request.
func (s *side) commands(request string) (n int) {
	for _, m := range s.says {
		for _, c := range m.Commands {
			if c.Request == request {
				n++
			}
		}
	}
	return n
}

// goneFunctions tells of each folder that stays the public functions and types that went, that a program elsewhere asked for, and of which nothing
// says why they were there: no part of the plan has their file, and no comment of it names a requirement. A new name for the same lines is none.
func goneFunctions(was, now *side, changed []string, told []deletion) (out []deletion) {
	at := map[string]int{}
	var added string // what the changed programs hold now
	for _, p := range changed {
		if program(p) && slices.Contains(now.names, p) {
			b, _ := now.text(p)
			added += string(b)
		}
	}
	for _, p := range changed {
		dir := path.Dir(p)
		if path.Ext(p) != ".go" || !program(p) || !slices.Contains(was.names, p) || slices.ContainsFunc(told, func(d deletion) bool {
			return strings.HasPrefix(dir+"/", d.path+"/") || path.Dir(d.path) == dir && !d.piece
		}) {
			continue
		}
		b, _ := was.text(p)
		traced := slices.ContainsFunc(was.parts, func(q part) bool { return q.at(p) })
		for _, l := range comments(b, "serves", "traces") {
			traced = traced || len(wantedOf(was.g, ids(l))) > 0
		}
		if traced {
			continue
		}
		var gone []string
		for _, m := range publicAt.FindAllSubmatch(b, -1) {
			name, body := string(m[1]), strings.TrimSpace(string(m[2]))
			if !regexp.MustCompile(`(?m)^(?:func|type) `+name+`\b`).MatchString(added) && !strings.Contains(added, body) {
				gone = append(gone, name)
			}
		}
		if len(gone) == 0 {
			continue
		}
		for _, name := range gone {
			asks := was.asking(dir, name)
			if len(asks) == 0 {
				continue
			}
			i, ok := at[dir]
			if !ok {
				i, at[dir] = len(out), len(out)
				out = append(out, deletion{path: p, names: []string{dir}, piece: true, still: noReason + "no part of the plan has the file, and no comment of it names a requirement"})
			}
			if out[i].what != "" {
				out[i].what += ", and "
			}
			out[i].what += path.Base(dir) + "." + name + " is gone, which " + few(asks) + " asked for"
		}
	}
	return out
}

// publicAt is a public function or type of Go, with the line below its head.
var publicAt = regexp.MustCompile(`(?m)^(?:func|type) ([A-Z]\w*)[^\n]*\n([^\n]*)`)

// asking gives the folders of the programs that use the public name of the package in dir.
func (s *side) asking(dir, name string) (out []string) {
	use := regexp.MustCompile(`\b` + path.Base(dir) + `\.` + name + `\b`)
	for _, p := range s.names {
		if path.Ext(p) != ".go" || !program(p) || path.Dir(p) == dir {
			continue
		}
		if b, _ := s.text(p); bytes.Contains(b, []byte("/"+path.Base(path.Dir(dir))+"/"+path.Base(dir)+`"`)) && use.Match(b) {
			out = append(out, path.Dir(p))
		}
	}
	return once(out)
}

// fewer tells in one line of the wanted items that lost some of the tests, the programs or the pages that say they serve them, while others stay.
func fewer(was, now *side, changed []string, told []deletion) []deletion {
	count := func(s *side) map[string]map[string]int {
		n := map[string]map[string]int{}
		for _, v := range s.g.nodes {
			for _, l := range v.On {
				if n[l.ID] == nil {
					n[l.ID] = map[string]int{}
				}
				n[l.ID][supportKind(v.Kind)]++
			}
		}
		return n
	}
	had, has := count(was), count(now)
	var less []string
	d := deletion{piece: true, names: []string{"fewer supports"}}
	for _, id := range slices.Sorted(maps.Keys(had)) {
		if len(wantedOf(was.g, []string{id})) == 0 || slices.ContainsFunc(told, func(o deletion) bool { return slices.Contains(o.served, id) }) {
			continue
		}
		if _, _, ok := now.g.find(id); !ok {
			continue
		}
		var parts []string
		for _, k := range slices.Sorted(maps.Keys(had[id])) {
			if n := had[id][k] - has[id][k]; n > 0 {
				parts = append(parts, fmt.Sprintf("%d %s, %d left", n, k, has[id][k]))
			}
		}
		if len(parts) > 0 {
			less = append(less, id+" ("+strings.Join(parts, "; ")+")")
		}
	}
	if len(less) == 0 {
		return nil
	}
	d.path, d.what = changed[0], "these have fewer places that serve them than before: "+strings.Join(less, ", ")
	return []deletion{d}
}

// supportKind is the kind of a place that serves an item, as fewer counts it.
func supportKind(kind string) string {
	switch kind {
	case kindTest:
		return "of its tests"
	case kindCode:
		return "of its programs"
	}
	return "of its pages"
}

// goneTests are the wanted items, with those of their facets, that had a test and have none now. What told names already as served by
// nothing any more is not told again.
func goneTests(was, now *side, changed []string, told []deletion) (out []deletion) {
	bare := map[string]bool{}
	for _, d := range told {
		for _, id := range d.bare(was, now) {
			bare[id] = true
		}
	}
	left := map[string]bool{} // what the tests name now
	for _, n := range now.g.nodes {
		for _, l := range n.On {
			left[l.ID] = left[l.ID] || n.Kind == kindTest
		}
	}
	at := map[string]int{} // of an item: its place in out
	went := map[string][]string{}
	for _, n := range was.g.nodes {
		if n.Kind != kindTest || !slices.Contains(changed, n.Path) {
			continue
		}
		for _, l := range n.On {
			i, _, ok := was.g.find(l.ID)
			if whole := walked(was.g, l.ID); !ok && whole != "" && !left[l.ID] && !bare[l.ID] && walked(now.g, l.ID) != "" {
				bare[l.ID] = true
				if _, ok := at["line "+whole]; !ok {
					at["line "+whole] = len(out)
					out = append(out, deletion{path: n.Path, names: []string{whole}, served: []string{whole}, piece: true})
				}
				d := &out[at["line "+whole]]
				d.names = append(d.names, l.ID)
				d.what = "no test walks these lines of " + whole + " any more: " + strings.Join(d.names[1:], ", ")
			}
			if !ok || bare[l.ID] || !was.g.nodes[i].wants() {
				continue
			}
			bare[l.ID] = true
			if _, _, ok := now.g.find(l.ID); !ok || len(now.of(l.ID).tests) > 0 {
				continue // the item went too, which is a loss of its own
			}
			whole := was.g.nodes[i].ID
			went[whole] = append(went[whole], was.of(l.ID).tests...)
			k, ok := at[whole]
			if !ok {
				k, at[whole] = len(out), len(out)
				out = append(out, deletion{path: n.Path, names: []string{whole}})
			}
			out[k].served = append(out[k].served, l.ID)
			out[k].what = "nothing tests " + few(out[k].served) + " any more: " + few(once(went[whole])) + " went"
		}
	}
	return out
}

// walked gives the item of which id is a line and no facet: UC1 for UC1.f1, and Story 3.2 for S3.2.r1; "" for none.
func walked(g *graph, id string) string {
	item := id[:max(strings.LastIndex(id, "."), 0)]
	if m := storyLine.FindStringSubmatch(id); m != nil {
		item = "Story " + m[1]
	}
	if i, letter, ok := g.find(item); ok && letter == "" && g.nodes[i].wants() {
		return g.nodes[i].ID
	}
	return ""
}

var storyLine = regexp.MustCompile(`^S(\d+(?:\.\d+)?)(?:\.\w+)?$`)

// titled is the item or the facet id with its name and the start of its words.
func titled(g *graph, id string) string {
	i, letter, ok := g.find(id)
	if !ok {
		return id
	}
	n := g.nodes[i]
	f, has := n.facet(letter)
	if letter == "" || !has {
		return id + " " + n.called()
	}
	letters, begin := knownAt(n.Text, n.Facets)
	if len(begin) == 0 {
		letters, begin = facetsAt(n.Text)
	}
	at := strings.Index(letters, letter)
	if at < 0 {
		return id + " " + n.called()
	}
	end := len(n.Text)
	if at+1 < len(begin) {
		end = begin[at+1]
	}
	if f.Begins == "" { // the text alone names it
		return id + ", \"" + brief(facetMark.ReplaceAllString(n.Text[begin[at]:end], "")) + "\""
	}
	name := strings.TrimSuffix(strings.TrimPrefix(f.Begins, letter+". "), ":")
	return id + " " + name + ", \"" + brief(n.Text[begin[at]+len(f.Begins):end]) + "\""
}

// brief gives the first sentence of the text, and no more than a line holds.
func brief(text string) string {
	s, _, _ := strings.Cut(strings.Join(strings.Fields(text), " "), ". ")
	if r := []rune(s); len(r) > 140 {
		s = strings.TrimRight(string(r[:137]), " ,;:") + "..."
	}
	return strings.TrimSuffix(s, ".")
}

// noneLeft marks the thing of which only the words are left.
const noneLeft = " (no program and no test is left for it)"

// serving says what the things of ids are, what still serves them, and who wants them: the use cases, the stories and their values.
func serving(was, now *side, ids []string) string {
	var whats, orphans []string
	up := map[int]bool{}
	if wanted := wantedOf(was.g, ids); len(wanted) > 0 { // a decision says how, and the owner asks what for
		ids = wanted
	}
	for _, id := range ids {
		i, letter, ok := was.g.find(id)
		if !ok {
			continue
		}
		n := was.g.nodes[i]
		if n.Kind == items.KindRequirement || !n.wants() {
			s := titled(was.g, id)
			switch left := now.of(id); {
			case !left.none() && len(left.tests) > 0:
				s += " (" + testsOf(len(left.tests)) + " still)"
			case !left.none():
				s += " (" + few(append(left.parts, left.code...)) + " still)"
			case !was.of(id).none():
				s += noneLeft
			}
			whats = append(whats, s)
		} else {
			up[i] = true
		}
		above := was.g.above[i]
		if f, _ := n.facet(letter); letter != "" && len(f.On) > 0 {
			above = nil
			for _, on := range f.On {
				if to, _, ok := was.g.find(on); ok {
					above = append(above, edge{to: to})
				}
			}
		}
		for _, e := range above {
			up[e.to] = true
			for _, u := range was.g.reach(e.to, was.g.above) {
				up[u] = true
			}
		}
	}
	slices.SortStableFunc(whats, func(a, b string) int { // first what is worst
		return cmp.Compare(strings.Count(b, noneLeft), strings.Count(a, noneLeft))
	})
	var cases, stories, values []string
	for _, i := range slices.Sorted(maps.Keys(up)) {
		n := was.g.nodes[i]
		switch n.Kind {
		case items.KindUseCase:
			cases = append(cases, n.ID+" "+n.called())
		case items.KindStory:
			stories = append(stories, n.ID+" "+n.called())
			for _, l := range n.On {
				if _, _, ok := was.g.find(l.ID); !ok {
					values = append(values, l.ID)
				}
			}
		}
		if n.wants() && was.held(n.ID) && !now.held(n.ID) {
			orphans = append(orphans, n.ID+" "+n.called())
		}
	}
	var out []string
	add := func(head string, all []string) {
		if all = once(all); len(all) > 0 {
			out = append(out, head+few(all))
		}
	}
	add("it served ", whats)
	add("people need it for: ", cases)
	add("the stories: ", stories)
	add("the values: ", values)
	add("left with no program and no test: ", orphans)
	if len(out) == 0 {
		return ""
	}
	return ". " + strings.ToUpper(out[0][:1]) + strings.Join(out, "; ")[1:]
}

func testsOf(n int) string {
	if n == 1 {
		return "1 test"
	}
	return itoa(n) + " tests"
}
