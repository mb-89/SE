package app

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/learn/notes"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// This file gives what is in the backlog at a gate (F53.d): the items of the project, the packages that a plan puts off, the points that reviews sent there, and the notes
// that a preparation put there. Each gate asks for each of them.

// parked is a thing in the backlog.
type parked struct{ Name, What, Reason string }

// says names the thing for the person.
func (p parked) says() string { return strings.TrimSpace(p.Name + " " + p.What) }

// stands gives why the thing is in the backlog.
func (p parked) stands() string { return cmp.Or(p.Reason, "no reason given") }

// backlogged gives what is in the backlog at the gate g. A point and a note of an earlier gate leaves it when a later preparation says on a line with
// its name that it is done or dropped.
func backlogged(x sio.IO, g state.Step) ([]parked, error) {
	items, err := checks.Backlog(x)
	if err != nil {
		return nil, err
	}
	var out, sent []parked
	for _, it := range items {
		out = append(out, parked{Name: it.ID, What: it.Title, Reason: it.Reason})
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	off, err := putOffUpTo(x, model, g)
	if err != nil {
		return nil, err
	}
	for _, p := range off {
		if !slices.ContainsFunc(out, func(o parked) bool { return o.Name == p.Name }) { // its own page can say so too
			out = append(out, p)
		}
	}
	said := "" // what the preparations up to now say
	for _, s := range model {
		if e, ok := gateOf(model, s); ok && chapterNumber(e) <= chapterNumber(g) {
			text, err := outputOf(x, s)
			if err != nil {
				return nil, err
			}
			said += text + "\n"
			r, _, err := settled(x, s.ID)
			if err != nil {
				return nil, err
			}
			for _, n := range r.Entries {
				if n.Disposition == notes.Backlogged {
					sent = append(sent, parked{Name: n.Note, What: "(a note)", Reason: n.Fields["reason"]})
				}
			}
		}
		if s.Gate && chapterNumber(s) > 0 && chapterNumber(s) < chapterNumber(g) {
			report, err := outputOf(x, s)
			if err != nil {
				return nil, err
			}
			ps, _ := wstate.Points(report)
			for _, p := range ps {
				if p.Backlogged() {
					sent = append(sent, parked{Name: s.ID + " " + p.ID, What: p.Point, Reason: p.Fix})
				}
			}
		}
	}
	for _, p := range sent {
		if w, _ := became(said, p.Name); w != "done" && w != "dropped" {
			out = append(out, p)
		}
	}
	return out, nil
}

// putOffUpTo gives the packages that a plan puts off, in the chapters up to the gate g: each gate from the plan on names them until they are built.
func putOffUpTo(x sio.IO, model []state.Step, g state.Step) (out []parked, err error) {
	for _, e := range model {
		if !e.Gate || chapterNumber(e) == 0 || chapterNumber(e) > chapterNumber(g) {
			continue
		}
		for _, s := range state.ChapterSteps(model, e) {
			off, _, err := wstate.PutOff(s.Holds, x.Files)
			if err != nil {
				return nil, err
			}
			for _, p := range off {
				out = append(out, parked{Name: p.ID, What: p.What, Reason: p.Why})
			}
		}
	}
	return out, nil
}

// became gives what a text says that became of the thing with the name, such as "gate-5 OP2" or "n-12", on one line: done, dropped or
// open, or "" for a state in other words, and the line; no line for nothing. The last line with one of the three words counts.
func became(text, name string) (word, line string) {
	for _, l := range strings.Split(text, "\n") {
		rest, ok := l, true
		for _, n := range strings.Fields(name) { // each word of the name, in its order
			at := wordAt(rest, n)
			if ok = ok && at >= 0; ok {
				rest = rest[at:]
			}
		}
		if !ok {
			continue
		}
		if w := stateWord.FindString(l); w != "" {
			word, line = strings.ToLower(w), l
		} else if word == "" && strings.Trim(rest, " \t:;,.|*_-") != "" {
			line = l
		}
	}
	return word, line
}

// wordAt gives the end of the name in the text, where it stands as a word: n-2 is not in n-21. -1 for none.
func wordAt(text, name string) int {
	at := regexp.MustCompile(`(?:^|[^A-Za-z0-9-])` + regexp.QuoteMeta(name) + `(?:[^A-Za-z0-9-]|$)`).FindStringIndex(text)
	if at == nil {
		return -1
	}
	return min(at[1], strings.Index(text[at[0]:], name)+at[0]+len(name))
}
