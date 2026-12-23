package retro

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Redone is a file whose text was corrected twice or more, or came back to an earlier text (F22.d). Works are the pieces of
// work that did it (CardOf). What one piece of work did again cost nothing outside it; each further one cost its own way
// through the checks and the push.
type Redone struct {
	File        string
	Corrections int
	Returns     int
	Works       []string
	Places      []Change // the commits, oldest first
}

// Costs says whether doing it again took a further piece of work.
func (d Redone) Costs() bool { return len(d.Works) > 1 }

// redoneClass is the class of what was corrected twice or changed back and forth. A person decides only what cost something.
const redoneClass = "Corrected twice, or changed back and forth"

// corrects is how the subject of a commit says that it corrects something.
var corrects = regexp.MustCompile(`(?i)\b(fix(e[sd])?|correct(s|ed|ion)?|repair(s|ed)?|revert(s|ed)?|undo(es)?)\b`)

// step is what one commit did to the text of one file.
type step struct {
	by      Change
	was, is string
}

// RedoneIn reads the commits, newest first, as the log gives them. A file came back when a commit gives it a text that it had
// before, over the steps in between. It was corrected twice when two commits say that they correct, and touch it. A bulk
// change counts for no file, nor the commit at which a shallow clone begins, and the same commit on two branches counts once. What cost the most stands first.
func RedoneIn(cs []Change) []Redone {
	files := map[string][]step{}
	for _, c := range slices.Backward(cs) {
		if c.Cut || len(c.Files) >= Bulk {
			continue
		}
		for _, f := range c.Files {
			s := step{c, c.Texts[f].Was, c.Texts[f].Is}
			twice := func(o step) bool { return o.by.Subject == c.Subject && o.was == s.was && o.is == s.is }
			if s.was != s.is && !slices.ContainsFunc(files[f], twice) {
				files[f] = append(files[f], s)
			}
		}
	}
	var out []Redone
	for f, steps := range files {
		d := Redone{File: f}
		in := map[string]bool{}
		var fixes []Change
		for i, s := range steps {
			if corrects.MatchString(s.by.Subject) {
				fixes = append(fixes, s.by)
			}
			if undone := back(steps[:i], s); len(undone) > 0 {
				d.Returns++
				in[s.by.ID] = true
				for _, u := range undone {
					in[u.by.ID] = true
				}
			}
		}
		if len(fixes) > 1 {
			d.Corrections = len(fixes)
			for _, c := range fixes {
				in[c.ID] = true
			}
		}
		if len(in) == 0 {
			continue
		}
		for _, s := range steps {
			if in[s.by.ID] {
				d.Places = append(d.Places, s.by)
				if w := CardOf(s.by); !slices.Contains(d.Works, w) {
					d.Works = append(d.Works, w)
				}
			}
		}
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b Redone) int {
		return cmp.Or(len(b.Works)-len(a.Works), b.Returns-a.Returns, b.Corrections-a.Corrections, cmp.Compare(a.File, b.File))
	})
	return out
}

// back gives the steps that s undoes: those that led from the text that it brings to the text that it found. nil when the
// file never had that text.
func back(before []step, s step) []step {
	var undone []step
	at := s.was
	for _, b := range slices.Backward(before) {
		if s.is == "" || at == "" || b.is != at {
			continue
		}
		undone = append(undone, b)
		if at = b.was; at == s.is {
			return undone
		}
	}
	return nil
}

// told gives those that the retro tells one by one, and costly those that it asks the person about.
func told(ds []Redone) []Redone { return ds[:min(len(ds), mostTold)] }

func costly(ds []Redone) []Finding {
	var out []Finding
	for _, d := range told(ds) {
		if d.Costs() {
			out = append(out, d.finding())
		}
	}
	return out
}

// mostPlaces is the most commits that a finding names; the count says how many there are.
const mostPlaces = 4

func (d Redone) finding() Finding {
	var says, places []string
	if d.Corrections > 0 {
		says = append(says, "corrected in "+count(d.Corrections, "commit", "commits"))
	}
	if d.Returns > 0 {
		says = append(says, "back to an earlier text "+count(d.Returns, "time", "times"))
	}
	for _, c := range d.Places[max(0, len(d.Places)-mostPlaces):] {
		places = append(places, fmt.Sprintf("%s %s", code(c.ID[:min(len(c.ID), 9)]), short(c.Subject, 60)))
	}
	head := strings.Join(says, ", ") + "; "
	if !d.Costs() {
		return plan(code(d.File), head+"all in one piece of work: "+strings.Join(places, "; "), "nothing: it cost no further piece of work")
	}
	return plan(code(d.File), head+count(len(d.Works), "piece", "pieces")+" of work: "+strings.Join(places, "; "),
		onYes+"one work item finds the cause, and adds the test or the rule that holds it")
}
