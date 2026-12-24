package state

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/msg/openpoint"
	"se/internal/vc/trail"
	"se/internal/work/output"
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

// TrailerReason holds why a person or an agent set a step by hand (se step done).
const TrailerReason = "SE-Reason"

// Bless is the bless of the person on the issue of a step, as the merge of its branch records it.
type Bless struct {
	By, Issue string
	Commit    string // the merge
	At        time.Time
}

// BlessIn gives the bless that the mark c records; false for none.
func BlessIn(c sio.Commit) (Bless, bool) {
	by := strings.TrimSpace(c.Trailers.Get(trail.TrailerBlessed))
	if by == "" {
		return Bless{}, false
	}
	b := Bless{By: by, Issue: c.Trailers.Get(trail.TrailerIssue), Commit: c.ID, At: c.Date}
	if i := strings.LastIndex(by, " "); i > 0 { // a name of Git can hold blanks, the login of an issue has none
		if t, err := time.Parse(time.RFC3339, by[i+1:]); err == nil {
			b.By, b.At = by[:i], t
		}
	}
	return b, true
}

// Points gives the open points of a report, from the table in its section "Open points", and what is wrong with the
// section. A report with no such section has none: it was written before the reviews had one.
func Points(text string) ([]msg.OpenPoint, []string) {
	body, ok := section(text, openpoint.PointsHeading)
	if !ok {
		return nil, nil
	}
	return openpoint.Points(body)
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
		text, err := output.Text(f, h.In)
		if err != nil {
			return nil, err
		}
		if _, ok := section(text, openpoint.PointsHeading); !ok {
			out = append(out, fmt.Sprintf("%s has no heading %q: %s", h.In, openpoint.PointsHeading, pointsSay))
			continue
		}
		ps, faults := Points(text)
		for _, x := range faults {
			out = append(out, fmt.Sprintf("%q of %s %s", openpoint.PointsHeading, h.In, x))
		}
		v, _ := proposal(text)
		for _, p := range ps {
			for _, x := range openpoint.Faults(p) {
				out = append(out, p.ID+" of "+h.In+" "+x)
			}
			if v.Word != Failed && !openpoint.Settled(p) {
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

var (
	// fixLine is a line "Fix:" of a report: also in a list, with a number or a box, and in a table.
	fixLine = regexp.MustCompile(`(?i)^[\s>#*+|-]*(?:\d+[.)]\s*)?(?:\[[ x]?\]\s*)?[*_]*Fix(?: ?\d+)?[*_]*\s*:[*_]*[ \t]*(\S.*?)[\s|]*$`)
	// goesOn is a line that goes on with the fix above it.
	goesOn = regexp.MustCompile(`(?i)^(?:[ \t]+\S|[>*+→_ -]*(?:not )?done\b)`)
	// said is what became of a fix, with its proof or its reason, in the words behind those of the reviewer.
	said = regexp.MustCompile(`(?i)\bdone\b[^\pL\pN:]*:(.*)`)
	// blank is the place of a proof or a reason in the form that SE gives (LogFixes).
	blank = regexp.MustCompile(`<[^>]*>`)
)

// fixesIn gives the fixes of a report. What a line below goes on with, further in or with "Done:", belongs to the fix.
func fixesIn(text string) (out []string) {
	in := false
	for l := range strings.Lines(text) {
		m := fixLine.FindStringSubmatch(l)
		switch {
		case m != nil:
			out, in = append(out, m[1]), true
		case strings.TrimSpace(l) == "":
		case in && goesOn.MatchString(l):
			out[len(out)-1] += " " + strings.TrimSpace(l)
		default:
			in = false
		}
	}
	return out
}

// Proposal gives what the report of a gate says; false when it has no word of a verdict, or no name.
func Proposal(holds []msg.Hold, f sio.Files) (Said, bool, error) {
	for _, h := range holds {
		if h.Verdict {
			text, err := output.Text(f, h.In)
			if err != nil {
				return Said{}, false, err
			}
			v, ok := proposal(text)
			return v, ok, nil
		}
	}
	return Said{}, false, nil
}

// behind gives what stands in the fix now behind the words was of the reviewer; false when now does not begin with them. The mark at their end
// can be another one.
func behind(was, now string) (string, bool) {
	was, now = strings.TrimRight(strings.Join(strings.Fields(was), " "), ".;:,!?*_)| "), strings.Join(strings.Fields(now), " ")
	rest, ok := strings.CutPrefix(now, was)
	r, _ := utf8.DecodeRuneInString(rest)
	return rest, ok && was != "" && !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

// answers says whether the words of the author say what became of the fix.
func answers(words string) bool {
	m := said.FindStringSubmatch(words)
	return m != nil && strings.ContainsFunc(blank.ReplaceAllString(m[1], ""), func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
}

// unlogged gives the fixes of the report p of the gate s that do not say yet what became of them. The words of the reviewer are those of the oldest
// checkpoint of the gate that has them, and what stands behind them is the author's: so no sign and no quote matters, and a "Done:" that the
// reviewer cites answers nothing. repaired says that the gate was prepared again after the review, so the author is at the log.
func unlogged(s Step, p Said, marks []sio.Commit, ids map[string]string, g Git) (open []string, repaired bool, err error) {
	if p.Word != WithFixes {
		return nil, false, nil
	}
	was := make([]string, len(p.Fixes)) // the words of the reviewer
	seen, prepared := false, false
	for _, c := range marks {
		id := ids[c.Trailers.Get(trail.TrailerStep)]
		if slices.Contains(s.Inputs, id) {
			prepared = true
			repaired = repaired || !seen
			continue
		}
		if id != s.ID || c.Trailers.Get(TrailerReview) != "" {
			continue
		}
		old, _, err := Proposal(s.Holds, at{g: g, id: c.ID})
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, false, err
		}
		if old.Word != WithFixes {
			break
		}
		found := false
		for i, now := range p.Fixes {
			best := ""
			for _, o := range old.Fixes {
				if _, ok := behind(o, now); ok && len(o) > len(best) {
					best = o
				}
			}
			if best != "" {
				was[i], found = best, true
			}
		}
		repaired = repaired || prepared && seen && (found || slices.ContainsFunc(p.Fixes, said.MatchString)) // also behind changed words
		if !found && prepared {                                                                              // another review
			break
		}
		if found { // else the author wrote other words in between
			seen, prepared = true, false
		}
	}
	for i, now := range p.Fixes {
		if rest, ok := behind(was[i], now); !ok || !answers(rest) {
			open = append(open, now)
		}
	}
	return open, repaired, nil
}

// at is the files of a commit, for a report that is read as it was.
type at struct {
	sio.Files
	g  Git
	id string
}

func (a at) Read(p string) ([]byte, error) { return a.g.Show(a.id, p) }

func (a at) List(p string) ([]string, error) {
	ps, err := a.g.Files(a.id + ":" + p)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, q := range ps {
		n, _, _ := strings.Cut(strings.TrimPrefix(q, p+"/"), "/")
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out, nil
}

// Words gives the verdict for the person, with each fix and what became of it.
func (v Said) Words() string {
	return strings.Join(append([]string{v.Word}, v.Fixes...), "; ")
}

// LogFixes says how the author logs the fixes of a review. Nobody reviews them again: the person comes next.
const LogFixes = `write behind the words of the reviewer in each line "Fix:" of the report "Done: <proof>" or "Not done: <reason>", and leave those words as they are`

func proposal(text string) (Said, bool) {
	m := verdictForm.FindStringSubmatch(line(text, "Verdict"))
	if m == nil || len(words(m[2])) == 0 {
		return Said{}, false
	}
	v := Said{Word: strings.ToLower(m[1]), By: m[2]}
	if v.Word == WithFixes {
		v.Fixes = fixesIn(text)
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
// preparation has a newer checkpoint with other evidence: it is on the text that the person saw. A checkpoint of the gate that says that SE's
// checks were enough lets the older word stand.
func (st *States) judge(steps []Step, marks []sio.Commit, ids map[string]string, g Git, f sio.Files, done map[string]bool) error {
	for _, s := range steps {
		if !s.Judged() || !done[s.ID] {
			continue
		}
		newer, review, carried := "", "", false // the step of the newest checkpoint that counts, and the review it asks for
		var b Bless
		blessed := false
		for i, c := range marks {
			id := ids[c.Trailers.Get(trail.TrailerStep)]
			if id != s.ID && !slices.Contains(s.Inputs, id) || carried && id != s.ID {
				continue
			}
			said, ok := BlessIn(c)
			if ok = ok && id == s.ID; !ok && again(c, marks[i+1:], ids) {
				continue
			}
			review = c.Trailers.Get(TrailerReview)
			if id == s.ID && review != "" {
				carried = true
				continue
			}
			newer, b, blessed = id, said, ok
			break
		}
		if blessed {
			st.Blessed[s.ID] = b
			continue
		}
		p, _, err := Proposal(s.Holds, f)
		if err != nil {
			return err
		}
		open, repaired, err := unlogged(s, p, marks, ids, g)
		if err != nil {
			return fmt.Errorf("the review of %s could not be read as it was: %w", s.ID, err)
		}
		if len(open) > 0 {
			st.Unlogged[s.ID] = open
		}
		switch {
		case newer != s.ID && review != "": // it was blessed before
			st.Waits[s.ID] = review
		case len(open) > 0 && (repaired || len(open) < len(p.Fixes)): // repaired, or logged in part
			st.Waits[s.ID] = "the fixes of its review are not logged: " + strings.Join(open, "; ") + ": " + LogFixes
		case newer != s.ID:
			st.Waits[s.ID] = "its report is older than the gate preparation: a reviewer with a fresh context writes a new one"
		case p.Word == Passed, p.Word == WithFixes && len(open) == 0:
			st.HandIn = append(st.HandIn, s.ID)
			st.Waits[s.ID] = "waits for the bless of the person"
		default: // the reviewer found something: the agents repair it before the person sees the gate
			st.Waits[s.ID] = "the reviewer says " + p.Words() + ": repair the chapter, and end the gate preparation again"
			for _, in := range s.Inputs {
				st.Waits[in] = s.ID + ": " + st.Waits[s.ID]
			}
		}
	}
	return nil
}

// again says whether the checkpoint c is the one before it of its step once more, with the same evidence: a squash of a branch
// that began on another branch brings the checkpoints of that branch a second time. ids gives the step of a trailer.
func again(c sio.Commit, older []sio.Commit, ids map[string]string) bool {
	step := func(m sio.Commit) string { return ids[m.Trailers.Get(trail.TrailerStep)] }
	i := slices.IndexFunc(older, func(m sio.Commit) bool { return step(m) == step(c) })
	same := func(key string) bool { return c.Trailers.Get(key) == older[i].Trailers.Get(key) }
	return i >= 0 && c.Trailers.Get(trail.TrailerOutput) != "" && same(trail.TrailerInputs) && same(trail.TrailerOutput) && same(TrailerReview)
}
