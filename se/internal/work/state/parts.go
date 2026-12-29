package state

import (
	"fmt"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// byRule says whether the paragraph after "Skipped:" has the words of one of the rules and more, which say why it holds here.
func byRule(rules []string, para string) bool {
	said := " " + squeeze(para) + " "
	return slices.ContainsFunc(rules, func(rule string) bool {
		before, after, ok := strings.Cut(said, " "+squeeze(rule)+" ")
		return ok && says(before+" "+after)
	})
}

// partsOut says whether each paragraph "Skipped: ..." of the text goes by a rule for a part of the output, and gives the headings that go with
// those parts.
func partsOut(h msg.Hold, text string) (gone []string, byRules bool) {
	for _, at := range beganSkip.FindAllStringIndex(text, -1) {
		para, _, _ := strings.Cut(strings.TrimSpace(text[at[1]:]), "\n\n")
		if next := beganSkip.FindStringIndex(para); next != nil {
			para = para[:next[0]]
		}
		i := slices.IndexFunc(h.SkipPart, func(p msg.HoldPart) bool { return byRule([]string{p.Rule}, para) })
		if i < 0 {
			return nil, false
		}
		gone = append(gone, h.SkipPart[i].Sections...)
	}
	return gone, true
}

// throughSay tells what the section of a trace has.
func throughSay(h msg.Hold) string {
	var by []string
	for _, r := range h.Through.By {
		by = append(by, r.Prefix+"<number> of "+r.From)
	}
	return fmt.Sprintf(`below %q a line for each of them such as "- %s1: %s1": what it is reached through, %s. SE refuses a line that goes straight to %[5]s<number> of %[6]s, but where %[7]s has no %[3]s<number>: there the line names the %[5]s<number>`,
		h.Through.Section, h.Names[0].Prefix, h.Through.By[0].Prefix, strings.Join(by, " or "), h.Through.Not.Prefix, h.Through.Not.From, h.Through.By[0].From)
}

// throughFaults gives the items that the section of a trace does not reach through one of by, and those that jump over them. Where the first
// of by has no item, as after a step that was left out by its rule, there is nothing to go through: a rule that stands there alone carries not all.
func throughFaults(h msg.Hold, text string, f sio.Files) ([]string, error) {
	ids := func(r msg.HoldRef) ([]string, error) {
		t, err := textOf(f, r.From)
		return itemIDs(t, r.Prefix), err
	}
	var by []string
	for i, r := range h.Through.By {
		found, err := ids(r)
		if err != nil || i == 0 && len(found) == 0 {
			return nil, err
		}
		by = append(by, found...)
	}
	not, err := ids(h.Through.Not)
	if err != nil {
		return nil, err
	}
	body, _ := section(text, h.Through.Section)
	hasOne := func(l string, of []string) bool {
		return slices.ContainsFunc(of, func(id string) bool { return names(l, id) })
	}
	var none, jump []string
	for _, n := range h.Names {
		if n.Prefix == h.Through.Not.Prefix {
			continue
		}
		mine, err := ids(n)
		if err != nil {
			return nil, err
		}
		later, err := backlog(f, n.From, n.Prefix)
		if err != nil {
			return nil, err
		}
		for _, id := range mine {
			reached, direct := false, false
			for _, l := range strings.Split(body, "\n") {
				if names(l, id) {
					reached = reached || hasOne(l, by)
					direct = direct || !hasOne(l, by) && hasOne(l, not)
				}
			}
			switch {
			case later[id]:
			case direct:
				jump = append(jump, id)
			case !reached:
				none = append(none, id)
			}
		}
	}
	var out []string
	if len(jump) > 0 {
		out = append(out, fmt.Sprintf("%s has a direct link from %s to an element of %s: no path jumps to an element; name what each is reached through, such as %s",
			h.In, strings.Join(jump, ", "), h.Through.Not.From, by[0]))
	}
	if len(none) > 0 {
		out = append(out, fmt.Sprintf("%s reaches nothing from %s below %q: name what each is reached through, such as %s", h.In, strings.Join(none, ", "), h.Through.Section, by[0]))
	}
	return out, nil
}
