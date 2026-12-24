package joinloss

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

	"se/internal/checks/say"
	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/checks/worktree"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/keep"
	"se/internal/resolve"
)

// side is the project at one end of a change: its files, its trace, the parts of its plan, and the code files that name an ID in a comment.
type side struct {
	t        *worktree.Run
	names    []string
	programs []string // those of them that are code and no test
	g        *trace.Graph
	parts    []part
	named    map[string][]string
}

// part is a package of the plan (trace.PlanFile): what it does, the folders and files where it stands, and what it serves.
type part struct {
	ID, Title, Do        string
	Serves, Where, Names []string // Names are the outputs that it writes or answers
	stands               bool     // it has a program
}

// at says whether the file stands where the part does.
func (p part) at(file string) bool {
	return slices.ContainsFunc(p.Where, func(w string) bool { return file == w || strings.HasPrefix(file, strings.TrimSuffix(w, "/")+"/") })
}

// thing is what a change can take from somebody.
type thing struct {
	kind, id, title string // "the command", "se share", "send a form to a colleague"
	path            string
	serves          []string               // the items and the facets that it is for
	asks            []string               // who asks for it
	programs        func(file string) bool // whether the file is of it, for one that is there while its programs are
	same            string                 // what it keeps when it gets another ID
	lost            string                 // one of its programs that went
	sent            bool                   // a command asks for it, and tells it
	told            bool                   // it is only told: nothing says that somebody misses it
}

// The kinds of the things that are no item.
const (
	aFacet   = "the facet"
	aPart    = "the part"
	aCommand = "the command"
	anOutput = "the output"
	aTest    = "the last test of"
)

// LostByDeletion says what the change from the commit from to the commit to takes from the people that the work is for: a wanted item, the last
// test of one, a part of the plan, a module, a folder of code, a command, and an output that somebody asks for. With to "" the change goes up to
// the files as they are now. Each finding names what the thing was for, up to the story and its value. A thing that a message of the change
// names goes on purpose: it is told, and stops nothing. What one of the commits lacks does not have
// either is left out.
func LostByDeletion(x sio.IO, from, to string, lacks ...string) ([]store.Finding, error) {
	t := worktree.NewRun(x)
	if from == "" || !t.IsSE() {
		return nil, nil
	}
	span, end := from+".."+to, to
	if to == "" {
		span, end = from, "HEAD"
	}
	changed, err := t.Since(span)
	if err != nil {
		return nil, err
	}
	t.X.Hub = nil // the hub knows the files of now alone
	was, now := &side{t: t}, &side{t: t}
	if was.t, err = t.AsAt(from); err != nil {
		return nil, err
	}
	if to != "" {
		if now.t, err = t.AsAt(to); err != nil {
			return nil, err
		}
	}
	if !took(was, now, changed) {
		return nil, cmp.Or(was.t.Broken, now.t.Broken)
	}
	was.load()
	now.load()
	things := lostThings(was, now, changed)
	things = slices.DeleteFunc(things, func(th thing) bool {
		return slices.ContainsFunc(lacks, func(rev string) bool { return th.goneAt(was, now, rev) })
	})
	if err := cmp.Or(was.t.Broken, now.t.Broken); err != nil || len(things) == 0 {
		return nil, err
	}
	cs, err := x.VCS.Log(from + ".." + end)
	if err != nil {
		return nil, err
	}
	var out []store.Finding
	for _, th := range things {
		f := store.Finding{Rule: GoneRule, Path: th.path, Severity: "error", Cause: th.says(was, now),
			Remedy: "bring it back; or, where it goes on purpose, say so with its name (" + th.id + ") in the message of a commit: then the push goes on, and still tells the person what is lost"}
		if th.kind == aPart {
			f.Remedy = "where it was built anew, name its new place in the plan (`where` in " + trace.PlanFile + "); else " + f.Remedy
		}
		for _, f := range store.InForce(x, []store.Finding{f}) {
			if i := slices.IndexFunc(cs, func(c sio.Commit) bool { return th.named(was, now, c) }); i >= 0 {
				title, _, _ := strings.Cut(cs[i].Message, "\n")
				f.Severity, f.Cause = "info", f.Cause+fmt.Sprintf(". It goes on purpose: %.7s (%s)", cs[i].ID, title)
			}
			if th.told && f.Severity == "error" {
				f.Severity = "warning"
			}
			out = append(out, f)
		}
	}
	return out, nil
}

// took says whether the change took a file away, or a line that defines something: with neither, nothing is lost. It reads the changed files
// alone, for nearly each push ends here.
func took(was, now *side, changed []string) bool {
	for _, p := range changed {
		a, ok := was.text(p)
		if !ok || items.Planted(p) {
			continue
		}
		b, ok := now.text(p)
		if !ok {
			return true
		}
		for l := range strings.Lines(string(a)) {
			n, _ := thingAt(p, strings.TrimRight(l, "\r\n"))
			defines := n != "" || path.Base(p) == worktree.ManifestName || path.Base(p) == trace.PlanFile || len(trace.Comments([]byte(l), "serves", "traces")) > 0
			if defines && !bytes.Contains(b, []byte(strings.TrimSpace(l))) {
				return true
			}
		}
	}
	return false
}

// load reads the list of the files, the trace, the plan, and the IDs in the comments of the code.
func (s *side) load() {
	s.named = map[string][]string{}
	for _, p := range s.t.Tree() {
		b, ok := s.text(p)
		if !ok { // the list has a file until its deletion is committed, and one that came since
			continue
		}
		s.names = append(s.names, p)
		if program(p) {
			s.programs = append(s.programs, p)
		}
		for _, id := range say.Once(namedID.FindAllString(strings.Join(commentLine.FindAllString(string(b), -1), "\n"), -1)) {
			if keep.IsCode(p) {
				s.named[id] = append(s.named[id], p)
			}
		}
		if path.Base(p) == trace.PlanFile {
			var plan yaml.Node
			if yaml.Unmarshal(b, &plan) == nil { // YAML that does not read is the finding of another rule
				s.parts = append(s.parts, partsIn(&plan)...)
			}
		}
	}
	for i, p := range s.parts {
		s.parts[i].stands = slices.ContainsFunc(s.programs, p.at)
	}
	s.g = s.t.Graph()
}

var (
	commentLine = regexp.MustCompile(`(?m)^\s*(?://|#).*$`)
	namedID     = regexp.MustCompile(`\b(?:IF|UC|[A-Z])[0-9]+(?:\.[a-z])?\b`)
)

// text gives the file; ok is false for one that is not there. One that does not read ends the run (checkRun.miss).
func (s *side) text(p string) (b []byte, ok bool) {
	b, err := s.t.Read(p)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, false
	}
	s.t.Miss("", err)
	return b, true
}

// partsIn gives the parts of the plan, whatever groups hold them: each entry that says where it stands and what it serves.
func partsIn(n *yaml.Node) (out []part) {
	for i, c := range n.Content {
		if p := (part{}); n.Kind == yaml.MappingNode && i%2 == 1 && c.Kind == yaml.MappingNode && c.Decode(&p) == nil && len(p.Where) > 0 && len(p.Serves) > 0 {
			p.ID = n.Content[i-1].Value
			out = append(out, p)
			continue
		}
		out = append(out, partsIn(c)...)
	}
	return out
}

// program says whether the file is code that is no test.
func program(p string) bool { return keep.IsCode(p) && !keep.IsTest(p) }

// things gives all that a change could take.
func (s *side) things() []thing {
	var out []thing
	tested := map[string]bool{}
	for _, n := range s.g.Nodes {
		if !n.Wants() {
			for _, id := range wantedOf(s.g, n.Names()) {
				if n.Kind == trace.KindTest && !tested[id] {
					tested[id] = true
					out = append(out, thing{kind: aTest, id: id, path: n.Path, serves: []string{id}})
				}
			}
			continue
		}
		out = append(out, thing{kind: "the " + trace.KindName(n.Kind), id: n.ID, title: n.Called(), path: n.Path, serves: []string{n.ID}, same: trace.Plain(n.Text)})
		for _, f := range n.Facets {
			id := n.ID + "." + f.Letter
			title := strings.TrimPrefix(titled(s.g, id), id+" ")
			out = append(out, thing{kind: aFacet, id: id, title: title, path: n.Path, serves: []string{id}, same: n.ID + title})
		}
	}
	for _, p := range s.parts {
		if p.stands {
			out = append(out, thing{kind: aPart, id: p.ID, title: trace.Node{Text: p.Title + ": " + strings.TrimSuffix(p.Do, ".")}.Called(), serves: p.Serves, programs: p.at, same: p.Title + p.Do})
		}
	}
	return append(out, s.registered()...)
}

// registered gives the folders of code, and what the manifests of the modules register: the commands and the outputs that a module asks another for.
func (s *side) registered() []thing {
	var folders, out []thing
	titles, sent, at := map[string]string{}, map[string]bool{}, map[string]string{}
	gives, takes := map[string][]string{}, map[string][]string{}
	for _, p := range s.names {
		dir := path.Dir(p)
		if program(p) && dir != "." && !slices.ContainsFunc(folders, func(th thing) bool { return th.id == dir }) {
			folders = append(folders, thing{kind: "the code of", id: dir, path: dir, programs: func(f string) bool { return strings.HasPrefix(f, dir+"/") }})
		}
		var m resolve.Manifest
		if b, _ := s.text(p); path.Base(p) != worktree.ManifestName || yaml.Unmarshal(b, &m) != nil && m.Element == "" {
			continue
		}
		title := cmp.Or(m.Title, m.Element)
		titles[dir] = title
		for _, c := range m.Commands {
			out = append(out, thing{kind: aCommand, id: "se " + c.Name, title: strings.TrimSuffix(c.Purpose, "."), path: p, same: c.Purpose})
			sent[c.Request] = true
		}
		for _, k := range slices.Sorted(maps.Keys(m.Ports)) {
			way, _, _ := strings.Cut(m.Ports[k].Port, " ")
			for _, name := range m.Ports[k].Name {
				switch way {
				case "answer", "out":
					gives[name], at[name] = append(gives[name], title), p
				case "call", "in":
					takes[name] = append(takes[name], title)
				}
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(gives)) {
		takes[name] = slices.DeleteFunc(takes[name], func(m string) bool { return slices.Contains(gives[name], m) })
		if len(takes[name]) == 0 {
			continue
		}
		th := thing{kind: anOutput, id: name, title: "of " + say.Few(say.Once(gives[name])), path: at[name], asks: say.Once(takes[name]), same: path.Base(name), sent: sent[name]}
		for _, p := range s.parts {
			if slices.Contains(p.Names, name) {
				th.serves = append(th.serves, p.Serves...)
			}
		}
		out = append(out, th)
	}
	for i, th := range folders {
		if title := titles[th.id]; title != "" {
			folders[i].kind, folders[i].title = "the module", title
		}
	}
	return append(folders, out...)
}

// lostThings gives the things that the change took away. A test is lost with the item that it tests, and a folder with the part or the module
// that has it. What moved, or got another ID, is not lost, and neither is code that nobody asked for while others serve the same.
func lostThings(was, now *side, changed []string) (out []thing) {
	had := was.things()
	there := map[string]bool{} // by the ID, and for one that is new, by what it keeps with another ID
	old := map[string]bool{}
	for _, th := range had {
		old[th.kind+th.id] = true
	}
	for _, th := range now.things() {
		if there[th.kind+th.id] = true; !old[th.kind+th.id] && th.same != "" {
			there[th.kind+"\x00"+th.same] = true
		}
	}
	moved := movedIn(was, now, changed)
	bare := map[string]bool{}
	var tests []thing
	for _, th := range had {
		switch {
		case there[th.kind+th.id] || there[th.kind+"\x00"+th.same] || now.g.InBacklog(th.id) || th.sent || th.programs != nil && slices.ContainsFunc(now.programs, th.programs):
			continue
		case th.kind == aTest:
			if left, _ := now.of(th.id); len(left) == 0 {
				went, _ := was.of(th.id)
				th.title = say.Few(went)
				tests = append(tests, th)
			}
			continue
		case th.kind == aFacet:
			if _, _, stays := now.g.Find(th.id); !stays { // it went with its item
				continue
			}
		case th.programs != nil:
			for _, f := range was.programs { // a program that did not move, and that no thing of out has
				told := th.kind != aPart && slices.ContainsFunc(out, func(o thing) bool { return o.programs != nil && o.programs(f) })
				if th.programs(f) && !told && !moved[f] {
					th.lost = f
				}
			}
			if th.lost == "" {
				continue
			}
			if th.path = cmp.Or(th.path, th.lost); th.kind != aPart {
				th = was.used(th)
				if th.told = len(th.asks) == 0 && len(th.serves) == 0; !th.told && len(th.asks) == 0 && len(th.bare(was, now)) == 0 {
					continue
				}
			}
		case th.kind == aCommand:
			th.serves = was.typed(th.id)
		}
		out = append(out, th)
		for _, id := range th.bare(was, now) {
			bare[id] = true
		}
	}
	return append(out, slices.DeleteFunc(tests, func(th thing) bool { // one of an item or a facet that is not there went with it
		i, letter, ok := now.g.Find(th.id)
		if ok && letter != "" {
			_, ok = now.g.Nodes[i].Facet(letter)
		}
		return bare[th.id] || !ok
	})...)
}

// movedIn gives the programs that are gone and most of whose lines stand in one file now, or in the changed files together. One with no line
// that tells it apart, such as an empty __init__.py, counts as moved.
func movedIn(was, now *side, changed []string) map[string]bool {
	lines := func(s *side, p string) map[string]bool {
		out := map[string]bool{}
		b, _ := s.text(p)
		for l := range strings.Lines(string(b)) {
			if l = strings.TrimSpace(l); len(l) > 12 { // a shorter one stands in every file
				out[l] = true
			}
		}
		return out
	}
	all, of := map[string]int{}, map[string][]string{} // the number of the lines of a program, and the programs with a line
	for _, p := range changed {
		if _, there := now.text(p); !there && program(p) {
			gone := lines(was, p)
			all[p] = len(gone)
			for l := range gone {
				of[l] = append(of[l], p)
			}
		}
	}
	moved, wrote := map[string]bool{}, map[string]bool{}
	count := func(in map[string]bool) {
		n := map[string]int{}
		for l := range in {
			for _, p := range of[l] {
				n[p]++
			}
		}
		for p := range all {
			moved[p] = moved[p] || 2*n[p] >= all[p]
		}
	}
	for _, p := range now.names {
		if len(all) == 0 || !keep.IsCode(p) && !slices.Contains(changed, p) {
			continue
		}
		in := lines(now, p)
		count(in)
		if slices.Contains(changed, p) {
			maps.Copy(wrote, in)
		}
	}
	count(wrote)
	return moved
}

// used gives the folder with the wanted items that its comments name, and the folders whose programs import it.
func (s *side) used(th thing) thing {
	for id, files := range s.named {
		if slices.ContainsFunc(files, th.programs) {
			th.serves = append(th.serves, id)
		}
	}
	th.serves = wantedOf(s.g, slices.Sorted(slices.Values(th.serves)))
	imports := []byte("/" + path.Join(path.Base(path.Dir(th.id)), path.Base(th.id)) + `"`)
	for _, p := range s.programs {
		if b, _ := s.text(p); !th.programs(p) && bytes.Contains(b, imports) {
			th.asks = say.Once(append(th.asks, path.Dir(p)))
		}
	}
	return th
}

// typed gives the wanted items whose page has the command as a person types it.
func (s *side) typed(command string) (out []string) {
	use := regexp.MustCompile(`(?:\bse |/se:)` + regexp.QuoteMeta(strings.TrimPrefix(command, "se ")) + `(?:$|[^\w-])`)
	for _, n := range s.g.Nodes {
		if b, _ := s.text(n.Path); n.Own && n.Wants() && use.Match(b) {
			out = append(out, n.ID)
		}
	}
	return out
}

// of gives the tests, and the programs and the parts of the plan with a program, that serve the item or the facet id. What names an item whole
// counts for each of its facets. A program serves what its comments name.
func (s *side) of(id string) (tests, others []string) {
	i, letter, ok := s.g.Find(id)
	if !ok {
		return nil, nil
	}
	for _, e := range s.g.Below[i] {
		switch n := s.g.Nodes[e.To]; {
		case letter != "" && e.Part != "" && !strings.Contains(e.Part, letter):
		case n.Kind == trace.KindTest:
			tests = append(tests, cmp.Or(n.Name, n.Path))
		case n.Kind == trace.KindCode:
			others = append(others, n.Path)
		}
	}
	for _, p := range s.parts {
		if p.stands && slices.ContainsFunc(p.Serves, func(o string) bool {
			to, l, ok := s.g.Find(o)
			return ok && to == i && (l == letter || l == "" || letter == "")
		}) {
			others = append(others, p.ID)
		}
	}
	return tests, say.Once(append(others, s.named[id]...))
}

// bare gives those of the wanted items that the thing was for that no program and no test serves any more.
func (th thing) bare(was, now *side) []string {
	none := func(tests, others []string) bool { return len(tests)+len(others) == 0 }
	return slices.DeleteFunc(wantedOf(was.g, th.serves), func(id string) bool { return none(was.of(id)) || !none(now.of(id)) })
}

// wantedOf gives those of the ids that name what a person wants: no decision and no other design.
func wantedOf(g *trace.Graph, ids []string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool {
		i, _, ok := g.Find(id)
		return !ok || !g.Nodes[i].Wants()
	})
}

// named says whether the message of the commit names the thing, or each wanted item that nothing serves without it. A message from before the
// deletion does not count, and neither do the trailers and the head of a merge, which names a branch.
func (th thing) named(was, now *side, c sio.Commit) bool {
	head, rest, _ := strings.Cut(c.Message, "\n")
	if mergeHead.MatchString(head) {
		head = ""
	}
	message := head + "\n" + rest
	for _, t := range c.Trailers {
		message = strings.Replace(message, t.Key+": "+t.Value, "", 1)
	}
	said := func(id string) bool { return names(message, id) || names(message, was.whole(id)) }
	bare := th.bare(was, now)
	all := len(bare) > 0 && !slices.ContainsFunc(bare, func(id string) bool { return !said(id) })
	if strings.HasPrefix(th.path, th.id) || th.path == path.Join(th.id, worktree.ManifestName) { // a folder, by its path with a slash
		short := regexp.QuoteMeta(path.Join(path.Base(path.Dir(th.id)), path.Base(th.id)))
		if !strings.Contains(th.id, "/") {
			short += "/"
		}
		return (all || regexp.MustCompile(`(?:^|[^\w-])`+short+`/?(?:$|[^\w/-])`).MatchString(message)) && th.goneAt(was, now, c.ID)
	}
	return (all || said(th.id)) && th.goneAt(was, now, c.ID)
}

// mergeHead is the first line that Git or se push writes for a merge.
var mergeHead = regexp.MustCompile(`^(?:Merge |push \S+ to )`)

// goneAt says whether the commit lacks the thing already: its program, or each line that its file had of it and lacks now.
func (th thing) goneAt(was, now *side, commit string) bool {
	p := cmp.Or(th.lost, th.path)
	b, err := now.t.X.VCS.Show(commit, p)
	if errors.Is(err, sio.ErrNotFound) || th.lost != "" {
		return err != nil
	}
	now.t.Miss("", err)
	a, _ := was.text(p)
	left, _ := now.text(p)
	mark := strings.TrimPrefix(th.id, "se ")
	if th.kind == aFacet {
		mark = "letter: " + th.id[strings.LastIndex(th.id, ".")+1:]
	}
	for l := range strings.Lines(string(a)) {
		if l = strings.TrimSpace(l); strings.Contains(l, mark) && !bytes.Contains(left, []byte(l)) && bytes.Contains(b, []byte(l)) {
			return false
		}
	}
	return true
}

// whole gives the ID of the item of which id is a facet, or id.
func (s *side) whole(id string) string {
	if i, _, ok := s.g.Find(id); ok {
		return s.g.Nodes[i].ID
	}
	return id
}

// titled gives the ID with the title of its item, or with the words of the facet.
func titled(g *trace.Graph, id string) string {
	i, letter, _ := g.Find(id)
	n := g.Nodes[i]
	if _, words, ok := strings.Cut(n.As(trace.Edge{Part: letter}).Says(), letter+". "); ok && letter != "" {
		return id + " " + trace.Node{Text: strings.TrimSuffix(strings.TrimSpace(words), ".")}.Called()
	}
	return id + " " + n.Called()
}

// says is what the person reads: first the thing that is gone, who asked for it, and what people need it for; then what is left for that, the stories
// and the values.
func (th thing) says(was, now *side) string {
	out := th.kind + " " + th.id
	if th.title != "" {
		out += " (" + strings.TrimPrefix(th.title, th.id+" ") + ")"
	}
	if out += " is gone"; len(th.asks) > 0 {
		out += ", which " + say.Few(th.asks) + " asked for"
	}
	wanted, bare := wantedOf(was.g, th.serves), th.bare(was, now)
	if len(wanted) == 0 {
		return out + "; the trace does not say what it was for: no requirement, use case or story is named with it"
	}
	var left, cases, stories, values []string
	for _, id := range wanted {
		i, letter, _ := was.g.Find(id)
		if was.g.Nodes[i].Kind == items.KindRequirement && !slices.Contains(bare, id) && (id != th.id || th.kind == aTest) {
			tests, others := now.of(id)
			left = append(left, fmt.Sprintf("%s (%d tests and %d programs or parts still)", titled(was.g, id), len(tests), len(others)))
		}
		up := append(was.g.Reach(i, was.g.Above), i)
		if f, _ := was.g.Nodes[i].Facet(letter); letter != "" && len(f.On) > 0 { // a facet can say itself who needs it
			up = nil
			for _, on := range f.On {
				if to, _, ok := was.g.Find(on); ok {
					up = append(append(up, to), was.g.Reach(to, was.g.Above)...)
				}
			}
		}
		for _, u := range up {
			switch n := was.g.Nodes[u]; n.Kind {
			case items.KindUseCase:
				if n.ID != th.id {
					cases = append(cases, n.ID+" "+n.Called())
				}
			case items.KindStory:
				stories = append(stories, n.ID+" "+n.Called())
				for _, id := range n.Names() {
					if _, _, ok := was.g.Find(id); !ok {
						values = append(values, id)
					}
				}
			}
		}
	}
	for i, id := range bare {
		bare[i] = titled(was.g, id)
	}
	for _, row := range []struct {
		head string
		ids  []string
	}{{"people need it for ", cases}, {"no program and no test names any more ", bare}, {"it served ", left}, {"the stories: ", stories}, {"the values: ", values}} {
		if len(row.ids) > 0 {
			out += "; " + row.head + say.Few(say.Once(row.ids))
		}
	}
	return out
}

// LostSincePush gives a line for each thing that the work since the last push took away (LostByDeletion), committed or not.
func LostSincePush(x sio.IO) (lines []string, err error) {
	base, _, err := worktree.LastPush(x)
	if err != nil {
		return nil, err
	}
	fs, err := LostByDeletion(x, base, "")
	for _, f := range fs {
		lines = append(lines, "  "+f.Cause)
	}
	return lines, err
}
