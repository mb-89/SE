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

// This file reads how a gate passes. A gate is an issue like every other: the agents write the preparation and the report on
// a branch and hand it in, the person blesses the issue, and the flow tool merges the branch. The message of that merge says
// who blessed it and when, and nothing else passes a gate (F61.d). The line "Verdict:" in a report is what the reviewer says.

// The words of the reviewer in the line "Verdict:".
const (
	Passed    = "passed"
	WithFixes = "passed with fixes"
	Failed    = "failed"
)

// The trailers that the flow tool writes into the message of a merge, beside SE-Step for the step of the issue.
const (
	TrailerIssue   = "SE-Issue"   // owner/name#n
	TrailerBlessed = "SE-Blessed" // "<login> <time>"
)

// TrailerReview stands in the checkpoint of a gate preparation: the review that a late change asks for. In a checkpoint of a
// gate it says that SE's checks were enough, so what was said of the gate before counts on.
const TrailerReview = "SE-Review"

// Bless is the bless of the person on the issue of a step, as the merge of its branch records it.
type Bless struct {
	By, Issue string
	Commit    string // the merge
	At        time.Time
}

// Line gives the bless in words: "blessed by kim on o/r#7".
func (b Bless) Line() string {
	if b.Issue == "" {
		return "blessed by " + b.By
	}
	return "blessed by " + b.By + " on " + b.Issue
}

// BlessIn gives the bless that the commit c records; false for none.
func BlessIn(c sio.Commit) (Bless, bool) {
	by, at, _ := strings.Cut(strings.TrimSpace(c.Trailers.Get(TrailerBlessed)), " ")
	if by == "" {
		return Bless{}, false
	}
	b := Bless{By: by, Issue: c.Trailers.Get(TrailerIssue), Commit: c.ID, At: c.Date}
	if t, err := time.Parse(time.RFC3339, at); err == nil {
		b.At = t
	}
	return b, true
}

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
// a review that has its bless stays as it is.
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

// Said is what the reviewer says in the line "Verdict:" of a report: the word, who, and the fixes.
type Said struct {
	Word, By string
	Fixes    []string
}

// verdictForm is the value of a line "Verdict:".
var verdictForm = regexp.MustCompile(`(?i)^[\s*]*(passed with fixes|passed|failed)\b[\s,;.:*-]*(?:by\b)?\s*(.*?)[\s*.]*$`)

// fixLine is a line "Fix:" of a report, also in a list.
var fixLine = regexp.MustCompile(`(?im)^[\s>#*-]*Fix\**\s*:\**[ \t]*(\S.*?)\s*$`)

// Proposal gives what the report of a gate says; false when it has no word of a verdict, or no name.
func Proposal(holds []msg.Hold, f sio.Files) (Said, bool, error) {
	for _, h := range holds {
		if h.Verdict {
			text, err := textOf(f, h.In)
			if err != nil {
				return Said{}, false, err
			}
			v, ok := proposal(text)
			return v, ok, nil
		}
	}
	return Said{}, false, nil
}

func proposal(text string) (Said, bool) {
	m := verdictForm.FindStringSubmatch(line(text, "Verdict"))
	if m == nil || len(words(m[2])) == 0 {
		return Said{}, false
	}
	v := Said{Word: strings.ToLower(m[1]), By: m[2]}
	if v.Word == WithFixes {
		for _, m := range fixLine.FindAllStringSubmatch(text, -1) {
			v.Fixes = append(v.Fixes, m[1])
		}
	}
	return v, true
}

// verdictFaults gives what the line of the verdict in the report text of the hold h lacks.
func verdictFaults(h msg.Hold, text string) []string {
	v, ok := proposal(text)
	switch {
	case !ok:
		return []string{h.In + " has no line " + verdictLines}
	case v.Word == WithFixes && len(v.Fixes) == 0:
		return []string{h.In + ` says "passed with fixes" and has no line "Fix: ..." that names one`}
	}
	return nil
}

// verdictLines are the lines that a report may have for its verdict.
const verdictLines = `"Verdict: passed, by <who>", "Verdict: passed with fixes, by <who>" with a line "Fix: ..." for each fix, or "Verdict: failed, by <who>"`

// Judged says whether the person decides on the step: it is a gate whose report has a verdict.
func (s Step) Judged() bool {
	return slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Verdict })
}

// judge finds the bless that counts for each gate, and what the others wait for. marks are the checkpoints and the merges of
// blessed steps, newest first, and ids gives the step of a trailer. A bless counts while neither the report nor the gate
// preparation has a newer checkpoint: it is on the text that the person saw. A checkpoint of the gate that says that SE's
// checks were enough lets the older word stand.
func (st *States) judge(steps []Step, marks []sio.Commit, ids map[string]string, f sio.Files, done map[string]bool) error {
	for _, s := range steps {
		if !s.Judged() || !done[s.ID] {
			continue
		}
		newer, review, carried := "", "", false // the step of the newest checkpoint that counts, and the review it asks for
		var b Bless
		blessed := false
		for _, c := range marks {
			id := ids[c.Trailers.Get(vc.TrailerStep)]
			if id != s.ID && !slices.Contains(s.Inputs, id) || carried && id != s.ID {
				continue
			}
			review = c.Trailers.Get(TrailerReview)
			if id == s.ID && review != "" {
				carried = true
				continue
			}
			newer = id
			if id == s.ID {
				b, blessed = BlessIn(c)
			}
			break
		}
		if blessed {
			st.Blessed[s.ID] = b
			continue
		}
		p, _, err := Proposal(s.Holds, f)
		switch {
		case err != nil:
			return err
		case newer != s.ID && review != "": // it was blessed before
			st.Waits[s.ID] = review
		case newer != s.ID:
			st.Waits[s.ID] = "its report is older than the gate preparation: a reviewer with a fresh context writes a new one"
		case p.Word == Passed:
			st.HandIn = append(st.HandIn, s.ID)
			st.Waits[s.ID] = "waits for the bless of its issue"
		default: // the reviewer found something: the agents repair it before the person sees the gate
			st.Waits[s.ID] = "the reviewer says " + strings.Join(append([]string{p.Word}, p.Fixes...), "; ") + ": repair the chapter, and end the gate preparation again"
			for _, in := range s.Inputs {
				st.Waits[in] = s.ID + ": " + st.Waits[s.ID]
			}
		}
	}
	return nil
}

// Text gives the text of the file p, or of every text file below the folder p.
func Text(f sio.Files, p string) (string, error) { return textOf(f, p) }
