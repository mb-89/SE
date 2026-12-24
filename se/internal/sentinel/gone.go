package sentinel

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/sentinel/line"
	"se/internal/state"
)

// An agent may delete a branch of the remote that nobody needs any more, whoever made it. This file judges the deletions of one push:
// what is on another branch too goes freely, and what is nowhere else goes with a reason, which the person reads in a note.

const (
	deleted = "git.delete-branch"
	// NoteName is the request that keeps a note for the person: the bar counts it, and the next retro shows it.
	NoteName = "notes/add"
)

// goes is a branch that the push deletes: its name, its commit on the remote, and the commits that no other branch there has.
type goes struct {
	name, id string
	lost     []sio.Commit
}

// deletes gives the verdict on the act a, {"delete", remote, why, ref, commit, ...}: the branches that one push deletes, each with the
// commit that it has on the remote now. why is the reason of the agent, "" for none.
func (e *Element) deletes(a *msg.Action, at Place) []msg.Message {
	remote, why := a.Args[1], strings.TrimSpace(a.Args[2])
	all := pairs(a.Args[3:])
	stop := func(cause, remedy string) []msg.Message {
		return e.answer(a, []*msg.Verdict{e.refusal(line.Entry{Rule: deleted, Cause: cause, Remedy: remedy}, at)}, at)
	}
	if cause := kept(all, at); cause != "" {
		return stop("the push deletes "+cause, "leave this branch, and tell the person, who can delete it; no reason of an agent does")
	}
	lose, cause, remedy := losses(remote, all, at)
	switch {
	case cause != "":
		return stop(cause, remedy)
	case len(lose) == 0:
		return []msg.Message{&msg.Verdict{Allow: true, Rule: deleted, Cause: "the work is on another branch too",
			Reason: "nothing is lost: the work of " + called(all) + " is on another branch of " + remote + " too, as far as this clone knows. " + unseenPull}}
	case why == "":
		return stop("the push deletes work on "+remote+" that no other branch there has, as far as this clone knows: "+tells(lose, at.Clock.Now()),
			fmt.Sprintf("is it not needed any more? Then say why: git -c se.why=\"<why>\" push %s --delete %s. SE notes the reason and the commit for the person. Else leave it. %s",
				remote, strings.ReplaceAll(called(all), ",", ""), unseenPull))
	}
	if _, err := e.port.Call(NoteName, &msg.Request{Kind: NoteName, Actor: "agent", Session: a.Session, Args: map[string]any{"text": noted(lose, remote, why)}}); err != nil {
		return stop("the push deletes work that is nowhere else, and SE cannot write the note for the person ("+err.Error()+")", "se status starts SE; then delete it again")
	}
	e.log("finding", deleted, " (with a reason)", a)
	return []msg.Message{&msg.Verdict{Allow: true, Rule: deleted, Cause: "deleted with a reason",
		Reason: "SE noted for the person what goes, with the commit and your reason: " + called(lose) + ". Back: " + back(lose, remote)}}
}

// unseenPull says what SE cannot know: no answer of GitHub is asked for in a hook of Git.
const unseenPull = "SE cannot see here whether a pull request is open for it: the deletion closes one, so look first"

func pairs(words []string) (out []goes) {
	for i := 0; i+1 < len(words); i += 2 {
		out = append(out, goes{name: strings.TrimPrefix(words[i], "refs/heads/"), id: words[i+1]})
	}
	return out
}

// kept names the first branch of all that no agent deletes, with what it is; "" for none.
func kept(all []goes, at Place) string {
	dev, _, err := at.VCS.DefaultBranch()
	for _, g := range all {
		switch {
		case g.name == dev || err != nil && slices.Contains([]string{"main", "master"}, g.name):
			return g.name + ", the default branch"
		case at.Release != nil && g.name == at.Release():
			return g.name + ", the release branch"
		case state.CardBranch(g.name) && at.flow(): // a merged one never gets here: the hook of Git lets it go
			return g.name + ", the branch of an issue: its work is not in the default branch, so SE takes the issue as under way"
		}
	}
	return ""
}

// losses gives the branches of all with commits that no other branch of the remote has. A cause says why SE does not know it.
func losses(remote string, all []goes, at Place) (lose []goes, cause, remedy string) {
	var names []string
	for _, g := range all {
		names = append(names, g.name)
	}
	for _, g := range all {
		lost, err := at.VCS.Lost(remote, g.id, names)
		switch {
		case errors.Is(err, sio.ErrNotFound):
			return nil, "SE does not know what goes with " + g.name + ": its commit " + g.id + " is not in this clone",
				"git fetch " + remote + " " + g.name + "; then delete it again"
		case err != nil:
			return nil, "Git does not say what goes with " + g.name + " (" + err.Error() + ")", "git fetch " + remote + "; then delete it again"
		case len(lost) > 0:
			g.lost = lost
			lose = append(lose, g)
		}
	}
	return lose, "", ""
}

func called(gs []goes) string {
	var names []string
	for _, g := range gs {
		names = append(names, g.name)
	}
	return strings.Join(names, ", ")
}

// tells says what goes with each branch: how many commits, who wrote them and how old they are.
func tells(lose []goes, now time.Time) string {
	var out []string
	for _, g := range lose {
		by := map[string]int{}
		var who []string // the writer of the newest commit first
		old, young := g.lost[0].Date, g.lost[0].Date
		for _, c := range g.lost {
			name, _, _ := strings.Cut(c.Author, " <")
			if by[name]++; by[name] == 1 {
				who = append(who, name)
			}
			if c.Date.Before(old) {
				old = c.Date
			}
			if c.Date.After(young) {
				young = c.Date
			}
		}
		for i, name := range who {
			if len(who) > 1 {
				who[i] = fmt.Sprintf("%s (%d)", name, by[name])
			}
		}
		age := days(now.Sub(young)) + " old"
		if days(now.Sub(old)) != days(now.Sub(young)) {
			age = "the oldest " + days(now.Sub(old)) + " old and the newest " + days(now.Sub(young))
		}
		out = append(out, fmt.Sprintf("%s has %s by %s, %s", g.name, commits(len(g.lost)), strings.Join(who, ", "), age))
	}
	return strings.Join(out, "; ")
}

func commits(n int) string {
	if n == 1 {
		return "1 commit"
	}
	return fmt.Sprintf("%d commits", n)
}

func days(d time.Duration) string {
	if n := int(d.Hours() / 24); n != 1 {
		return fmt.Sprintf("%d days", max(n, 0))
	}
	return "1 day"
}

// noted is the note for the person.
func noted(lose []goes, remote, why string) string {
	var out []string
	for _, g := range lose {
		out = append(out, fmt.Sprintf("%s (commit %s, with %s that no other branch had)", g.name, g.id, commits(len(g.lost))))
	}
	return "An agent deleted on " + remote + ": " + strings.Join(out, ", ") + ". Its reason: " + why + ". It comes back with: " + back(lose, remote)
}

// back gives the command that brings the branches back from this clone, where refs/se/gone keeps their commits (state/githook.sh).
func back(lose []goes, remote string) string {
	out := "git push " + remote
	for _, g := range lose {
		out += " " + g.id + ":refs/heads/" + g.name
	}
	return out
}
