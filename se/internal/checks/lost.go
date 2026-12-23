package checks

import (
	"bytes"
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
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
func LostInJoins(x sio.IO, remote, from, to string) (found []Finding, left int, err error) {
	g := x.VCS
	joins, err := g.Joins(from + ".." + to)
	if err != nil || len(joins) == 0 {
		return nil, 0, err
	}
	for _, by := range deeper() {
		var cut []string
		for _, j := range joins {
			cut = append(cut, j.Cut...)
		}
		slices.Sort(cut)
		if cut = slices.Compact(cut); len(cut) == 0 || remote == "" || g.Deepen(remote, by, cut) != nil {
			break // with no way to the remote, the joins that are whole here are compared
		}
		if joins, err = g.Joins(from + ".." + to); err != nil {
			return nil, 0, err
		}
	}
	needs := newRun(x).needs()
	for _, j := range joins {
		if len(j.Cut) > 0 {
			left++
			continue
		}
		lost, err := lostIn(g, j, to, needs)
		if err != nil {
			return nil, 0, err
		}
		if len(lost) == 0 {
			continue
		}
		cs, err := g.Log(j.ID + ".." + to) // not the commits before: the one that added the thing names it too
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
	return InForce(x, found), left, nil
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

// lostIn gives what the join lost and to does not have, in the order of the files.
func lostIn(g sio.VersionControl, j sio.Join, to string, needs []string) ([]loss, error) {
	things := func(ref string, paths []string) (map[thing]string, error) {
		out := map[thing]string{}
		for _, p := range paths {
			b, err := g.Show(ref, p)
			if err == sio.ErrNotFound {
				continue
			}
			if err != nil {
				return nil, err
			}
			for _, t := range thingsOf(p, b, needs) {
				if _, ok := out[t]; !ok {
					out[t] = p
				}
			}
		}
		return out, nil
	}
	differs := func(a, b string) ([]string, error) {
		ps, err := g.Changed(a + ".." + b)
		return slices.DeleteFunc(ps, func(p string) bool { return !hasNodes(p) && path.Base(p) != manifestName }), err
	}
	// A thing of a parent that the join lacks stands in a file that differs between the two.
	var files []string
	for _, p := range j.Parents {
		ps, err := differs(p, j.ID)
		if err != nil {
			return nil, err
		}
		files = append(files, ps...)
	}
	slices.Sort(files)
	files = slices.Compact(files)
	here, err := things(j.ID, files)
	if err != nil {
		return nil, err
	}
	parents, bases := make([]map[thing]string, len(j.Parents)), make([]map[thing]string, len(j.Bases))
	for i, p := range j.Parents {
		if parents[i], err = things(p, files); err != nil {
			return nil, err
		}
	}
	for i, b := range j.Bases {
		if bases[i], err = things(b, files); err != nil {
			return nil, err
		}
	}
	has := func(t thing) func(map[thing]string) bool {
		return func(m map[thing]string) bool { _, ok := m[t]; return ok }
	}
	var out []loss
	for i, m := range parents {
		for t, p := range m {
			all := !slices.ContainsFunc(parents, func(m map[thing]string) bool { return !has(t)(m) })
			if has(t)(here) || slices.ContainsFunc(parents[:i], has(t)) || !all && slices.ContainsFunc(bases, has(t)) {
				continue
			}
			out = append(out, loss{t, p, j.Parents[i]})
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	later, err := differs(j.ID, to)
	if err != nil {
		return nil, err
	}
	now, err := things(to, later)
	if err != nil {
		return nil, err
	}
	out = slices.DeleteFunc(out, func(l loss) bool { return has(l.thing)(now) })
	// an item that went took its facets with it
	out = slices.DeleteFunc(out, func(l loss) bool {
		whole, _, ok := strings.Cut(l.name, ".")
		return ok && l.kind == "facet" && slices.ContainsFunc(out, func(o loss) bool { return o.name == whole })
	})
	slices.SortFunc(out, func(a, b loss) int { return strings.Compare(a.path+"\n"+a.name, b.path+"\n"+b.name) })
	return out, nil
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

// thingsOf gives the things that the file p holds.
func thingsOf(p string, b []byte, needs []string) (out []thing) {
	if path.Base(p) == manifestName {
		return entriesOf(b)
	}
	if IsTest(p) { // each test, also one that names no requirement
		for _, s := range testsIn(p, b) {
			out = append(out, thing{kindTest, s.Name})
		}
		return out
	}
	for _, n := range nodesOf(p, b, needs) {
		switch {
		case n.Kind == kindCode:
		case n.Kind == kindTest:
			out = append(out, thing{"case", n.Name})
		default:
			out = append(out, thing{kindName(n.Kind), n.ID})
			letters, _ := facetsAt(n.Text)
			for _, l := range letters {
				out = append(out, thing{"facet", n.ID + "." + string(l)})
			}
		}
	}
	return out
}

// entriesOf gives the entries of a module manifest: its commands, settings, rules, errors, help topics and requests. An error
// counts by its name, for a join gives numbers anew.
func entriesOf(b []byte) (out []thing) {
	var m struct {
		Template string
		Commands []struct{ Name string }
		Settings []struct{ Key string } `yaml:"parameters"`
		Sentinel []struct{ Name string }
		Errors   []struct{ Name string }
		Help     []struct{ Topic string }
		Ports    map[string]struct{ Name any }
	}
	if !bytes.Contains(b, []byte("manifest/")) || yaml.Unmarshal(b, &m) != nil {
		return nil
	}
	for _, e := range m.Commands {
		out = append(out, thing{"command", e.Name})
	}
	for _, e := range m.Settings {
		out = append(out, thing{"setting", e.Key})
	}
	for _, e := range m.Sentinel {
		out = append(out, thing{"guard rule", e.Name})
	}
	for _, e := range m.Errors {
		out = append(out, thing{"error", e.Name})
	}
	for _, e := range m.Help {
		out = append(out, thing{"help entry", e.Topic})
	}
	for _, e := range m.Ports {
		if n, ok := e.Name.(string); ok {
			out = append(out, thing{"request or value", n})
		}
	}
	return out
}
