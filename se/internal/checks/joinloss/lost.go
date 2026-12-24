// Package joinloss finds what a push loses: what a join of two branches lost, and what a deletion takes from the people that the work is for.
package joinloss

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks/say"
	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/checks/worktree"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/items"
	"se/internal/keep"
)

// A join can lose work without a word: both sides build, the conflict is solved by hand, and an item, a test or a rule of one
// side is not there any more. The tests go with it, so nothing is red. This rule asks Git what the hand took out of each join.

// A deletion loses more than its lines. The file deletion.go says from the trace what it was for (LostByDeletion).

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
	Here             bool   // the folder holds the commit To
	Main             string // the default branch: what it lacks is no loss of this push; "" for a push to it
}

// LostInJoins gives what the joins of the span lost. A join says that a loss is on purpose when its message, or that of a later commit
// of the span, has the name of the thing. In a shallow clone it brings the missing commits from the remote ("" for none); left is the
// number of the joins for which it could not, and which are not compared.
func LostInJoins(x sio.IO, s Span) (found []store.Finding, left int, err error) {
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
			found = append(found, store.Finding{Rule: LostRule, Path: l.Path, Severity: "error",
				Cause:  fmt.Sprintf("the join %.7s (%s) lost the %s, which its parent %.7s has", j.ID, title, l.Name, l.Parent),
				Remedy: fmt.Sprintf("bring it back from %.7s; or say why it goes, with its name, in the message of a commit", l.Parent)})
		}
	}
	return store.InForce(x, found), left, nil
}

// Lost gives all that a push loses: what its joins lost (LostInJoins, with left), and what it deletes (LostByDeletion). What a branch of
// work deletes is told and stops nothing: it stops where the work goes to everybody.
func Lost(x sio.IO, s Span) (found []store.Finding, left int, err error) {
	if found, left, err = LostInJoins(x, s); err != nil {
		return nil, 0, err
	}
	base, err := x.VCS.Meet(s.From, s.To) // what the remote got since is nothing that this push deletes
	if errors.Is(err, sio.ErrNotFound) {  // a shallow clone, or two histories
		return append(found, store.Finding{Rule: GoneRule, Severity: "info", Cause: "not compared what this push deletes: this clone lacks the commit where the work began",
			Remedy: "git fetch --unshallow " + remoteWord(s.Remote) + ", then push again"}), left, nil
	}
	if err != nil {
		return nil, 0, err
	}
	var lacks []string
	if s.Main != "" { // a branch of work that took the default branch in tells nothing of what is gone there
		id, err := x.VCS.Tip(s.Main)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, 0, err
		}
		if err == nil {
			lacks = append(lacks, id)
		}
	}
	to := s.To
	if s.Here {
		to = ""
	}
	gone, err := LostByDeletion(x, base, to, lacks...)
	if err != nil {
		return nil, 0, err
	}
	for _, f := range gone {
		if s.New && f.Severity == "error" {
			f.Severity = "warning"
		}
		found = append(found, f)
	}
	return found, left, nil
}

// remoteWord gives the remote as a word of a line to type.
func remoteWord(remote string) string {
	if remote == "" {
		return "<remote>"
	}
	return quote.Word(remote)
}

// NotCompared says how many joins a push did not compare, and what helps.
func NotCompared(left int, remote string) (cause, remedy string) {
	return say.Counted(left, "join", "joins") + " of this push not compared with what they join: this clone lacks the commits before", "git fetch --unshallow " + remoteWord(remote) + ", then push again"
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
	case path.Base(p) == worktree.ManifestName:
		if m := entryAt.FindStringSubmatch(line); m != nil {
			n := strings.TrimSpace(m[2])
			return map[string]string{"name": "entry ", "key": "setting ", "topic": "help entry "}[m[1]] + n, n
		}
	case keep.IsTest(p):
		if at := trace.TestAt(p); at != nil {
			if m := at.FindStringSubmatch(line); m != nil {
				n := strings.Join(m[2:], "")
				return "test " + n, n
			}
		}
	case path.Ext(p) == ".md" || trace.HoldsCases(p):
		m := itemAt.FindStringSubmatch(strings.TrimSpace(line))
		switch {
		case m == nil:
		case m[1] == "letter":
			return "facet " + strings.TrimSuffix(path.Base(p), ".md") + "." + m[2], "letter:"
		case trace.HoldsCases(p):
			return "case " + m[2], m[2]
		default:
			return "item " + m[2], m[2]
		}
	}
	return "", ""
}

// names says whether the text names the thing as a word of its own: "R1.a" does not name R1, and "R1." does.
func names(text, name string) bool {
	return regexp.MustCompile(`(?:^|\W)` + regexp.QuoteMeta(name) + `(?:$|[^\w.]|\.(?:$|[^a-z0-9]))`).MatchString(text)
}
