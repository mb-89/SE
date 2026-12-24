package checks

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
)

// A join can lose work without a word: both sides build, the conflict is solved by hand, and an item, a test or a rule of one
// side is not there any more. The tests go with it, so nothing is red. This rule asks Git what the hand took out of each join, and each
// push shows it. It stops none: the loss is fine when the trace holds without the thing.

// LostRule is the rule of a join that lost something.
const LostRule = string(errid.JoinLost)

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
			found = append(found, Finding{Rule: LostRule, Path: l.Path, Severity: levels()[LostRule],
				Cause:  fmt.Sprintf("the join %.7s (%s) lost the %s, which its parent %.7s has", j.ID, title, l.Name, l.Parent),
				Remedy: fmt.Sprintf("bring it back from %.7s; or say why it goes, with its name, in the message of a commit; it is fine when the trace holds without it: se check --trace", l.Parent)})
		}
	}
	if len(found) == 0 {
		return nil, left, nil
	}
	in := state.Read(x, Settings(), x.Harness.Caller(x.Env).Chat)
	if err := in.Unread(); err != nil { // on the defaults alone, what the project made an error would stop nothing
		return nil, 0, fmt.Errorf("the settings do not read: %w", err)
	}
	return atLevel(in, found), left, nil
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
