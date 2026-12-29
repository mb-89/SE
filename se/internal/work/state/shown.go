package state

import (
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// This file reads what stands behind a question to the person, in the output of the step or in another place that the output points to.

// Parked is an item with a file of its own that is not done now: its first words, and why.
type Parked struct{ ID, What, Why string }

// PutOff gives the items that an output of the holds puts into the backlog, by their numbers. asked says whether one of the outputs has such a list.
func PutOff(holds []msg.Hold, f sio.Files) (out []Parked, asked bool, err error) {
	for _, h := range holds {
		for _, n := range h.Names {
			if !n.Files || n.Later == "" {
				continue
			}
			asked = true
			text, err := below(f, h.In+"#"+n.Later)
			if err != nil {
				return nil, false, err
			}
			at, err := fileNames(f, n.From, n.Prefix)
			if err != nil {
				return nil, false, err
			}
			away, _ := putAway(text, n.Prefix)
			for _, id := range inOrder(at, n.Prefix) {
				why, ok := away[id]
				if !ok {
					continue
				}
				card, err := textOf(f, at[id])
				if err != nil {
					return nil, false, err
				}
				out = append(out, Parked{id, firstWords(card), strings.Join(strings.Fields(why), " ")})
			}
		}
	}
	return out, asked, nil
}

// firstWords gives the first line of a text that is no heading, without the full stop.
func firstWords(text string) string {
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" && !heading.MatchString(l) {
			return strings.TrimSuffix(strings.TrimLeft(l, "-*> "), ".")
		}
	}
	return ""
}

// Ratings gives the entries of the register that the person decides on with the outputs of the holds, each with its rating, and the file where they
// stand; none for a step that asks for no such entry.
func Ratings(holds []msg.Hold, f sio.Files) (lines []string, where string, err error) {
	for _, h := range holds {
		if len(h.Person) == 0 || !slices.ContainsFunc(h.Register, func(r msg.HoldEntry) bool { return r.High }) {
			continue
		}
		text, err := textOf(f, h.In)
		if err != nil {
			return nil, "", err
		}
		rows, err := registerRows(f)
		if err != nil {
			return nil, "", err
		}
		for _, r := range h.Register {
			for _, id := range entriesIn(text, r.Prefix, rows) {
				row, ok := rows[id]
				if !ok || !r.High {
					continue
				}
				l := id + " " + row[2] + ": probability " + row[3] + ", impact " + row[4]
				for i, name := range []string{"tripwire", "fallback"} {
					if row[5+i] != "" {
						l += ", " + name + ": " + row[5+i]
					}
				}
				lines = append(lines, l)
			}
		}
	}
	if len(lines) > 0 {
		where, err = registerPlace(f)
	}
	return lines, where, err
}
