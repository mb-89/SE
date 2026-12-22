package state

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/vc"
)

// This file reads the verdicts of the gates (PS5.2). The line "Verdict:" in a report is the proposal of the reviewer. The
// verdict is a commit of the person with the trailers below, and nothing else passes a gate (F61.d).

// The words of a verdict.
const (
	Passed    = "passed"
	WithFixes = "passed with fixes"
	Failed    = "failed"
)

// The trailers of the commit of a verdict, beside those of a checkpoint. TrailerOf names the commit of the person's own
// verdict in a commit of SE that says that this verdict stands for the repaired text.
const (
	TrailerVerdict = "SE-Verdict"
	TrailerFix     = "SE-Fix"
	TrailerOf      = "SE-Verdict-Of"
	TrailerReview  = "SE-Review"  // in the checkpoint of a gate preparation: the review that a late change asks for
	TrailerBacklog = "SE-Backlog" // the answer of the person for a backlogged item: "keep F12 <file>" or "work F12 <file>"
)

// Verdict is the verdict of the person on a gate: the word, the name, the fixes, and its commit with its time.
type Verdict struct {
	Word, By string
	Fixes    []string
	Backlog  []Answer // the answer for each backlogged item
	Commit   string
	At       time.Time
	Of       string // the commit of the person's own verdict that this one carries on; "": it is that one
}

// Answer is what the person said of a backlogged item at a gate (F53.d): keep it backlogged, or work on it.
type Answer struct {
	Item, Path string
	Work       bool
}

// Text gives the answer as the value of its trailer.
func (a Answer) Text() string {
	word := "keep"
	if a.Work {
		word = "work"
	}
	return word + " " + a.Item + " " + a.Path
}

// answerOf reads the value of the trailer of an answer.
func answerOf(value string) (Answer, bool) {
	word, rest, _ := strings.Cut(value, " ")
	id, p, ok := strings.Cut(rest, " ")
	return Answer{Item: id, Path: p, Work: word == "work"}, ok && (word == "work" || word == "keep")
}

// Backlogged says whether the text of an item's file says that it is in the backlog.
func Backlogged(text string) bool {
	head, _, ok := strings.Cut(strings.TrimPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "---\n"), "\n---")
	return ok && backlogState.MatchString(head)
}

var backlogState = regexp.MustCompile(`(?m)^state:\s*backlogged\s*$`)

// Points gives the open points of a report, from the table in its section "Open points", and what is wrong with the
// section. A report with no such section has none: it was written before the reviews had one.
func Points(text string) ([]msg.OpenPoint, []string) {
	body, ok := section(text, msg.PointsHeading)
	if !ok {
		return nil, nil
	}
	return msg.Points(body)
}

// PointFaults gives what the open points of a review lack (PS2.12), for each hold with a verdict: each is whole, and a
// review that lets the chapter pass has none without a place to go. The end of the gate asks for them (Missing does not):
// a review that has its verdict stays as it is.
func PointFaults(holds []msg.Hold, f sio.Files) ([]string, error) {
	var out []string
	for _, h := range holds {
		if !h.Verdict {
			continue
		}
		text, err := textOf(f, h.In)
		if err != nil {
			return nil, err
		}
		if _, ok := section(text, msg.PointsHeading); !ok {
			out = append(out, fmt.Sprintf("%s has no heading %q: %s", h.In, msg.PointsHeading, pointsSay))
			continue
		}
		ps, faults := Points(text)
		for _, x := range faults {
			out = append(out, fmt.Sprintf("%q of %s %s", msg.PointsHeading, h.In, x))
		}
		v, _ := proposal(text)
		for _, p := range ps {
			for _, x := range p.Faults() {
				out = append(out, p.ID+" of "+h.In+" "+x)
			}
			if v.Word != Failed && !p.Settled() {
				to := "name an issue, a later chapter or backlog as its Disposition, or ask the person"
				if p.Disposition == "person" {
					to = "ask the person, and write what they say as its Disposition: an issue, a later chapter or backlog"
				}
				out = append(out, p.ID+" of "+h.In+" has no place to go: "+to)
			}
		}
	}
	return out, nil
}

// pointsSay tells what stands below the heading "Open points" of a review.
const pointsSay = `what the review leaves open, in the table "| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |" with "Criticality: high", "medium" or "low" in Problem, or the word none`

// Line gives the verdict as a line of text: "passed, by Kim".
func (v Verdict) Line() string { return v.Word + ", by " + v.By }

// verdictForm is the value of a line "Verdict:".
var verdictForm = regexp.MustCompile(`(?i)^[\s*]*(passed with fixes|passed|failed)\b[\s,;.:*-]*(?:by\b)?\s*(.*?)[\s*.]*$`)

// verdictOf reads the value of a line "Verdict:"; false for one with no word of a verdict or no name.
func verdictOf(value string) (Verdict, bool) {
	v, ok := givenIn(value)
	return v, ok && len(words(v.By)) > 0
}

// givenIn reads the value of the trailer of a verdict, which SE wrote with the name that Git gives: any name counts, also
// one of a single letter or sign, and one that a report takes for a filler, such as Null.
func givenIn(value string) (Verdict, bool) {
	m := verdictForm.FindStringSubmatch(value)
	if m == nil || m[2] == "" {
		return Verdict{}, false
	}
	return Verdict{Word: strings.ToLower(m[1]), By: m[2]}, true
}

// fixLine is a fix that a verdict names.
var fixLine = regexp.MustCompile(`(?im)^[\s>#*-]*Fix\**\s*:\**[ \t]*(\S.*?)\s*$`)

// Proposal gives the verdict that the report of a gate proposes, with its fixes; false when it proposes none.
func Proposal(holds []msg.Hold, f sio.Files) (Verdict, bool, error) {
	for _, h := range holds {
		if h.Verdict {
			text, err := textOf(f, h.In)
			if err != nil {
				return Verdict{}, false, err
			}
			v, ok := proposal(text)
			return v, ok, nil
		}
	}
	return Verdict{}, false, nil
}

func proposal(text string) (Verdict, bool) {
	v, ok := verdictOf(line(text, "Verdict"))
	if ok && v.Word == WithFixes {
		for _, m := range fixLine.FindAllStringSubmatch(text, -1) {
			v.Fixes = append(v.Fixes, m[1])
		}
	}
	return v, ok
}

// verdictFaults gives what the line of the verdict in the report text of the hold h lacks.
func verdictFaults(h msg.Hold, text string) []string {
	v, ok := proposal(text)
	switch {
	case !ok:
		return []string{h.In + " has no line " + verdictLines}
	case v.Word == WithFixes && len(v.Fixes) == 0:
		return []string{h.In + ` proposes "passed with fixes" and names no fix: write a line "Fix: ..." for each`}
	}
	return nil
}

// verdictLines are the lines that a report may have for its verdict.
const verdictLines = `"Verdict: passed, by <who>", "Verdict: passed with fixes, by <who>" with a line "Fix: ..." for each fix, or "Verdict: failed, by <who>"`

// Judged says whether the person gives a verdict on the step: it is a gate whose report has one.
func (s Step) Judged() bool {
	return slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Verdict })
}

// VerdictIn gives the verdict that the commit c records; false for none.
func VerdictIn(c sio.Commit) (Verdict, bool) {
	v, ok := givenIn(c.Trailers.Get(TrailerVerdict))
	if !ok {
		return Verdict{}, false
	}
	v.Commit, v.At, v.Of = c.ID, c.Date, c.Trailers.Get(TrailerOf)
	for _, t := range c.Trailers {
		if t.Key == TrailerFix {
			v.Fixes = append(v.Fixes, t.Value)
		}
		if a, ok := answerOf(t.Value); ok && t.Key == TrailerBacklog {
			v.Backlog = append(v.Backlog, a)
		}
	}
	return v, true
}

// judge finds the verdict that counts for each gate, and what waits for one. marks are the checkpoints, newest first, and
// ids gives the step of a trailer. A verdict counts while neither the report nor the gate preparation has a newer
// checkpoint: it is on the text that the person saw.
func (st *States) judge(steps []Step, marks []sio.Commit, ids map[string]string, f sio.Files, done map[string]bool) error {
	for _, s := range steps {
		if !s.Judged() || !done[s.ID] {
			continue
		}
		newer := "" // the step of the newest checkpoint of the gate and of what it reads
		review := ""
		var v Verdict
		for _, c := range marks {
			id := ids[c.Trailers.Get(vc.TrailerStep)]
			if id != s.ID && !slices.Contains(s.Inputs, id) {
				continue
			}
			newer = id
			if id == s.ID {
				v, _ = VerdictIn(c)
			}
			review = c.Trailers.Get(TrailerReview)
			break
		}
		if v.Word != "" {
			st.Verdicts[s.ID] = v
		}
		p, ok, err := Proposal(s.Holds, f)
		if err != nil {
			return err
		}
		switch {
		case v.Word == Failed:
			st.Waits[s.ID] = v.Line()
			for _, in := range s.Inputs {
				st.Waits[in] = s.ID + " " + v.Line() + ": repair the chapter, then end " + in + " again"
			}
		case v.Word == WithFixes && v.Of == "":
			for _, in := range s.Inputs {
				st.Waits[in] = s.ID + " " + v.Line() + ": make each fix, name it in the output of " + in + " with its place, and end " + in + " again: " + strings.Join(v.Fixes, "; ")
			}
		case v.Word != "":
		case newer != s.ID && review != "": // the person passed it before
			st.Waits[s.ID] = review
		case newer != s.ID:
			st.Waits[s.ID] = "its report is older than the gate preparation: a reviewer with a fresh context writes a new one"
		case ok:
			st.Judge = append(st.Judge, s.ID)
			st.Waits[s.ID] = "waits for the verdict of the person; the reviewer proposes: " + p.Word
		}
	}
	return nil
}

// Lacking gives the fixes that the text does not name.
func Lacking(fixes []string, text string) []string {
	return slices.DeleteFunc(slices.Clone(fixes), func(f string) bool { return strings.Contains(squeeze(text), squeeze(f)) })
}

// Text gives the text of the file p, or of every text file below the folder p.
func Text(f sio.Files, p string) (string, error) { return textOf(f, p) }
