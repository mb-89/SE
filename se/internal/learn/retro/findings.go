package retro

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"se/internal/errid"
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

// each gives the finding of f for each of ts, but at most `most` of them. An empty one says that there is none.
func each[T any](ts []T, most int, f func(T) Finding) []Finding {
	var out []Finding
	for _, t := range ts {
		if g := f(t); g != (Finding{}) && len(out) < most {
			out = append(out, g)
		}
	}
	return out
}

// all is no bound for each.
const all = math.MaxInt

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
	// said gives a finding for each text, with the same evidence and the same action for all
	said := func(ts []string, evidence, action string) []Finding {
		return each(ts, all, func(t string) Finding { return Finding{What: t, Evidence: evidence, Action: action} })
	}
	add("Live tests that failed", each(r.Live, all, func(t live.Test) Finding {
		if t.Result != live.Fail {
			return Finding{}
		}
		return plan(t.Name+": "+cell(t.Cause), "limit: "+t.Limit+"; the event stream is "+code(t.Record), "repair what the cause names, then run "+code("se bench --live"))
	}))
	if r.Overhaul != nil { // the overhaul comes first (LN2.6)
		r.Overhaul.classes(add, said)
	}
	add("Risks that came true", said(r.CameTrue, "its check says so", "do its fallback"))
	add("Tests that the impact check missed", said(r.MissedTests, "it failed at a release only", "add the missing input to the test's impact"))
	add("Costly steps", each(shares, TopSteps, func(s Share) Finding {
		if s.Part < CostlyAt || s.What == Thinking {
			return Finding{}
		}
		return plan(code(s.What), fmt.Sprintf("%s of the working time in %s", percent(s.Part), count(s.Runs, "run", "runs")), "make it faster, or run it less often")
	}))
	add("Commands that failed again and again", each(same, mostTold, func(a Again) Finding {
		if a.Failed*2 < a.Runs {
			return Finding{}
		}
		return plan(code(short(a.Text, 90)), fmt.Sprintf("%d runs in the same words, %d failed", a.Runs, a.Failed), "find why it fails, and say it in the refusal or the guidance")
	}))
	add(stepsRepeat, each(seqs, mostTold, func(s Sequence) Finding {
		if s.Count < RepeatMin || !toolable(s) {
			return Finding{}
		}
		return plan(sequence(s), count(s.Count, "time", "times"), "build one tool for it")
	}))
	add("rules that refuse again and again", each(refusals, all, func(g Rule) Finding {
		if g.Count < RepeatMin {
			return Finding{}
		}
		return plan(code(g.Name), count(g.Count, "refusal", "refusals"), "tell the agent the rule before the call; when the refusal is wrong, make it a test")
	}))
	add("rules that cost more than they save", each(Worths(r.Chats), all, func(w Worth) Finding {
		if !w.Costs() {
			return Finding{}
		}
		return plan(code(w.Name), fmt.Sprintf("%d of %s ran later in the same words; %s lost", w.Same, count(w.Refusals, "refused call", "refused calls"), took(w.Lost)),
			"narrow its pattern, with these calls as its tests; leave it on")
	}))
	add("rules that were overridden", each(overrides, all, func(g Rule) Finding {
		return plan(code(g.Name), count(g.Count, "override", "overrides"), "fix the rule, or switch it on again")
	}))
	add("Rules that are switched off", each(r.SwitchedOff, all, func(s string) Finding {
		return plan(code(s), "switched off in this project", "fix the rule, or remove it")
	}))
	add(scriptsClass, each(Dispositions(r.Scripts), all, Disposed.finding))
	add("Corrections without a rule", said(r.Corrections, "you said it, and nothing checks it", "make it a rule"))
	add(redoneClass, each(r.Redone, mostTold, Redone.finding))
	add(unusedClass, each(r.Unused, all, Unused.finding))
	add(leftBranches, append(each(r.Leftover, all, func(b string) Finding {
		return plan(code(b), "every commit of it is on the default branch", code("git branch -d "+b))
	}), each(r.Squashed, all, func(b string) Finding { // git branch -d refuses it, as its commits are on no other branch
		return plan(code(b), "its content is on the default branch, without its commits", code("git branch -D "+b))
	})...))
	add(missingLogs, each(r.Missing, all, func(m Missing) Finding { return plan(m.What, m.Why, m.Remedy) }))
	return out
}

// kinds counts the hotspots of each kind.
func (o Overhaul) kinds() map[string]int {
	n := map[string]int{}
	for _, h := range o.Hotspots {
		n[h.Kind]++
	}
	return n
}

// classes adds the classes of an overhaul.
func (o Overhaul) classes(add func(string, []Finding), said func([]string, string, string) []Finding) {
	one := func(name string, n int, what, evidence, action string) {
		if n > 0 {
			add(name, said([]string{what}, evidence, action))
		}
	}
	add("Central files", each(o.Hotspots, mostTold, func(h Hotspot) Finding {
		if h.Kind != Central {
			return Finding{}
		}
		return plan(code(h.File), fmt.Sprintf("%.0f %% of the packages rebuild; %s changed it", h.Reach*100, count(h.Cards, "card", "cards")), "split it by owner")
	}))
	copied, old, never := o.kinds()[Copy], o.kinds()[Old], len(o.NeverFired)
	const table = "see the table of the overhaul"
	one("Copies", copied, count(copied, "group of files that are copies", "groups of files that are copies"), table, "keep one file of each group, or write down why more stay")
	one("Old names", old, count(old, "file has an old name", "files have old names"), table, "rename each, or remove what is old")
	add("Budgets that are exceeded", said(o.OverBudget, "the note of its test", "one work item: make it cheaper, or change the budget and say why"))
	one(neverClass, never, count(never, "rule", "rules")+": [["+slug(neverClass)+"\\|the list]]", "no refusal and no open finding",
		"nothing by itself; a rule of the list that has nothing to guard in this project can go off")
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
	return len(slices.DeleteFunc(slices.Clone(s.Verbs), func(v string) bool {
		return !strings.Contains(v, " ") // a tool of the harness, or a quick program
	})) >= 2
}

func sequence(s Sequence) string {
	var out []string
	for _, v := range s.Verbs {
		out = append(out, code(v))
	}
	return strings.Join(out, " → ")
}
