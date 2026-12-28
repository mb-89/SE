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

// TrailerReview stands in the checkpoint of a gate preparation: the review that a late change asks for. In a checkpoint of a
// gate it says that SE's checks were enough, so what was said of the gate before counts on.
const TrailerReview = "SE-Review"

// sinceForm is the TrailerReview of a gate whose change a second agent reviewed alone and found right: an older yes stands. It names the
// commit that the change was measured from.
var sinceForm = regexp.MustCompile(`^review of the change only since ([0-9a-f]{7,64}), `)

// ReviewedSince gives the commit from which the small review of the checkpoint was measured; "" for a checkpoint with none.
func ReviewedSince(c sio.Commit) string {
	if m := sinceForm.FindStringSubmatch(c.Trailers.Get(TrailerReview)); m != nil {
		return m[1]
	}
	return ""
}

// carriesForm ends the TrailerReview of a gate for which SE's own checks were enough: the checkpoint whose word it carries on, and the one
// from which that was measured, when it was a small review itself. A squash keeps only the newest checkpoint of each step, so it has to
// name both.
var carriesForm = regexp.MustCompile(`; carries ([0-9a-f]{7,64})(?: ([0-9a-f]{7,64}))?$`)

// CarriesOn gives that end; root is "" for none.
func CarriesOn(word, root string) string { return strings.TrimRight("; carries "+word+" "+root, " ") }

// StandsOn gives the commits that a checkpoint of a gate with a TrailerReview rests on, the first that is there counts; none for one of an
// older SE, which names none.
func StandsOn(c sio.Commit) []string {
	if since := ReviewedSince(c); since != "" {
		return []string{since}
	}
	if m := carriesForm.FindStringSubmatch(c.Trailers.Get(TrailerReview)); m != nil {
		return slices.DeleteFunc(m[1:], func(id string) bool { return id == "" })
	}
	return nil
}

// ChecksOnly says whether the checkpoint only carries on what was said of the gate before: SE's own checks were enough.
func ChecksOnly(c sio.Commit) bool {
	return c.Trailers.Get(TrailerReview) != "" && ReviewedSince(c) == ""
}

// Bless is the bless of the person on the issue of a step, as the merge of its branch records it.
type Bless struct {
	By, Issue string
	Word      string // vc.ByPerson or vc.ByWords where the person gave it themselves
	Commit    string // the merge
	At        time.Time
}

// BlessIn gives the bless that the mark c records; false for none.
func BlessIn(c sio.Commit) (Bless, bool) {
	by := strings.TrimSpace(c.Trailers.Get(vc.TrailerBlessed))
	if by == "" {
		return Bless{}, false
	}
	b := Bless{By: by, Issue: c.Trailers.Get(vc.TrailerIssue), Commit: c.ID, At: c.Date, Word: c.Trailers.Get(vc.TrailerBlessedBy)}
	if i := strings.LastIndex(by, " "); i > 0 { // a name of Git can hold blanks, the login of an issue has none
		if t, err := time.Parse(time.RFC3339, by[i+1:]); err == nil {
			b.By, b.At = by[:i], t
		}
	}
	return b, true
}

// choiceForm is the TrailerReview at the yes of the person to a real choice. The flow tool keeps this line in a squash, and those of a bless
// only for the step of its issue.
var choiceForm = regexp.MustCompile(`^yes of the person \((` + vc.ByPerson + `|` + vc.ByWords + `)\), (.+) (\S+)$`)

// ChoiceSays gives that line.
func ChoiceSays(by, who, at string) string {
	return "yes of the person (" + by + "), " + who + " " + at
}

// ChoiceIn gives the yes of the person to a real choice at the checkpoint, or false.
func ChoiceIn(c sio.Commit) (Bless, bool) {
	if b, ok := BlessIn(c); ok {
		return b, b.Own()
	}
	m := choiceForm.FindStringSubmatch(c.Trailers.Get(TrailerReview))
	if m == nil {
		return Bless{}, false
	}
	at, err := time.Parse(time.RFC3339, m[3])
	return Bless{By: m[2], Word: m[1], Commit: c.ID, At: at}, err == nil
}

// SameCommit says whether the yes at marks[i] was given to the text that the step has at the end of that commit. A squash puts the yes and a
// later text into one commit, so that no file changed since. isStep finds the checkpoints of the step; the newest mark comes first.
func SameCommit(marks []sio.Commit, i int, isStep func(sio.Commit) bool) bool {
	j := slices.IndexFunc(marks[:i], func(c sio.Commit) bool { return c.ID == marks[i].ID && isStep(c) })
	if j < 0 {
		return true
	}
	k := slices.IndexFunc(marks[i+1:], isStep)
	return k >= 0 && marks[i+1+k].Trailers.Get(vc.TrailerOutput) == marks[j].Trailers.Get(vc.TrailerOutput)
}

// Own says whether the person gave the bless themselves. One that an agent wrote down for them passes no gate, and one of an older
// flow tool, which does not say it, passes none by mistake.
func (b Bless) Own() bool { return b.Word == vc.ByPerson || b.Word == vc.ByWords }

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
// review that lets the chapter pass has none without a place to go, and none that is high. The end of the gate asks for them (Missing does not):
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
		if n := len(heads(text, msg.PointsHeading)); n > 1 {
			out = append(out, fmt.Sprintf("%s has %d headings %q: one review has one table", h.In, n, msg.PointsHeading))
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
				if p.Disposition == "now" {
					to = "it says now: after the repair take the row out, or let the review say failed"
				}
				if p.Disposition == "person" {
					to = "write a place of your own choice as its Disposition: an issue, a later chapter or backlog; ask the person first where you can. The gate shows them the place"
				}
				out = append(out, p.ID+" of "+h.In+" has no place to go: "+to)
			}
			if v.Word != Failed && p.Criticality == "high" {
				out = append(out, p.ID+" of "+h.In+" is high: repair the chapter first, after the word failed; or rate the point lower")
			}
		}
	}
	return out, nil
}

// pointsSay tells what stands below the heading "Open points" of a review.
const pointsSay = `what the review leaves open, in the table "| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |" with the IDs OP1, OP2 and so on, "Criticality: high", "medium" or "low" in Problem, and where the point goes in Disposition ("now" for a repair, when the review says failed); or the word none`

// Said is what the reviewer says in the line "Verdict:" of a report: the word, who, and the fixes.
type Said struct {
	Word, By string
	Fixes    []string
	Short    string // what the chapter says, in one or two sentences for the person; "" in a report without the line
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

// answered is what the author writes behind a fix: what became of it, with its proof or its reason.
var answered = regexp.MustCompile(`\b(?:Done|Not done):\s*\S`)

// Unanswered gives the fixes of the report that do not say yet what became of them.
func (v Said) Unanswered() []string {
	return slices.DeleteFunc(slices.Clone(v.Fixes), answered.MatchString)
}

// notDone begins the reason of a fix that the author did not make.
const notDone = "Not done:"

// Refused gives the reason of each fix that the author did not make.
func (v Said) Refused() []string {
	var out []string
	for _, f := range v.Fixes {
		if _, why, ok := strings.Cut(f, notDone); ok {
			out = append(out, strings.TrimSpace(why))
		}
	}
	return out
}

// Words gives the verdict for the person, with each fix and what became of it.
func (v Said) Words() string {
	return strings.Join(append([]string{v.Word}, v.Fixes...), "; ")
}

// LogFixes says how the author logs the fixes of a review. Nobody reviews them again: the person comes next.
const LogFixes = `write behind each line "Fix:" of the report "Done: <proof>" or "Not done: <reason>"`

// ShortLine begins the line of a report that says to the person what the chapter says.
const ShortLine = "In short"

// ShortSay says how that line is.
const ShortSay = `"In short: ..." with one or two sentences for the person: what the chapter says and what they agree to with their yes, in plain words, with no ID and no path`

// SaidIn gives what a report says; no word for one that says nothing.
func SaidIn(text string) Said { v, _ := proposal(text); return v }

func proposal(text string) (Said, bool) {
	m := verdictForm.FindStringSubmatch(line(text, "Verdict"))
	if m == nil || len(words(m[2])) == 0 {
		return Said{}, false
	}
	v := Said{Word: strings.ToLower(m[1]), By: m[2], Short: line(text, ShortLine)}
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
	var said []string // SE reads the first one, so nobody would see a second
	for _, l := range lines(text, "Verdict") {
		if m := verdictForm.FindStringSubmatch(l); m != nil {
			said = append(said, strings.ToLower(m[1]))
		}
	}
	switch {
	case len(said) > 1:
		return []string{fmt.Sprintf("%s has %d lines with a verdict (%s): one review has one; take the old report out", h.In, len(said), strings.Join(said, ", "))}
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
// preparation has a newer checkpoint with other evidence: it is on the text that the person saw. A checkpoint of the gate that says that SE's
// checks were enough lets the older word stand.
func (st *States) judge(steps []Step, marks []sio.Commit, ids map[string]string, f sio.Files, done map[string]bool) error {
	for _, s := range steps {
		if !s.Judged() || !done[s.ID] {
			continue
		}
		newer, review, carried := "", "", false // the step of the newest checkpoint that counts, and the review it asks for
		since := ""                             // what the checkpoints met so far rest on: a small review found the change right: the checkpoints of the gate down to this commit are about that change
		var b Bless
		blessed, noted, asItIs := false, false, false // noted: a bless that is not the person's own. asItIs: it goes to the person though its review failed
		for i, c := range marks {
			id := ids[c.Trailers.Get(vc.TrailerStep)]
			if id != s.ID && !slices.Contains(s.Inputs, id) || carried && id != s.ID {
				continue
			}
			if since != "" && !strings.HasPrefix(c.ID, since) {
				continue
			}
			since = ""
			said, ok := BlessIn(c)
			if ok = ok && id == s.ID; ok && !said.Own() {
				ok, noted = false, newer == "" && !carried
			}
			if id == s.ID && newer == "" && c.Trailers.Get(vc.TrailerAsItIs) != "" {
				asItIs = true
			}
			if !ok && again(c, marks[i+1:], ids) {
				continue
			}
			review = c.Trailers.Get(TrailerReview)
			if id == s.ID && review != "" {
				carried = true
				on := StandsOn(c)
				if i := slices.IndexFunc(on, func(id string) bool {
					return slices.ContainsFunc(marks[i+1:], func(o sio.Commit) bool {
						return strings.HasPrefix(o.ID, id) && ids[o.Trailers.Get(vc.TrailerStep)] == s.ID
					})
				}); i >= 0 {
					since = on[i]
				} else if len(on) > 0 { // what it rests on is gone, and with it the yes
					newer, review = s.ID, ""
					break
				}
				continue
			}
			newer, b, blessed = id, said, ok
			if id != s.ID && review != "" && slices.ContainsFunc(marks[i+1:], func(o sio.Commit) bool { return o.ID == c.ID && ids[o.Trailers.Get(vc.TrailerStep)] == s.ID }) {
				review = "review of the whole chapter: a squash put the last review and the change into one commit"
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
		case len(p.Unanswered()) > 0 && (newer != s.ID || len(p.Unanswered()) < len(p.Fixes)): // repaired, or logged in part
			st.Waits[s.ID] = "the fixes of its review are not logged: " + strings.Join(p.Unanswered(), "; ") + ": " + LogFixes
		case newer != s.ID:
			st.Waits[s.ID] = "its report is older than the gate preparation: a reviewer with a fresh context writes a new one"
		case p.Word == Passed, p.Word == WithFixes && len(p.Unanswered()) == 0, p.Word == Failed && asItIs:
			st.HandIn = append(st.HandIn, s.ID)
			st.Waits[s.ID] = WaitsForYou
			if noted {
				st.Waits[s.ID] += "; the merge of its issue does not say that the person gave the yes themselves (" + vc.TrailerBlessedBy + ": " + vc.ByPerson + "), so it counts for no gate"
			}
		default: // the reviewer found something: the agents repair it before the person sees the gate
			st.Waits[s.ID] = "the reviewer says " + p.Words() + ": repair the chapter, and end the gate preparation again"
			for _, in := range s.Inputs {
				st.Waits[in] = s.ID + ": " + st.Waits[s.ID]
			}
		}
	}
	return nil
}

// WaitsForYou is what a gate waits for whose report is ready.
const WaitsForYou = "waits for the bless of the person"

// again says whether the checkpoint c is the one before it of its step once more, with the same evidence: a squash of a branch
// that began on another branch brings the checkpoints of that branch a second time. ids gives the step of a trailer.
func again(c sio.Commit, older []sio.Commit, ids map[string]string) bool {
	step := func(m sio.Commit) string { return ids[m.Trailers.Get(vc.TrailerStep)] }
	i := slices.IndexFunc(older, func(m sio.Commit) bool { return step(m) == step(c) })
	same := func(key string) bool { return c.Trailers.Get(key) == older[i].Trailers.Get(key) }
	return i >= 0 && c.Trailers.Get(vc.TrailerOutput) != "" && same(vc.TrailerInputs) && same(vc.TrailerOutput) && same(TrailerReview)
}

// ratingHead is the section of a report that has each finding of the review, with its impact and its repair (#Rounds).
const ratingHead = "Rating"

var (
	listMark  = regexp.MustCompile(`^\s{0,3}(?:[-*+]|\d+[.)])\s+`)
	tableRule = regexp.MustCompile(`^\s*\|?[\s:|-]*-[\s:|-]*$`)
)

// RatedFindings gives each finding in the section "Rating" of a report on one line: a row of its list or table, or a paragraph. The lines
// "Fix:" and "Verdict:" are none.
func RatedFindings(text string) []string { return Listed(text, ratingHead) }

// Listed is RatedFindings for the section with the heading.
func Listed(text, heading string) []string {
	body, _ := section(text, heading)
	var out []string
	open := false // the last finding can go on
	ls := strings.Split(body, "\n")
	for i, l := range ls {
		flat := strings.TrimSpace(l)
		switch {
		case flat == "" || tableRule.MatchString(l) || fixLine.MatchString(l) || line(l, "Verdict") != "":
			open = false
		case strings.HasPrefix(flat, "|"):
			if open = false; i+1 < len(ls) && tableRule.MatchString(ls[i+1]) { // the head of the table
				continue
			}
			cells := strings.Split(strings.Trim(flat, "|"), "|")
			for n := range cells {
				cells[n] = strings.TrimSpace(cells[n])
			}
			out = append(out, strings.Join(cells, ", "))
		case open && !listMark.MatchString(l):
			out[len(out)-1] += " " + flat
		default:
			out, open = append(out, strings.TrimSpace(listMark.ReplaceAllString(l, ""))), true
		}
	}
	return out
}

// Text gives the text of the file p, or of every text file below the folder p.
func Text(f sio.Files, p string) (string, error) { return textOf(f, p) }
