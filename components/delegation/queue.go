// se:template se/go-package 1.0.0

package delegation

import (
	"strings"

	"se/components/snap"
	workqueue "se/components/work-queue"
)

// The starts ask the work queue (components/work-queue) which issue is startable and which blocker
// holds one, and keep no rule of their own: its Startable reads the labels and assignees, its
// Blocked the native links and the Blocked by lines.

// issueOf is item as the work queue reads it, an issue of repo; state, where given, is its state.
func issueOf(repo Repo, item *Obj, state string) snap.Issue {
	m := objMap(item)
	if state != "" {
		m["state"] = state
	}
	i, _ := snap.IssueOf(repo.Slug(), m)
	return i
}

// asClaimed is i as it was when this checkout's own claim took it: labelled ready and not
// in-progress, so Startable reads every other reason, as for any start.
func asClaimed(i snap.Issue) snap.Issue {
	labels := []string{workqueue.ReadyLabel}
	for _, l := range i.Labels {
		if l != InProgressLabel && l != workqueue.ReadyLabel {
			labels = append(labels, l)
		}
	}
	i.Labels = labels
	return i
}

// startableWhy is why item's own labels and assignees keep it from starting, "" where they do not;
// held: on this checkout's own claim (asClaimed).
func startableWhy(repo Repo, item *Obj, held bool) string {
	i := issueOf(repo, item, "open")
	if held {
		i = asClaimed(i)
	}
	return workqueue.Startable(i)
}

// blockedWhy is why a blocker holds item, "" where none does: open are the issues known open, read
// the blockers read by number, nil where one could not be read.
func blockedWhy(repo Repo, item *Obj, open []*Obj, read map[int]*Obj) string {
	opened, known := map[string]snap.Issue{}, map[string]snap.Issue{}
	for _, o := range open {
		i := issueOf(repo, o, "open")
		opened[workqueue.Key(i.Repo, i.Number)] = i
	}
	for n, o := range read {
		k := workqueue.Key(repo.Slug(), n)
		if o == nil {
			known[k] = snap.Issue{Repo: repo.Slug(), Number: n, State: "unknown"}
		} else if i := issueOf(repo, o, ""); i.State == "open" {
			opened[k] = i
		} else {
			known[k] = i
		}
	}
	return workqueue.Blocked(issueOf(repo, item, "open"), opened, known)
}

// notStartableLabels are the labels the queue holds a ready issue by, for a plan's note.
func notStartableLabels() string {
	labels := append(append([]string{}, workqueue.NotStartable...), workqueue.WaitingOnPerson...)
	return strings.Join(sortedKeys(setOf(labels)), ", ")
}

func setOf(names []string) map[string]bool {
	set := map[string]bool{}
	for _, n := range names {
		set[n] = true
	}
	return set
}
