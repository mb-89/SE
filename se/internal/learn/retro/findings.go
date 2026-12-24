package retro

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"se/internal/errid"
	"se/internal/learn"
	"se/internal/learn/live"
)

// Finding is one thing the retro found, with its evidence and the one planned action (F22.d, LN2.11).
type Finding struct {
	What     string `yaml:"what"`
	Evidence string `yaml:"evidence"`
	Action   string `yaml:"action"`
	Issue    int    `yaml:"issue,omitempty"` // the issue that does it; 0: none yet
}

// plan gives a finding with its one planned action.
func plan(what, evidence, action string) Finding {
	return Finding{What: what, Evidence: evidence, Action: action}
}

// Class groups the findings with one cause. One work item per class finds and fixes every instance.
type Class struct {
	Name     string    `yaml:"name"`
	Findings []Finding `yaml:"findings"`
}

// here says whether the class names what to do on this machine only: it needs no issue.
func here(class string) bool { return class == leftBranches || class == missingLogs }

const (
	leftBranches = "Leftover branches"
	missingLogs  = "Missing logs"
)

// stepsRepeat is the class whose action is a tool.
const stepsRepeat = "Steps that repeat"

// scriptsClass is the class of the ad hoc scripts. Nothing happens to one before the person says yes.
const scriptsClass = "Ad hoc scripts"

// waits says whether the findings of the class wait for one yes of the person, so that none goes into an issue before.
func waits(class string) bool {
	return class == scriptsClass || class == redoneClass || class == unusedClass
}

// asks says whether the class holds a finding that a yes changes something for.
func asks(c Class) bool {
	return waits(c.Name) && slices.ContainsFunc(c.Findings, func(f Finding) bool {
		return strings.HasPrefix(f.Action, onYes) && !strings.HasPrefix(f.Action, onYes+string(Freeze))
	})
}

// The limits of the proposals (LN2.3).
const (
	TopSteps  = 3    // the costliest kinds of work that get a proposal
	CostlyAt  = 0.05 // a kind of work below this share is not costly
	RepeatMin = 3    // the runs from which a step is repeated
	mostTold  = 5    // the most findings of a class that the retro tells one by one
)

// each gives what f makes of each of xs, in the same order.
func each[X, Y any](xs []X, f func(X) Y) []Y {
	var out []Y
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// where gives those of xs that ok says yes to.
func where[X any](xs []X, ok func(X) bool) []X {
	return slices.DeleteFunc(slices.Clone(xs), func(x X) bool { return !ok(x) })
}

// atMost gives the first n of xs.
func atMost[X any](n int, xs []X) []X { return xs[:min(n, len(xs))] }

// Classes gives the findings of the report by class, those of an overhaul first and the missing logs last. Empty classes are left out.
func Classes(r Report) []Class {
	shares, _ := Shares(r.Chats)
	same, seqs := Repeats(r.Chats, RepeatMin)
	refusals, overrides, _ := Rules(r.Chats, r.Ops)
	var out []Class
	add := func(name string, fs []Finding) {
		if len(fs) > 0 {
			out = append(out, Class{name, fs})
		}
	}
	add("Live tests that failed", each(where(r.Live, func(t live.Test) bool { return t.Result == live.Fail }), func(t live.Test) Finding {
		return plan(t.Name+": "+cell(t.Cause), "limit: "+t.Limit+"; the event stream is "+code(t.Record), "repair what the cause names, then run "+code("se bench --live"))
	}))
	if r.Overhaul != nil { // the overhaul comes first (LN2.6)
		r.Overhaul.findings(add)
	}
	add("Risks that came true", each(r.CameTrue, func(t string) Finding { return plan(t, "its check says so", "do its fallback") }))
	add("Tests that the impact check missed", each(r.MissedTests, func(t string) Finding {
		return plan(t, "it failed at a release only", "add the missing input to the test's impact")
	}))
	slow := where(shares, func(s Share) bool { return s.Part >= CostlyAt && s.What != Thinking })
	add("Costly steps", each(atMost(TopSteps, slow), func(s Share) Finding {
		return plan(code(s.What), fmt.Sprintf("%s of the working time in %s", percent(s.Part), learn.Count(s.Runs, "run", "runs")), "make it faster, or run it less often")
	}))
	failed := where(same, func(a Again) bool { return a.Failed*2 >= a.Runs })
	add("Commands that failed again and again", each(atMost(mostTold, failed), func(a Again) Finding {
		return plan(code(short(a.Text, 90)), fmt.Sprintf("%d runs in the same words, %d failed", a.Runs, a.Failed), "find why it fails, and say it in the refusal or the guidance")
	}))
	often := where(seqs, func(s Sequence) bool { return s.Count >= RepeatMin && toolable(s) })
	add(stepsRepeat, each(atMost(mostTold, often), func(s Sequence) Finding {
		return plan(sequence(s), learn.Count(s.Count, "time", "times"), "build one tool for it")
	}))
	add("rules that refuse again and again", each(where(refusals, func(g Rule) bool { return g.Count >= RepeatMin }), func(g Rule) Finding {
		return plan(code(g.Name), learn.Count(g.Count, "refusal", "refusals"), "tell the agent the rule before the call; when the refusal is wrong, make it a test")
	}))
	add("rules that cost more than they save", each(where(Worths(r.Chats), Worth.Costs), func(w Worth) Finding {
		return plan(code(w.Name), fmt.Sprintf("%d of %s ran later in the same words; %s lost", w.Same, learn.Count(w.Refusals, "refused call", "refused calls"), took(w.Lost)),
			"narrow its pattern, with these calls as its tests; leave it on")
	}))
	add("rules that were overridden", each(overrides, func(g Rule) Finding {
		return plan(code(g.Name), learn.Count(g.Count, "override", "overrides"), "fix the rule, or switch it on again")
	}))
	add("Rules that are switched off", each(r.SwitchedOff, func(s string) Finding {
		return plan(code(s), "switched off in this project", "fix the rule, or remove it")
	}))
	add(scriptsClass, each(Dispositions(r.Scripts), Disposed.finding))
	add("Corrections without a rule", each(r.Corrections, func(c string) Finding { return plan(c, "you said it, and nothing checks it", "make it a rule") }))
	add(redoneClass, each(atMost(mostTold, r.Redone), Redone.finding))
	add(unusedClass, dropping(r.Unused))
	add(leftBranches, slices.Concat(each(r.Leftover, func(b string) Finding {
		return plan(code(b), "every commit of it is on the default branch", code("git branch -d "+b))
	}), each(r.Squashed, func(b string) Finding { // git branch -d refuses it, as its commits are on no other branch
		return plan(code(b), "its content is on the default branch, without its commits", code("git branch -D "+b))
	})))
	add(missingLogs, each(r.Missing, func(m Missing) Finding { return plan(m.What, m.Why, m.Remedy) }))
	return out
}

// findings gives add the classes of the overhaul: the central files one by one, and one finding for all copies, old names and rules.
func (o Overhaul) findings(add func(class string, fs []Finding)) {
	of := func(kind string) []Hotspot { return where(o.Hotspots, func(h Hotspot) bool { return h.Kind == kind }) }
	add("Central files", each(atMost(mostTold, of(Central)), func(h Hotspot) Finding {
		return plan(code(h.File), fmt.Sprintf("%.0f %% of the packages rebuild; %s changed it", h.Reach*100, learn.Count(h.Cards, "card", "cards")), "split it by owner")
	}))
	if n := len(of(Copy)); n > 0 {
		add("Copies", []Finding{plan(learn.Count(n, "group of files that are copies", "groups of files that are copies"), "see the table of the overhaul", "keep one file of each group, or write down why more stay")})
	}
	if n := len(of(Old)); n > 0 {
		add("Old names", []Finding{plan(learn.Count(n, "file has an old name", "files have old names"), "see the table of the overhaul", "rename each, or remove what is old")})
	}
	add("Budgets that are exceeded", each(o.OverBudget, func(w string) Finding {
		return plan(w, "the note of its test", "one work item: make it cheaper, or change the budget and say why")
	}))
	if len(o.NeverFired) > 0 {
		add(neverClass, []Finding{plan(learn.Count(len(o.NeverFired), "rule", "rules")+": [["+slug(neverClass)+"\\|the list]]", "no refusal and no open finding",
			"nothing by itself; a rule of the list that has nothing to guard in this project can go off")})
	}
}

const neverClass = "Rules that never fired"

// ruleWords says in words what the rule id expects, or what it is about.
func ruleWords(id string) string {
	for _, e := range errid.Rules() {
		if e.ID.String() == id {
			return cmp.Or(e.Expects, strings.NewReplacer(".", " ", "-", " ").Replace(e.Name))
		}
	}
	return "a rule of this project"
}

// toolable says whether one tool could do the sequence: at least two of its steps run a program. The agent's own
// file tools alone are its normal work.
func toolable(s Sequence) bool {
	return len(where(s.Verbs, func(v string) bool { return strings.Contains(v, " ") })) >= 2 // else a tool of the harness, or a quick program
}

func sequence(s Sequence) string { return strings.Join(each(s.Verbs, code), " → ") }
