package process

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

// This file holds what the gate steps need (PS5.1): the order of a chapter, the checks of F61.a and F61.c at load, and
// the brief of the fresh reviewer (F61.b).

// chapterOf gives the chapter of the tag chapter-<n>, or 0.
func chapterOf(tags []string) int {
	for _, t := range tags {
		if s, ok := strings.CutPrefix(t, "chapter-"); ok {
			n, _ := strconv.Atoi(s)
			return n
		}
	}
	return 0
}

// place is where a use stands in its chapter: the steps, then the gate preparation, then the gate.
func place(u Use) int {
	switch {
	case u.Kind == "gate":
		return 2
	case isPrep(u):
		return 1
	}
	return 0
}

func isPrep(u Use) bool { return slices.Contains(u.Tags, "gate-prep") }

// inChapters orders the uses by chapter, each chapter with its preparation and its gate last. Uses of no chapter keep
// their place.
func inChapters(uses []Use) {
	slices.SortStableFunc(uses, func(a, b Use) int {
		if a.Chapter == 0 || b.Chapter == 0 {
			return 0
		}
		if a.Chapter != b.Chapter {
			return a.Chapter - b.Chapter
		}
		return place(a) - place(b)
	})
}

// gateFindings checks the gates of a model that has gate preparations. F61.a: each step of a chapter is an input of
// its gate preparation, directly or through other steps, and only the gate takes the preparation. F61.c: a gate owns
// only the folder of its report. A gate of a project's own process, with no chapter, is not checked for these two. F61.d: each gate asks
// for a verdict, for one that asks for none would pass with no reviewer and no bless.
func gateFindings(uses []Use) []msg.Finding {
	byID, prep := map[string]Use{}, map[int]Use{}
	for _, u := range uses {
		byID[u.ID] = u
		if isPrep(u) {
			prep[u.Chapter] = u
		}
	}
	var out []msg.Finding
	bad := func(u Use, cause, expect, remedy string) {
		out = append(out, finding(ruleModel, u.Pos.File, u.Pos.Line, u.ID+" "+cause, expect, remedy))
	}
	for _, u := range uses {
		if u.Kind == "gate" && len(u.Owns) > 0 && !slices.ContainsFunc(u.Holds, func(h msg.Hold) bool { return h.Verdict && ownsPath(u.Owns, h.In) }) {
			bad(u, "is a gate and asks for no verdict in its report", "each gate has the report of its reviewers, and then the verdict of the person (F61.d)",
				fmt.Sprintf("add {in: %q, verdict: true} to the holds of %s", u.Owns[0], u.ID))
		}
		if u.Chapter == 0 {
			continue
		}
		if u.Kind == "gate" {
			p, ok := prep[u.Chapter]
			switch {
			case !ok:
				bad(u, fmt.Sprintf("closes chapter %d, which has no gate preparation", u.Chapter),
					"each gate reviews what its gate preparation handed over (F61.a)", "add a #GatePrep for the chapter")
			case !slices.Equal(u.Inputs, []string{p.ID}):
				bad(u, "takes "+strings.Join(u.Inputs, ", "), "the one input of a gate is its gate preparation (F61.a)",
					"set the inputs of "+u.ID+" to "+p.ID)
			}
			if want := fmt.Sprintf("ch%d/gate/", u.Chapter); !slices.Equal(u.Owns, []string{want}) {
				bad(u, "owns "+strings.Join(u.Owns, ", "), "a gate changes nothing and owns only its report (F61.c)",
					"set the owned paths of "+u.ID+" to "+want)
			}
			continue
		}
		for _, in := range u.Inputs {
			if isPrep(byID[in]) {
				bad(u, "takes the gate preparation "+in, "only the gate takes the gate preparation (F61.a)",
					"take "+in+" out of the inputs of "+u.ID)
			}
		}
		if p, ok := prep[u.Chapter]; ok && !isPrep(u) && !reaches(byID, p.ID, u.ID, map[string]bool{}) {
			bad(u, "does not reach the gate preparation "+p.ID,
				"the gate preparation is the last step of its chapter (F61.a)", "add "+u.ID+" to the inputs of "+p.ID)
		}
	}
	return out
}

// ownsPath says whether the path p is one of owns, or in a folder of them.
func ownsPath(owns []string, p string) bool {
	return slices.ContainsFunc(owns, func(o string) bool { return p == o || strings.HasSuffix(o, "/") && strings.HasPrefix(p, o) })
}

// reaches says whether the step from reads the step to, directly or through other steps.
func reaches(byID map[string]Use, from, to string, seen map[string]bool) bool {
	if seen[from] {
		return false
	}
	seen[from] = true
	for _, in := range byID[from].Inputs {
		if in == to || reaches(byID, in, to, seen) {
			return true
		}
	}
	return false
}

// Brief is all that the fresh reviewer of a gate gets (F61.b): the chapter's files, the method and the folder of the
// report. It holds no chat, no note and no path of another chapter.
type Brief struct {
	Gate   string
	Paths  []string // the owned paths of the chapter's steps, the gate preparation included
	Method []Note   // the notes of the gate, in the order of the resolution
	Report string   // the folder that the gate owns
	Last   bool     // the report of an earlier review is there
	// AsksFirst and Asks are what SE asks of the report at the end of the gate, a line for each thing: of round 1, and of the rest.
	AsksFirst, Asks []string
	// Since and Changed are of a late change (F37.e): the commit of the last passed gate, and each thing that
	// changed since, with its two texts. Paths then holds only the files that changed or that the change touches, and the last report.
	Since   string
	Changed []Changed
	Read    string // the checkpoint of the preparation that hands the text over, for the line "Read:"; "" for none
	Part    string // the heading of the part of the report about the change
	delta   []Note // the notes of the method for a change alone
}

// Changed is a thing whose text changed, or its file when the file has no item.
type Changed struct{ Name, Was, Now string }

// FirstPage is the page of the report with round 1; the other rounds have a page of their own.
const FirstPage = "round-1.md"

// Texts gives the brief as the tasks of the two reviewers: one for round 1, and one for the rounds after it, who rates the findings of both.
func (b Brief) Texts() []string { return []string{b.text(true), b.text(false)} }

func (b Brief) text(first bool) string {
	page, rounds, paths := b.Report+FirstPage, "round 1", b.Paths
	if !first {
		page, rounds = b.Report+"report.md", "rounds 2 to 7"
		if !slices.Contains(b.Paths, b.Report) {
			paths = append(slices.Clone(b.Paths), "for round 7 also "+b.Report+FirstPage)
		}
	}
	method := slices.DeleteFunc(slices.Clone(b.Method), func(n Note) bool {
		round, ok := strings.CutPrefix(n.Name, "round ")
		return ok && (round == "1") != first
	})
	asks := b.Asks
	if first {
		asks = b.AsksFirst
	}
	lines := []string{"Review " + b.Gate + ", " + rounds + ". Read only these files: " + strings.Join(paths, ", ") + "."}
	if b.Since != "" {
		lines[0] = "Review what changed for " + b.Gate + " since the last passed gate, the commit " + b.Since + ", and what that change touches, " + rounds +
			". Read only these files: " + strings.Join(paths, ", ") + "."
		for _, c := range b.Changed {
			lines = append(lines, "", c.Name+" was:", quoted(c.Was), c.Name+" is now:", quoted(c.Now))
		}
	}
	for _, n := range method {
		if n.Text != "" {
			lines = append(lines, "", n.Name, strings.TrimSpace(n.Text))
		}
	}
	if len(asks) > 0 {
		lines = append(append(lines, "", "SE takes the report only with all of this:"), asks...)
	}
	end := "Write your report into " + page + ". The gate changes nothing: it only writes its report."
	if b.Last {
		end = "Write your report into " + page + ", in place of the last one. The gate changes nothing: it only writes its report."
	}
	if b.Since != "" {
		end = "Keep the last report in " + page + ", bring what the change makes wrong there up to date, and add the heading \"" + b.Part +
			"\" with your findings on the change. The gate changes nothing: it only writes its report."
	}
	if !first && b.Since == "" && b.Read != "" {
		end += " Begin it with the line \"Read: " + b.Read + "\", which says what text you got, and then the line \"In short:\"."
	}
	return strings.Join(append(lines, "", end), "\n")
}

// quoted gives a text as a quotation of Markdown; "nothing" for none.
func quoted(text string) string {
	if strings.TrimSpace(text) == "" {
		return "> nothing"
	}
	return "> " + strings.ReplaceAll(strings.TrimSpace(text), "\n", "\n> ")
}

// DeltaNote is the note of the method for the review of a change alone.
const DeltaNote = "the review of a late change" // after the rounds in each list, which has the notes by their names

// ForChange cuts the brief to a change since the commit since: the files paths, with the note of the method for it.
func (b Brief) ForChange(since, part string, paths []string, changed []Changed) Brief {
	b.Since, b.Part, b.Changed = since, part, changed
	b.Paths = append(slices.Clone(paths), b.Report)
	b.Method = append(b.Method, b.delta...)
	return b
}

// BriefOf gives the brief of the gate. The caller reads the files as the gate preparation handed them over: Paths can hold a file
// or a pattern of the top of the project, such as go.mod or *.py, that this project does not have.
func BriefOf(r *Resolution, gate string) (Brief, error) {
	g, ok := r.Use(gate)
	if !ok || g.Kind != "gate" || g.Chapter == 0 {
		return Brief{}, msg.Refuse(errid.ProcessGate, gate+" is no gate of a chapter", "a gate of the process",
			"se state names the gates")
	}
	b := Brief{Gate: gate, Report: g.Owns[0]}
	for _, n := range g.Notes {
		if n.Name == DeltaNote {
			b.delta = append(b.delta, n)
		} else {
			b.Method = append(b.Method, n)
		}
	}
	for _, u := range r.Uses() {
		if u.Chapter == g.Chapter && u.Kind != "gate" {
			b.Paths = append(b.Paths, u.Owns...)
		}
	}
	return b, nil
}
