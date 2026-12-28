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
// who blessed it and when, and nothing else passes a gate (F61.d). A report gives findings and no verdict: the person alone gives it.

// The three words of the person. Their yes to a report with listed fixes says WithFixes, for the text that they read says so.
const (
	Passed    = "passed"
	WithFixes = "passed, once the listed fixes are made"
	Failed    = "failed"
)

// TrailerReview stands in the checkpoint of a gate preparation: the review that a late change asks for. In a checkpoint of a
// gate it says that SE's checks were enough, so what was said of the gate before counts on.
const TrailerReview = "SE-Review"

// carriesForm ends the TrailerReview of a gate for which SE's own checks were enough: the checkpoint whose word it carries on.
var carriesForm = regexp.MustCompile(`; carries ([0-9a-f]{7,64})$`)

// CarriesOn gives that end.
func CarriesOn(word string) string { return "; carries " + word }

// StandsOn gives the commit that a checkpoint of a gate with a TrailerReview rests on; "" for one that names none.
func StandsOn(c sio.Commit) string {
	if m := carriesForm.FindStringSubmatch(c.Trailers.Get(TrailerReview)); m != nil {
		return m[1]
	}
	return ""
}

// ChecksOnly says whether the checkpoint only carries on what was said of the gate before: SE's own checks were enough.
func ChecksOnly(c sio.Commit) bool {
	return c.Trailers.Get(TrailerReview) != ""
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

// Own says whether the person gave the bless themselves. One that an agent wrote down for them passes no gate, and one of an older
// flow tool, which does not say it, passes none by mistake.
func (b Bless) Own() bool { return b.Word == vc.ByPerson || b.Word == vc.ByWords }

// Fails says whether the mark c records that the person said failed.
func Fails(c sio.Commit) bool { return c.Trailers.Get(vc.TrailerFailed) != "" }

// Point is an open point of a report: it is carried, with where, and does not stop the pass.
type Point struct{ ID, Point, Impact, Difficulty, Fix, Where string }

// Blocks says whether the point is a blocking one, which is a listed fix: impact H, or M with difficulty H.
func (p Point) Blocks() bool { return p.Impact == "H" || p.Impact == "M" && p.Difficulty == "H" }

// Chapter gives the number of the later chapter that the point goes to, or "".
func (p Point) Chapter() string {
	if m := toChapter.FindStringSubmatch(p.Where); m != nil {
		return m[1]
	}
	return ""
}

// Backlogged says whether the point goes to the backlog.
func (p Point) Backlogged() bool { return strings.EqualFold(p.Where, "backlog") }

// Words gives the texts of the point on one line.
func (p Point) Words() string { return p.Point + " | " + p.Fix }

var toChapter = regexp.MustCompile(`(?i)^chapter ([0-9]+)$`)

// The headings of a report for what comes out of its rounds.
const (
	FixesHeading = "Listed fixes"
	noneThere    = "none"
	pointsHead   = "| ID | Point | Impact | Difficulty | Fix | Where |"
)

// Points gives the open points of a report, from the table in its section "Open points", and what is wrong with the table. The columns go by
// their names, so the table of an older report counts too: its Disposition is Where, and its Proposal is Fix.
func Points(text string) (ps []Point, faults []string) {
	body, ok := section(text, msg.PointsHeading)
	if !ok {
		return nil, nil
	}
	var head []string
	first := ""
	for _, l := range strings.Split(body, "\n") {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "|") {
			if head == nil && first == "" {
				first = l
			}
			continue
		}
		cells := msg.Cells(l)
		if head == nil {
			for _, c := range cells {
				head = append(head, strings.ToLower(c))
			}
			if !slices.Contains(head, "id") || !slices.Contains(head, "point") || !slices.Contains(head, "where") && !slices.Contains(head, "disposition") {
				return nil, []string{"has a table with another header; the header is " + pointsHead}
			}
			continue
		}
		if strings.Trim(strings.Join(cells, ""), "-: ") == "" {
			continue
		}
		if len(cells) != len(head) {
			faults = append(faults, "has a row of "+cells[0]+` with another number of cells; the header is `+pointsHead+` and a | in a cell is \|`)
			continue
		}
		cell := func(names ...string) string {
			i := slices.IndexFunc(head, func(h string) bool { return slices.Contains(names, h) })
			if i < 0 {
				return ""
			}
			return cells[i]
		}
		p := Point{cell("id"), cell("point"), level(cell("impact")), level(cell("difficulty")), cell("fix", "proposal"), cell("where", "disposition")}
		if slices.ContainsFunc(ps, func(o Point) bool { return o.ID == p.ID }) {
			faults = append(faults, "has two rows "+p.ID)
		}
		ps = append(ps, p)
	}
	if head == nil && !strings.EqualFold(strings.Trim(first, " .*_-"), noneThere) {
		faults = append(faults, "has no table and does not say none; the header of the table is "+pointsHead)
	}
	return ps, faults
}

// level gives H, M or L for a rating in any spelling, such as "high"; another text stays.
func level(cell string) string {
	switch w := strings.ToUpper(strings.Trim(cell, " .*_`")); w {
	case "H", "HIGH":
		return "H"
	case "M", "MEDIUM":
		return "M"
	case "L", "LOW":
		return "L"
	default:
		return w
	}
}

// ReportFaults gives what the listed fixes and the open points of a report lack, for each hold with a verdict. The end of the gate asks for
// them (Missing does not): an older report that has its yes stays as it is.
func ReportFaults(holds []msg.Hold, f sio.Files) ([]string, error) {
	var out []string
	for _, h := range holds {
		if !h.Verdict {
			continue
		}
		text, err := textOf(f, h.In)
		if err != nil {
			return nil, err
		}
		for _, x := range [][2]string{{FixesHeading, fixesSay}, {msg.PointsHeading, pointsSay}} {
			if n := len(heads(text, x[0])); n == 0 {
				out = append(out, fmt.Sprintf("%s has no heading %q: %s", h.In, x[0], x[1]))
			} else if n > 1 {
				out = append(out, fmt.Sprintf("%s has %d headings %q: a gate has one", h.In, n, x[0]))
			}
		}
		if body, ok := section(text, FixesHeading); ok && len(SaidIn(text).Fixes) == 0 && !strings.EqualFold(strings.Trim(body, " .*_-\n"), noneThere) {
			out = append(out, fmt.Sprintf("%q of %s has no line \"Fix: ...\" and does not say none", FixesHeading, h.In))
		}
		ps, faults := Points(text)
		for _, x := range faults {
			out = append(out, fmt.Sprintf("%q of %s %s", msg.PointsHeading, h.In, x))
		}
		for _, p := range ps {
			of := p.ID + " of " + h.In
			for _, x := range [][2]string{{"ID", p.ID}, {"point", p.Point}, {"fix", p.Fix}, {"where", p.Where}} {
				if strings.TrimSpace(x[1]) == "" {
					out = append(out, of+" has no "+x[0])
				}
			}
			for _, x := range [][2]string{{"impact", p.Impact}, {"difficulty", p.Difficulty}} {
				if !slices.Contains([]string{"H", "M", "L"}, x[1]) {
					out = append(out, of+" has no "+x[0]+": write H, M or L")
				}
			}
			if p.Blocks() {
				out = append(out, of+` is blocking, and a blocking point is a listed fix: write it as a line "Fix: ..." below "`+FixesHeading+`"`)
			}
		}
	}
	return out, nil
}

// fixesSay and pointsSay tell what stands below the two headings of a report.
const (
	fixesSay  = `each blocking point (impact H, or M with difficulty H) on a line "Fix: ..." with its place, which is the file and the ID of the item; or the word none`
	pointsSay = `each other finding, in the table "` + pointsHead + `" with the IDs OP1, OP2 and so on, H, M or L for the impact and the difficulty, and in Where an issue such as #12, a later chapter such as "chapter 6", backlog or another place; or the word none`
)

// Said is what a report says to the person beside its findings.
type Said struct {
	Fixes []string // the listed fixes
	Fails []string // why the gate fails, as the reviewers see it: the word itself is the person's
	Short string   // what the chapter says, in one or two sentences for the person; "" in a report without the line
}

// Word is what the person says with their yes to the report.
func (v Said) Word() string {
	if len(v.Fixes) > 0 {
		return WithFixes
	}
	return Passed
}

var (
	// fixLine is a line "Fix:" of a report, also in a list; failLine is a line "The gate fails:".
	fixLine  = regexp.MustCompile(`(?im)^[\s>#*-]*Fix\**\s*:\**[ \t]*(\S.*?)\s*$`)
	failLine = regexp.MustCompile(`(?im)^[\s>#*-]*The gate fails\**\s*:\**[ \t]*(\S.*?)\s*$`)
)

// FailSay says how a reviewer writes that the gate fails.
const FailSay = `"The gate fails: ..." with the reason, for each thing that fails the gate; the person gives the verdict`

// ShortLine begins the line of a report that says to the person what the chapter says.
const ShortLine = "In short"

// ShortSay says how that line is.
const ShortSay = `"In short: ..." with one or two sentences for the person: what the chapter says and what they agree to with their yes, in plain words, with no ID and no path`

// SaidIn gives what a report says.
func SaidIn(text string) Said {
	v := Said{Short: line(text, ShortLine)}
	body, _ := section(text, FixesHeading)
	for _, m := range fixLine.FindAllStringSubmatch(body, -1) {
		v.Fixes = append(v.Fixes, m[1])
	}
	for _, m := range failLine.FindAllStringSubmatch(text, -1) {
		v.Fails = append(v.Fails, m[1])
	}
	return v
}

// SaidOf gives what the report of a gate says in the files f; nothing for a step with no report.
func SaidOf(holds []msg.Hold, f sio.Files) (Said, error) {
	for _, h := range holds {
		if h.Verdict {
			text, err := textOf(f, h.In)
			return SaidIn(text), err
		}
	}
	return Said{}, nil
}

// Judged says whether the person decides on the step: it is a gate whose report has a verdict.
func (s Step) Judged() bool {
	return slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Verdict })
}

// Asked says whether the person decides something in the step, which is no gate (hold.person): it is not done before their own word on its output.
func (s Step) Asked() bool {
	return !s.Judged() && slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return len(h.Person) > 0 })
}

// Question gives the hash of what the person is asked in the step.
func (s Step) Question() string {
	var all []string
	for _, h := range s.Holds {
		all = append(all, h.Person...)
	}
	return sum([]byte(strings.Join(all, "\n")))[:12]
}

// ask finds the word of the person for each step that asks for one, and what the others wait for. Only the newest checkpoint of the step counts: their
// own word on this output, made from these inputs, to this question. A yes counts only for what it was asked for: that to the gate of the chapter is no
// word on the step.
func (st *States) ask(steps []Step, marks []sio.Commit, ids map[string]string, done map[string]bool) {
	for _, s := range steps {
		if !s.Asked() || !done[s.ID] {
			continue
		}
		word := false
		for i, c := range marks {
			if ids[c.Trailers.Get(vc.TrailerStep)] != s.ID {
				continue
			}
			b, blessed := BlessIn(c)
			if !blessed && again(c, marks[i+1:], ids) { // a squash brought it a second time
				continue
			}
			if word = blessed && b.Own() && c.Trailers.Get(vc.TrailerQuestion) == s.Question(); word {
				st.Blessed[s.ID] = b
			}
			break
		}
		if !word {
			st.HandIn = append(st.HandIn, s.ID)
			st.Waits[s.ID] = WaitsForWord
		}
	}
	at := map[string]int{} // in the order of the process, so that the earliest question comes first
	for i, s := range steps {
		at[s.ID] = i
	}
	slices.SortStableFunc(st.HandIn, func(a, b string) int { return at[a] - at[b] })
}

// WaitsForWord is what a step waits for in which the person decides.
const WaitsForWord = "waits for the word of the person"

// judge finds the word of the person that counts for each gate, and what the others wait for. marks are the checkpoints and the merges of
// blessed steps, newest first, and ids gives the step of a trailer. A word counts while neither the report nor the gate
// preparation has a newer checkpoint with other evidence: it is on the text that the person saw. A checkpoint of the gate that says that SE's
// checks were enough lets the older word stand.
func (st *States) judge(steps []Step, marks []sio.Commit, ids map[string]string, done map[string]bool) {
	for _, s := range steps {
		if !s.Judged() || !done[s.ID] {
			continue
		}
		newer, review, carried := "", "", false // the step of the newest checkpoint that counts, and the review it asks for
		since := ""                             // the checkpoint whose word a newer one carries on
		var b Bless
		blessed, noted, failed := false, false, false // noted: a bless that is not the person's own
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
			if id == s.ID && Fails(c) {
				newer, failed = id, true
				break
			}
			if !ok && again(c, marks[i+1:], ids) {
				continue
			}
			review = c.Trailers.Get(TrailerReview)
			if id == s.ID && review != "" {
				carried = true
				if on := StandsOn(c); slices.ContainsFunc(marks[i+1:], func(o sio.Commit) bool {
					return on != "" && strings.HasPrefix(o.ID, on) && ids[o.Trailers.Get(vc.TrailerStep)] == s.ID
				}) {
					since = on
				} else if on != "" { // what it rests on is gone, and with it the yes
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
		switch {
		case blessed:
			st.Blessed[s.ID] = b
		case failed:
			st.Waits[s.ID] = SaysFailed
			for _, in := range s.Inputs {
				st.Waits[in] = s.ID + ": " + SaysFailed
			}
		case newer != s.ID && review != "": // it was passed before
			st.Waits[s.ID] = review
		case newer != s.ID:
			st.Waits[s.ID] = "its report is older than the gate preparation: a reviewer with a fresh context writes a new one"
		default:
			st.HandIn = append(st.HandIn, s.ID)
			st.Waits[s.ID] = WaitsForYou
			if noted {
				st.Waits[s.ID] += "; the merge of its issue does not say that the person gave the yes themselves (" + vc.TrailerBlessedBy + ": " + vc.ByPerson + "), so it counts for no gate"
			}
		}
	}
}

// SaysFailed is what a gate waits for after the person said failed.
const SaysFailed = "the person says failed: a new preparation, and then a second gate"

// WaitsForYou is what a gate waits for whose report is ready.
const WaitsForYou = "waits for the verdict of the person"

// again says whether the checkpoint c is the one before it of its step once more, with the same evidence: a squash of a branch
// that began on another branch brings the checkpoints of that branch a second time. ids gives the step of a trailer.
func again(c sio.Commit, older []sio.Commit, ids map[string]string) bool {
	step := func(m sio.Commit) string { return ids[m.Trailers.Get(vc.TrailerStep)] }
	i := slices.IndexFunc(older, func(m sio.Commit) bool { return step(m) == step(c) })
	same := func(key string) bool { return c.Trailers.Get(key) == older[i].Trailers.Get(key) }
	return i >= 0 && c.Trailers.Get(vc.TrailerOutput) != "" && same(vc.TrailerInputs) && same(vc.TrailerOutput) && same(TrailerReview)
}

// ratingHead is the section of a report that has each finding of the review, with its impact and its repair (#Rounds).
const ratingHead = "Rate every finding"

var (
	listMark  = regexp.MustCompile(`^\s{0,3}(?:[-*+]|\d+[.)])\s+`)
	tableRule = regexp.MustCompile(`^\s*\|?[\s:|-]*-[\s:|-]*$`)
)

// RatedFindings gives each finding in the section "Rate every finding" of a report on one line: a row of its list or table, or a paragraph. A line
// "Fix:" is none.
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
		case flat == "" || tableRule.MatchString(l) || fixLine.MatchString(l) || failLine.MatchString(l):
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
