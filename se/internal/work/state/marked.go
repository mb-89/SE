package state

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// This file is the one place that says what an item is where items go through several outputs, such as the packages of work: a line that begins
// with the ID and has the mark, which is one label of the hold (msg.HoldItems.Mark). Any other line with the ID is a mention, wherever it stands,
// and a mention answers nothing and cuts nothing.

// marked gives the items of the prefix in the text, in their order, each with the text after its ID. One in the backlog needs no mark.
func marked(text, prefix, mark string) []ItemText {
	type start struct {
		id       string
		line, at int
	}
	var all, items []start
	for _, m := range itemStart(prefix).FindAllStringSubmatchIndex(text, -1) {
		n, _ := strconv.Atoi(text[m[2]:m[3]])
		all = append(all, start{prefix + strconv.Itoa(n), m[0], m[3]})
	}
	for i, s := range all {
		end := len(text)
		if i+1 < len(all) {
			end = max(s.at, all[i+1].line)
		}
		own := toHeading(text[s.at:end])
		if labelAt(own, mark) < 0 && !aBacklogged.MatchString(own) || slices.ContainsFunc(items, func(o start) bool { return o.id == s.id }) {
			continue
		}
		items = append(items, s)
	}
	var out []ItemText
	for i, s := range items {
		end := len(text)
		if i+1 < len(items) {
			end = max(s.at, items[i+1].line)
		}
		out = append(out, ItemText{s.id, toHeading(text[s.at:end])})
	}
	return out
}

func idsOf(items []ItemText) (out []string) {
	for _, i := range items {
		out = append(out, i.ID)
	}
	return out
}

// mentioned says whether a line of the text begins with the ID, though it is no item.
func mentioned(text, prefix, id string) bool { return slices.Contains(itemIDs(text, prefix), id) }

// anyLabel begins a label of any name: "Stream:", "Checks handed on:".
var anyLabel = regexp.MustCompile(`(?:^|[\s.;,|(*])\p{Lu}\pL+(?: \pL+){0,3}\**\s*:`)

// noReason gives the items in the backlog with no reason: only what stands before the next label is one.
func noReason(items []ItemText) (out []string) {
	for _, i := range items {
		at := aBacklogged.FindStringIndex(i.Text)
		if at == nil {
			continue
		}
		why := i.Text[at[1]:]
		if l := anyLabel.FindStringIndex(why); l != nil {
			why = why[:l[0]]
		}
		if len(strings.FieldsFunc(why, func(r rune) bool { return !isWord(r) })) < 2 {
			out = append(out, i.ID)
		}
	}
	return out
}

// away gives the items of the ref n that are in the backlog of its place.
func away(n msg.HoldRef, from string, f sio.Files) (map[string]bool, error) {
	later, err := backlog(f, n.From, n.Prefix)
	if err != nil || n.Mark == "" {
		return later, err
	}
	for _, i := range marked(from, n.Prefix, n.Mark) {
		later[i.ID] = later[i.ID] || aBacklogged.MatchString(i.Text)
	}
	return later, nil
}

// defined gives the items that the ref n is about: those of its place.
func defined(n msg.HoldRef, from string) []string {
	if n.Mark == "" {
		return itemIDs(from, n.Prefix)
	}
	return idsOf(marked(from, n.Prefix, n.Mark))
}

// dueOf gives the items of the ref n that the output has to have now, and those of which it has to have one. from is the text that defines them.
func dueOf(n msg.HoldRef, from string, later map[string]bool, f sio.Files) (due, one []string, err error) {
	ids := slices.DeleteFunc(defined(n, from), func(id string) bool { return later[id] })
	in := func(o *msg.HoldOut) (out []string) {
		if o != nil && err == nil {
			var text string
			text, err = textOf(f, o.In)
			out = idsOf(marked(text, n.Prefix, o.Mark))
		}
		return out
	}
	if n.After != nil {
		there := in(n.After)
		ids = slices.DeleteFunc(ids, func(id string) bool { return !slices.Contains(there, id) })
	}
	finished, aside := in(n.Done), ""
	if place, heading := PlaceOf(n.Last); place != "" && err == nil {
		aside, err = textOf(f, place)
		if heading != "" {
			aside, _ = section(aside, heading)
		}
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

// OneByOne says whether the output of the step grows item by item: it is not done again, it goes on with the next.
func OneByOne(holds []msg.Hold) bool {
	return slices.ContainsFunc(holds, func(h msg.Hold) bool {
		return slices.ContainsFunc(h.Names, func(n msg.HoldRef) bool { return n.One || n.After != nil })
	})
}

// nothingDue says whether the hold asks for items of its own, and each of them is in the backlog.
func nothingDue(h msg.Hold, f sio.Files) (bool, error) {
	none := false
	for _, n := range h.Names {
		if !n.Own {
			continue
		}
		from, err := textOf(f, n.From)
		if err != nil {
			return false, err
		}
		later, err := away(n, from, f)
		if err != nil {
			return false, err
		}
		ids := defined(n, from)
		if slices.ContainsFunc(ids, func(id string) bool { return !later[id] }) {
			return false, nil
		}
		none = none || len(ids) > 0
	}
	return none, nil
}

// lackOf says which items the output has not, where each needs one of its own.
func lackOf(h msg.Hold, n msg.HoldRef, text string, lack []string) string {
	id, mark := lack[0], h.Items.Mark
	t := fmt.Sprintf(`%s has no item %s of %s: write a line that begins with %s and has "%s: ..." and the rest`, h.In, strings.Join(lack, ", "), n.From, id, mark)
	if mentioned(text, n.Prefix, id) {
		t += fmt.Sprintf(`; the line there that begins with %s has no "%s: ...", so SE takes it for a word about %s`, id, mark, id)
	}
	return t
}

// aCommit is the name of a commit: 7 to 40 signs.
var aCommit = regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)

// Commit is a commit that an item of an output names.
type Commit struct{ Item, In, ID string }

// Commits gives the commits that the outputs name at the labels that ask for one: the caller sees whether Git has them.
func Commits(holds []msg.Hold, f sio.Files) (out []Commit, err error) {
	for _, h := range holds {
		if h.Items == nil || !slices.ContainsFunc(h.Items.Labels, func(l msg.Named) bool { return l.Commit }) {
			continue
		}
		text, err := textOf(f, h.In)
		if err != nil {
			return nil, err
		}
		for _, id := range idsIn(holds, h, text) {
			for _, l := range h.Items.Labels {
				if c := aCommit.FindString(label(itemIn(holds, h, text, id), l.Name, h.Items.Labels)); l.Commit && c != "" {
					out = append(out, Commit{id, h.In, c})
				}
			}
		}
	}
	return out, nil
}
