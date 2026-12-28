package state

import (
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// This file makes the steps that are done once for each item of a plan (msg.Each): 7.1 of the package W3 is the step 7.1.W3. From there on it is a step
// like any other, so its state is read from the commits. The plan says which items there are, in which order, and what each waits for.

// Label names in the card of an item.
const (
	kindLabel    = "Kind"
	trivialLabel = "Trivial"
	filesLabel   = "Files"
	answerHead   = "Answer"
	filesPlace   = "<files>"
)

// Packages gives the steps with those of each item of their plan in the place of the one that the process has. A step with a plan that has no item
// yet stays as it is. An item in the backlog has no steps.
func Packages(steps []Step, f sio.Files) ([]Step, error) {
	if f == nil || !slices.ContainsFunc(steps, func(s Step) bool { return s.Each != nil }) {
		return steps, nil
	}
	made := map[string][]string{} // a step of the process -> those made of it
	var out []Step
	for i := 0; i < len(steps); {
		if steps[i].Each == nil || steps[i].Item != "" {
			out = append(out, steps[i])
			i++
			continue
		}
		j := i // the steps that stand side by side go through the plan item by item
		for j < len(steps) && steps[j].Each != nil && steps[j].Item == "" {
			j++
		}
		more, err := perItem(steps[i:j], f, made)
		if err != nil {
			return nil, err
		}
		out, i = append(out, more...), j
	}
	for i, s := range out {
		if s.Item != "" {
			continue
		}
		var in []string
		for _, id := range s.Inputs { // who reads such a step reads it for each item
			if ids, ok := made[id]; ok {
				in = append(in, ids...)
			} else {
				in = append(in, id)
			}
		}
		out[i].Inputs = in
	}
	return out, nil
}

// perItem gives the steps of one group for each item of their plan.
func perItem(group []Step, f sio.Files, made map[string][]string) ([]Step, error) {
	e := group[0].Each
	plan, err := textOf(f, e.Plan)
	if err != nil {
		return nil, err
	}
	cards, err := textOf(f, e.Cards)
	if err != nil {
		return nil, err
	}
	away, err := backlog(f, e.Cards, e.Prefix)
	if err != nil {
		return nil, err
	}
	items := slices.DeleteFunc(itemIDs(plan, e.Prefix), func(id string) bool { return away[id] })
	if len(items) == 0 {
		return group, nil
	}
	var out []Step
	taken := map[string]bool{} // a file has one owner: the first item of the plan that names it
	for _, w := range items {
		card := item(cards, e.Prefix, w)
		kind, trivial := strings.ToLower(squeeze(value(card, kindLabel))), strings.HasPrefix(squeeze(value(card, trivialLabel)), "yes")
		own := !slices.ContainsFunc([]string{"enabler", "spike", "tool"}, func(k string) bool { return strings.HasPrefix(kind, k) }) // in doubt the person
		fill := func(p string) string { return strings.ReplaceAll(p, "<"+e.Prefix+">", w) }
		stuck, err := textOf(f, fill(e.Stuck))
		if err != nil {
			return nil, err
		}
		parked := ""
		if answer, _ := section(stuck, answerHead); strings.TrimSpace(stuck) != "" && !says(answer) {
			parked = "parked: " + fill(e.Stuck) + " has no answer yet"
		}
		needs := idsOf(e.Prefix, label(item(plan, e.Prefix, w), e.Needs, nil))
		var files []string
		for _, p := range pathsOf(value(card, filesLabel)) {
			if !taken[p] {
				taken[p], files = true, append(files, p)
			}
		}
		for _, s := range group {
			if s.Each.Parks && strings.TrimSpace(stuck) == "" {
				continue
			}
			n := s
			n.ID, n.Of, n.Item, n.Name, n.RenamedFrom = s.ID+"."+w, s.ID, w, s.Name+" of "+w, nil
			n.Owns = nil
			for _, o := range s.Owns {
				if o == filesPlace { // what stands after it is the code of the whole project: of that an item owns what its card names
					n.Owns = append(n.Owns, files...)
					break
				}
				n.Owns = append(n.Owns, fill(o))
			}
			n.Inputs = nil
			for _, in := range s.Inputs {
				if s.Each.Parks && slices.ContainsFunc(group, func(g Step) bool { return g.ID == in }) {
					continue // it is the way out of them, at any time
				}
				if slices.ContainsFunc(group, func(g Step) bool { return g.ID == in }) {
					in += "." + w
				}
				n.Inputs = append(n.Inputs, in)
			}
			if s.Each.After != "" {
				for _, o := range needs {
					if o != w && slices.Contains(items, o) {
						n.Inputs = append(n.Inputs, s.Each.After+"."+o)
					}
				}
			}
			n.Card = squeeze(item(plan, e.Prefix, w)) + "\n" + squeeze(card)
			n.FindsIn = nil
			for _, o := range items {
				if s.Each.Finds != "" && o != w {
					n.FindsIn = append(n.FindsIn, strings.ReplaceAll(s.Each.Finds, "<"+e.Prefix+">", o))
				}
			}
			if !s.Each.Parks {
				n.Parked = parked
			}
			n.Holds = nil
			for _, h := range s.Holds {
				h.In, h.Command = fill(h.In), fill(h.Command)
				switch {
				case trivial: // it goes under the word on the plan
					h.Person = nil
				case !own && len(h.Person) > 0 && s.Each.Finds != "": // the design input of an enabler, a spike or a tool: an agent blesses it
					h.Person = nil
					h.Lines = append(slices.Clone(h.Lines), msg.Named{Name: "Blessed by", Says: "the agent that read it and did not write it"})
				}
				n.Holds = append(n.Holds, h)
			}
			out, made[s.ID] = append(out, n), append(made[s.ID], n.ID)
		}
	}
	return out, nil
}

// Trivial gives the items of the plan in the output of the step s that go to the merge with no word of the person of their own.
func Trivial(steps []Step, s Step, f sio.Files) ([]string, error) {
	i := slices.IndexFunc(steps, func(m Step) bool {
		return m.Each != nil && OwnerOf(s.Owns, m.Each.Plan) != "" || m.Each != nil && slices.Contains(s.Owns, m.Each.Plan)
	})
	if i < 0 {
		return nil, nil
	}
	e := steps[i].Each
	plan, err := textOf(f, e.Plan)
	if err != nil {
		return nil, err
	}
	cards, err := textOf(f, e.Cards)
	return slices.DeleteFunc(itemIDs(plan, e.Prefix), func(w string) bool {
		return !strings.HasPrefix(squeeze(value(item(cards, e.Prefix, w), trivialLabel)), "yes")
	}), err
}

// value gives the value of the label name in a card, to the next label of any name or the end of its line.
func value(card, name string) string {
	at := labelAt(card, name)
	if at < 0 {
		return ""
	}
	_, rest, _ := strings.Cut(card[at:], ":")
	rest, _, _ = strings.Cut(rest, "\n")
	if m := nextLabel.FindStringIndex(rest); m != nil {
		rest = rest[:m[0]]
	}
	return strings.TrimSpace(rest)
}

// nextLabel begins another label on the same line: "Files: a.go. Serves: F1".
var nextLabel = regexp.MustCompile(`[.;,|]?\s+\**[A-Z][a-z]+(?: [a-z]+)?\**:`)

// idsOf gives the items of the prefix that a text names.
func idsOf(prefix, text string) []string {
	return regexp.MustCompile(`\b`+prefix+`[0-9]+\b`).FindAllString(text, -1)
}

// pathsOf gives the paths of files and folders in the value of a label: each has a slash or an ending.
func pathsOf(text string) (out []string) {
	for _, p := range regexp.MustCompile("[\\s,;`*]+").Split(text, -1) {
		p = strings.TrimPrefix(strings.TrimRight(p, "."), "./")
		if p == "" || path.IsAbs(p) || strings.HasPrefix(p, "..") || !strings.Contains(p, "/") && path.Ext(p) == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}

// Finds gives the lines that the other items hand to the item of the step s: "for W3: ...".
func (s Step) Finds(f sio.Files) ([]string, error) {
	var out []string
	for _, p := range s.FindsIn {
		text, err := textOf(f, p)
		if err != nil {
			return nil, err
		}
		for _, m := range regexp.MustCompile(`(?im)^[\s>*-]*for\s+`+s.Item+`\b\**\s*:\s*(.+)$`).FindAllStringSubmatch(text, -1) {
			out = append(out, strings.TrimSpace(m[1])+" ("+p+")")
		}
	}
	return out, nil
}

// idle gives the steps that cannot begin yet: one of an item whose needs are not there, and what reads from it. It writes what they wait for, and
// which steps wait for a parked item: those hold up nothing else.
func (st *States) idle(steps []Step, holds func(string) bool, green map[string]bool) map[string]bool {
	out, byID := map[string]bool{}, map[string]Step{}
	for _, s := range steps {
		byID[s.ID] = s
		if green[s.ID] {
			continue
		}
		if s.Parked != "" {
			st.Parked[s.ID] = s.Parked
		}
		var wait []string
		for _, in := range s.Inputs {
			m := byID[in]
			switch {
			case st.Parked[in] != "":
				if s.Item != "" && st.Parked[s.ID] == "" {
					st.Parked[s.ID] = "it waits for " + in + ", which is " + strings.TrimPrefix(st.Parked[in], "it waits for ")
				}
			case out[in], s.Item != "" && !holds(in), m.Item != "" && !holds(in), s.Each != nil && s.Each.Blessed && !green[in]:
				wait = append(wait, in)
			}
		}
		if len(wait) > 0 {
			out[s.ID] = true
			if s.Item != "" && st.Waits[s.ID] == "" {
				st.Waits[s.ID] = "waits for " + strings.Join(wait, ", ")
			}
		}
		if p := st.Parked[s.ID]; p != "" && st.Waits[s.ID] == "" {
			st.Waits[s.ID] = p
		}
	}
	return out
}
