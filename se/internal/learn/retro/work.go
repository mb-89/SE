package retro

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Share is one kind of work with its part of the working time.
type Share struct {
	What         string
	Part         float64 // of the working time, 0 to 1
	Runs, Failed int
}

// Thinking is the share of the agent's own thinking and writing.
const Thinking = "the agent thinks and writes"

// Shares gives each kind of work with its part of the working time of all chats, the largest first, and the part of
// the whole time that the sessions waited for a message.
func Shares(chats []Chat) (shares []Share, wait float64) {
	by := map[string]*Share{}
	add := func(what string, d time.Duration) *Share {
		s := at(by, what)
		s.What, s.Part = what, s.Part+float64(d)
		return s
	}
	for _, c := range chats {
		if c.Think > 0 {
			add(Thinking, c.Think)
		}
		for _, k := range c.Calls {
			s := add(k.Verb, k.Share)
			s.Runs++
			if k.Failed || k.Refused != "" {
				s.Failed++
			}
		}
	}
	work, waited := sum(chats, Chat.Work), sum(chats, func(c Chat) time.Duration { return c.Wait })
	for _, s := range by {
		s.Part /= float64(max(work, 1))
	}
	shares = ranked(by, func(a, b Share) int { return cmp.Or(cmp.Compare(b.Part, a.Part), b.Runs-a.Runs) })
	return shares, share(waited, work+waited)
}

// sum adds up the time that f gives for each x.
func sum[T any](xs []T, f func(T) time.Duration) (all time.Duration) {
	for _, x := range xs {
		all += f(x)
	}
	return all
}

// share gives the part of all that d is, 0 to 1.
func share(d, all time.Duration) float64 { return float64(d) / float64(max(all, 1)) }

// at gives what by holds for the key, a new one the first time.
func at[T any](by map[string]*T, key string) *T {
	if by[key] == nil {
		by[key] = new(T)
	}
	return by[key]
}

// ranked gives what by holds in the order of less; the equal ones stand in the order of their keys.
func ranked[T any](by map[string]*T, less func(a, b T) int) []T {
	out := Each(slices.Sorted(maps.Keys(by)), func(k string) T { return *by[k] })
	slices.SortStableFunc(out, less)
	return out
}

// Slow is one slow call: the call, its chat and its part of the working time of all chats.
type Slow struct {
	Call
	Chat string
	Part float64
}

// Slowest gives the n calls that took longest, the slowest first. A call that took no time is none.
func Slowest(chats []Chat, n int) []Slow {
	var all []Slow
	work := sum(chats, Chat.Work)
	for _, c := range chats {
		for _, k := range c.Calls {
			if k.Took > 0 {
				all = append(all, Slow{k, c.ID, share(k.Share, work)})
			}
		}
	}
	slices.SortStableFunc(all, func(a, b Slow) int { return cmp.Compare(b.Took, a.Took) })
	return first(n, all)
}

// Again is one command that ran several times in the same words.
type Again struct {
	Text         string
	Runs, Failed int
	Part         float64 // of the working time
}

// Repeats gives the shell commands that ran at least atLeast times in the same words within one chat, the costliest
// first, and the sequences of steps that repeat.
func Repeats(chats []Chat, atLeast int) (same []Again, seqs []Sequence) {
	work := sum(chats, Chat.Work)
	var verbs [][]string
	for _, c := range chats {
		var vs []string
		by := map[string]*Again{}
		var order []string
		for _, k := range c.Calls {
			vs = append(vs, k.Verb)
			if k.Text == k.Verb && !strings.Contains(k.Text, " ") { // a tool call that shows no words of its own
				continue
			}
			a := at(by, k.Text)
			if a.Runs == 0 {
				a.Text = k.Text
				order = append(order, k.Text)
			}
			a.Runs++
			a.Part += float64(k.Share)
			if k.Failed {
				a.Failed++
			}
		}
		for _, t := range order {
			if by[t].Runs >= atLeast {
				same = append(same, *by[t])
			}
		}
		verbs = append(verbs, vs)
	}
	for i := range same {
		same[i].Part /= float64(max(work, 1))
	}
	slices.SortStableFunc(same, func(a, b Again) int { return cmp.Or(cmp.Compare(b.Part, a.Part), b.Runs-a.Runs) })
	return same, mine(verbs)
}

// OpLine is one line of the operation log .se/op.log (C06).
type OpLine struct {
	At                 time.Time
	Source, Op, Result string
	Details            []string
}

// OpLines reads the lines of the operation log from since on. A line in no known form is left out.
func OpLines(lines []string, since time.Time) []OpLine {
	var out []OpLine
	for _, l := range lines {
		f := strings.Split(l, "\t")
		if len(f) < 4 {
			continue
		}
		at, err := time.Parse(time.RFC3339, f[0])
		if err != nil || at.Before(since) {
			continue
		}
		out = append(out, OpLine{at, f[1], f[2], f[3], f[4:]})
	}
	return out
}

// Rule is what one rule did: how often, and what it said of one call, or the call.
type Rule struct {
	Name, Sample string
	Count        int
}

// Rules gives the refusals, the overrides and the calls that no rule could read, each by rule, most first. The
// chats show the refusals of the agent's calls. The operation log shows those of the person's commands, and those of
// the agent's calls only when no chat can be read.
func Rules(chats []Chat, op []OpLine) (refusals, overrides, unseen []Rule) {
	r, o, u := tally{}, tally{}, tally{}
	for _, c := range chats {
		for _, k := range c.Calls {
			if k.Refused != "" {
				r.add(k.Refused, k.Cause)
			}
		}
	}
	for _, l := range op {
		switch {
		case l.Result == "refused" && (l.Source != "hook" || len(chats) == 0):
			name := l.Op
			if l.Source == "hook" {
				name = strings.TrimPrefix(strings.Join(l.Details, " "), "module=")
			}
			r.add(short(name, 60), l.Op)
		case l.Result == "allowed" && len(l.Details) > 0:
			if g, _, ok := strings.Cut(l.Details[0], " off: "); ok && strings.HasPrefix(g, "sentinel.") {
				o.add(g, l.Op)
			}
			if w, ok := strings.CutPrefix(l.Details[0], "unguarded: "); ok {
				name, _, _ := strings.Cut(w, ",")
				if strings.HasPrefix(name, "an unknown variable") {
					name = "an unknown variable or substitution"
				}
				u.add(short(name, 60), l.Op)
			}
		}
	}
	return r.sorted(), o.sorted(), u.sorted()
}

// Unchecked is the result of a line of the operation log that says how many tool calls passed with no verdict of the sentinel, and why.
const Unchecked = "unchecked"

// Passed gives the times at which tool calls passed with no verdict of the sentinel, and how many calls that were.
func Passed(op []OpLine) (times []OpLine, calls int) {
	for _, l := range op {
		if l.Result == Unchecked && len(l.Details) > 1 {
			n, _ := strconv.Atoi(l.Details[0])
			times, calls = append(times, l), calls+n
		}
	}
	return times, calls
}

// Worth is what the refusals of one rule cost, and whether they changed what the agent did.
type Worth struct {
	Name     string
	Refusals int
	Same     int           // refused calls that ran later in the same chat in the same words: the refusal kept nothing away
	Again    int           // refusals of a chat whose next call the same rule refused: the agent did not learn from it
	Lost     time.Duration // the time from the refused call to the start of the next one
}

// Costs says whether the rule costs more than it saves: it refused often, and at least half of the refused calls ran
// later all the same. A rule is never switched off for it: its pattern takes too much, or its state comes too late.
func (w Worth) Costs() bool { return w.Refusals >= RepeatMin && w.Same*2 >= w.Refusals }

// Worths gives for each rule what its refusals of the agent's calls cost, the dearest first. The permission check of the
// harness is none of SE's, and a person can have said yes after it, so it is left out.
func Worths(chats []Chat) []Worth {
	by := map[string]*Worth{}
	for _, c := range chats {
		ran := map[string]bool{} // the calls that ran after the one at hand, by their words
		next := ""               // the rule that refused the call after it
		for _, k := range slices.Backward(c.Calls) {
			if k.Refused == "" {
				ran[k.Text], next = true, ""
				continue
			}
			if k.Refused != Permission {
				w := at(by, k.Refused)
				w.Name = k.Refused
				w.Refusals++
				w.Lost += k.Lost
				if ran[k.Text] && strings.Contains(k.Text, " ") { // else the call shows no words of its own
					w.Same++
				}
				if next == k.Refused {
					w.Again++
				}
			}
			next = k.Refused
		}
	}
	return ranked(by, func(a, b Worth) int { return cmp.Compare(b.Lost, a.Lost) })
}

type tally map[string]*Rule

func (t tally) add(name, sample string) {
	r := at(t, name)
	if r.Count++; r.Count == 1 {
		r.Name, r.Sample = name, sample
	}
}

func (t tally) sorted() []Rule { return ranked(t, func(a, b Rule) int { return b.Count - a.Count }) }

// total counts the calls of gs.
func total(gs []Rule) int {
	n := 0
	for _, g := range gs {
		n += g.Count
	}
	return n
}

// percent gives a share as the person reads it: "42 %", "0.4 %".
func percent(p float64) string {
	switch {
	case p <= 0:
		return "0 %"
	case p < 0.001:
		return "under 0.1 %"
	case p < 0.0995:
		return fmt.Sprintf("%.1f %%", p*100)
	}
	return fmt.Sprintf("%.0f %%", p*100)
}

// took gives a time as the person reads it: "3 min 20 s".
func took(d time.Duration) string {
	switch {
	case d < time.Second:
		return "under 1 s"
	case d < time.Minute:
		return fmt.Sprintf("%d s", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%d min %d s", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%d h %d min", int(d.Hours()), int(d.Minutes())%60)
}
