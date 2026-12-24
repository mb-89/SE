package retro

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"se/internal/errid/register"
	"se/internal/io/programs/quote"
	"se/internal/learn/live"
	"se/internal/learn/principles"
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
	// said plans the same action for each of the texts.
	said := func(evidence, action string) func(string) Finding {
		return func(t string) Finding { return plan(t, evidence, action) }
	}
	add("Live tests that failed", Each(Those(r.Live, func(t live.Test) bool { return t.Result == live.Fail }), func(t live.Test) Finding {
		return plan(t.Name+": "+cell(t.Cause), "limit: "+t.Limit+"; the event stream is "+code(t.Record), "repair what the cause names, then run "+code("se bench --live"))
	}))
	if r.Overhaul != nil { // the overhaul comes first (LN2.6)
		out = append(out, overhaulClasses(*r.Overhaul)...)
	}
	add("Risks that came true", Each(r.CameTrue, said("its check says so", "do its fallback")))
	add("Tests that the impact check missed", Each(r.MissedTests, said("it failed at a release only", "add the missing input to the test's impact")))
	costly := Those(shares, func(s Share) bool { return s.What != Thinking && s.Part >= CostlyAt })
	add("Costly steps", Each(first(TopSteps, costly), func(s Share) Finding {
		return plan(code(s.What), fmt.Sprintf("%s of the working time in %s", percent(s.Part), count(s.Runs, "run", "runs")), "make it faster, or run it less often")
	}))
	failing := Those(same, func(a Again) bool { return a.Failed*2 >= a.Runs })
	add("Commands that failed again and again", Each(first(mostTold, failing), func(a Again) Finding {
		return plan(code(short(a.Text, 90)), fmt.Sprintf("%d runs in the same words, %d failed", a.Runs, a.Failed), "find why it fails, and say it in the refusal or the guidance")
	}))
	often := Those(seqs, func(s Sequence) bool { return s.Count >= RepeatMin && toolable(s) })
	add(stepsRepeat, Each(first(mostTold, often), func(s Sequence) Finding {
		return plan(sequence(s), count(s.Count, "time", "times"), "build one tool for it")
	}))
	add("rules that refuse again and again", Each(Those(refusals, func(g Rule) bool { return g.Count >= RepeatMin }), func(g Rule) Finding {
		return plan(code(g.Name), count(g.Count, "refusal", "refusals"), "tell the agent the rule before the call; when the refusal is wrong, make it a test")
	}))
	add("rules that cost more than they save", Each(Those(Worths(r.Chats), Worth.Costs), func(w Worth) Finding {
		return plan(code(w.Name), fmt.Sprintf("%d of %s ran later in the same words; %s lost", w.Same, count(w.Refusals, "refused call", "refused calls"), took(w.Lost)),
			"narrow its pattern, with these calls as its tests; leave it on")
	}))
	add("rules that were overridden", Each(overrides, func(g Rule) Finding {
		return plan(code(g.Name), count(g.Count, "override", "overrides"), "fix the rule, or switch it on again")
	}))
	add("Rules that are switched off", Each(Each(r.SwitchedOff, code), said("switched off in this project", "fix the rule, or remove it")))
	add(scriptsClass, Each(Dispositions(r.Scripts), Disposed.finding))
	add("Corrections without a rule", Each(r.Corrections, said("you said it, and nothing checks it", "make it a rule")))
	add(redoneClass, Each(first(mostTold, r.Redone), Redone.finding))
	add(unusedClass, dropping(r.Unused))
	branches := func(evidence, flag string) func(string) Finding {
		return func(b string) Finding { return plan(code(b), evidence, code("git branch "+flag+" "+quote.Word(b))) }
	}
	add(leftBranches, append(Each(r.Leftover, branches("every commit of it is on the default branch", "-d")),
		Each(r.Squashed, branches("its content is on the default branch, without its commits", "-D"))...)) // -d refuses it, as its commits are on no other branch
	add(missingLogs, Each(r.Missing, func(m Missing) Finding { return plan(m.What, m.Why, m.Remedy) }))
	return out
}

// Each gives f of each x.
func Each[T, R any](xs []T, f func(T) R) []R {
	var out []R
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// Those gives the xs that ok says yes to.
func Those[T any](xs []T, ok func(T) bool) []T {
	return slices.DeleteFunc(slices.Clone(xs), func(x T) bool { return !ok(x) })
}

// first gives at most n of the xs.
func first[T any](n int, xs []T) []T { return xs[:min(n, len(xs))] }

func overhaulClasses(o Overhaul) []Class {
	var out []Class
	add := func(name string, fs ...Finding) {
		if len(fs) > 0 {
			out = append(out, Class{name, fs})
		}
	}
	add("Central files", Each(first(mostTold, o.of(Central)), func(h Hotspot) Finding {
		return plan(code(h.File), fmt.Sprintf("%.0f %% of the packages rebuild; %s changed it", h.Reach*100, count(h.Cards, "card", "cards")), "split it by owner")
	})...)
	if n := len(o.of(Copy)); n > 0 {
		add("Copies", plan(count(n, "group of files that are copies", "groups of files that are copies"), "see the table of the overhaul", "keep one file of each group, or write down why more stay"))
	}
	if n := len(o.of(Old)); n > 0 {
		add("Old names", plan(count(n, "file has an old name", "files have old names"), "see the table of the overhaul", "rename each, or remove what is old"))
	}
	add("Design principles", Each(Those(o.Principles, func(t principles.Table) bool { return t.Open() > 0 && !strings.EqualFold(t.Name, "locality") }), func(t principles.Table) Finding {
		return plan(t.Name, count(t.Open(), "place without a written reason", "places without a written reason"), "fix the first rows of its table; write the reason where one holds")
	})...)
	add("Budgets that are exceeded", Each(o.OverBudget, func(w string) Finding {
		return plan(w, "the note of its test", "one work item: make it cheaper, or change the budget and say why")
	})...)
	if n := len(o.NeverFired); n > 0 {
		add(neverClass, plan(count(n, "rule", "rules")+": [["+slug(neverClass)+"\\|the list]]", "no refusal and no open finding",
			"nothing by itself; a rule of the list that has nothing to guard in this project can go off"))
	}
	return out
}

const neverClass = "Rules that never fired"

// ruleWords says in words what the rule id expects, or what it is about.
func ruleWords(id string) string {
	for _, e := range register.Rules() {
		if e.ID.String() == id {
			return cmp.Or(e.Expects, strings.NewReplacer(".", " ", "-", " ").Replace(e.Name))
		}
	}
	return "a rule of this project"
}

// toolable says whether one tool could do the sequence: at least two of its steps run a program. The agent's own
// file tools alone are its normal work.
func toolable(s Sequence) bool {
	return len(Those(s.Verbs, func(v string) bool { return strings.Contains(v, " ") })) >= 2 // else a tool of the harness, or a quick program
}

func sequence(s Sequence) string { return strings.Join(Each(s.Verbs, code), " → ") }
