// Package plan reads the plan of an iteration from the forge's issues (WQ2.1, DEC18): the package issues with their
// state, blockers and taker, read with the cockpit's own state table, so the Work queue and the cockpit agree.
package plan

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/issues"
	"se/internal/msg"
)

// Plan is the plan of an iteration: the packages in issue order, and each package's blockers by ID.
type Plan struct {
	Packages []msg.Package
	Blockers map[string][]string
	// Problems are the cockpit's item problems of each open package that has some (WQ5.1): its two checks that need
	// no comments, two state labels and no estimate_min.
	Problems map[string][]string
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
		"se:output-blessed": "taken"}[label] // blessed, open: the integrator merges it; nothing waits for the person
}

// Read reads the plan of iteration iter in repo: the issues with the labels se:package and se:iter-<iter>. Each
// gives a package: its ID from the title, its state from the labels, its taker from the first assignee. A closed
// issue counts as merged when it was completed, and is left out when it was not planned. A package with no state
// label is planned while one of its blockers is open, else ready. Blockers are read only for issues that have some.
func Read(h issues.Host, repo string, iter int) (Plan, error) {
	return read(h, repo, []string{"se:package", fmt.Sprintf("se:iter-%d", iter)})
}

// ReadAll reads the plan of every iteration in repo: the issues with the label se:package (WQ5.1).
func ReadAll(h issues.Host, repo string) (Plan, error) { return read(h, repo, []string{"se:package"}) }

// read reads the package issues with the labels.
func read(h issues.Host, repo string, labels []string) (Plan, error) {
	list, err := h.List(repo, labels)
	if err != nil {
		return Plan{}, err
	}
	p := Plan{Blockers: map[string][]string{}, Problems: map[string][]string{}}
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
		if ps := problems(i); len(ps) > 0 {
			p.Problems[id] = ps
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

// estimate is the cockpit's estimateOf: estimate_min in the front matter of a body.
var (
	frontMatter = regexp.MustCompile(`^---\s*\n([\s\S]*?)\n---`)
	estimateMin = regexp.MustCompile(`(?m)^estimate_min:\s*(\d+(?:\.\d+)?)\s*$`)
)

// problems gives the cockpit's problems of an open issue that need no comments (item-checks: problems(issue, null)):
// two state labels, or no estimate_min in the front matter (a blessed output needs none). A closed issue has none.
func problems(i issues.Issue) []string {
	if i.State == "closed" {
		return nil
	}
	var states []string
	for _, l := range i.Labels {
		if n, ok := oldNames()[l]; ok {
			l = n
		}
		if slices.Contains(stateLabels(), l) && !slices.Contains(states, l) {
			states = append(states, l)
		}
	}
	if len(states) > 1 {
		return []string{"two state labels: " + strings.Join(states, ", ")}
	}
	if len(states) == 1 && states[0] == "se:output-blessed" {
		return nil
	}
	if fm := frontMatter.FindStringSubmatch(i.Body); fm == nil || !estimateMin.MatchString(fm[1]) {
		return []string{"has no estimate_min in its front matter"}
	}
	return nil
}
