// Package plan reads the plan of an iteration from the forge's issues (WQ2.1, DEC18): the package issues with their
// state, blockers and taker, read with the cockpit's own state table, so the Work queue and the cockpit agree.
package plan

import (
	"fmt"
	"slices"
	"strings"

	"se/internal/issues"
	"se/internal/msg"
)

// Plan is the plan of an iteration: the packages in issue order, and each package's blockers by ID.
type Plan struct {
	Packages []msg.Package
	Blockers map[string][]string
}

// stateLabels are the cockpit's state labels, in its order (cockpit.html, item-checks: STATES).
func stateLabels() []string {
	return []string{"se:design", "se:wait-input", "se:input-blessed", "se:build", "se:wait-output", "se:sent-back",
		"se:output-blessed"}
}

// oldNames are the cockpit's old names of a state label (item-checks: OLD_NAMES, CP1.7).
func oldNames() map[string]string { return map[string]string{"se:accepted": "se:output-blessed"} }

// StateLabel gives the state label of an issue's labels as the cockpit reads it: each old name as its new one, the
// first label of the cockpit's states; "" when none. TestSameStatesAsTheCockpit keeps it equal to the cockpit's code.
func StateLabel(labels []string) string {
	var canon []string
	for _, l := range labels {
		if n, ok := oldNames()[l]; ok {
			l = n
		}
		if !slices.Contains(canon, l) {
			canon = append(canon, l)
		}
	}
	for _, l := range canon {
		if slices.Contains(stateLabels(), l) {
			return l
		}
	}
	return ""
}

// packageState gives the #Package state of a state label (the state table of WQ2.1).
func packageState(label string) string {
	return map[string]string{"se:design": "taken", "se:wait-input": "input waiting", "se:input-blessed": "input blessed",
		"se:build": "taken", "se:wait-output": "output waiting", "se:sent-back": "sent back",
		"se:output-blessed": "output waiting"}[label]
}

// Read reads the plan of iteration iter in repo: the issues with the labels se:package and se:iter-<iter>. Each
// gives a package: its ID from the title, its state from the labels, its taker from the first assignee. A closed
// issue counts as merged when it was completed, and is left out when it was not planned. A package with no state
// label is planned while one of its blockers is open, else ready. Blockers are read only for issues that have some.
func Read(h issues.Host, repo string, iter int) (Plan, error) {
	list, err := h.List(repo, []string{"se:package", fmt.Sprintf("se:iter-%d", iter)})
	if err != nil {
		return Plan{}, err
	}
	p := Plan{Blockers: map[string][]string{}}
	for _, i := range list {
		if i.State == "closed" && i.StateReason != "completed" {
			continue // not planned, a duplicate: no package of the plan
		}
		id, _, _ := strings.Cut(i.Title, " ")
		k := msg.Package{Type: "package", V: msg.Version("package"), ID: id, Issue: fmt.Sprintf("%s#%d", i.Repo, i.Number)}
		if len(i.Assignees) > 0 {
			k.Taker = i.Assignees[0]
		}
		open := false
		if i.BlockedBy > 0 {
			bs, err := h.Blockers(repo, i.Number)
			if err != nil {
				return Plan{}, err
			}
			for _, b := range bs {
				bid, _, _ := strings.Cut(b.Title, " ")
				p.Blockers[id] = append(p.Blockers[id], bid)
				open = open || b.State == "open"
			}
		}
		label := StateLabel(i.Labels)
		switch {
		case i.State == "closed":
			k.State = "merged"
		case label != "":
			k.State = packageState(label)
		case open:
			k.State = "planned"
		default:
			k.State = "ready"
		}
		p.Packages = append(p.Packages, k)
	}
	return p, nil
}
