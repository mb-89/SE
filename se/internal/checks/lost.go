package checks

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/msg"
)

// A join can lose work without a word: both sides build, the conflict is solved by hand, and an item, a test or a rule of one
// side is not there any more. The tests go with it, so nothing is red. This rule compares each join of a push with its parents.

// LostRule is the rule of a join that lost something.
const LostRule = string(errid.JoinLost)

// thing is one named thing of the project: an item, a facet of it, a test, a case, or an entry of a module manifest.
type thing struct{ kind, name string }

func (t thing) String() string { return t.kind + " " + t.name }

// LostInJoins looks at each join among the commits of to that from lacks. A join lost a thing that it does not have, and that
// one parent added or that every parent had. A thing that one parent took away is no loss, nor one that is back at to. A
// join says that it is on purpose when its message, or that of a later commit up to to, has the name of the thing.
// In a shallow clone it brings the missing commits from the remote ("" for none), only back to where the sides of a join went
// apart; left is the number of the joins for which it could not, and which are not compared.
// A join that an earlier push of this machine found whole is not compared again: the hub has the list (WholeName).
func LostInJoins(x sio.IO, s Span) (found []Finding, left int, err error) {
	g := x.VCS
	read := func() ([]sio.Join, error) {
		if s.New {
			return g.Joins(s.From+".."+s.To, s.Remote)
		}
		return g.Joins(s.From+".."+s.To, "")
	}
	joins, err := read()
	if err != nil || len(joins) == 0 {
		return nil, 0, err
	}
	whole := wholeJoins(x)
	fresh := func() {
		joins = slices.DeleteFunc(joins, func(j sio.Join) bool { return slices.Contains(whole, j.ID) })
	}
	if fresh(); len(joins) == 0 {
		return nil, 0, nil
	}
	for _, by := range deeper() {
		var cut []string
		for _, j := range joins {
			cut = append(cut, j.Cut...)
		}
		slices.Sort(cut)
		if cut = slices.Compact(cut); len(cut) == 0 || s.Remote == "" || g.Deepen(s.Remote, by, cut) != nil {
			break // with no way to the remote, the joins that are whole here are compared
		}
		if joins, err = read(); err != nil {
			return nil, 0, err
		}
		fresh()
	}
	had := len(whole)
	r := reader{g, newRun(x).needs(), map[string]held{}, map[string]held{}}
	for _, j := range joins {
		if len(j.Cut) > 0 {
			left++
			continue
		}
		lost, two, err := r.lostIn(j, s.To)
		if err != nil {
			return nil, 0, err
		}
		for _, ps := range two {
			found = append(found, r.numberFinding(j, s, ps))
		}
		if len(lost) == 0 {
			if len(two) == 0 {
				whole = append(whole, j.ID)
			}
			continue
		}
		cs, err := g.Log(j.ID + ".." + s.To) // not the commits before: the one that added the thing names it too
		if err != nil {
			return nil, 0, err
		}
		said := j.Message
		for _, c := range cs {
			said += "\n" + c.Message
		}
		for _, l := range lost {
			if names(said, l.name) {
				continue
			}
			title, _, _ := strings.Cut(j.Message, "\n")
			found = append(found, Finding{Rule: LostRule, Path: l.path, Severity: "error",
				Cause:  fmt.Sprintf("the join %.7s (%s) lost the %s, which its parent %.7s has", j.ID, title, l.thing, l.parent),
				Remedy: fmt.Sprintf("bring it back from %.7s; or say why it goes, with its name, in the message of a commit", l.parent)})
		}
	}
	if len(whole) > had {
		keepWhole(x, whole)
	}
	return InForce(x, found), left, nil
}

// Span are the commits of a push: those of To that From lacks. New leaves out what a branch of the remote has already: the push
// that brought it there compared it.
type Span struct {
	Remote, From, To string
	New              bool
}

// WholeName is the value with the joins that a push of this machine compared and found whole.
const WholeName = "joins/compared"

// mostWhole is the number of joins that the value holds, the newest ones.
const mostWhole = 2000

// wholeJoins gives the joins that the hub has as whole; none without a hub, or when another SE compared them: it can look at more.
func wholeJoins(x sio.IO) []string {
	p, err := portOf(x)
	if p == nil || err != nil {
		return nil
	}
	v, err := p.Read(WholeName)
	if err != nil || len(v.Messages) != 1 {
		return nil
	}
	st, ok := v.Messages[0].(*msg.State)
	if !ok || st.Values["by"] != releases.This() {
		return nil
	}
	ids, _ := st.Values["whole"].([]any)
	var out []string
	for _, id := range ids {
		if s, ok := id.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// keepWhole gives the hub the joins. Where it cannot, the next push compares them again.
func keepWhole(x sio.IO, ids []string) {
	p, err := portOf(x)
	if p == nil || err != nil {
		return
	}
	var all []any
	for _, id := range ids[max(0, len(ids)-mostWhole):] {
		all = append(all, id)
	}
	_ = p.Write(WholeName, &msg.State{Type: "state", V: msg.Version("state"), Kind: "joins", Values: map[string]any{"by": releases.This(), "whole": all}})
}

// deeper are the commits that each try to deepen a shallow clone brings: few first, for a join is mostly of today.
func deeper() []int { return []int{100, 400, 1600} }

// NotCompared says how many joins a push did not compare, and what helps.
func NotCompared(left int, remote string) (cause, remedy string) {
	joins := "1 join"
	if left > 1 {
		joins = fmt.Sprintf("%d joins", left)
	}
	return joins + " of this push not compared with what they join: this clone lacks the commits before", "git fetch --unshallow " + cmp.Or(remote, "<remote>") + ", then push again"
}

// loss is a thing that a join lost, with the file and the parent that have it.
type loss struct {
	thing
	path, parent string
}

// registered is a registered number, such as chk-112 or F12, with what has it, and the line.
type registered struct {
	id, what string
	line     int
}

// held is what a file holds.
type held struct {
	things  []thing
	numbers []registered
}

// reader reads the things of commits. The same content stands in many commits, so each is parsed once.
type reader struct {
	g     sio.VersionControl
	needs []string        // the places of the requirements (checkRun.needs)
	known map[string]held // by the path and the content
	at    map[string]held // by the commit and the path: a join is the parent of the next one
}

// file gives what the file p holds at ref, nothing when it is not there.
func (r reader) file(ref, p string) (held, error) {
	h, ok := r.at[ref+"\x00"+p]
	if ok {
		return h, nil
	}
	b, err := r.g.Show(ref, p)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return h, err
	}
	if err == nil {
		key := p + "\x00" + hashOf(string(b)) // the path too: it says what kind of file it is
		if h, ok = r.known[key]; !ok {
			h = heldBy(p, b, r.needs)
			r.known[key] = h
		}
	}
	r.at[ref+"\x00"+p] = h
	return h, nil
}

// things gives the things that the files paths hold at ref, each with its file.
func (r reader) things(ref string, paths []string) (map[thing]string, error) {
	out := map[thing]string{}
	for _, p := range paths {
		h, err := r.file(ref, p)
		if err != nil {
			return nil, err
		}
		for _, t := range h.things {
			if _, ok := out[t]; !ok {
				out[t] = p
			}
		}
	}
	return out, nil
}

// differs gives the files with things in which the commits a and b differ.
func (r reader) differs(a, b string) ([]string, error) {
	ps, err := r.g.Changed(a + ".." + b)
	return slices.DeleteFunc(ps, func(p string) bool { return !hasNodes(p) && path.Base(p) != manifestName }), err
}

// lostIn gives what the join lost and to does not have, in the order of the files, and the numbers that it has twice.
func (r reader) lostIn(j sio.Join, to string) ([]loss, [][2]standing, error) {
	// A thing of a parent that the join lacks stands in a file that differs between the two.
	var out []loss
	var files []string
	for _, p := range j.Parents {
		ps, err := r.differs(p, j.ID)
		if err != nil {
			return nil, nil, err
		}
		files = append(files, ps...)
		had, err := r.things(p, ps)
		if err != nil {
			return nil, nil, err
		}
		has, err := r.things(j.ID, ps)
		if err != nil {
			return nil, nil, err
		}
		for t, at := range had {
			if _, ok := has[t]; !ok && !slices.ContainsFunc(out, func(l loss) bool { return l.thing == t }) {
				out = append(out, loss{t, at, p})
			}
		}
	}
	slices.Sort(files)
	files = slices.Compact(files)
	two, err := r.twice(j, to, files)
	if err != nil || len(out) == 0 {
		return nil, two, err
	}
	in := func(refs ...string) (ms []map[thing]string, err error) {
		for _, ref := range refs {
			m, err := r.things(ref, files)
			if err != nil {
				return nil, err
			}
			ms = append(ms, m)
		}
		return ms, nil
	}
	here, err := in(j.ID) // it can have moved to another file
	if err != nil {
		return nil, nil, err
	}
	parents, err := in(j.Parents...)
	if err != nil {
		return nil, nil, err
	}
	bases, err := in(j.Bases...)
	if err != nil {
		return nil, nil, err
	}
	has := func(t thing) func(map[thing]string) bool {
		return func(m map[thing]string) bool { _, ok := m[t]; return ok }
	}
	out = slices.DeleteFunc(out, func(l loss) bool {
		all := !slices.ContainsFunc(parents, func(m map[thing]string) bool { return !has(l.thing)(m) })
		return has(l.thing)(here[0]) || !all && slices.ContainsFunc(bases, has(l.thing)) // a parent took it away
	})
	if len(out) == 0 {
		return nil, two, nil
	}
	later, err := r.differs(j.ID, to)
	if err != nil {
		return nil, nil, err
	}
	now, err := r.things(to, later)
	if err != nil {
		return nil, nil, err
	}
	out = slices.DeleteFunc(out, func(l loss) bool { return has(l.thing)(now) })
	// an item that went took its facets with it
	out = slices.DeleteFunc(slices.Clone(out), func(l loss) bool {
		whole, _, ok := strings.Cut(l.name, ".")
		return ok && l.kind == "facet" && slices.ContainsFunc(out, func(o loss) bool { return o.name == whole })
	})
	slices.SortFunc(out, func(a, b loss) int { return strings.Compare(a.path+"\n"+a.name, b.path+"\n"+b.name) })
	return out, two, nil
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

// heldBy gives what the file p with the bytes b holds.
func heldBy(p string, b []byte, needs []string) (h held) {
	if path.Base(p) == manifestName {
		return entriesOf(b)
	}
	if IsTest(p) { // each test, also one that names no requirement
		for _, s := range testsIn(p, b) {
			if s.Name != "" { // else the file as a whole
				h.things = append(h.things, thing{kindTest, s.Name})
			}
		}
		return h
	}
	for _, n := range nodesOf(p, b, needs) {
		switch {
		case n.Kind == kindCode:
		case n.Kind == kindTest:
			h.things = append(h.things, thing{"case", n.Name})
		default:
			h.things = append(h.things, thing{kindName(n.Kind), n.ID})
			letters, _ := facetsAt(n.Text)
			for _, l := range letters {
				h.things = append(h.things, thing{"facet", n.ID + "." + string(l)})
			}
			if n.List {
				h.numbers = append(h.numbers, registered{n.ID, cmp.Or(n.Title, firstWords(n.Text)), n.Line})
			}
		}
	}
	return h
}

// firstWords gives the start of a text, for a line that names it.
func firstWords(text string) string {
	ws := strings.Fields(text)
	return strings.Join(ws[:min(8, len(ws))], " ")
}

// entriesOf gives the entries of a module manifest: its commands, settings, rules, errors, help topics and requests. An error
// counts by its name, for a join gives numbers anew.
func entriesOf(b []byte) (h held) {
	var m struct {
		Commands []struct{ Name string }
		Settings []struct{ Key string } `yaml:"parameters"`
		Sentinel []struct{ Name string }
		Errors   []yaml.Node
		Help     []struct{ Topic string }
		Ports    map[string]struct{ Name any }
	}
	if !bytes.Contains(b, []byte("manifest/")) || yaml.Unmarshal(b, &m) != nil {
		return h
	}
	add := func(kind, name string) { h.things = append(h.things, thing{kind, name}) }
	for _, e := range m.Commands {
		add("command", e.Name)
	}
	for _, e := range m.Settings {
		add("setting", e.Key)
	}
	for _, e := range m.Sentinel {
		add("guard rule", e.Name)
	}
	for _, n := range m.Errors {
		var e struct{ ID, Name string }
		if n.Decode(&e) == nil && e.ID != "" {
			add("error", e.Name)
			h.numbers = append(h.numbers, registered{e.ID, e.Name, n.Line})
		}
	}
	for _, e := range m.Help {
		add("help entry", e.Topic)
	}
	for _, e := range m.Ports {
		if n, ok := e.Name.(string); ok {
			add("request or value", n)
		}
	}
	return h
}
