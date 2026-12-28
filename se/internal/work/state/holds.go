package state

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/msg"
)

// This file checks what the output of a step says (#Hold, step.cue). SE can check that an output says something, that
// it has its parts and that it names the items it must answer. It cannot check that the words are true.

// Missing gives what the output of a step does not say yet, one sentence each; none when it says all of it. It reads
// the files as they are now and runs nothing: the tests of a hold are the checkpoint's (TestCommand).
func Missing(holds []msg.Hold, f sio.Files) ([]string, error) {
	var out []string
	for _, h := range holds {
		if h.IfAny && answers(h) {
			if some, err := toAnswer(h, f); err != nil {
				return nil, err
			} else if !some {
				continue
			}
		}
		text, err := textOf(f, h.In)
		if err != nil {
			return nil, err
		}
		if len(words(text)) == 0 {
			out = append(out, h.In+" says nothing; it must have "+Asks(h))
			continue
		}
		if leftOut(h, text) {
			continue
		}
		if beganSkip.MatchString(text) {
			out = append(out, noRule(h))
		}
		plain := len(h.Sections)+len(h.Lines)+len(h.Names)+len(h.Register)+len(h.Titles) == 0 && h.Items == nil && h.Named == nil && h.Table == nil && !h.Verdict
		if (plain || h.Tests != "") && !says(text) {
			out = append(out, h.In+" says too little; it must have "+Asks(h))
		}
		seen := map[string]string{} // the text of a section -> its heading
		for _, s := range h.Sections {
			body, ok := section(text, s.Name)
			switch first, twice := seen[squeeze(body)]; {
			case !ok:
				out = append(out, fmt.Sprintf("%s has no heading %q: %s", h.In, s.Name, s.Says))
			case s.None && isNone(body):
			case s.Short && !tells(body), !s.Short && !says(body), squeeze(body) == squeeze(s.Says):
				out = append(out, fmt.Sprintf("%s says nothing below %q: %s", h.In, s.Name, s.Says))
			case twice:
				out = append(out, fmt.Sprintf("%s says the same below %q as below %q: %s", h.In, s.Name, first, s.Says))
			default:
				seen[squeeze(body)] = s.Name
			}
		}
		for _, l := range h.Lines {
			if v := cmp.Or(line(text, l.Name), inside(text, l.Name)); len(words(v)) == 0 && !(l.None && isNone(v)) {
				out = append(out, fmt.Sprintf(`%s has no line "%s: ...": %s`, h.In, l.Name, l.Says))
			}
		}
		if h.Items != nil {
			later := map[string]bool{}
			if h.IfAny && answers(h) {
				if later, err = backlogOf(h, f); err != nil {
					return nil, err
				}
			}
			out = append(out, itemFaults(holds, h, text, later)...)
			lack, err := unregistered(holds, h, text, f)
			if err != nil {
				return nil, err
			}
			out = append(out, lack...)
		}
		if h.Verdict {
			out = append(out, verdictFaults(h, text)...)
		}
		if h.Table != nil {
			out = append(out, tableFaults(h, text)...)
		}
		if h.Named != nil {
			out = append(out, namedFaults(h, text)...)
		}
		for _, n := range h.Titles {
			lack, err := untitled(h, n, text, f)
			if err != nil {
				return nil, err
			}
			out = append(out, lack...)
		}
		if len(h.Register) > 0 {
			lack, err := registerFaults(h, text, f)
			if err != nil {
				return nil, err
			}
			out = append(out, lack...)
		}
		for _, n := range h.Names {
			from, err := textOf(f, n.From)
			if err != nil {
				return nil, err
			}
			later, err := backlog(f, n.From, n.Prefix)
			if err != nil {
				return nil, err
			}
			also := ""
			if n.Also != "" {
				if also, err = textOf(f, n.Also); err != nil {
					return nil, err
				}
			}
			due, one, err := dueOf(n, from, later, f)
			if err != nil {
				return nil, err
			}
			own := h.IfAny && answers(h) // a result of its own: a word about it in another one is none
			has := func(id string) bool { return names(text+also, id) }
			if stepwise(n) { // a mention is no answer: the item stands here itself
				here := itemIDs(text, n.Prefix)
				has = func(id string) bool { return slices.Contains(here, id) }
			}
			var lack []string
			for _, id := range due {
				there := has(id)
				if own {
					there = slices.Contains(idsIn(holds, h, text), id)
				}
				if !there && !later[id] {
					lack = append(lack, id)
				}
			}
			if len(one) > 0 && !slices.ContainsFunc(one, has) {
				lack = append(lack, one[0])
			}
			if bare := noReason(from, n.Prefix, later); stepwise(n) && len(bare) > 0 {
				out = append(out, fmt.Sprintf(`%s puts %s into the backlog with no reason; write "Backlogged: " and why`, n.From, strings.Join(bare, ", ")))
			}
			if len(lack) > 0 && own {
				out = append(out, fmt.Sprintf(`%s has no result of its own for %s of %s; write a line such as "- %s: ..." for each: %s`, h.In,
					strings.Join(lack, ", "), n.From, lack[0], h.Items.Says))
			} else if len(lack) > 0 && stepwise(n) {
				out = append(out, fmt.Sprintf("%s has no item %s of %s: write it as a line of its own that begins with %s; a word about it in another item is none", h.In,
					strings.Join(lack, ", "), n.From, lack[0]))
			} else if len(lack) > 0 {
				out = append(out, fmt.Sprintf("%s does not name %s of %s: each %s there needs its answer here", orIn(h.In, n.Also),
					strings.Join(lack, ", "), n.From, n.Prefix+"<number>"))
			}
		}
	}
	return out, nil
}

// dueOf gives the items of the ref n that the output has to have now, and those of which it has to have one. from is the text that defines them.
func dueOf(n msg.HoldRef, from string, later map[string]bool, f sio.Files) (due, one []string, err error) {
	ids := slices.DeleteFunc(itemIDs(from, n.Prefix), func(id string) bool { return later[id] })
	if !stepwise(n) {
		return ids, nil, nil
	}
	read := func(p string) (text string) {
		if p != "" && err == nil {
			text, err = textOf(f, p)
		}
		return text
	}
	if n.After != "" {
		there := itemIDs(read(n.After), n.Prefix)
		ids = slices.DeleteFunc(ids, func(id string) bool { return !slices.Contains(there, id) })
	}
	finished := itemIDs(read(n.Done), n.Prefix)
	place, heading := PlaceOf(n.Last)
	aside := read(place)
	if heading != "" {
		aside, _ = section(aside, heading)
	}
	var open, set []string
	for _, id := range ids {
		switch {
		case slices.Contains(finished, id):
			due = append(due, id)
		case names(aside, id):
			set = append(set, id)
		default:
			open = append(open, id)
		}
	}
	switch {
	case len(open) == 0:
		return append(due, set...), nil, err
	case !n.One:
		return append(due, open...), nil, err
	}
	return due, open, err
}

// stepwise says whether the items of the ref go through several outputs one after the other.
func stepwise(n msg.HoldRef) bool { return n.After != "" || n.Done != "" || n.One || n.Last != "" }

// OneByOne says whether the output of the step grows item by item: it is not done again, it goes on with the next.
func OneByOne(holds []msg.Hold) bool {
	return slices.ContainsFunc(holds, func(h msg.Hold) bool { return slices.ContainsFunc(h.Names, stepwise) })
}

// noReason gives the items in the backlog of the text with no reason beside the word.
func noReason(text, prefix string, later map[string]bool) (out []string) {
	for _, id := range itemIDs(text, prefix) {
		body := item(text, prefix, id)
		if at := aBacklogged.FindStringIndex(body); later[id] && at != nil && !says(body[at[1]:]) {
			out = append(out, id)
		}
	}
	return out
}

// answers says whether the items of a hold are the answers to items of the same names in another output, as a result is to a
// requirement.
func answers(h msg.Hold) bool {
	return h.Items != nil && slices.ContainsFunc(h.Names, func(n msg.HoldRef) bool { return n.Prefix == h.Items.Prefix })
}

// toAnswer says whether an output that the hold names has an item that is not in the backlog. One that was left out, with a
// line "Skipped: ..." that says why, has none.
func toAnswer(h msg.Hold, f sio.Files) (bool, error) {
	later, err := backlogOf(h, f)
	if err != nil {
		return false, err
	}
	for _, n := range h.Names {
		text, err := textOf(f, n.From)
		if err != nil {
			return false, err
		}
		if !says(line(text, "Skipped")) && slices.ContainsFunc(itemIDs(text, n.Prefix), func(id string) bool { return !later[id] }) {
			return true, nil
		}
	}
	return false, nil
}

// backlogOf gives the items in the backlog of all outputs that the hold names.
func backlogOf(h msg.Hold, f sio.Files) (map[string]bool, error) {
	out := map[string]bool{}
	for _, n := range h.Names {
		later, err := backlog(f, n.From, n.Prefix)
		if err != nil {
			return nil, err
		}
		for id := range later {
			out[id] = true
		}
	}
	return out, nil
}

// beside gives the prefixes of the items that other holds ask for in the output of h: there an item of h ends too.
func beside(holds []msg.Hold, h msg.Hold) []string {
	var out []string
	for _, o := range holds {
		if o.In == h.In && o.Items != nil && o.Items.Prefix != h.Items.Prefix {
			out = append(out, o.Items.Prefix)
		}
	}
	return out
}

// Strange gives the names in the output of a step that nothing has: V9 in a user story, where the chapter before defines V1 to
// V3. It reads the documents and no code, where F1 can be the name of anything.
func Strange(holds []msg.Hold, f sio.Files) ([]string, error) {
	var out []string
	for _, h := range holds {
		if h.Tests != "" {
			continue
		}
		text, err := textOf(f, h.In)
		if err != nil {
			return nil, err
		}
		text = inCode.ReplaceAllString(text, " ")
		for _, n := range h.Names {
			from, err := textOf(f, n.From)
			if err != nil {
				return nil, err
			}
			has := itemIDs(from, n.Prefix)
			if len(has) == 0 {
				continue
			}
			var no []string
			for _, m := range regexp.MustCompile(`\b`+n.Prefix+`([0-9]+)\b`).FindAllStringSubmatch(text, -1) {
				i, _ := strconv.Atoi(m[1])
				if id := n.Prefix + strconv.Itoa(i); !slices.Contains(has, id) && !slices.Contains(no, id) {
					no = append(no, id)
				}
			}
			if len(no) > 0 {
				all := strings.Join(has, ", ")
				if len(has) > 3 {
					all = fmt.Sprintf("%d of them, %s to %s", len(has), has[0], has[len(has)-1])
				}
				out = append(out, fmt.Sprintf("%s names %s, and %s has %s", h.In, strings.Join(no, ", "), n.From, all))
			}
		}
	}
	return out, nil
}

// inCode is what stands as code in a text, on its own lines or between backquotes.
var inCode = regexp.MustCompile("(?ms)^\\s*```.*?^\\s*```|`[^`\n]*`")

// aBacklogged begins the text of an item that is in the backlog, after the marks of its line.
var aBacklogged = regexp.MustCompile(`(?i)^[\s:.|*_\]-]*backlogged\s*:`)

// backlog gives the items of the prefix that are in the backlog, of the file p or of the files below the folder p: each
// item of a file that says state: backlogged, and each item whose text begins with "Backlogged:".
func backlog(f sio.Files, p, prefix string) (map[string]bool, error) {
	out := map[string]bool{}
	names, err := f.List(strings.TrimSuffix(p, "/"))
	if err != nil {
		text, err := textOf(f, p)
		if err != nil {
			return nil, err
		}
		whole := false
		if front, ok := keep.Cut([]byte(text)); ok {
			whole = strings.TrimSpace(line(front.Head, "state")) == "backlogged"
			if id := strings.TrimSpace(line(front.Head, "id")); whole && id != "" {
				out[id] = true
			}
		}
		for _, id := range itemIDs(text, prefix) {
			if whole || aBacklogged.MatchString(item(text, prefix, id)) {
				out[id] = true
			}
		}
		return out, nil
	}
	for _, n := range names {
		if slices.Contains(Junk(), path.Base(n)) {
			continue
		}
		more, err := backlog(f, strings.TrimSuffix(p, "/")+"/"+path.Base(n), prefix)
		if err != nil {
			return nil, err
		}
		for id := range more {
			out[id] = true
		}
	}
	return out, nil
}

// Asks gives what a hold asks for, in words, for the person or the agent who writes the output.
func Asks(h msg.Hold) string {
	var parts []string
	for _, s := range h.Sections {
		parts = append(parts, fmt.Sprintf(`a heading %q: %s`, s.Name, s.Says))
	}
	if i := h.Items; i != nil {
		form := "- " + i.Prefix + "1: ..."
		if i.Results {
			form += " Result: pass."
		}
		for _, l := range i.Labels {
			form += " " + l.Name + ": ..."
		}
		t := fmt.Sprintf("items %q: %s", form, i.Says)
		if i.Optional {
			t += " (none, when there is none)"
		}
		for _, l := range i.Labels {
			t += "; " + l.Name + ": " + l.Says
		}
		if i.Results {
			t += `; "Result: open" for a check that only the person can do, on their own machine: Seen then says what you tried and what the person does`
		}
		parts = append(parts, t)
	}
	for _, l := range h.Lines {
		parts = append(parts, fmt.Sprintf(`a line "%s: ...": %s`, l.Name, l.Says))
	}
	if h.Verdict {
		parts = append(parts, fmt.Sprintf("a heading %q: %s", msg.PointsHeading, pointsSay), "a line "+verdictLines)
	}
	for _, n := range h.Names {
		each := "the name of each " + n.Prefix + "<number> of " + orThere(n.From, n.Also)
		if stepwise(n) {
			each = "an item for each " + n.Prefix + "<number> of " + n.From
		}
		if n.One {
			each += ", one after the other: the next one when the last one is in " + n.Done + "; one that is not done now goes into the backlog: begin its text in " + n.From + ` with "Backlogged: " and why`
		}
		if n.After != "" {
			each += " that is in " + n.After
		}
		if n.Last != "" {
			place, heading := PlaceOf(n.Last)
			each += fmt.Sprintf("; one that %s names below %q waits, and the others go on", place, heading)
		}
		parts = append(parts, each)
	}
	if n := h.Named; n != nil {
		t := "for each, a heading with its name: " + n.Says + "; below it"
		for i, l := range n.Labels {
			t += map[bool]string{true: "", false: ";"}[i == 0] + fmt.Sprintf(` a line "%s: ...": %s`, l.Name, l.Says)
		}
		parts = append(parts, t)
	}
	if h.Table != nil {
		parts = append(parts, "a table: "+h.Table.Says)
	}
	for _, n := range h.Titles {
		parts = append(parts, "the name of each item of "+orThere(n.From, n.Also))
	}
	for _, r := range h.Register {
		parts = append(parts, fmt.Sprintf("the ID of %s in %s, such as %s1; se raid add makes the entry, with its probability, its impact and where it comes from", r.Says, registerPath, r.Prefix))
	}
	if len(parts) == 0 {
		parts = append(parts, "its content")
	}
	if h.IfAny && answers(h) {
		return "for each " + h.Items.Prefix + "<number> of " + h.Names[0].From + " that is not in the backlog: " + strings.Join(parts, "; ")
	}
	for _, s := range h.Skip {
		parts = append(parts, fmt.Sprintf(`or a line "Skipped: %s. Here: ...", which says why that is so here`, strings.TrimSuffix(s, ".")))
	}
	return strings.Join(parts, "; ")
}

// beganSkip finds the line that leaves an output out.
var beganSkip = regexp.MustCompile(`(?im)^[\s>#*-]*Skipped\**\s*:`)

// noRule says why the line "Skipped: ..." in the output of h lets nothing go.
func noRule(h msg.Hold) string {
	if len(h.Skip) == 0 {
		return h.In + ` says "Skipped", and no rule of the process lets this output go`
	}
	var rules []string
	for _, q := range h.Skip {
		rules = append(rules, strconv.Quote(q))
	}
	return h.In + ` says "Skipped" with no rule of the process that lets it go, or without why the rule holds here; the rules: ` + strings.Join(rules, " or ")
}

// leftOut says whether the output is left out by a rule of the hold: a paragraph "Skipped: ..." has the words of the rule and
// more, which say why it holds here.
func leftOut(h msg.Hold, text string) bool {
	at := beganSkip.FindStringIndex(text)
	if at == nil {
		return false
	}
	para, _, _ := strings.Cut(strings.TrimSpace(text[at[1]:]), "\n\n")
	said := " " + squeeze(para) + " "
	return slices.ContainsFunc(h.Skip, func(rule string) bool {
		before, after, ok := strings.Cut(said, " "+squeeze(rule)+" ")
		return ok && says(before+" "+after)
	})
}

// ItemText is an item that an output defines, with its text.
type ItemText struct{ ID, Text string }

// ItemTexts gives the items that the text of the hold's output defines.
func ItemTexts(h msg.Hold, text string) []ItemText {
	if h.Items == nil {
		return nil
	}
	var out []ItemText
	for _, id := range itemIDs(text, h.Items.Prefix) {
		out = append(out, ItemText{id, strings.TrimSpace(strings.TrimLeft(item(text, h.Items.Prefix, id), ":.* "))})
	}
	return out
}

// itemFaults gives the faults of the items a hold defines, without those of the backlog in later.
func itemFaults(holds []msg.Hold, h msg.Hold, text string, later map[string]bool) []string {
	i := h.Items
	ids := idsIn(holds, h, text)
	if len(ids) == 0 && h.IfAny && answers(h) {
		return nil // Missing names each that has no result
	}
	if len(ids) == 0 && i.Optional {
		return nil
	}
	if len(ids) == 0 {
		return []string{fmt.Sprintf(`%s has no item; write lines such as "- %s1: ...": %s`, h.In, i.Prefix, i.Says)}
	}
	var out []string
	if i.Results && !h.IfAny && len(openIn(holds, h, text)) == len(ids) {
		out = append(out, h.In+` has only open results: do the checks that you can do, and write "Result: pass" or "Result: fail"`)
	}
	for _, id := range ids {
		if later[id] {
			continue
		}
		body := itemIn(holds, h, text, id)
		lead := body
		for _, l := range i.Labels {
			if at := labelAt(lead, l.Name); at >= 0 {
				lead = lead[:at]
			}
			switch value := label(body, l.Name, i.Labels); {
			case labelAt(body, l.Name) < 0:
				out = append(out, fmt.Sprintf(`%s of %s has no "%s: ...": %s`, id, h.In, l.Name, l.Says))
			case l.None && isNone(value):
			case l.Short && !tells(value), !l.Short && !says(value):
				out = append(out, fmt.Sprintf(`%s of %s: "%s:" says too little; write %s`, id, h.In, l.Name, l.Says))
			case !oneOf(l, value):
				out = append(out, fmt.Sprintf(`%s of %s: "%s:" has none of %s: %s`, id, h.In, l.Name, strings.Join(l.OneOf, ", "), l.Says))
			case l.Facets:
				if lack := unnamedFacets(lead, value); len(lack) > 0 {
					out = append(out, fmt.Sprintf(`%s of %s: "%s:" does not name the facet %s; write "%s: ..." for it: %s`, id, h.In, l.Name, strings.Join(lack, ", "), lack[0], l.Says))
				}
			}
		}
		if i.Results {
			switch r := words(label(body, "Result", i.Labels)); {
			case len(r) > 0 && strings.HasPrefix(r[0], "fail"):
				out = append(out, id+" of "+h.In+" failed: repair the build and look again, or change what "+id+" asks for")
			case len(r) == 0 || !strings.HasPrefix(r[0], "pass") && r[0] != resultOpen:
				out = append(out, id+` of `+h.In+` has no "Result: pass", "Result: fail" or "Result: open"`)
			}
		} else if len(words(lead)) < min(2, 3-len(i.Labels)) && !says(lead) {
			out = append(out, fmt.Sprintf("%s of %s says nothing: %s", id, h.In, i.Says))
		}
		if len(i.OneOf) > 0 && !slices.ContainsFunc(words(lead), func(w string) bool { return slices.Contains(i.OneOf, w) }) {
			out = append(out, fmt.Sprintf("%s of %s has none of the words %s: %s", id, h.In, strings.Join(i.OneOf, ", "), i.Says))
		}
	}
	return out
}

// resultOpen is the result of a check that only the person can do.
const resultOpen = "open"

// openIn gives the items of a hold whose result is open.
func openIn(holds []msg.Hold, h msg.Hold, text string) []string {
	var out []string
	for _, id := range idsIn(holds, h, text) {
		if r := words(label(itemIn(holds, h, text, id), "Result", h.Items.Labels)); len(r) > 0 && r[0] == resultOpen {
			out = append(out, id)
		}
	}
	return out
}

// Open gives the items that wait for a check of the person: "R4 of docs/acceptance.md".
func Open(holds []msg.Hold, f sio.Files) []string {
	var out []string
	for _, h := range holds {
		if h.Items == nil || !h.Items.Results {
			continue
		}
		text, err := textOf(f, h.In)
		if err != nil {
			continue
		}
		for _, id := range openIn(holds, h, text) {
			out = append(out, id+" of "+h.In)
		}
	}
	return out
}

// TestCommand gives what the project's tests must do at the end of the step ("fail" or "pass"), and the command that
// the hold's file names; "" for a step that runs no test.
func TestCommand(holds []msg.Hold, f sio.Files) (want, command string, err error) {
	for _, h := range holds {
		if h.Tests == "" {
			continue
		}
		text, err := textOf(f, h.Command)
		if err != nil {
			return "", "", err
		}
		return h.Tests, commandIn(line(text, "Test command")), nil
	}
	return "", "", nil
}

// endOfSentence is the full stop after a word. One after a space, a slash or a dot belongs to the command: it names a folder.
var endOfSentence = regexp.MustCompile("([^\\s./])\\.$")

// commandIn gives the command of a line's value: what stands between the first two backquotes, else the whole value with no
// marks around it and no full stop.
func commandIn(v string) string {
	if _, after, ok := strings.Cut(v, "`"); ok {
		if in, _, ok := strings.Cut(after, "`"); ok && strings.TrimSpace(in) != "" {
			return strings.TrimSpace(in)
		}
	}
	return endOfSentence.ReplaceAllString(strings.Trim(v, "`* "), "$1")
}

// Junk are the names of the folders that a build or a test run makes. They are no output of a step.
func Junk() []string {
	return []string{"__pycache__", ".pytest_cache", "node_modules", ".venv", "target", "dist", "coverage"}
}

// InJunk says whether the file p is in such a folder.
func InJunk(p string) bool {
	return slices.ContainsFunc(strings.Split(path.Dir(p), "/"), func(d string) bool { return slices.Contains(Junk(), d) })
}

// textOf gives the text of the file p, or of every text file below the folder p ("docs/"), joined; "" when missing. Of a
// part of a file ("SPEC.md#1. Stories") it gives that part.
func textOf(f sio.Files, p string) (string, error) {
	if file, heading := PlaceOf(p); heading != "" {
		return partText(f, file, heading)
	}
	b, err := f.Read(strings.TrimSuffix(p, "/"))
	if err == nil {
		if slices.Contains(b, 0) {
			return "", nil // no text
		}
		return asItem(strings.ReplaceAll(string(b), "\r\n", "\n")), nil
	}
	names, lerr := f.List(strings.TrimSuffix(p, "/"))
	if lerr != nil {
		if errors.Is(lerr, sio.ErrNotFound) && errors.Is(err, sio.ErrNotFound) {
			return "", nil
		}
		return "", err
	}
	var out []string
	for _, n := range names {
		if slices.Contains(Junk(), path.Base(n)) {
			continue
		}
		t, err := textOf(f, strings.TrimSuffix(p, "/")+"/"+path.Base(n))
		if err != nil {
			return "", err
		}
		out = append(out, t)
	}
	return strings.Join(out, "\n"), nil
}

// fillers gives the words that stand where a text is still to come.
func fillers() []string {
	return []string{"todo", "tbd", "tba", "xxx", "fixme", "lorem", "ipsum", "placeholder", "none", "null", "nil",
		"undefined", "na", "asdf"}
}

// words gives the words of a text in lower case, without fillers and single letters.
func words(text string) []string {
	var out []string
	empty := fillers()
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(w)) > 1 && !slices.Contains(empty, w) && strings.IndexFunc(w, unicode.IsLetter) >= 0 {
			out = append(out, w)
		}
	}
	return out
}

// idWord is the id of an item, such as r1: it says nothing by itself.
var idWord = regexp.MustCompile(`^[a-z]{1,2}[0-9]+$`)

// says says whether a text says something: three different words, or six different signs of a script that writes no
// blanks between words.
func says(text string) bool {
	seen, signs := map[string]bool{}, map[rune]bool{}
	for _, w := range words(text) {
		if !idWord.MatchString(w) {
			seen[w] = true
		}
	}
	for _, r := range text {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai) {
			signs[r] = true
		}
	}
	return len(seen) >= 3 || len(signs) >= 6
}

// tells says whether a short value is one: an id, a name or a number, no filler and no single letter.
func tells(value string) bool {
	return len(words(value)) > 0 || strings.IndexFunc(value, unicode.IsDigit) >= 0
}

func squeeze(s string) string { return strings.Join(words(s), " ") }

var heading = regexp.MustCompile(`^\s{0,3}(#{1,6})\s+(.*?)\s*#*\s*$`)

// ofChapter is the word of a heading that says which chapter it is of: "Chapter 1 · 1.9 Pitch".
var ofChapter = regexp.MustCompile(`(?i)^chapter\s+[0-9]+\W+`)

// section gives the text below the heading name, up to the next heading of its level or above, without the headings
// in it. A heading that starts with the name counts ("Parts of the tool"), as does a numbered one ("2. Parts").
func section(text, name string) (string, bool) {
	level, fence := 0, keep.Fence{}
	var out []string
	for _, l := range strings.Split(text, "\n") {
		code := fence.In(l)
		if m := heading.FindStringSubmatch(l); m != nil && !code {
			switch {
			case level > 0 && len(m[1]) <= level:
				return strings.Join(out, "\n"), true
			case level == 0 && strings.HasPrefix(squeeze(ofChapter.ReplaceAllString(m[2], ""))+" ", squeeze(name)+" "):
				level = len(m[1])
			}
			continue
		}
		if level > 0 {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n"), level > 0
}

// heads gives the headings of the text that section takes for the name.
func heads(text, name string) []string {
	fence := false
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if m := heading.FindStringSubmatch(l); m != nil && !fence && strings.HasPrefix(squeeze(ofChapter.ReplaceAllString(m[2], ""))+" ", squeeze(name)+" ") {
			out = append(out, m[2])
		}
	}
	return out
}

// lines gives the value of each line "<name>: <value>" of the text, as line reads the first one.
func lines(text, name string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`(?im)^[\s>#*-]*`+regexp.QuoteMeta(name)+`\**\s*:\**[ \t]*(.*)$`).FindAllStringSubmatch(text, -1) {
		out = append(out, strings.TrimSpace(m[1]))
	}
	return out
}

// line gives the value of the line "<name>: <value>"; list marks and bold around the name are allowed. A value on the
// next lines, as in a code block, counts too.
func line(text, name string) string {
	at := regexp.MustCompile(`(?im)^[\s>#*-]*` + regexp.QuoteMeta(name) + `\**\s*:\**[ \t]*(.*)$`).FindStringSubmatchIndex(text)
	if at == nil {
		return ""
	}
	if v := strings.TrimSpace(text[at[2]:at[3]]); v != "" {
		return v
	}
	for _, l := range strings.Split(text[at[1]:], "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "```") {
			return l
		}
	}
	return ""
}

// inside gives what stands behind "<name>:" at the start of a sentence inside a paragraph.
func inside(text, name string) string {
	m := regexp.MustCompile(`[.!?;]\s+` + regexp.QuoteMeta(name) + `:[ \t]*(.*)`).FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	return m[1]
}

// itemStart finds the lines that define an item of the prefix: "- R1: ...", "### R1 ...", "**R1** ...", "| R1 | ...".
func itemStart(prefix string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^[\s>#*|+-]*` + prefix + `([0-9]+)\b`)
}

// itemIDs gives the ids of the items that a text defines, in their order.
func itemIDs(text, prefix string) []string {
	var out []string
	for _, m := range itemStart(prefix).FindAllStringSubmatch(text, -1) {
		if n, _ := strconv.Atoi(m[1]); !slices.Contains(out, prefix+strconv.Itoa(n)) {
			out = append(out, prefix+strconv.Itoa(n))
		}
	}
	return out
}

// item gives the text of the item id: from its line to the next item or to the next heading that is no item.
func item(text, prefix, id string) string {
	starts := itemStart(prefix).FindAllStringSubmatchIndex(text, -1)
	for i, m := range starts {
		if n, _ := strconv.Atoi(text[m[2]:m[3]]); prefix+strconv.Itoa(n) != id {
			continue
		}
		end := len(text)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		return toHeading(text[m[1]:end])
	}
	return ""
}

// toHeading gives the text up to its first heading.
func toHeading(body string) string {
	if h := regexp.MustCompile(`(?m)^#{1,6}\s`).FindStringIndex(body); h != nil {
		return body[:h[0]]
	}
	return body
}

// begun is an item that begins in an output with the items of several holds: its prefix, its id, and where its line begins
// and its text begins.
type begun struct {
	prefix, id string
	line, text int
}

// begins gives the items of the prefixes in the text. Here a line must show that it begins an item, by a mark (of a list, a
// heading, a table or bold) or by a colon after the id, and it must not be a point below an item of another prefix: "Q1 asks
// for." on the second line of the result of F1 begins none, and so does "- Q1 was in the same run." below that result.
func begins(text string, prefixes []string) []begun {
	at := regexp.MustCompile(`(?m)^([ \t>]*)([#*|+-][ \t>#*|+-]*)?(` + strings.Join(prefixes, "|") + `)([0-9]+)\b(\**[ \t]*:)?`)
	var out []begun
	deep := 0 // how deep the last item stands
	for _, m := range at.FindAllStringSubmatchIndex(text, -1) {
		prefix, in := text[m[6]:m[7]], m[3]-m[2]
		if m[4] < 0 && m[10] < 0 || len(out) > 0 && out[len(out)-1].prefix != prefix && in > deep {
			continue
		}
		n, _ := strconv.Atoi(text[m[8]:m[9]])
		deep = in
		out = append(out, begun{prefix, prefix + strconv.Itoa(n), m[0], m[9]})
	}
	return out
}

// idsIn gives the ids of the items of the hold h in the text of its output. Items that answer others beside those of another
// hold must each begin as begins says.
func idsIn(holds []msg.Hold, h msg.Hold, text string) []string {
	if !h.IfAny || !answers(h) {
		return itemIDs(text, h.Items.Prefix)
	}
	var out []string
	for _, b := range begins(text, append(beside(holds, h), h.Items.Prefix)) {
		if b.prefix == h.Items.Prefix && !slices.Contains(out, b.id) {
			out = append(out, b.id)
		}
	}
	return out
}

// itemIn gives the text of the item id of the hold h in the text of its output. An item of another hold ends it too.
func itemIn(holds []msg.Hold, h msg.Hold, text, id string) string {
	others := beside(holds, h)
	if len(others) == 0 {
		return item(text, h.Items.Prefix, id)
	}
	all := begins(text, append(others, h.Items.Prefix))
	if !h.IfAny || !answers(h) { // the items of h begin as in any output
		for _, m := range itemStart(h.Items.Prefix).FindAllStringSubmatchIndex(text, -1) {
			n, _ := strconv.Atoi(text[m[2]:m[3]])
			all = append(all, begun{h.Items.Prefix, h.Items.Prefix + strconv.Itoa(n), m[0], m[3]})
		}
		slices.SortStableFunc(all, func(a, b begun) int { return a.text - b.text })
		all = slices.CompactFunc(all, func(a, b begun) bool { return a.text == b.text })
	}
	for i, b := range all {
		if b.id != id {
			continue
		}
		end := len(text)
		if i+1 < len(all) {
			end = max(b.text, all[i+1].line)
		}
		return toHeading(text[b.text:end])
	}
	return ""
}

// facetBefore ends with the mark of a facet at the start of a line: "d. ".
var facetBefore = regexp.MustCompile(`(?:^|\n)[\s>*-]*[a-z][.):]\s+\**$`)

// marksBefore ends at the start of a line, with the marks of a list, a table or bold.
var marksBefore = regexp.MustCompile(`(?:^|\n)[\s>#*|_+-]*$`)

// labelAt gives where the label "<name>:" of an item stands, -1 for nowhere: at the start of a line, or inside it with the capital of its
// name. The name of a facet ("d. Why: a link") is no label, nor is a word of a sentence ("who, when and why: ...").
func labelAt(text, name string) int {
	for _, at := range regexp.MustCompile(`(?i)(^|[^\pL])(`+regexp.QuoteMeta(name)+`)\**\s*:`).FindAllStringSubmatchIndex(text, -1) {
		before := text[:at[4]]
		if marksBefore.MatchString(before) || !facetBefore.MatchString(before) && text[at[4]:at[4]+1] == name[:1] {
			return at[0]
		}
	}
	return -1
}

// label gives the text after the label "<name>:" up to the next label.
func label(text, name string, all []msg.Named) string {
	at := labelAt(text, name)
	if at < 0 {
		return ""
	}
	_, rest, _ := strings.Cut(text[at:], ":")
	end := len(rest)
	for _, l := range append([]msg.Named{{Name: "Result"}}, all...) {
		if i := labelAt(rest, l.Name); i >= 0 && l.Name != name {
			end = min(end, i)
		}
	}
	return rest[:end]
}

// Needs gives the places where a process keeps the requirements of its project, a file or a folder with "/": what its tests
// must name.
func Needs(holds []msg.Hold) []string {
	var out []string
	for _, h := range holds {
		if h.Tests == "" {
			continue
		}
		for _, n := range h.Names {
			if file, _ := PlaceOf(n.From); !slices.Contains(out, file) {
				out = append(out, file)
			}
		}
	}
	return out
}

// Traced says whether a document of the process traces the code file p with the text own: an output that must name items
// names the file, or its folder below a top one, or the file is such an output itself and names an item. doc is the
// document where a file can be named; "" when the process has none. read gives the text of a file, "" for none.
func Traced(holds []msg.Hold, p, own string, read func(p string) string) (doc string, ok bool) {
	dir := path.Dir(p) + "/"
	for _, h := range holds {
		for _, n := range h.Names {
			ids := itemIDs(read(n.From), n.Prefix)
			switch {
			case strings.HasSuffix(h.In, "/"):
				if strings.HasPrefix(p, h.In) && slices.ContainsFunc(ids, func(id string) bool { return names(own, id) }) {
					return doc, true
				}
			case len(h.Lines) > 0: // the document of the parts: it also names the test command
				text := read(h.In)
				if text != "" {
					doc, _ = PlaceOf(h.In)
				}
				if strings.Contains(text, p) || strings.Count(dir, "/") > 1 && strings.Contains(text, dir) {
					return doc, true
				}
			}
		}
	}
	return doc, false
}

// Lack is an item with no example, and the line of the text where it starts.
type Lack struct {
	ID   string
	Line int
}

// concrete is what an example has and words about it have not: a number, a name in code or in quotes, a file.
var concrete = regexp.MustCompile("[0-9]|`[^`]+`|\"[^\"]+\"|“[^”]+”|\\b[\\w-]+\\.[a-z]{2,4}\\b")

// anID is the name of an item, such as UC9: its digit is no value. In quotes it can be one: "B12".
var anID = regexp.MustCompile("(^|[^\"`“\\w.-])[A-Z]{1,2}[0-9]+\\b")

// NoExample gives the items of a hold that lack the example their label owes. It sees whether an example stands there, not
// whether it is a good one.
func NoExample(h msg.Hold, text string) []Lack {
	if h.Items == nil {
		return nil
	}
	var out []Lack
	for _, l := range h.Items.Labels {
		if !l.Example {
			continue
		}
		for _, id := range itemIDs(text, h.Items.Prefix) {
			if concrete.MatchString(anID.ReplaceAllString(label(item(text, h.Items.Prefix, id), l.Name, h.Items.Labels), "$1")) {
				continue
			}
			line := 0
			for _, m := range itemStart(h.Items.Prefix).FindAllStringSubmatchIndex(text, -1) {
				if n, _ := strconv.Atoi(text[m[2]:m[3]]); line == 0 && h.Items.Prefix+strconv.Itoa(n) == id {
					line = 1 + strings.Count(text[:m[2]], "\n")
				}
			}
			out = append(out, Lack{id, line})
		}
	}
	return out
}

// names says whether a text names the item id, also inside a name of code: "test_r1_finds", "TestR1Finds".
func names(text, id string) bool {
	prefix := strings.TrimRight(id, "0123456789")
	n := strings.TrimPrefix(id, prefix)
	return regexp.MustCompile(`(?:(?:^|[^A-Za-z0-9])(?i:` + prefix + `)|[a-z]` + prefix + `)0*` + n + `(?:[^0-9]|$)`).MatchString(text)
}

// Files gives how many files are below the folder p, without the folders that a build makes.
func Files(f sio.Files, p string) int {
	p = strings.TrimSuffix(p, "/")
	names, err := f.List(p)
	if err != nil {
		return 0
	}
	n := 0
	for _, name := range names {
		name = path.Base(name)
		if slices.Contains(Junk(), name) {
			continue
		}
		if _, err := f.Read(p + "/" + name); err == nil {
			n++
		} else {
			n += Files(f, p+"/"+name)
		}
	}
	return n
}

// isNone says whether the value is "none".
func isNone(value string) bool {
	return strings.EqualFold(strings.Trim(value, " \t\r\n.*"), "none")
}

// oneOf says whether the value has one of the words that the label asks for, or a word that begins so.
func oneOf(l msg.Named, value string) bool {
	return len(l.OneOf) == 0 || slices.ContainsFunc(l.OneOf, func(w string) bool {
		return regexp.MustCompile(`(?i)(^|[^\pL\pN])` + regexp.QuoteMeta(w) + `\pL*($|[^\pN])`).MatchString(value)
	})
}

// orIn and orThere name an output and the other one that may answer in its place.
func orIn(in, also string) string {
	if also == "" {
		return in
	}
	return in + " or " + also
}

func orThere(from, also string) string {
	if also == "" {
		return from
	}
	return from + ", here or in " + also
}

// oneWord is a heading of one word in the file of an item: the name of a label.
var oneWord = regexp.MustCompile(`(?m)^#{2,6}[ \t]+(\pL+)[ \t]*$`)

// beginsWithID finds the lines that begin with an ID.
var beginsWithID = regexp.MustCompile(`(?m)^[ \t>#*|+-]*[A-Z]+[0-9]+\b`)

// asItem gives the text of a file that is one item, with its ID and its short fields in the front matter, as an item in a text has
// them. Any other text stays.
func asItem(text string) string {
	head, body, ok := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
	var f struct {
		ID, Type                string
		Phases, From, Qualities []string
	}
	if !ok || !strings.HasPrefix(text, "---\n") || yaml.Unmarshal([]byte(head), &f) != nil || f.Type == "" {
		return text
	}
	if m := entryID.FindString(f.ID); m == "" || m != f.ID || slices.Contains(itemIDs(body, strings.TrimRight(m, "0123456789")), m) {
		return text
	}
	body = beginsWithID.ReplaceAllString(body, "· $0") // the file defines one item: a line that begins with another ID is a mention
	out := "- " + f.ID + ": " + oneWord.ReplaceAllString(strings.TrimSpace(body), "$1:")
	fields := "\nKind: " + strings.Join(append([]string{f.Type}, f.Qualities...), "; ") + "\nPhase: " + strings.Join(f.Phases, ", ") + "\nFrom: " + strings.Join(f.From, ", ") + "\n"
	if i := regexp.MustCompile(`(?m)^#`).FindStringIndex(out); i != nil { // what stands below another heading is no part of the item
		return out[:i[0]] + fields + "\n" + out[i[0]:]
	}
	return out + fields
}

// facetAt begins a facet of an item: a line "a. Start: ...", also in a list.
var facetAt = regexp.MustCompile(`(?m)^[\s>*-]*([a-z])[.):]\s`)

// facetList is what names facets in a verification: "a.", "b, c. Test", "a to c:", "b and c:".
var facetList = regexp.MustCompile(`(?m)(?:^|[^\pL\pN])([a-z](?:\s*(?:,|to|and|–|-)\s*[a-z])*)\s*[.:)]`)

// unnamedFacets gives the facets of the lead of an item that the value of a label does not name. A value that begins with no facet is
// one for all of them, as "Test per facet" is. A facet in the backlog needs none.
func unnamedFacets(lead, value string) (lack []string) {
	value = strings.TrimLeft(value, " \t\r\n*->")
	lists := facetList.FindAllStringSubmatchIndex(value, -1)
	if len(lists) == 0 || lists[0][2] != 0 {
		return nil
	}
	named := map[string]bool{}
	for _, l := range lists {
		letters := regexp.MustCompile(`\b([a-z])\b|\bto\b|–|-`).FindAllString(value[l[2]:l[3]], -1)
		for i, w := range letters {
			switch {
			case len(w) == 1 && w != "-":
				named[w] = true
			case i > 0 && i+1 < len(letters):
				for c := letters[i-1][0]; c <= letters[i+1][0]; c++ {
					named[string(c)] = true
				}
			}
		}
	}
	for _, m := range facetAt.FindAllStringSubmatchIndex(lead, -1) {
		if name := lead[m[2]:m[3]]; !named[name] && !strings.HasPrefix(lead[m[1]:], "Backlogged:") {
			lack = append(lack, name)
		}
	}
	return lack
}

// tableFaults gives what the table of the hold h lacks: its first table counts.
func tableFaults(h msg.Hold, body string) []string {
	var head []string
	var rows [][]string
	for _, l := range strings.Split(body, "\n") {
		switch cells := rowCells(l); {
		case len(cells) < 2:
		case head == nil:
			head = cells
		case strings.Trim(strings.Join(cells, ""), ":- ") != "":
			rows = append(rows, cells)
		}
	}
	if head == nil {
		return []string{fmt.Sprintf("%s has no table: %s", h.In, h.Table.Says)}
	}
	plain := func(s string) string {
		return strings.Join(strings.Fields(strings.ToLower(strings.ReplaceAll(s, "*", ""))), " ") + " "
	}
	begins := func(cells []string, name string) bool {
		return slices.ContainsFunc(cells, func(c string) bool { return strings.HasPrefix(plain(c), plain(name)) })
	}
	var first, noRow, noColumn []string
	marked := false
	for _, r := range rows {
		first = append(first, r[0])
		marked = marked || strings.Join(r[1:], "") != ""
	}
	for _, n := range h.Table.Rows {
		if !begins(first, n) {
			noRow = append(noRow, n)
		}
	}
	for _, n := range h.Table.Columns {
		if !begins(head[1:], n) {
			noColumn = append(noColumn, n)
		}
	}
	var out []string
	if len(noRow) > 0 {
		out = append(out, fmt.Sprintf("the table in %s has no row for %s", h.In, strings.Join(noRow, ", ")))
	}
	if len(noColumn) > 0 {
		out = append(out, fmt.Sprintf("the table in %s has no column for %s", h.In, strings.Join(noColumn, ", ")))
	}
	if !marked {
		out = append(out, fmt.Sprintf("the table in %s has no mark", h.In))
	}
	return out
}
