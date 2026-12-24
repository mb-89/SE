package sentinel

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/io/programs/quote"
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

// goes is a branch that the push deletes: its name, its commit on the remote, and the commits that no other branch there has. pull are the
// numbers of the pull requests of that commit, as "open 12", or as "7, 9" where Git does not tell whether they are open.
type goes struct {
	name, id, pull string
	lost           []sio.Commit
}

// deletes gives the verdict on the act a, {"delete", remote, why, silent, ref, commit, pull, ...}: the branches that one push deletes, each with
// the commit that it has on the remote now and the numbers of its pull requests. why is the reason of the agent, "" for none; silent says why
// the remote did not tell its pull requests. The hook of Git asked it (app.away), for a verdict does not wait for a remote.
func (e *Element) deletes(a *msg.Action, at Place) []msg.Message {
	remote, why, silent := a.Args[1], strings.TrimSpace(a.Args[2]), a.Args[3]
	var all []goes
	for w := a.Args[4:]; len(w) > 2; w = w[3:] {
		all = append(all, goes{name: strings.TrimPrefix(w[0], "refs/heads/"), id: w[1], pull: w[2]})
	}
	stop := func(cause, remedy string) []msg.Message {
		return e.answer(a, []*msg.Verdict{e.refusal(line.Entry{Rule: deleted, Cause: cause, Remedy: remedy}, at)}, at)
	}
	if cause := kept(all, silent == "", at); cause != "" {
		return stop("the push deletes "+cause, leave)
	}
	if silent != "" {
		return stop("SE does not know whether a pull request is open for "+called(all)+": "+remote+" did not say it ("+silent+")",
			"delete it again when this answers: git ls-remote "+quote.Word(remote)+" 'refs/pull/*'")
	}
	lose, cause, remedy := losses(remote, all, at)
	switch {
	case cause != "":
		return stop(cause, remedy)
	case len(lose) == 0:
		return []msg.Message{&msg.Verdict{Allow: true, Rule: deleted, Cause: "the work is on another branch too",
			Reason: "nothing is lost: the work of " + called(all) + " is on another branch of " + remote + " too, as far as this clone knows, and no pull request has it"}}
	case why == "":
		return stop("the push deletes "+tells(lose, remote, at.Clock.Now()),
			fmt.Sprintf("is it not needed any more? Then say why: git -c se.why=\"<why>\" push %s --delete %s. SE notes the reason and the commit for the person. Else leave it",
				quote.Word(remote), quoted(all)))
	}
	if _, err := e.port.Call(NoteName, &msg.Request{Kind: NoteName, Actor: "agent", Session: a.Session, Args: map[string]any{"text": noted(lose, remote, why)}}); err != nil {
		return stop("the push deletes a branch that the person may still want, and SE cannot write the note for them ("+err.Error()+")", "se status starts SE; then delete it again")
	}
	e.log("finding", deleted, " (with a reason)", a)
	return []msg.Message{&msg.Verdict{Allow: true, Rule: deleted, Cause: "deleted with a reason",
		Reason: "SE noted for the person what goes, with the commit and your reason: " + called(lose) + ". Back: " + back(lose, remote)}}
}

// leave is the remedy for a branch that no reason of an agent deletes.
const leave = "leave this branch, and tell the person, who can delete it; no reason of an agent does"

// kept names the first branch of all that no agent deletes, with what it is; "" for none. told says that the remote told its pull requests: a card whose pull
// request is no longer open was merged by squash, or is given up, and Git does not see either.
func kept(all []goes, told bool, at Place) string {
	dev, _, err := at.VCS.DefaultBranch()
	for _, g := range all {
		switch {
		case g.name == dev || err != nil && slices.Contains([]string{"main", "master"}, g.name):
			return g.name + ", the default branch"
		case at.Release != nil && g.name == at.Release():
			return g.name + ", the release branch"
		case told && g.pull == "" && state.CardBranch(g.name) && at.flow(): // a merged one never gets here: the hook of Git lets it go
			return g.name + ", the branch of an issue: SE does not see its work in the default branch, and it has no pull request, so SE takes the issue as under way"
		case strings.HasPrefix(g.pull, "open "):
			return g.name + ", the branch of the open pull request #" + strings.TrimPrefix(g.pull, "open ")
		}
	}
	return ""
}

// losses gives the branches of all with a pull request that is perhaps open, or with commits that no other branch of the remote has. A cause says why SE does not know it.
func losses(remote string, all []goes, at Place) (lose []goes, cause, remedy string) {
	var names []string
	for _, g := range all {
		names = append(names, g.name)
	}
	for _, g := range all {
		if g.pull != "" { // GitHub keeps its commit, so nobody has to look for what is lost
			lose = append(lose, g)
			continue
		}
		lost, err := at.VCS.Lost(remote, g.id, names)
		switch {
		case errors.Is(err, sio.ErrNotFound):
			return nil, "SE does not know what goes with " + g.name + ": its commit " + g.id + " is not in this clone",
				"git fetch " + quote.Word(remote) + " " + quote.Word(g.name) + "; then delete it again"
		case err != nil:
			return nil, "Git does not say what goes with " + g.name + " (" + err.Error() + ")", "git fetch " + quote.Word(remote) + "; then delete it again"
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

func quoted(gs []goes) string {
	var names []string
	for _, g := range gs {
		names = append(names, quote.Word(g.name))
	}
	return strings.Join(names, " ")
}

// tells says what goes with each branch: how many commits, who wrote them and how old they are.
func tells(lose []goes, remote string, now time.Time) string {
	var out, pulls []string
	for _, g := range lose {
		if g.pull != "" {
			first, _, _ := strings.Cut(g.pull, ",")
			pulls = append(pulls, fmt.Sprintf("%s is the branch of pull request #%s, perhaps open: look first. GitHub keeps its commit as refs/pull/%s/head, so the work is not lost", g.name, g.pull, first))
			continue
		}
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
	if len(out) > 0 {
		out[0] = "work on " + remote + " that no other branch there has, as far as this clone knows: " + out[0]
	}
	if len(pulls) > 0 {
		pulls[0] = "a branch of " + remote + " with a pull request: " + pulls[0]
	}
	return strings.Join(append(out, pulls...), "; ")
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
		what := "with " + commits(len(g.lost)) + " that no other branch had"
		if g.pull != "" {
			what = "the head of pull request #" + g.pull
		}
		out = append(out, fmt.Sprintf("%s (commit %s, %s)", g.name, g.id, what))
	}
	return "An agent asked " + remote + " to delete " + strings.Join(out, ", ") + ". Its reason: " + why + ". What is gone comes back with: " + back(lose, remote)
}

// back gives the command that brings the branches back from this clone, where refs/se/gone keeps their commits (state/githook.sh).
func back(lose []goes, remote string) string {
	out := "git push " + quote.Word(remote)
	for _, g := range lose {
		out += " " + quote.Word(g.id+":refs/heads/"+g.name)
	}
	return out
}

// unhookedDeletes gives the entries of the branches that the command r deletes where the repository has hooks of its own. No hook of SE gives the
// commit, the pull requests and the reason there: what the default branch has goes, and the rest is the person's.
func (e *Element) unhookedDeletes(r line.Ran, dev string, at Place) (out []line.Entry) {
	remote, names := r.Deletes()
	remote = cmp.Or(remote, "origin")
	for _, n := range names {
		n = strings.TrimPrefix(n, "refs/heads/")
		if strings.HasPrefix(n, "refs/tags/") {
			continue
		}
		cause := kept([]goes{{name: n}}, false, at)
		if cause == "" {
			tip, err := at.VCS.Tip("refs/remotes/" + remote + "/" + n)
			if err == nil {
				var met string
				if met, err = at.VCS.Meet(tip, "refs/remotes/"+remote+"/"+dev); err == nil && met == tip {
					continue
				}
			}
			cause = n + ". The repository has hooks of its own, so SE cannot look at what goes with it, or keep a reason for the person"
		}
		out = append(out, line.Entry{Rule: deleted, Match: n, Cause: "the push deletes " + cause, Remedy: leave})
	}
	return out
}
