package retro

import (
	"cmp"
	"fmt"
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

// Classes gives the findings of the report by class, those of an overhaul first and the missing logs last. Empty classes are left out.
func Classes(r Report) []Class {
	shares, _ := Shares(r.Chats)
	same, seqs := Repeats(r.Chats, RepeatMin)
	refusals, overrides, _ := Guards(r.Chats, r.Ops)
	var out []Class
	add := func(name string, fs []Finding) {
		if len(fs) > 0 {
			out = append(out, Class{name, fs})
		}
	}
	var fs []Finding
	for _, t := range r.Live {
		if t.Result == live.Fail {
			fs = append(fs, plan(t.Name+": "+cell(t.Cause), "limit: "+t.Limit+"; the event stream is "+code(t.Record), "repair what the cause names, then run "+code("se bench --live")))
		}
	}
	add("Live tests that failed", fs)
	if r.Overhaul != nil { // the overhaul comes first (LN2.6)
		out = append(out, overhaulClasses(*r.Overhaul)...)
	}
	fs = nil
	for _, t := range r.CameTrue {
		fs = append(fs, plan(t, "its check says so", "do its fallback"))
	}
	add("Risks that came true", fs)

	fs = nil
	for _, t := range r.MissedTests {
		fs = append(fs, plan(t, "it failed at a release only", "add the missing input to the test's impact"))
	}
	add("Tests that the impact check missed", fs)

	fs = nil
	for _, s := range shares {
		if len(fs) == TopSteps || s.Part < CostlyAt {
			break
		}
		if s.What == Thinking {
			continue
		}
		fs = append(fs, plan(code(s.What), fmt.Sprintf("%s of the working time in %s", percent(s.Part), count(s.Runs, "run", "runs")),
			"make it faster, or run it less often"))
	}
	add("Costly steps", fs)

	fs = nil
	for _, a := range same {
		if len(fs) == mostTold {
			break
		}
		if a.Failed*2 >= a.Runs {
			fs = append(fs, plan(code(short(a.Text, 90)), fmt.Sprintf("%d runs in the same words, %d failed", a.Runs, a.Failed),
				"find why it fails, and say it in the refusal or the guidance"))
		}
	}
	add("Commands that failed again and again", fs)

	fs = nil
	for _, s := range seqs {
		if len(fs) == mostTold {
			break
		}
		if s.Count >= RepeatMin && toolable(s) {
			fs = append(fs, plan(sequence(s), count(s.Count, "time", "times"), "build one tool for it"))
		}
	}
	add(stepsRepeat, fs)

	fs = nil
	for _, g := range refusals {
		if g.Count >= RepeatMin {
			fs = append(fs, plan(code(g.Name), count(g.Count, "refusal", "refusals"),
				"tell the agent the rule before the call; when the refusal is wrong, make it a test"))
		}
	}
	add("Guards that refuse again and again", fs)

	fs = nil
	for _, w := range Worths(r.Chats) {
		if w.Costs() {
			fs = append(fs, plan(code(w.Name), fmt.Sprintf("%d of %s ran later in the same words; %s lost", w.Same, count(w.Refusals, "refused call", "refused calls"), took(w.Lost)),
				"narrow its pattern, with these calls as its tests; leave it on"))
		}
	}
	add("Guards that cost more than they save", fs)

	fs = nil
	for _, g := range overrides {
		fs = append(fs, plan(code(g.Name), count(g.Count, "override", "overrides"), "fix the guard, or switch it on again"))
	}
	add("Guards that were overridden", fs)

	fs = nil
	for _, s := range r.SwitchedOff {
		fs = append(fs, plan(code(s), "switched off in this project", "fix the rule, or remove it"))
	}
	add("Rules that are switched off", fs)

	fs = nil
	for _, d := range Dispositions(r.Scripts) {
		fs = append(fs, d.finding())
	}
	add(scriptsClass, fs)

	fs = nil
	for _, c := range r.Corrections {
		fs = append(fs, plan(c, "you said it, and nothing checks it", "make it a rule"))
	}
	add("Corrections without a rule", fs)

	fs = nil
	for _, d := range told(r.Redone) {
		fs = append(fs, d.finding())
	}
	add(redoneClass, fs)
	add(unusedClass, dropping(r.Unused))

	fs = nil
	for _, b := range r.Leftover {
		fs = append(fs, plan(code(b), "every commit of it is on the default branch", code("git branch -d "+b)))
	}
	for _, b := range r.Squashed { // git branch -d refuses it, as its commits are on no other branch
		fs = append(fs, plan(code(b), "its content is on the default branch, without its commits", code("git branch -D "+b)))
	}
	add(leftBranches, fs)

	fs = nil
	for _, m := range r.Missing {
		fs = append(fs, plan(m.What, m.Why, m.Remedy))
	}
	add(missingLogs, fs)
	return out
}

func overhaulClasses(o Overhaul) []Class {
	var out []Class
	kinds := map[string]int{}
	var central []Finding
	for _, h := range o.Hotspots {
		kinds[h.Kind]++
		if h.Kind == Central && len(central) < mostTold {
			central = append(central, plan(code(h.File), fmt.Sprintf("%.0f %% of the packages rebuild; %s changed it", h.Reach*100, count(h.Cards, "card", "cards")),
				"split it by owner"))
		}
	}
	if len(central) > 0 {
		out = append(out, Class{"Central files", central})
	}
	if n := kinds[Copy]; n > 0 {
		out = append(out, Class{"Copies", []Finding{plan(count(n, "group of files that are copies", "groups of files that are copies"), "see the table of the overhaul", "keep one file of each group, or write down why more stay")}})
	}
	if n := kinds[Old]; n > 0 {
		out = append(out, Class{"Old names", []Finding{plan(count(n, "file has an old name", "files have old names"), "see the table of the overhaul", "rename each, or remove what is old")}})
	}
	var fs []Finding
	for _, t := range o.Principles {
		if n := t.Open(); n > 0 && !strings.EqualFold(t.Name, "locality") {
			fs = append(fs, plan(t.Name, count(n, "place without a written reason", "places without a written reason"), "fix the first rows of its table; write the reason where one holds"))
		}
	}
	if len(fs) > 0 {
		out = append(out, Class{"Design principles", fs})
	}
	if len(o.OverBudget) > 0 {
		fs = nil
		for _, w := range o.OverBudget {
			fs = append(fs, plan(w, "the note of its test", "one work item: make it cheaper, or change the budget and say why"))
		}
		out = append(out, Class{"Budgets that are exceeded", fs})
	}
	if len(o.NeverFired) > 0 {
		out = append(out, Class{neverClass, []Finding{plan(count(len(o.NeverFired), "rule", "rules")+": [["+slug(neverClass)+"\\|the list]]", "no refusal and no open finding",
			"nothing by itself; a rule of the list that has nothing to guard in this project can go off")}})
	}
	return out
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
